"use client";
import { useEffect, useRef, useState } from "react";
import { CustomerAuth } from "@/components/booking/customer-auth";
import { useSession, type SessionAPI } from "@/components/auth/session-provider";
import { useCommand } from "@/components/provider/use-command";
import { Button } from "@/components/ui/button";
import { RequestState } from "@/components/ui/request-state";
import { createClient, RequestError } from "@/lib/api/client";
import type { BusinessComment, BusinessCommentPage } from "@/lib/api/contract";
import { ReviewThread } from "./review-thread";
import { fa } from "./feed";
import "./review-thread.css";
import "./reviews.css";

export function BusinessComments({ username, reviewFromNotice }: { username: string; reviewFromNotice?: string }) {
  const { session, profile, status, suspended, error } = useSession("customer");
  const [login, setLogin] = useState(false);
  useEffect(() => { void session.ensure(); }, [session]);
  const signed = status === "authenticated" && Boolean(profile) && !suspended;
  return <section className="thread-content" aria-labelledby="business-comments-title">
    <div><h3 id="business-comments-title">کامنت‌های کسب‌وکار</h3>
      <p className="review-muted">برای نوشتن کامنت نیازی به رزرو یا دادن امتیاز نیست.</p></div>
    {error ? <RequestState error={error} retry={() => void session.ensure(true)}/> : null}
    {login && !signed && status === "anonymous" && !suspended
      ? <CustomerAuth allowUnnamed onReady={() => void session.ensure(true)}/> : null}
    <CommentList key={signed ? profile?.id : "public"} username={username} api={session.api} signed={signed}
      reviewFromNotice={reviewFromNotice} beginOpen={login && signed} askLogin={!signed && !login ? () => setLogin(true) : undefined}/>
  </section>;
}

export function ProviderComments({ api, reviewFromNotice }: { api: SessionAPI; reviewFromNotice?: string }) {
  return <CommentList api={api} signed provider reviewFromNotice={reviewFromNotice}/>;
}

