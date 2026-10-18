"use client";
import { useEffect, useState } from 'react';
import { Copy, Check } from 'lucide-react';
import type { Workspace } from '@/lib/api/contract';
import { Button } from '@/components/ui/button';
import { RequestState } from '@/components/ui/request-state';
import type { ProviderContext } from './shell';
import { useCommand } from './use-command';
import { publicProfileURL, absolutePublicURL, validSiteUsername } from '@/lib/public-site';

export function UsernameEditor({ctx,onBlockedChange}:{ctx:ProviderContext;onBlockedChange?:(blocked:boolean)=>void}) {
 const [value,setValue]=useState(ctx.workspace.username ?? ''),[saved,setSaved]=useState(false),[copied,setCopied]=useState(false),[error,setError]=useState<Error|null>(null);
 const cmd=useCommand(ctx.api);
 const normalized=value.trim().replace(/^@/,'').toLowerCase();
 const valid=validSiteUsername(normalized);
 const changed=normalized!==ctx.workspace.username;
 useEffect(()=>{onBlockedChange?.(changed||cmd.busy||cmd.unknown);return()=>onBlockedChange?.(false)},[changed,cmd.busy,cmd.unknown,onBlockedChange]);
 const path=publicProfileURL(ctx.workspace.username);
 async function refresh(){try{const w=await ctx.api.call<Workspace>('/v1/provider/workspace',{fresh:true});ctx.setWorkspace(w);setValue(w.username ?? '');setError(null);return true}catch(e){if(e instanceof Error)setError(e);return false}}
 async function save(){setSaved(false);setError(null);if(await cmd.run('/v1/provider/workspace/username',{method:'PATCH',body:{username:normalized},version:ctx.workspace.version})){setSaved(await refresh())}}
 async function copy(){try{await navigator.clipboard.writeText(absolutePublicURL(path));setCopied(true)}catch{setError(new Error('کپی انجام نشد؛ آدرس پایین را انتخاب و کپی کن.'))}}
 return <section className="editor-sheet" aria-labelledby="username-heading">
  <h2 id="username-heading">آدرس اختصاصی صفحه</h2>
  <p className="field-note">مشتری‌ها با این آدرس نمونه‌کارهایت را می‌بینند و نوبت می‌گیرند. روزی یک بار می‌توانی نام کاربری را تغییر بدهی؛ لینک قبلی هم کار می‌کند.</p>
  {!validSiteUsername(ctx.workspace.username)?<p className="field-note">لینک قبلی محفوظ است. برای فعال شدن آدرس اختصاصی، یک نام بدون زیرخط انتخاب کن.</p>:null}
  <form onSubmit={e=>{e.preventDefault();void save()}}>
   <label htmlFor="business-username">نام کاربری <span className="requirement">ضروری</span></label>
   <div className="flex items-center gap-2" dir="ltr"><span aria-hidden="true">@</span><input id="business-username" dir="ltr" autoCapitalize="none" autoCorrect="off" spellCheck={false} maxLength={31} value={value} aria-describedby="username-help" disabled={cmd.busy||cmd.unknown} onChange={e=>{setValue(e.target.value);setSaved(false);cmd.clear()}}/></div>
   <p id="username-help" className="field-note">۳ تا ۳۰ حرف انگلیسی، عدد یا خط تیره؛ با حرف شروع و با حرف یا عدد تمام شود.</p>
   <p className="field-note break-all" dir="ltr">{absolutePublicURL(publicProfileURL(normalized))}</p>
   <p className="control-help">{changed?'آزاد بودن این آدرس هنگام ذخیره بررسی می‌شود.':'این آدرس برای آرایشگاه تو ثبت شده؛ می‌توانی همین را نگه داری.'}</p>
   {changed?<button type="button" className="text-action" disabled={cmd.busy||cmd.unknown} onClick={()=>setValue(ctx.workspace.username)}>نگه داشتن آدرس فعلی</button>:null}
   <RequestState error={error??cmd.error}/>
   <div className="action-row"><Button type="submit" loading={cmd.busy} disabled={cmd.busy||(!cmd.unknown&&(!valid||!changed))}>{cmd.busy?'در حال ذخیره…':cmd.unknown?'بررسی نتیجهٔ درخواست':'ذخیرهٔ نام کاربری'}</Button><Button type="button" variant="outline" onClick={()=>void copy()}><Copy size={16}/>{copied?'کپی شد':'کپی لینک فعلی'}</Button>{(error||cmd.error)&&!cmd.unknown?<Button type="button" variant="outline" onClick={()=>void refresh()}>خواندن نسخهٔ تازه</Button>:null}</div>
   {saved?<p role="status" className="saved-banner"><Check size={16}/>آدرس صفحه ذخیره شد.</p>:null}
  </form>
 </section>;
}
