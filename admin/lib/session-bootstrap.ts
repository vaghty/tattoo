// Start the same-origin, non-cacheable inquiry while deferred app scripts load.
// The response stays in memory for one consumption and has a finite deadline.
export const sessionBootstrap = `(function(){try{window.__vaghtySessionBootstrap={startedAt:Date.now(),result:fetch('/v1/admin/session',{credentials:'same-origin',cache:'no-store',signal:AbortSignal.timeout(5000)}).then(async function(response){return {response:new Response(await response.arrayBuffer(),{status:response.status,headers:response.headers})}}).catch(function(){return {failed:true}})}}catch(e){}})();`;
