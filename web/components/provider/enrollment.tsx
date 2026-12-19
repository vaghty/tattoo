"use client";
import { useEffect, useRef, useState } from "react";
import { readDraft, writeDraft } from "@/lib/setup/draft";
import { commandKey, RequestError } from "@/lib/api/client";
import type { SessionAPI } from "@/components/auth/session-provider";
import { money } from "@/lib/money-format";
import "./enrollment.css";

type Offer = { id: string; paid_months: number; price_rial: string };
type Catalog =
 | {state:"loading"|"failed"|"closed"|"empty"}
 | {state:"ready"; offers:Offer[]};

type Registration={name:string;business_type:string};
const blank:Registration={name:"",business_type:""};

export default function Enrollment({
  actorKey,
  api,
  reason,
}: {
  actorKey:string;
  api: SessionAPI;
  reason: string;
}) {
  const [catalog,setCatalog]=useState<Catalog>({state:"loading"});
  const [attempt,reload]=useState(0);
  const saving=useRef(false);
  const unresolved=useRef<string|null>(null);
  const key="enroll:"+actorKey;
  const [draft,setDraft]=useState(()=>reason==="provider.business_required"?readDraft(key,blank):blank);
  function edit(patch:Partial<Registration>){
    const value={...draft,...patch};
    setDraft(value);
    if(reason==="provider.business_required")writeDraft(key,value);
  }
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const locked = reason === "provider.subscription_required";
  const existing = reason === "provider.type_required";
  useEffect(() => {
    if (locked || existing) return;
    const controller = new AbortController();
    api
      .call<{ items: Offer[]; sales_enabled: boolean }>(
        "/v1/provider/subscription/offers",
        { fresh: true, signal: controller.signal },
      )
      .then(data=>{
        if(controller.signal.aborted)return;
        if(data.sales_enabled===false){setCatalog({state:"closed"});return}
        if(data.sales_enabled!==true||!Array.isArray(data.items))throw new Error();
        const offers=data.items.filter(o=>o && typeof o.id==="string" && o.id.trim() &&
          Number.isSafeInteger(o.paid_months) && o.paid_months>0 &&
          typeof o.price_rial==="string" && /^[1-9][0-9]*$/.test(o.price_rial));
        if(data.items.length&&!offers.length)throw new Error();
        setCatalog(offers.length?{state:"ready",offers}:{state:"empty"});
      })
      .catch(()=>{if(!controller.signal.aborted)setCatalog({state:"failed"})});
    return () => controller.abort();
  }, [api, locked, existing, attempt]);
  return (
    <main className="enroll" dir="rtl" id="main">
      <img src="/logo.svg" width="46" height="46" alt="وقتی" />
      <h1>
        {locked
          ? "اشتراک کسب‌وکار"
          : existing
            ? "تأیید نوع کسب‌وکار"
            : "ثبت کسب‌وکار"}
      </h1>
      <p>
        برای استفاده از پنل، اشتراک فعال لازم است. پرداخت فقط پس از انتخاب دوره
        و تأیید شما انجام می‌شود.
      </p>
      {locked ? (
        <a className="enroll-action" href="/provider/subscription/">
          خرید، تمدید یا بررسی وضعیت پرداخت
        </a>
      ) : (
        <form
          onSubmit={async (e) => {
            e.preventDefault();
            if (saving.current || (!existing && catalog.state!=="ready")) return;
            if(!draft.business_type||(!existing&&!draft.name.trim()))return;
            saving.current=true;

            setError("");
            setBusy(true);
            try {
              const body = {
                business_type: draft.business_type,
                ...(existing
                  ? { confirm_existing: true }
                  : { name: draft.name.trim() }),
              };
              unresolved.current ??= commandKey();
              const result = await api.call<{
                business_id: string;
                next_action: string;
              }>("/v1/provider/enrollment", {
                method: "POST",
                key: unresolved.current,
                body,
              });
              if (
                !result.business_id ||
                !["payment_required", "refresh"].includes(result.next_action)
              )
                throw new Error();
              writeDraft(key);
              window.location.replace(
                existing ? "/provider/" : "/provider/subscription/",
              );
            } catch (cause) {
              saving.current=false;
              if(cause instanceof RequestError&&!cause.outcomeUnknown&&cause.code!=="command.in_flight")
                unresolved.current=null;
              setError(unresolved.current
                ?"نتیجهٔ ثبت روشن نیست. برای پیگیری، همین درخواست را دوباره بررسی کن."
                :"ثبت تأیید نشد. اطلاعات را بررسی و دوباره تلاش کن.");
              setBusy(false);
            }
          }}
        >
          <fieldset disabled={busy||!!unresolved.current}>
            <legend>نوع کسب‌وکار را انتخاب کنید</legend>
            <label>
              <input required type="radio" name="business_type" value="salon" checked={draft.business_type==="salon"} onChange={()=>edit({business_type:"salon"})} />
              <span>
                سالن زیبایی و آرایشگاه<small>رزرو از فهرست خدمات</small>
              </span>
            </label>
            <label>
              <input
                required
                type="radio"
                name="business_type"
                value="tattoo" checked={draft.business_type==="tattoo"} onChange={()=>edit({business_type:"tattoo"})}
              />
              <span>
                هنرمند و استودیوی تتو<small>دریافت طرح و پیشنهاد زمان</small>
              </span>
            </label>
          </fieldset>
          {!existing && (
            <>
              <label className="enroll-name">
                نام کسب‌وکار
                <input
                  name="name"
                  value={draft.name}
                  onChange={event=>edit({name:event.target.value})}
                  disabled={busy||!!unresolved.current}
                  maxLength={100}
                  pattern=".*\S.*"
                  required
                />
              </label>
              {catalog.state==="loading" ? (
                <p role="status">بررسی دوره‌ها…</p>
              ) : catalog.state==="ready" ? (
                <>
                  <h2>دوره‌های اشتراک</h2>
                  {catalog.offers.map((o) => (
                    <div key={o.id} className="enroll-price">
                      <span>{o.paid_months.toLocaleString("fa-IR")} ماه</span>
                      <strong>{money(o.price_rial)}</strong>
                    </div>
                  ))}
                  <p>
                    دوره را در مرحله بعد انتخاب کنید. برای ادامه پس از پایان
                    دوره، اشتراک را تمدید کنید.
                  </p>
                </>
              ) : (
                <div>
                  <p role={catalog.state==="failed"?"alert":"status"}>
                    {catalog.state==="closed"?"فروش اشتراک موقتاً بسته است.":
                     catalog.state==="empty"?"دوره‌ای برای انتخاب وجود ندارد.":"دریافت دوره‌ها انجام نشد."}
                  </p>
                  <button type="button" className="text-action" onClick={()=>{
                    setCatalog({state:"loading"});
                    reload(v=>v+1);
                  }}>بررسی دوباره</button>
                </div>
              )}
            </>
          )}
          <p>پس از تأیید، تغییر نوع کسب‌وکار از پنل امکان‌پذیر نیست.</p>
          <button
            className="enroll-action"
            disabled={busy || (!existing && catalog.state!=="ready")}
          >
            {busy
              ? "در حال ثبت…"
              : unresolved.current ? "بررسی نتیجهٔ ثبت" : existing
                ? "تأیید نوع کسب‌وکار"
                : "ثبت و ادامه به اشتراک"}
          </button>
        </form>
      )}
      {error && <p role="alert">{error}</p>}
      <footer>
        <a href="/help/">راهنما و پشتیبانی</a>
        <button
          onClick={async () => {
            try {
              await api.logout();
              location.replace("/login/");
            } catch {
              setError("خروج انجام نشد. دوباره تلاش کنید.");
            }
          }}
        >
          خروج
        </button>
      </footer>
    </main>
  );
}
