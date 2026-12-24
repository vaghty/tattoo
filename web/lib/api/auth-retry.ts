import { changedSession } from './client.ts';
export type RotationState = {current:{csrf:string|undefined;work:Promise<string>}|null};

// Only an already-rejected request reaches this chunk. The caller checks its
// generation/cancellation both before import and before replay, never waits for
// a module to dispatch the first command.
export async function retry401<T>(state:RotationState,csrf:string|undefined,rotate:()=>Promise<string>,current:()=>void,send:(token:string)=>Promise<T>) {
  if(!state.current){
    const pending={csrf,work:rotate()};
    state.current=pending;
    void pending.work.finally(()=>{if(state.current===pending)state.current=null;}).catch(()=>{});
  }
  if(state.current.csrf!==csrf)throw changedSession();
  const token=await state.current.work;
  current();
  return send(token);
}
