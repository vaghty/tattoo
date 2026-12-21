"use client";
import { useLeaveGuard } from "@/components/provider/use-leave-guard";
import { useCallback, useEffect, useRef, useState } from "react";
import { Dialog, DialogContent, DialogDescription, DialogTitle, DialogTrigger } from "@/components/ui/dialog";
import { RequestState } from "@/components/ui/request-state";
import { Button } from "@/components/ui/button";
import { useSession, type SessionAPI } from "@/components/auth/session-provider";
import { CustomerAuth } from "@/components/booking/customer-auth";
import { useCommand } from "@/components/provider/use-command";
import { createClient, RequestError } from "@/lib/api/client";
import type { BusinessComment, BusinessReviewReply, BusinessReviewThread } from "@/lib/api/contract";
import { fa } from "./feed";
import "./review-thread.css";

type Props = { review: Pick<BusinessComment, "id" | "state" | "comment">; username?: string; providerApi?: SessionAPI; fromNotice?: boolean };

function discardReply() {
  return window.confirm("پاسخ ارسال نشده است. متن را کنار می‌گذاری؟");
}

export function ReviewThread(props: Props) {
  const [open, setOpen] = useState(Boolean(props.fromNotice));
  const lock = useRef(false);
  const draft = useRef(false);
  if (props.review.state !== "active") return null;
  return <Dialog open={open} onOpenChange={state => { if (state || (!lock.current && (!draft.current || discardReply()))) setOpen(state); }}>
    <DialogTrigger asChild><Button type="button" variant="outline">{props.fromNotice ? "گفت‌وگوی این اعلان" : "گفت‌وگو"}</Button></DialogTrigger>
    {open ? <ThreadDialog {...props} guard={lock} draft={draft}/> : null}
  </Dialog>;
}

function ThreadDialog({ review, username, providerApi, guard, draft }: Props & { guard: React.RefObject<boolean>; draft: React.RefObject<boolean> }) {
  const { session, profile, workspace, status, suspended, error } = useSession(providerApi ? "provider" : "customer");
  const [login, setLogin] = useState(false);
  useEffect(() => { if (!providerApi) void session.ensure(); }, [providerApi, session]);
  const signed = Boolean(providerApi) || (status === "authenticated" && Boolean(profile) && !suspended);
  const owner = JSON.stringify([review.id, username, providerApi ? "provider" : "customer", profile?.id, workspace?.id, signed]);
  return <DialogContent className="review-dialog thread-dialog"
    onEscapeKeyDown={event => { if (guard.current) event.preventDefault(); }}
    onPointerDownOutside={event => { if (guard.current || draft.current || (login && !signed)) event.preventDefault(); }}>
    <DialogTitle>گفت‌وگوی نظر</DialogTitle>
    <DialogDescription>کسب‌وکار و مشتریان می‌توانند پاسخ بدهند. پاسخ‌ها امتیاز کسب‌وکار را تغییر نمی‌دهند.</DialogDescription>
    {review.comment ? <blockquote className="thread-root review-comment" dir="auto">{review.comment}</blockquote> : null}
    {!providerApi && error ? <RequestState error={error} retry={() => void session.ensure(true)}/> : null}
    {!providerApi && login && !signed && status === "anonymous" && !suspended
      ? <CustomerAuth allowUnnamed onReady={() => void session.ensure(true)}/> : null}
    <ThreadContents key={owner} review={review.id} username={username}
      signed={signed} sessionApi={providerApi ?? session.api} provider={Boolean(providerApi)}
      askLogin={!providerApi && !signed && !login ? () => setLogin(true) : undefined} guard={guard} draft={draft}/>
  </DialogContent>;
}

