"use client";
import { useEffect, useState } from "react";
import { commandKey } from "@/lib/api/client";
import type { SessionAPI } from "@/components/auth/session-provider";
import { money } from "@/lib/money-format";
import "./enrollment.css";

type Offer = { id: string; paid_months: number; price_rial: string };
export default function Enrollment({
  api,
  reason,
}: {
  api: SessionAPI;
  reason: string;
}) {
  const [offers, setOffers] = useState<Offer[] | null>(null);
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
      .then((data) =>
        setOffers(
          data.sales_enabled === true
            ? data.items.filter(
                (o) =>
                  Number.isInteger(o.paid_months) &&
                  o.paid_months > 0 &&
                  /^[1-9][0-9]*$/.test(o.price_rial),
              )
            : [],
        ),
      )
      .catch(() => {
        if (!controller.signal.aborted) setOffers([]);
      });
    return () => controller.abort();
  }, [api, locked, existing]);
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
            if (busy) return;
            const data = new FormData(e.currentTarget);
            setError("");
            setBusy(true);
            try {
              const body = {
                business_type: data.get("business_type"),
                ...(existing
                  ? { confirm_existing: true }
                  : { name: String(data.get("name")).trim() }),
              };
              const result = await api.call<{
                business_id: string;
                next_action: string;
              }>("/v1/provider/enrollment", {
                method: "POST",
                key: commandKey(),
                body,
              });
              if (
                !result.business_id ||
                !["payment_required", "refresh"].includes(result.next_action)
              )
                throw new Error();
              window.location.replace(
                existing ? "/provider/" : "/provider/subscription/",
              );
            } catch {
              setError(
                "ثبت تأیید نشد. وضعیت حساب را بررسی و دوباره تلاش کنید.",
              );
              setBusy(false);
            }
          }}
        >
          <fieldset disabled={busy}>
            <legend>نوع کسب‌وکار را انتخاب کنید</legend>
            <label>
              <input required type="radio" name="business_type" value="salon" />
              <span>
                سالن زیبایی و آرایشگاه<small>رزرو از فهرست خدمات</small>
              </span>
            </label>
            <label>
              <input
                required
                type="radio"
                name="business_type"
                value="tattoo"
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
                  disabled={busy}
                  maxLength={100}
                  pattern=".*\S.*"
                  required
                />
              </label>
              {offers === null ? (
                <p role="status">بررسی دوره‌ها…</p>
              ) : offers.length ? (
                <>
                  <h2>دوره‌های اشتراک</h2>
                  {offers.map((o) => (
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
                <p role="alert">
                  فروش اشتراک فعلاً در دسترس نیست. <a href="">بررسی دوباره</a>
                </p>
              )}
            </>
          )}
          <p>پس از تأیید، تغییر نوع کسب‌وکار از پنل امکان‌پذیر نیست.</p>
          <button
            className="enroll-action"
            disabled={busy || (!existing && !offers?.length)}
          >
            {busy
              ? "در حال ثبت…"
              : existing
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
