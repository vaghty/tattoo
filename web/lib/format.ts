const dayParts = new Intl.DateTimeFormat('en-CA',{timeZone:'Asia/Tehran',year:'numeric',month:'2-digit',day:'2-digit'});
const fullDate = new Intl.DateTimeFormat('fa-IR',{dateStyle:'full',timeZone:'Asia/Tehran'});
const shortTime = new Intl.DateTimeFormat('fa-IR',{timeStyle:'short',timeZone:'Asia/Tehran',hourCycle:'h23'});
export const weekdays=[{day:6,name:'شنبه'},{day:0,name:'یکشنبه'},{day:1,name:'دوشنبه'},{day:2,name:'سه‌شنبه'},{day:3,name:'چهارشنبه'},{day:4,name:'پنجشنبه'},{day:5,name:'جمعه'}];
export const money=(rial:string)=>/^[0-9]+$/.test(rial)?(BigInt(rial)/10n).toLocaleString('fa-IR')+(BigInt(rial)%10n?'٫'+(BigInt(rial)%10n).toLocaleString('fa-IR'):'')+' تومان':'قیمت نامعتبر';
export function dateKey(date:Date){const parts=dayParts.formatToParts(date);return ['year','month','day'].map(k=>parts.find(p=>p.type===k)?.value).join('-')}
export function today(){return dateKey(new Date())}
export const dateLabel=(date:string)=>fullDate.format(new Date(date+'T12:00:00+03:30'));
export const timeLabel=(date:string)=>shortTime.format(new Date(date));
