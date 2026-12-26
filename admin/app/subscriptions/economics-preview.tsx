"use client";
import {useRef,useState,type FormEvent} from "react";
import {Button} from "@/components/ui/button";
import {Input} from "@/components/ui/input";
import {ErrorState} from "@/components/states";
import {api,sessionGeneration} from "@/lib/api";
import {date,money,number} from "@/lib/format";
import {tomanToRial,unsigned} from "@/lib/subscription-commerce";

type Scenario={commission_rial:string;remaining_before_unknown_costs_rial:string;estimated_contribution_rial:string|null;margin_status:"negative"|"nonnegative"|"indeterminate"};
type Estimate={as_of:string;paid_months:number;base_price_rial:string;discount_rial:string;sale_price_rial:string;commission_basis_points:number;monthly_included_segments:number;full_term_segments:number;gateway_cost_rial:string|null;sms_per_segment_rial:string|null;sms_full_term_cost_rial:string|null;gateway_cost_source:string;sms_cost_source:string;sms_cost_observed_at:string|null;unknown_costs:string[];direct:Scenario;eligible_first_sale:Scenario};
type InputData={paid_months:number;base_price_rial:string;promotion_kind:string;amount_rial:string;basis_points:number};
const exact=(v:unknown,signed=false):v is string=>typeof v==="string"&&(signed?/^-?(0|[1-9]\d{0,14})$/:/^(0|[1-9]\d{0,14})$/).test(v);
function valid(v:Estimate,incoming:InputData){
 if(!v||v.paid_months!==incoming.paid_months||v.base_price_rial!==incoming.base_price_rial||!Number.isFinite(Date.parse(v.as_of))||v.commission_basis_points!==9000||v.monthly_included_segments!==100||v.full_term_segments!==100*v.paid_months||![v.base_price_rial,v.discount_rial,v.sale_price_rial].every(x=>exact(x))||BigInt(v.sale_price_rial)<=0n||BigInt(v.base_price_rial)-BigInt(v.discount_rial)!==BigInt(v.sale_price_rial)||!Array.isArray(v.unknown_costs))return false;
 const base=BigInt(incoming.base_price_rial),amount=BigInt(incoming.amount_rial);
 const expected=incoming.promotion_kind==="fixed_price"?amount:incoming.promotion_kind==="fixed_amount"?base-amount:incoming.promotion_kind==="percentage_bps"?((base/10n*BigInt(10000-incoming.basis_points)+5000n)/10000n)*10n:base;
 if(expected<1n||expected>10_000_000_000n||expected%10n!==0n||BigInt(v.sale_price_rial)!==expected)return false;
 const sms=v.sms_full_term_cost_rial, gateway=v.gateway_cost_rial;
 if(![sms,gateway,v.sms_per_segment_rial].every(x=>x===null||exact(x)))return false;
 if((gateway===null)!==(v.gateway_cost_source==="unknown")||(gateway!==null&&v.gateway_cost_source!=="configured_estimate")||(sms===null)!==(v.sms_cost_source==="unknown")||(sms!==null&&(v.sms_cost_source!=="fresh_tariff_estimate"||!exact(v.sms_per_segment_rial)||BigInt(v.sms_per_segment_rial)*BigInt(v.full_term_segments)!==BigInt(sms)||!Number.isFinite(Date.parse(v.sms_cost_observed_at??""))))||(sms===null&&(v.sms_per_segment_rial!==null||v.sms_cost_observed_at!==null)))return false;
 const now=Date.parse(v.as_of),observed=Date.parse(v.sms_cost_observed_at??"");
 if(gateway!==null&&BigInt(gateway)>10_000_000_000n||sms!==null&&(!exact(v.sms_per_segment_rial)||BigInt(v.sms_per_segment_rial)<=0n||BigInt(v.sms_per_segment_rial)>10_000_000_000n||observed>now||observed<=now-30*86400000))return false;
 const missing=[...(gateway===null?["gateway"]:[]),...(sms===null?["sms"]:[])];
 if(JSON.stringify(v.unknown_costs)!==JSON.stringify(missing))return false;
 const sale=BigInt(v.sale_price_rial),known=BigInt(gateway??"0")+BigInt(sms??"0");
 return [[v.direct,0n],[v.eligible_first_sale,((sale*9n+50n)/100n)*10n]].every(([s,c])=>{
 const row=s as Scenario,commission=c as bigint,remaining=sale-commission-known;
 return row&&exact(row.commission_rial)&&BigInt(row.commission_rial)===commission&&exact(row.remaining_before_unknown_costs_rial,true)&&BigInt(row.remaining_before_unknown_costs_rial)===remaining&&row.estimated_contribution_rial===(missing.length?null:remaining.toString())&&row.margin_status===(remaining<0n?"negative":missing.length?"indeterminate":"nonnegative");
 });
}
export default function EconomicsPreview(){
 const [kind,setKind]=useState(""),[result,setResult]=useState<Estimate|null>(null),[error,setError]=useState<unknown>(null),[busy,setBusy]=useState(false);
 const request=useRef(0);
 function invalidate(){request.current++;setResult(null);setBusy(false);setError(null);}
 async function submit(e:FormEvent<HTMLFormElement>){
  e.preventDefault();const n=++request.current,epoch=sessionGeneration();setBusy(true);setResult(null);setError(null);
  try{
   const f=new FormData(e.currentTarget),value=(k:string)=>String(f.get(k)??"");
   const body:InputData={paid_months:unsigned(value("estimate_months"),24,1),base_price_rial:tomanToRial(value("estimate_base")),promotion_kind:kind,amount_rial:kind&&kind!=="percentage_bps"?tomanToRial(value("estimate_amount")):"0",basis_points:kind==="percentage_bps"?unsigned(value("estimate_amount"),9999,1):0};
   const v=await api<Estimate>("/subscriptions/economics-preview",{method:"POST",body:JSON.stringify(body)});
   if(n!==request.current||epoch!==sessionGeneration())return;
   if(!valid(v,body))throw Error("نتیجهٔ محاسبه قابل تأیید نیست.");
   setResult(v);
  }catch(e){if(n===request.current&&epoch===sessionGeneration())setError(e);}finally{if(n===request.current)setBusy(false);}
 }
 function display(v:string|null){return v===null?"نامشخص":money(v);}
 return <section className="detail-panel mt-6" aria-labelledby="economics-title">
  <h2 id="economics-title">پیش‌نمایش هزینه و حاشیهٔ مشارکت</h2>
  <p className="muted">محاسبهٔ فرضی برای یک فروش، نه درآمد واقعی یا تأیید صلاحیت بازاریاب. هزینه‌های ناشناخته صفر فرض نمی‌شوند.</p>
  <form className="form-stack" onSubmit={submit} onChange={invalidate}>
   <label>مدت پیشنهادی (ماه)<Input name="estimate_months" inputMode="numeric" required defaultValue="12"/></label>
   <label>قیمت پایهٔ پیشنهادی (تومان)<Input name="estimate_base" inputMode="numeric" required defaultValue="6000000"/></label>
   <label>روش محاسبهٔ تخفیف فرضی<select name="estimate_kind" value={kind} onChange={e=>setKind(e.target.value)}><option value="">بدون تخفیف</option><option value="fixed_price">قیمت نهایی ثابت</option><option value="fixed_amount">مبلغ تخفیف ثابت</option><option value="percentage_bps">درصد (واحد صدم درصد)</option></select></label>
   {kind&&<label>{kind==="percentage_bps"?"درصد تخفیف به صدم درصد":"مبلغ فرضی (تومان)"}<Input key={kind} name="estimate_amount" inputMode="numeric" required/></label>}
   <Button type="submit" disabled={busy}>{busy?"در حال محاسبه…":"محاسبهٔ فرضی"}</Button>
  </form>
  {error?<ErrorState error={error}/>:null}
  {result&&<div aria-live="polite" className="mt-4"><dl className="details"><div><dt>قیمت فروش پیشنهادی</dt><dd>{money(result.sale_price_rial)}</dd></div><div><dt>تخفیف</dt><dd>{money(result.discount_rial)}</dd></div><div><dt>برآورد هزینهٔ درگاه</dt><dd>{display(result.gateway_cost_rial)}</dd></div><div><dt>هزینهٔ پیامک با مصرف کامل {number(result.full_term_segments)} بخش در کل مدت</dt><dd>{display(result.sms_full_term_cost_rial)}</dd></div></dl>
  <p className="muted">سقف ۱۰۰ بخش پیامک در هر ماه تقویمی اشتراک است، نه اعتبار یکجای خرید. {result.sms_cost_observed_at&&<>زمان برآورد تعرفه: {date(result.sms_cost_observed_at)}. </>}زمان محاسبه: {date(result.as_of)}.</p>
  {([["فروش مستقیم / فاقد کمیسیون",result.direct],["فروش اولِ واجد شرایط کمیسیون (۹۰٪)",result.eligible_first_sale]] as const).map(([label,s])=><div key={label} className="mt-4"><h3>{label}</h3><dl className="details"><div><dt>کمیسیون فرضی</dt><dd>{money(s.commission_rial)}</dd></div><div><dt>مانده پس از هزینه‌های معلوم</dt><dd>{money(s.remaining_before_unknown_costs_rial)}</dd></div><div><dt>ماندهٔ مشارکت برآوردی</dt><dd>{display(s.estimated_contribution_rial)}</dd></div></dl>{s.margin_status==="negative"?<p role="status">هشدار: این سناریو با هزینه‌های معلوم نیز زیان‌ده است.</p>:s.margin_status==="indeterminate"?<p className="muted">حاشیهٔ نهایی به علت هزینهٔ ناشناخته قابل تعیین نیست.</p>:null}</div>)}
  <p className="muted">کمیسیون فقط پس از وصول و احراز شرایط فروش اول محقق می‌شود؛ این محاسبه قابلیت معرفی یا پرداخت را فعال نمی‌کند. مالیات، بازپرداخت و سایر هزینه‌ها در این برآورد نیستند؛ سود خالص نیست. حاشیهٔ کم یا منفی به‌تنهایی مانع انتشار نمی‌شود.</p></div>}
 </section>;
}
