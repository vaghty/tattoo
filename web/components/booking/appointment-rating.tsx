"use client";
import { useEffect, useState } from "react";
import { Button } from "@/components/ui/button";
import { Dialog, DialogTrigger, DialogContent, DialogTitle, DialogDescription } from "@/components/ui/dialog";
import { RequestState } from "@/components/ui/request-state";
import { useSession, type SessionAPI } from "@/components/auth/session-provider";
import { RequestError } from "@/lib/api/client";
import { useCommand } from "@/components/provider/use-command";

type Vote = {rating: {stars:number;version:number}|null; version:number; eligible:boolean};
type API = SessionAPI;
const fa = new Intl.NumberFormat("fa-IR");

export function AppointmentRating({id}:{id:string}) {
  const [open,setOpen]=useState(false);
  const {session}=useSession("customer");
  return <Dialog open={open} onOpenChange={setOpen}>
    <DialogTrigger asChild><Button type="button" variant="outline">امتیاز همین نوبت</Button></DialogTrigger>
    {open && <Editor api={session.api} id={id} close={()=>setOpen(false)}/>}
  </Dialog>;
}

function Editor({api,id,close}:{api:API;id:string;close:()=>void}) {
  const path="/v1/customer/bookings/"+encodeURIComponent(id)+"/rating";
  const [vote,setVote]=useState<Vote|null>(null);
  const [stars,setStars]=useState(0);
  const [error,setError]=useState<Error|null>(null);
  const [epoch,setEpoch]=useState(0);
  const command=useCommand(api);
  useEffect(()=>{
    const controller=new AbortController();
    setError(null);setVote(null);
    void api.call<Vote>(path,{fresh:true,signal:controller.signal}).then(result=>{
      if(!controller.signal.aborted){setVote(result);setStars(result.rating?.stars??0);}
    }).catch(error=>{if(!controller.signal.aborted&&error instanceof Error)setError(error);});
    return()=>controller.abort();
  },[api,path,epoch]);
  const locked=command.busy||command.unknown;
  const stale=command.error instanceof RequestError&&command.error.code==="reviews.version_conflict";
  const reload=()=>{command.clear();setEpoch(n=>n+1);};
  async function save(method:"PUT"|"DELETE"){
    if(!vote)return;
    if(await command.run(path,{method,version:vote.version,...(method==="PUT"?{body:{stars}}:{})}))close();
  }
  return <DialogContent allowBackdropClose={!locked && stars === (vote?.rating?.stars ?? 0)} onEscapeKeyDown={e=>{if(locked)e.preventDefault();}}>
    <DialogTitle>امتیاز همین نوبت</DialogTitle>
    <DialogDescription>این امتیاز فقط برای این نوبت است و میانگین کلی کسب‌وکار را تغییر نمی‌دهد.</DialogDescription>
    <RequestState pending={!vote&&!error} error={error} retry={reload}/>
    <RequestState error={command.error} retry={command.unknown?()=>void command.retry().then(ok=>{if(ok)close()}):stale?reload:undefined}/>
    {vote && <form onSubmit={event=>{event.preventDefault();void save("PUT");}}>
      {vote.eligible ? <fieldset disabled={locked||stale}>
        <legend>چند ستاره به این نوبت می‌دهی؟</legend>
        {[1,2,3,4,5].map(value=><label key={value} className="block">
          <input type="radio" name="appointment-stars" checked={stars===value} onChange={()=>setStars(value)}/>
          {" "+fa.format(value)+" ستاره"}
        </label>)}
      </fieldset>:<p>فقط نوبت قطعی را می‌توان امتیاز داد.</p>}
      <div className="booking-receipt-actions">
        {vote.eligible?<Button type="submit" disabled={!stars||locked||stale}>{vote.rating?"ذخیرهٔ امتیاز نوبت":"ثبت امتیاز نوبت"}</Button>:null}
        {vote.rating?<Button type="button" variant="outline" disabled={locked||stale} onClick={()=>void save("DELETE")}>برداشتن امتیاز نوبت</Button>:null}
      </div>
    </form>}
  </DialogContent>;
}
