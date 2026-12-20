import {useEffect,useRef} from 'react';
import {Button} from '@/components/ui/button';
import type {ShopDocument, ShopService, Workspace} from '@/lib/api/contract';

const labels={
 name:'نام آرایشگاه',owner_name:'نام صاحب حساب',address:'آدرس',neighborhood:'محله',
 bio:'معرفی کوتاه',week:'ساعت کاری',exceptions:'استثناهای تقویم',
 custom_requests_enabled:'درخواست اختصاصی',services:'خدمات',studio_form:'پرسش‌ها'
};
const same=(a:unknown,b:unknown)=>JSON.stringify(a)===JSON.stringify(b);

export default function SetupConflict({base,latest,draft,service,retry,resolve}:{
 base:Workspace;latest:Workspace;draft:ShopDocument;service:ShopService|null;
 retry:()=>void;resolve:(document:ShopDocument,index?:number)=>void;
}){
 const title=useRef<HTMLHeadingElement>(null);
 useEffect(()=>{
  title.current?.focus({preventScroll:true});
  title.current?.scrollIntoView({block:'start'});
 },[latest]);
 const fresh=latest.document;
 const next={...fresh};
 const changes=(Object.keys(labels) as Array<keyof ShopDocument>).filter(key=>!same(base.document[key],draft[key]));
 // Reapply only fields untouched on the server or already equal to our edit.
 const compatible=changes.every(key=>{
  if(!same(base.document[key],fresh[key])&&!same(draft[key],fresh[key]))return false;
  Object.assign(next,{[key]:draft[key]});
  return true;
 });
 const index=service?.id?fresh.services.findIndex(s=>s.id===service.id):-1;
 const safeService=!service?.id||(index>=0&&same(service,fresh.services[index]));
 return <section className="conflict-panel" style={{overflowWrap:'anywhere'}}>
  <h2 style={{scrollMarginBlockStart:120}} tabIndex={-1} ref={title}>اطلاعات این صفحه تغییر کرده است</h2>
  {latest.version<=base.version?<><p>نسخهٔ تازه هنوز در دسترس نیست. تغییراتت در این صفحه باقی می‌ماند.</p>
   <Button style={{whiteSpace:"normal"}} onClick={retry}>بررسی دوبارهٔ نسخهٔ ذخیره‌شده</Button></>:<>
   <p>{compatible&&safeService?'تغییراتت هنوز ذخیره نشده است. می‌توانی آن‌ها را روی نسخهٔ تازه مرور کنی.':'بخشی از تغییرات هم‌زمان ویرایش یا حذف شده است. پیش از کنار گذاشتن پیش‌نویس، موارد لازم را یادداشت کن.'}</p>
   <details><summary>مقایسه با نسخهٔ تازه</summary>
    {changes.map(key=><div key={key}><strong>{labels[key]}</strong>
     {typeof draft[key]==='string'?<><p>پیش‌نویس شما — <bdi>{String(draft[key])}</bdi></p>
      <p>نسخهٔ تازه — <bdi>{String(fresh[key]??'ثبت نشده')}</bdi></p></>:<p>{same(fresh[key],base.document[key])?'فقط در پیش‌نویس تغییر کرده':'نسخهٔ ذخیره‌شده تغییر کرده'}</p>}</div>)}
    {service&&<p>خدمت — <bdi>{service.name}</bdi></p>}
   </details>
   <div className="action-row" style={{flexWrap:"wrap"}}>
    {compatible&&safeService&&<Button style={{whiteSpace:"normal"}} onClick={()=>resolve(next,index)}>نگه داشتن پیش‌نویس برای ذخیره</Button>}
    <Button variant="outline" onClick={()=>resolve(fresh)}>استفاده از نسخهٔ تازه</Button>
   </div>
  </>}
 </section>;
}
