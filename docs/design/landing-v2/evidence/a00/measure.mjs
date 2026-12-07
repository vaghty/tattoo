import {readFileSync} from 'node:fs';
import {resolve,join} from 'node:path';
import {gzipSync} from 'node:zlib';
const [out,budgetsPath] = process.argv.slice(2);
const b=JSON.parse(readFileSync(budgetsPath));
const size=path=>gzipSync(readFileSync(path)).length;
const links=(html,tag,filter)=>[...new Set([...html.matchAll(new RegExp(`<${tag}\\b[^>]*>`,'g'))].map(([m])=>m).filter(filter).map(x=>x.match(/\s(?:src|href)="([^"]+)"/)?.[1]).filter(Boolean))];
const results={};
for(const [route,budget] of Object.entries(b.routes)){
 const file=join(out,route,'index.html'), html=readFileSync(file,'utf8');
 const js=links(html,'script',t=>/\ssrc="\/_next\/static\/chunks\//.test(t)&&!/\bnoModule\b/i.test(t)&&!/polyfills-[^/]*\.js"/.test(t));
 const css=links(html,'link',t=>/\srel="stylesheet"/.test(t)&&/\shref="\/_next\/static\/css\//.test(t));
 const count=(xs)=>xs.reduce((s,x)=>s+size(join(out,x)),0);
 const measured={js_gz:count(js),css_gz:count(css),html_gz:size(file)};
 results[route]={measured,budget,nominal_delta:Object.fromEntries(Object.keys(measured).map(k=>[k,measured[k]-budget[k]])),within_gate:Object.keys(measured).every(k=>measured[k]<=budget[k]+b.tolerance_bytes)};
}
console.log(JSON.stringify({tolerance_bytes:b.tolerance_bytes,routes:results},null,2));