type Task = { mode:"edit" | "delete" | "hide"; item:BusinessComment };
function CommentList({ username, api, signed, provider=false, beginOpen=false, askLogin, reviewFromNotice }:{
  username?:string; api:SessionAPI; signed:boolean; provider?:boolean; beginOpen?:boolean; askLogin?:()=>void; reviewFromNotice?:string;
}) {
  const [http] = useState(createClient);
  const [open, setOpen] = useState(beginOpen);
  const [task, setTask] = useState<Task | null>(null);
  const [text, setText] = useState("");
  const [notice, setNotice] = useState("");
  const [page, setPage] = useState<BusinessCommentPage | null>(null);
  const [cursor, setCursor] = useState("");
  const [epoch, setEpoch] = useState(0);
  const [pending, setPending] = useState(true);
  const [error,setError] = useState<Error|null>(null);
  const focus=useRef<HTMLTextAreaElement>(null);
  const cmd=useCommand(api);
  const locked=cmd.busy||cmd.unknown;
  const stale=cmd.error instanceof RequestError && cmd.error.code==="reviews.version_conflict";
  const path=provider ? "/v1/provider/comments"
    : "/v1/"+(signed ? "customer" : "public")+"/businesses/"+encodeURIComponent(username ?? "")+"/comments";
  useEffect(() => () => http.dispose(),[http]);
  useEffect(() => {
    const ctrl=new AbortController();
    const url=path+"?"+new URLSearchParams({cursor});
    const read=signed ? api.call<BusinessCommentPage>(url,{signal:ctrl.signal,fresh:true})
      : http.request<BusinessCommentPage>(url,{signal:ctrl.signal});
    setPending(true);setError(null);
    void read.then(data=>{if(!ctrl.signal.aborted)setPage(data);})
      .catch(error=>{if(!ctrl.signal.aborted&&error instanceof Error){setError(error);setPage(null);}})
      .finally(()=>{if(!ctrl.signal.aborted)setPending(false);});
    return()=>ctrl.abort();
  },[api,http,path,cursor,epoch,signed]);

  function begin(next:Task|null) {
    if(locked)return;
    cmd.clear();setTask(next);setText(next?.mode==="edit"?next.item.comment:"");setNotice("");setOpen(true);
    if(next?.mode!=="delete")requestAnimationFrame(()=>focus.current?.focus());
  }
  function refresh(){setCursor("");setEpoch(i=>i+1);}
  async function save(){
    const dest=task ? path+"/"+encodeURIComponent(task.item.id) : path;
    let ok:boolean;
    if(cmd.unknown)ok=await cmd.retry();
    else if(task?.mode==="hide"){ok=await cmd.run(dest+"/hide",{method:"POST",version:task.item.version,body:{reason:text.trim()}});}
    else if(task?.mode==="delete"){ok=await cmd.run(dest,{method:"DELETE",version:task.item.version});}
    else if(task?.mode==="edit"){ok=await cmd.run(dest,{method:"PATCH",version:task.item.version,body:{comment:text.trim()}});}
    else{ok=await cmd.run(dest,{method:"POST",body:{comment:text.trim()}});}
    if(ok){setTask(null);setText("");setOpen(false);setNotice("تغییر کامنت ثبت شد.");refresh();}
  }

  return <div className="thread-content">
    {reviewFromNotice ? <ReviewThread key={reviewFromNotice}
      review={{ id: reviewFromNotice, state: 'active', comment: '' }} username={username}
      providerApi={provider ? api : undefined} fromNotice/> : null}
    {!provider && !open ? signed
      ? <Button type="button" onClick={()=>begin(null)}>ثبت کامنت</Button>
      : askLogin ? <Button type="button" onClick={askLogin}>ثبت کامنت</Button> : null
      : null}
    {open && signed ? <form className="thread-composer" onSubmit={event=>{event.preventDefault();void save();}}>
      {task?.mode === "delete" ? <p>با حذف کامنت، گفت‌وگوی زیر آن نیز از صفحه کنار می‌رود.</p> :
        <label className="review-field">{task?.mode==="hide" ? "دلیل پنهان‌کردن کامنت" : "متن کامنت"}
          <textarea ref={focus} rows={3} maxLength={task?.mode==="hide"?500:1000}
            value={text} onChange={event=>setText(event.target.value)} disabled={locked}/>
        </label>}
      <RequestState error={cmd.error} retry={cmd.unknown?()=>void save():stale?()=>{cmd.clear();setTask(null);setOpen(false);refresh();}:undefined}/>
      <div className="thread-actions">
        <Button type="submit" disabled={locked||stale||(task?.mode!=="delete"&&text.trim().length<(task?.mode==="hide"?8:1))}>
          {task?.mode==="hide"?"تأیید پنهان‌کردن کامنت":task?.mode==="delete"?"تأیید حذف کامنت":task?.mode==="edit"?"ذخیرهٔ کامنت":"ارسال کامنت"}
        </Button>
        <Button type="button" variant="outline" disabled={locked} onClick={()=>{cmd.clear();setOpen(false);setTask(null);}}>انصراف</Button>
      </div>
    </form>:null}
    {notice&&<p role="status">{notice}</p>}
    <RequestState error={error} pending={pending} retry={()=>setEpoch(i=>i+1)}/>
    {page&&!pending&&!error ? <>
      {page.count ? <p className="review-muted">{fa.format(page.count)} کامنت فعال</p> : <p className="review-muted">هنوز کامنتی ثبت نشده است.</p>}
      <div className="review-items">{page.items.map(item => <article key={item.id} className="review-item">
        <div className="review-top">
          <strong>{item.mine?"کامنت شما":"کامنت مشتری"}</strong>
          {item.verified_booking ? <small className="review-badge">نوبت تأییدشده</small> : null}
        </div>
        {item.state==="active" ? <p className="review-comment" dir="auto">{item.comment}</p>
          : <p className="review-muted">متن این کامنت پنهان شده است.</p>}
        <div className="thread-actions">
          {!locked&&item.state==="active"&&<ReviewThread review={item} username={username} providerApi={provider?api:undefined}/>}
          {!provider&&item.mine&&item.version ? <>
            {item.state==="active"&&<Button type="button" variant="ghost" disabled={locked} onClick={()=>begin({mode:"edit",item})}>ویرایش کامنت</Button>}
            <Button type="button" variant="ghost" disabled={locked} onClick={()=>begin({mode:"delete",item})}>حذف کامنت</Button>
          </> : provider&&item.version ? <Button type="button" variant="ghost" disabled={locked} onClick={()=>begin({mode:"hide",item})}>پنهان‌کردن کامنت</Button> : null}
        </div>
      </article>)}</div>
      {cursor||page.next_cursor ? <div className="thread-actions">
        {cursor&&<Button type="button" variant="outline" disabled={locked} onClick={refresh}>تازه‌ترین کامنت‌ها</Button>}
        {page.next_cursor&&<Button type="button" variant="outline" disabled={locked} onClick={()=>setCursor(page.next_cursor)}>کامنت‌های قدیمی‌تر</Button>}
      </div> : null}
    </>:null}
  </div>;
}
