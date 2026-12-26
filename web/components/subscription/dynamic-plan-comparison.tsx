import { useEffect, useRef, useState, type ReactNode } from 'react';
import type { SessionAPI } from '@/components/auth/session-provider';
import type { CommercialProviderPreview } from '@/lib/api/contract';
import { parseProviderCommercialQuote } from '@/lib/provider-commercial-quote';
import { BadgeCheck, CalendarDays, Check, Globe2, MessageSquare, Sparkles } from 'lucide-react';
import { money } from '@/lib/money-format';
import { subscriptionInstant } from '@/lib/subscription-instant';
import { catalogueDeadline } from '@/lib/catalogue-clock';
import type { PlanCatalogue, PlanTerm } from '@/lib/subscription';
import { dynamicVersion } from '@/lib/catalogue-version';
import { usePublicPlans } from './use-public-plans';

export function DynamicOfferPrice({term}: {term: PlanTerm}) {
  return <>
    <p className="pro-plan-price mkt-term-price"><bdi>{money(term.price_rial)}</bdi> <span>{term.paid_months === 12 ? 'در سال' : term.paid_months === 1 ? 'در ماه' : `برای ${term.paid_months.toLocaleString('fa-IR')} ماه`}</span></p>
    {Boolean(term.discount_percent) && <p className="pro-plan-discount"><bdi>{term.discount_percent!.toLocaleString('fa-IR')}٪ تخفیف</bdi></p>}
    {term.monthly_equivalent_rial && term.paid_months > 1 && <p className="pro-plan-note">معادل ماهانه <bdi>{money(term.monthly_equivalent_rial)}</bdi></p>}
    {term.savings_rial && term.savings_rial !== '0' && <p className="pro-plan-note"><bdi>{money(term.savings_rial)}</bdi> صرفه‌جویی{term.comparison_kind === 'annualized_monthly' ? ' سالانه' : ''}</p>}
    {term.promotion_label && <p className="pro-plan-note">{term.promotion_label}{term.promotion_ends_at && <> تا <time dateTime={term.promotion_ends_at}>{subscriptionInstant(term.promotion_ends_at)}</time></>}</p>}
  </>;
}

// Dynamic checkout is deliberately not enabled by presentation or a catalogue
// flag alone. Actual admission and immutable quote wiring follow separately.
export function DynamicPlanComparison({catalogue,basicAction,api,preferredOffer}: {catalogue: PlanCatalogue;basicAction?: ReactNode;api?:SessionAPI;preferredOffer?:string}) {
  return <><div className="pro-comparison pro-comparison-dynamic">
    <article className="pro-plan-card mkt-term"><div className="pro-plan-top"><span className="pro-plan-icon"><CalendarDays size={21} aria-hidden="true"/></span><h3>{catalogue.basic.display_name}</h3></div>
      <p className="pro-plan-price mkt-term-price">رایگان</p>
      {catalogue.basic.description && <p className="pro-plan-note">{catalogue.basic.description}</p>}
      <ul className="pro-plan-benefits"><li><Check aria-hidden="true"/><span>صفحهٔ رزرو در وقتی</span></li><li><Check aria-hidden="true"/><span>خدمات، تقویم و مدیریت مشتری‌ها</span></li><li><Check aria-hidden="true"/><span>رزرو آنلاین</span></li></ul>
      {basicAction && <div className="pro-plan-action">{basicAction}</div>}
    </article>
    {catalogue.pro.length ? catalogue.pro.map(term => <article key={term.id} className={`pro-plan-card mkt-term${term.recommended ? ' pro-plan-featured' : ''}`}>
      <div className="pro-plan-top"><span className="pro-plan-icon"><Sparkles size={21} aria-hidden="true"/></span><h3>{term.display_name}</h3>{term.recommended && <span className="pro-plan-tag">پیشنهاد ویژه</span>}</div>
      <DynamicOfferPrice term={term}/>
      {term.description && <p className="pro-plan-note">{term.description}</p>}
      <ul className="pro-plan-benefits"><li><BadgeCheck aria-hidden="true"/><span>تمام امکانات پایه</span></li><li><Globe2 aria-hidden="true"/><span>زیردامنهٔ انتخابی <bdi dir="ltr">brand.vaghty.com</bdi>، پس از فعال‌سازی روی وقتی</span></li><li><MessageSquare aria-hidden="true"/><span>۱۰۰ اعتبار پیامک در هر ماه فعال</span></li></ul>
      <p className="pro-plan-note">{!catalogue.sales_enabled ? 'خرید آنلاین پرو فعلاً فعال نیست.' : !term.sales_available ? 'این طرح فعلاً برای خرید عرضه نمی‌شود.' : 'تعرفهٔ عمومی؛ خرید این طرح هنوز در این نسخه فعال نشده است.'}</p>
    </article>) : <p className="pro-plan-note" role="status">در حال حاضر طرح پرو برای عرضه وجود ندارد.</p>}
  </div>{api&&catalogue.pro.length?<ProviderQuotePreview api={api} catalogue={catalogue} preferredOffer={preferredOffer}/>:null}</>;
}

