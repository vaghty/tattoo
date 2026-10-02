"use client";
import { useState } from 'react';
import { Copy, Check } from 'lucide-react';
import type { Workspace } from '@/lib/api/contract';
import { Button } from '@/components/ui/button';
import { RequestState } from '@/components/ui/request-state';
import type { ProviderContext } from './shell';
import { useCommand } from './use-command';

export function UsernameEditor({ctx}:{ctx:ProviderContext}) {
 const [value,setValue]=useState(ctx.workspace.username ?? ''),[saved,setSaved]=useState(false),[copied,setCopied]=useState(false),[error,setError]=useState<Error|null>(null);
 const cmd=useCommand(ctx.api);
 const normalized=value.trim().replace(/^@/,'').toLowerCase();
 const valid=/^[a-z][a-z0-9_]{2,29}$/.test(normalized);
 const changed=normalized!==ctx.workspace.username;
 const path=`/business/@${ctx.workspace.username}`;
 async function refresh(){try{const w=await ctx.api.call<Workspace>('/v1/provider/workspace');ctx.setWorkspace(w);setValue(w.username ?? '');setError(null)}catch(e){if(e instanceof Error)setError(e)}}
 async function save(){setSaved(false);setError(null);if(await cmd.run('/v1/provider/workspace/username',{method:'PATCH',body:{username:normalized},version:ctx.workspace.version})){setSaved(true);await refresh()}}
 async function copy(){try{await navigator.clipboard.writeText(window.location.origin+path);setCopied(true)}catch{setError(new Error('کپی انجام نشد؛ آدرس پایین را انتخاب و کپی کن.'))}}
 return <section className="editor-sheet" aria-labelledby="username-heading">
  <h2 id="username-heading">آدرس اختصاصی صفحه</h2>
  <p className="field-note">مشتری‌ها با این آدرس نمونه‌کارهایت را می‌بینند و نوبت می‌گیرند. روزی یک بار می‌توانی نام کاربری را تغییر بدهی؛ لینک قبلی هم کار می‌کند.</p>
  <form onSubmit={e=>{e.preventDefault();void save()}}>
   <label htmlFor="business-username">نام کاربری</label>
   <div className="flex items-center gap-2" dir="ltr"><span aria-hidden="true">@</span><input id="business-username" dir="ltr" autoCapitalize="none" autoCorrect="off" spellCheck={false} maxLength={31} value={value} aria-describedby="username-help" disabled={cmd.busy||cmd.unknown} onChange={e=>{setValue(e.target.value);setSaved(false);cmd.clear()}}/></div>
   <p id="username-help" className="field-note">۳ تا ۳۰ حرف انگلیسی، عدد یا زیرخط؛ با حرف شروع شود.</p>
   <p className="field-note break-all" dir="ltr">{typeof window!=='undefined'?window.location.origin:''}/business/@{normalized}</p>
   <RequestState error={error??cmd.error}/>
   <div className="action-row"><Button type="submit" disabled={cmd.busy||(!cmd.unknown&&(!valid||!changed))}>{cmd.busy?'در حال ذخیره…':cmd.unknown?'بررسی نتیجهٔ درخواست':'ذخیرهٔ نام کاربری'}</Button><Button type="button" variant="outline" onClick={()=>void copy()}><Copy size={16}/>{copied?'کپی شد':'کپی لینک فعلی'}</Button>{cmd.error&&!cmd.unknown?<Button type="button" variant="outline" onClick={()=>void refresh()}>خواندن نسخهٔ تازه</Button>:null}</div>
   {saved?<p role="status" className="saved-banner"><Check size={16}/>آدرس صفحه ذخیره شد.</p>:null}
  </form>
 </section>;
}
