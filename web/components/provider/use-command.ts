"use client";
import { useRef, useState } from 'react';
import { commandKey, RequestError, type Options } from '@/lib/api/client';
import type { ProviderContext } from './shell';
import { useLeaveGuard } from './use-leave-guard';
// Keep the exact logical command after a timeout. A retry cannot become a second appointment.
export function useCommand(api:ProviderContext['api']){
 const [busy,setBusy]=useState(false),[error,setError]=useState<Error|null>(null),[unknown,setUnknown]=useState(false);
 const pending=useRef<{path:string;options:Options}|null>(null),lock=useRef(false);
 useLeaveGuard(busy||unknown);
 async function run(path:string,options:Options,result?:{current:unknown}):Promise<boolean>{
  if(lock.current)return false;lock.current=true;setBusy(true);setError(null);
  const retrying=!!pending.current;
  const attempt=pending.current??{path,options:{...options,key:commandKey()}};pending.current=attempt;
  try{const data=await api.call(attempt.path,attempt.options);if(result)result.current=data;pending.current=null;setUnknown(false);return true}
  catch(e){
   // A rejected retry only describes that transport attempt. It cannot resolve the first write.
   const interrupted=retrying&&e instanceof RequestError&&[0,408,429].includes(e.status);
   const aborted=e instanceof Error&&e.name==='AbortError';
   const uncertain=interrupted||aborted||(e instanceof RequestError&&(e.outcomeUnknown||e.code==='command.in_flight'));
   if(interrupted||aborted)setError(new Error('نتیجهٔ درخواست هنوز روشن نیست. همان درخواست را دوباره بررسی کن.'));
   else if(e instanceof Error)setError(e);
   setUnknown(uncertain);
   if(!uncertain)pending.current=null;
   return false;
  }
  finally{lock.current=false;setBusy(false)}
 }
 function clear(){if(!pending.current){setError(null);setUnknown(false)}}
 function retry(){
  const attempt=pending.current;
  return attempt ? run(attempt.path,attempt.options) : Promise.resolve(false);
 }
 return {run,retry,busy,error,unknown,clear};
}