export function CurrentPrices() {
  const {catalogue,loading,error,retry}=usePublicPlans();
  if(loading) return <p className="mkt-caption" role="status">در حال دریافت تعرفه‌های فعلی…</p>;
  if(error) return <p className="mkt-caption">تعرفه‌های فعلی دریافت نشد. <button type="button" className="mkt-text-link" onClick={retry}>تلاش دوباره</button></p>;
  if(catalogue?.catalogue_version!==dynamicVersion) return null;
  return <div className="pro-comparison pro-comparison-dynamic" aria-label="تعرفه‌های فعلی پرو">{catalogue.pro.length ? catalogue.pro.map(term=><article key={term.id} className={`pro-plan-card${term.recommended?' pro-plan-featured':''}`}><h3>{term.display_name}</h3><DynamicOfferPrice term={term}/><p className="pro-plan-note">{!catalogue.sales_enabled?'خرید آنلاین فعلاً فعال نیست.':!term.sales_available?'فعلاً عرضه نمی‌شود.':'تعرفهٔ عمومی؛ شرایط حساب هنگام خرید مشخص می‌شود.'}</p></article>) : <p className="mkt-caption">در حال حاضر طرح پرو برای عرضه وجود ندارد.</p>}</div>;
}

export { parsePlanCatalogue } from '@/lib/subscription';

// H is read-only. No payment action is shown, even if a public flag differs.
function ProviderQuotePreview({api,catalogue,preferredOffer}:{api:SessionAPI;catalogue:PlanCatalogue;preferredOffer?:string}){
 const initial=()=>catalogue.pro.find(t=>t.id===preferredOffer)?.id??catalogue.pro[0]?.id??'';
 const [selected,setSelected]=useState(initial),[preview,setPreview]=useState<'idle'|'loading'|'failed'|CommercialProviderPreview>('idle');
 const quote=typeof preview==='object'?preview:null,loading=preview==='loading',error=preview==='failed';
 const active=useRef<AbortController|null>(null);
 const expiry=useRef(0);
 const clear=()=>{active.current?.abort();active.current=null;setPreview('idle');};
 useEffect(()=>{clear();setSelected(id=>catalogue.pro.some(t=>t.id===id)?id:initial());return()=>{active.current?.abort();active.current=null;};},[api,catalogue,preferredOffer]);
 useEffect(()=>{if(!quote)return;const timer=window.setTimeout(()=>setPreview('failed'),Math.max(0,expiry.current-performance.now()));return()=>window.clearTimeout(timer);},[quote]);
 async function inspect(){
  if(!catalogue.pro.some(t=>t.id===selected))return;
  clear();const controller=new AbortController();active.current=controller;setPreview("loading");const started=performance.now();
  try{
   const raw=await api.call<unknown>('/v1/provider/subscription/quote?'+new URLSearchParams({offer_id:selected}),{fresh:true,signal:controller.signal});
   if(controller.signal.aborted||active.current!==controller)return;
   const parsed=parseProviderCommercialQuote(raw,selected);if(!parsed)throw new Error('invalid quote');
   expiry.current=catalogueDeadline(started,parsed.as_of,parsed.offer?.promotion_ends_at);if(expiry.current<=performance.now())throw new Error('expired quote');
   setPreview(parsed);
  }catch{if(!controller.signal.aborted&&active.current===controller)setPreview("failed");}
  finally{if(active.current===controller)active.current=null;}
 }
 return <section className="provider-commercial-quote" aria-labelledby="provider-quote-title"><h3 id="provider-quote-title">قیمت اختصاصی حساب</h3><p className="pro-plan-note">این بررسی فقط پیش‌نمایش است؛ رزرو یا سفارش ایجاد نمی‌شود.</p><label>پیشنهاد اشتراک<select value={selected} onChange={event=>{clear();setSelected(event.target.value);}}>{catalogue.pro.map(t=><option key={t.id} value={t.id}>{t.display_name}</option>)}</select></label><button type="button" className="provider-quote-check" disabled={!selected||loading} onClick={()=>void inspect()}>{loading?'در حال بررسی…':'بررسی قیمت اختصاصی'}</button>
 {error?<p role="alert">قیمت اختصاصی دریافت نشد یا تغییر کرده است. دوباره بررسی کن.</p>:null}
 {quote?.state==='closed'?<p role="status">بررسی قیمت اختصاصی فعلاً بسته است.</p>:quote?.state==='unavailable'?<p role="status">این پیشنهاد در حال حاضر در دسترس نیست.</p>:quote?.offer?<div role="status"><p><strong>{quote.offer.display_name}</strong> · {quote.offer.paid_months.toLocaleString('fa-IR')} ماه</p><p className="pro-plan-price"><bdi>{money(quote.offer.price_rial)}</bdi></p>{quote.offer.price_rial!==quote.offer.base_price_rial?<p className="pro-plan-note">قیمت پایه: <bdi>{money(quote.offer.base_price_rial)}</bdi></p>:null}{quote.offer.promotion_label?<p>{quote.offer.promotion_label} تا <time dateTime={quote.offer.promotion_ends_at}>{subscriptionInstant(quote.offer.promotion_ends_at!)}</time></p>:null}<p className="pro-plan-note">زمان بررسی: <time dateTime={quote.as_of}>{subscriptionInstant(quote.as_of)}</time></p><p className="pro-plan-note">فروش هنوز فعال نیست.</p></div>:null}</section>;
}
