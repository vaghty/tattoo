export function createRefreshGate(run:(forced:boolean)=>Promise<void>,ready:()=>boolean,delay=1500){
 let closed=false,running=false,pending=false,force=false,timer:ReturnType<typeof setTimeout>|null=null;
 function schedule(urgent=false){
  if(closed||!ready())return;pending=true;force ||= urgent;if(running||timer)return;
  timer=setTimeout(async()=>{timer=null;if(closed||!ready()){pending=force=false;return}
   const intent=force;pending=force=false;running=true;
   try{await run(intent)}catch{/* reads report failures through their own consumer */}
   finally{running=false;if(pending&&!closed)schedule()}
  },delay);
 }
 return {schedule,close(){closed=true;if(timer)clearTimeout(timer);pending=force=false}};
}
