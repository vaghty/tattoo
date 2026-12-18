// Tab-local, scoped by realm, actor, resource and base revision. Never store files or customer briefs.
export function readDraft<T>(key:string,fallback:T):T{
 try{return JSON.parse(sessionStorage.getItem('draft:'+key)??'null')??fallback}
 catch{return fallback}
}
export function writeDraft(key:string,value?:unknown){
 try{
  if(value===undefined)sessionStorage.removeItem('draft:'+key);
  else sessionStorage.setItem('draft:'+key,JSON.stringify(value));
 }catch{/* Storage is optional in private browsing. Keep the React state. */}
}
