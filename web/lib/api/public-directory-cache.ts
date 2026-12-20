// One neutral unfiltered public directory. Never store searches or visits.
export type DirectoryCard={kind:"salon"|"tattoo"|"unknown";username:string;name:string;services:number;preview:{name:string;minutes:number}|null};
export const directoryTTL=24*60*60*1000;
const key='vaghty-public-directory-1',limit=20,maxText=32_000;
const obj=(v:unknown):v is Record<string,unknown>=>!!v&&typeof v==='object'&&!Array.isArray(v);
// Contact-like names stay online. Count digits across arbitrary bidi marks and separators.
const contact=/@|[0-9۰-۹٠-٩](?:[^0-9۰-۹٠-٩]*[0-9۰-۹٠-٩]){8}/;
const text=(v:unknown):v is string=>typeof v==='string'&&v.length<=120&&v.trim().length>0&&!contact.test(v);
const handle=(v:unknown):v is string=>typeof v==='string'&&/^[a-z0-9][a-z0-9._-]{0,62}$/.test(v)&&!contact.test(v);
function preview(v:unknown){return obj(v)&&text(v.name)&&typeof v.minutes==='number'&&Number.isInteger(v.minutes)&&v.minutes>0&&v.minutes<=1440?{name:v.name,minutes:v.minutes}:null}
function pub(v:unknown):DirectoryCard|null{
 if(!obj(v)||v.published!==true||!handle(v.username)||!obj(v.document)||!text(v.document.name))return null;
 const kind=v.business_type==='tattoo'||v.business_type==='salon'?v.business_type:'unknown';
 if(kind==='tattoo')return {kind,username:v.username,name:v.document.name,services:0,preview:null};
 if(!Array.isArray(v.document.services))return null;
 const sv=v.document.services.slice(0,50).filter(s=>obj(s)&&s.archived===false);
 return {kind,username:v.username,name:v.document.name,services:sv.length,preview:sv.length?preview({name:sv[0].name,minutes:sv[0].duration_minutes}):null}
}
function disk(v:unknown):DirectoryCard|null{
 if(!obj(v)||!text(v.name)||!handle(v.username)||typeof v.services!=='number'||!Number.isInteger(v.services)||v.services<0||v.services>50)return null;
 if(v.kind!=='tattoo'&&v.kind!=='salon'&&v.kind!=='unknown')return null;
 if((v.kind==='tattoo'&&v.services!==0)||(!v.services&&v.preview!==null))return null;
 return {kind:v.kind,username:v.username,name:v.name,services:v.services,preview:preview(v.preview)};
}
export function publicDirectory(store:Pick<Storage,'getItem'|'setItem'|'removeItem'>|null,now=Date.now){
 function remove(){try{store?.removeItem(key)}catch{/* optional */}}
 function save(path:string,rows:unknown){if(path!=='/v1/public/businesses?cursor=&neighborhood='||!Array.isArray(rows)||rows.length>limit)return;
  const cards=rows.flatMap(r=>{const c=pub(r);return c?[c]:[]});const raw=JSON.stringify({schema:2,at:now(),cards});
  try{if(raw.length<=maxText)store?.setItem(key,raw);else remove()}catch{/* quota */}}
 function read():{at:number;cards:DirectoryCard[]}|null{if(!store)return null;try{const raw=store.getItem(key);if(!raw)return null;if(raw.length<=maxText){const v:unknown=JSON.parse(raw);
  if(obj(v)&&v.schema===2&&typeof v.at==='number'&&v.at<=now()&&now()-v.at<directoryTTL&&Array.isArray(v.cards)&&v.cards.length<=limit){
   // Only our exact serialized projection may remain on disk, including nested fields.
   const cards=v.cards.map(disk);if(cards.every((c):c is DirectoryCard=>c!==null)&&raw===JSON.stringify({schema:2,at:v.at,cards}))return {at:v.at,cards};
  }}}catch{/* optional */}remove();return null}
 return {read,save,remove};
}
export function browserDirectory(){try{return publicDirectory(window.localStorage)}catch{return publicDirectory(null)}}