const when = new Intl.DateTimeFormat("fa-IR", { dateStyle:"medium", timeZone:"Asia/Tehran" });
function roleName(role: BusinessReviewReply["role"]) { return role === "provider" ? "کسب‌وکار" : "مشتری"; }
type Task = { mode: "reply" | "edit" | "hide" | "delete"; item: BusinessReviewReply };
function ThreadContents({ review, username, signed, sessionApi, provider, askLogin, guard, draft }:{
  review:string; username?:string; signed:boolean; sessionApi:SessionAPI; provider:boolean; askLogin?:()=>void;
  guard:React.RefObject<boolean>; draft:React.RefObject<boolean>;
}) {
  const [http] = useState(createClient);
  const [replyID, setReplyID] = useState("");
  const [committed, setCommitted] = useState("");
  const [text, setText] = useState("");
  const [task, setTask] = useState<Task | null>(null);
  const [page, setPage] = useState<BusinessReviewThread | null>(null);
  const [cursor, setCursor] = useState("");
  const [epoch, setEpoch] = useState(0);
  const [pending, setPending] = useState(true);
  const [error, setError] = useState<Error | null>(null);
  const focus = useRef<HTMLTextAreaElement>(null);
  const base = provider ? "/v1/provider/comments/" + encodeURIComponent(review)
    : "/v1/" + (signed ? "customer" : "public") + "/businesses/" + encodeURIComponent(username ?? "") + "/comments/" + encodeURIComponent(review);
  const path = base + "/replies";
  const command = useCommand(sessionApi);
  const awaitingReply = Boolean(replyID && !page?.items.some(item => item.id === replyID));
  const locked = command.busy || command.unknown;
  useLeaveGuard(locked || Boolean(text.trim()));
  const stale = command.error instanceof RequestError && command.error.code === "reviews.version_conflict";
  const closed = error instanceof RequestError && error.status === 404;
  const latest = useCallback(() => { setCursor(""); setEpoch(i=>i+1); }, []);
  useEffect(() => () => http.dispose(), [http]);
  useEffect(() => { guard.current = locked; return () => { guard.current = false; }; }, [guard, locked]);
  useEffect(() => { draft.current = Boolean(text.trim()); return () => { draft.current = false; }; }, [draft, text]);
  useEffect(() => {
    const ctrl = new AbortController();
    const url = path + "?" + new URLSearchParams({cursor});
    const read = signed
      ? sessionApi.call<BusinessReviewThread>(url, {signal:ctrl.signal,fresh:true})
      : http.request<BusinessReviewThread>(url, {signal:ctrl.signal});
    setPending(true); setError(null);
    void read.then(data => { if (!ctrl.signal.aborted) setPage(data); })
      .catch(error => { if (!ctrl.signal.aborted && error instanceof Error) {setError(error);setPage(null);} })
      .finally(() => { if (!ctrl.signal.aborted) setPending(false); });
    return () => ctrl.abort();
  }, [sessionApi, http, path, cursor, epoch, signed]);
  function begin(mode: Task["mode"], item: BusinessReviewReply) {
    if (locked || (text.trim() && !discardReply())) return;
    command.clear();setTask({mode,item});setText(mode === "edit" ? item.comment : "");
    setReplyID("");
    setCommitted("");
    if (mode!=="delete") requestAnimationFrame(() => focus.current?.focus());
  }
  async function submit() {
    if (!signed || closed || pending || stale || command.busy) return;
    const dest = task ? path + "/" + encodeURIComponent(task.item.id) : path;
    let ok: boolean;
    if (command.unknown && task && task.mode !== "reply") {
      ok = await command.retry();
    } else if (task?.mode === "hide") {
      ok=await command.run(dest+"/hide", {method:"POST",version:task.item.version,body:{reason:text.trim()}});
    } else if (task?.mode === "edit") {
      ok=await command.run(dest, {method:"PATCH",version:task.item.version, body:{comment:text.trim()}});
    } else if (task?.mode === "delete") {
      ok=await command.run(dest, {method:"DELETE", version:task.item.version});
    } else {
      const result = {current: null as unknown};
      ok=command.unknown ? await command.retry(result) : await command.run(path, {method:"POST",body:{comment:text.trim(), ...(task?.mode==="reply" ? {reply_to_id:task.item.id} : {})}}, result);
      if (ok) {
        const data = result.current;
        const id = data && typeof data === "object" && "id" in data && typeof data.id === "string" ? data.id : "";
        setReplyID(id);
        setTask(null);
        setText("");
        setCommitted(id ? "پاسخت ثبت شد." : "فهرست پاسخ‌ها را بررسی کن.");
        latest();
      }
      return;
    }
    if (ok) {setTask(null);setText("");setCommitted("تغییر گفت‌وگو ثبت شد.");latest();}
  }
  return <div className="thread-content">
    {closed ? <p role="status">این گفت‌وگو در دسترس نیست یا حذف شده است.</p> : <RequestState pending={pending} error={error} retry={() => setEpoch(i=>i+1)}/>}
    {page ? <>
      <p className="review-muted">{fa.format(page.count)} پاسخ فعال</p>
      <ol className="thread-items" aria-label="پاسخ‌های نظر">
        {page.items.map(item => <li className="thread-item" key={item.id} id={"thread-"+item.id}>
          <div className="review-top">
            <span className={item.role === "provider" ? "review-badge" : undefined}>{roleName(item.role)}{item.mine ? " (شما)" : ""}</span>
            <time className="review-muted" dateTime={item.created_at}>{when.format(new Date(item.created_at))}</time>
          </div>
          {item.reply_to_id && item.reply_to_role ? <small className="thread-mention">در پاسخ به {roleName(item.reply_to_role)}</small> : null}
          {item.state === "active" ? <p className="review-comment" dir="auto">{item.comment}</p>
            : <p className="review-muted">{item.state === "hidden" ? "متن پاسخ پنهان شده است." : "این پاسخ حذف شده است."}</p>}
          {signed && item.state === "active" ? <div className="thread-actions">
            <Button type="button" variant="ghost" disabled={locked} onClick={() => begin("reply",item)}>پاسخ</Button>
            {item.mine && item.version ? <>
              <Button type="button" variant="ghost" disabled={locked} onClick={() => begin("edit",item)}>ویرایش پاسخ</Button>
              <Button type="button" variant="ghost" disabled={locked} onClick={() => begin("delete",item)}>حذف پاسخ</Button>
            </> : provider && item.version ? <Button type="button" variant="ghost" disabled={locked} onClick={() => begin("hide",item)}>پنهان‌کردن پاسخ</Button> : null}
          </div> : null}
        </li>)}
      </ol>
      {!page.items.length ? <p>هنوز پاسخی ثبت نشده است.</p> : null}
      {(page.next_cursor || cursor) ? <div className="thread-actions">
        {cursor && <Button variant="outline" type="button" disabled={pending || locked} onClick={latest}>تازه‌ترین پاسخ‌ها</Button>}
        {page.next_cursor && <Button variant="outline" type="button" disabled={pending || locked} onClick={() => setCursor(page.next_cursor)}>پاسخ‌های قدیمی‌تر</Button>}
      </div> : null}
    </> : null}
    {page && askLogin ? <Button type="button" onClick={askLogin}>ورود برای پاسخ</Button> : null}
    {page && signed ? <form className="thread-composer" onSubmit={event => {event.preventDefault();void submit();}}>
      {task?.mode === "reply" ? <p className="thread-mention">در حال پاسخ به {roleName(task.item.role)}</p> : null}
      {task?.mode === "delete" ? <p>از حذف متن این پاسخ مطمئنی؟ جای آن در گفت‌وگو باقی می‌ماند.</p> :
        <label className="review-field">{task?.mode === "hide" ? "دلیل پنهان‌کردن پاسخ" : "متن پاسخ"}
          <textarea ref={focus} rows={3} maxLength={task?.mode === "hide" ? 500 : 1000} value={text}
            onChange={event => {setCommitted("");setReplyID("");setText(event.target.value);}} disabled={locked}/>
        </label>}
      <RequestState error={command.error} retry={command.unknown ? () => void submit() : stale ? () => { if (text.trim() && !discardReply()) return; command.clear();setTask(null);setText("");latest(); } : undefined}/>
      <div className="thread-actions">
        <Button type="submit" disabled={locked || stale || pending || (task?.mode !== "delete" && text.trim().length < (task?.mode === "hide" ? 8 : 1))}>
          {task?.mode === "hide" ? "تأیید پنهان‌کردن پاسخ" : task?.mode === "delete" ? "تأیید حذف پاسخ" : task?.mode === "edit" ? "ذخیرهٔ پاسخ" : "ارسال پاسخ"}
        </Button>
        {task ? <Button type="button" variant="outline" disabled={locked} onClick={() => {if (text.trim() && !discardReply()) return;command.clear();setTask(null);setText("");}}>انصراف</Button> : null}
      </div>
      {committed && <p role="status">{committed}</p>}
      {awaitingReply && !pending && !cursor && <Button type="button" variant="outline" onClick={latest}>تازه‌سازی پاسخ‌ها</Button>}
    </form> : null}
  </div>;
}
