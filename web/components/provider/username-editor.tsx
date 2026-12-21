"use client";
import {readDraft,writeDraft} from '@/lib/setup/draft';
import { useEffect, useRef, useState } from 'react';
import { Copy, Check } from 'lucide-react';
import type { Workspace } from '@/lib/api/contract';
import { Button } from '@/components/ui/button';
import { RequestState } from '@/components/ui/request-state';
import type { ProviderContext } from './shell';
import { useCommand } from './use-command';
import { platformURL, absolutePublicURL, validSiteUsername } from '@/lib/public-site';

export function UsernameEditor({ctx,onBlockedChange}:{ctx:ProviderContext;onBlockedChange?:(blocked:boolean)=>void}) {
 const key='username:'+ctx.profile.id+':'+ctx.workspace.id+':'+ctx.workspace.version;
 const [value,setValue]=useState(()=>readDraft(key,ctx.workspace.username??'')),[saved,setSaved]=useState(false),[copied,setCopied]=useState(false),[error,setError]=useState<Error|null>(null);
 const cmd=useCommand(ctx.api);
 const input=useRef<HTMLInputElement>(null),saving=useRef(false);
 useEffect(()=>{if(error||cmd.error)input.current?.focus()},[error,cmd.error]);
 const normalized=value.trim().replace(/^@/,'').toLowerCase();
 const valid=validSiteUsername(normalized);
 const changed=normalized!==ctx.workspace.username;
 useEffect(()=>{onBlockedChange?.(changed||cmd.busy||cmd.unknown);return()=>onBlockedChange?.(false)},[changed,cmd.busy,cmd.unknown,onBlockedChange]);
 useEffect(()=>{if(!saved)return;const timer=setTimeout(()=>setSaved(false),4000);return()=>clearTimeout(timer)},[saved]);
 const path=platformURL('/business/@'+encodeURIComponent(ctx.workspace.username));
 async function refresh(){try{const w=await ctx.api.call<Workspace>('/v1/provider/workspace',{fresh:true});writeDraft(key);ctx.setWorkspace(w);setValue(w.username ?? '');setError(null);return true}catch(e){if(e instanceof Error)setError(e);return false}}
 async function save(){if(saving.current||(!changed&&!cmd.unknown))return;if(!valid&&!cmd.unknown){setError(new Error('نام کاربری باید ۳ تا ۳۰ حرف انگلیسی، عدد یا خط تیره باشد.'));input.current?.focus();return}saving.current=true;setSaved(false);setError(null);try{if(cmd.unknown ? await cmd.retry() : await cmd.run('/v1/provider/workspace/username',{method:'PATCH',body:{username:normalized},version:ctx.workspace.version})){setSaved(await refresh())}}finally{saving.current=false}}
 async function copy(){try{await navigator.clipboard.writeText(absolutePublicURL(path));setCopied(true)}catch{setError(new Error('کپی انجام نشد؛ آدرس پایین را انتخاب و کپی کن.'))}}
 return <section className="editor-sheet" aria-labelledby="username-heading">
  <h2 id="username-heading">نام کاربری و آدرس عمومی صفحه</h2>
  <p className="field-note">مشتری‌ها با این آدرس نمونه‌کارهایت را می‌بینند و نوبت می‌گیرند. روزی یک بار می‌توانی نام کاربری را تغییر بدهی؛ لینک قبلی هم کار می‌کند.</p>
  <p className="field-note">زیردامنهٔ پرو از بخش «صفحهٔ من» جداگانه مدیریت می‌شود.</p>
  <form onSubmit={e=>{e.preventDefault();void save()}}>
   <label htmlFor="business-username">نام کاربری <span className="requirement">ضروری</span></label>
   <div className="flex items-center gap-2" dir="ltr"><span aria-hidden="true">@</span><input ref={input} id="business-username" dir="ltr" autoCapitalize="none" autoCorrect="off" spellCheck={false} maxLength={31} value={value} aria-describedby="username-help" disabled={cmd.busy||cmd.unknown} onChange={e=>{writeDraft(key,e.target.value);setValue(e.target.value);setSaved(false);setError(null);cmd.clear()}}/></div>
   <p id="username-help" className="field-note">۳ تا ۳۰ حرف انگلیسی، عدد یا خط تیره؛ با حرف شروع و با حرف یا عدد تمام شود.</p>
   <p className="field-note break-all" dir="ltr">{absolutePublicURL(platformURL('/business/@'+encodeURIComponent(normalized)))}</p>
   <p className="control-help">{changed?'آزاد بودن این آدرس هنگام ذخیره بررسی می‌شود.':'این آدرس برای آرایشگاه تو ثبت شده؛ می‌توانی همین را نگه داری.'}</p>
   {changed?<button type="button" className="text-action" disabled={cmd.busy||cmd.unknown} onClick={()=>{writeDraft(key);setValue(ctx.workspace.username)}}>نگه داشتن آدرس فعلی</button>:null}
   <div className={(error||cmd.error)?"autosave-toast autosave-error":undefined}><RequestState error={error??cmd.error}/></div>
   <div className="action-row">{changed&&!cmd.unknown&&<Button type="submit" disabled={cmd.busy}>ذخیره نام کاربری</Button>}{cmd.unknown?<Button type="submit" loading={cmd.busy}>بررسی نتیجهٔ درخواست</Button>:null}<Button type="button" variant="outline" onClick={()=>void copy()}><Copy size={16}/>{copied?'کپی شد':'کپی لینک فعلی'}</Button>{(error||cmd.error)&&!cmd.unknown?<Button type="button" variant="outline" onClick={()=>void refresh()}>خواندن نسخهٔ تازه</Button>:null}</div>
   {saved?<p role="status" className="autosave-toast"><Check size={16}/>آدرس صفحه ذخیره شد.</p>:null}
  </form>
 </section>;
}
