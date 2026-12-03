"use client";
import { Copy, Link2 } from "lucide-react";
import { useState } from "react";
import { command, commandKey } from "@/lib/api";
import { useRemote } from "@/hooks/use-remote";
import { Button } from "./ui/button";
import { Input } from "./ui/input";
import { ErrorState, Loading } from "./states";
import { StepUp } from "./management";
import { number } from "@/lib/format";
const rial = (value: string) =>
  new Intl.NumberFormat("fa-IR").format(BigInt(value || "0") / 10n) + " تومان";
type Wallet = {
  available_rial: string;
  kyc: { state: string; iban_last4: string };
  payouts_enabled: boolean;
  kyc_enabled: boolean;
  transactions: {
    id: string;
    amount_rial: string;
    kind: string;
    created_at: string;
  }[];
  outgoing: { id: string; amount_rial: string; state: string }[];
};
export function AgentCommerce() {
  const [version, setVersion] = useState(0);
  const referrals = useRemote<{
    items: { code: string; url: string; active: boolean }[];
  }>("/agent/referrals?refresh=" + version);
  const wallet = useRemote<Wallet>("/agent/wallet?refresh=" + version);
  const [code, setCode] = useState(""),
    [amount, setAmount] = useState(""),
    [busy, setBusy] = useState(false),
    [error, setError] = useState<unknown>(null),
    [message, setMessage] = useState("");
  const [copyMessage, setCopyMessage] = useState("");
  const [identity, setIdentity] = useState({
    first_name: "",
    last_name: "",
    national_code: "",
    birthday: "",
    iban: "",
  });
  const [pending, setPending] = useState<{
    path: string;
    body: string;
    key: string;
  } | null>(null);
  async function submit(path: string, body: unknown) {
    if (busy) return;
    setBusy(true);
    setError(null);
    const raw = JSON.stringify(body);
    const k =
      pending?.path === path && pending.body === raw
        ? pending.key
        : commandKey();
    setPending({ path, body: raw, key: k });
    try {
      await command(path, body, k);
      setPending(null);
      if (path === "/agent/referrals") {
        setCode("");
        setCopyMessage("لینک فروش ساخته شد.");
      } else {
        setMessage("درخواست ثبت شد. وضعیت را از همین صفحه پیگیری کنید.");
      }
      setVersion((v) => v + 1);
    } catch (e) {
      setError(e);
    } finally {
      setBusy(false);
    }
  }
  async function copy(value: string, label: string) {
    try {
      await navigator.clipboard.writeText(value);
      setCopyMessage(label + " کپی شد.");
    } catch {
      setCopyMessage("کپی خودکار ممکن نیست. متن را انتخاب و کپی کنید.");
    }
  }
  return (
    <div className="agent-commerce">
      <section className="panel" aria-labelledby="agent-sales-links">
        <div className="section-heading">
          <h2 id="agent-sales-links">لینک‌های فروش پرو</h2>
          <span>{number(referrals.data?.items.length || 0)} لینک</span>
        </div>
        <p>
          لینک را برای صاحب کسب‌وکار بفرستید. با این لینک، نیازی به وارد کردن کد
          معرف در خرید نیست. اگر لینک را ندارد، کد را جداگانه بفرستید.
        </p>
        <form
          className="form-stack"
          onSubmit={(e) => {
            e.preventDefault();
            void submit("/agent/referrals", { code });
          }}
        >
          <label>
            کد دلخواه (اختیاری؛ ۴ تا ۴۰ حرف انگلیسی، عدد، زیرخط یا خط تیره)
            <Input
              value={code}
              dir="ltr"
              maxLength={40}
              autoCapitalize="none"
              spellCheck={false}
              onChange={(e) => setCode(e.target.value)}
              placeholder="navid-salon"
            />
          </label>
          <Button disabled={busy}>ساخت لینک فروش</Button>
        </form>
        <p role="status">{copyMessage}</p>
        {referrals.loading ? <Loading /> : null}
        {referrals.error ? (
          <ErrorState error={referrals.error} retry={referrals.refresh} />
        ) : null}
        {referrals.data && !referrals.data.items.length ? (
          <p>هنوز لینک فروشی نساخته‌اید.</p>
        ) : null}
        <div className="referral-list">
          {referrals.data?.items.map((link) => (
            <article key={link.code}>
              <div className="referral-meta">
                <strong>
                  کد معرف: <bdi>{link.code}</bdi>
                </strong>
                <span>{link.active ? "فعال" : "غیرفعال"}</span>
              </div>
              {link.active ? (
                <>
                  <a href={link.url} dir="ltr" target="_blank" rel="noreferrer">
                    <Link2 aria-hidden="true" />
                    <bdi>{link.url}</bdi>
                  </a>
                  <div className="referral-actions">
                    <Button
                      type="button"
                      variant="outline"
                      onClick={() => void copy(link.url, "لینک")}
                    >
                      <Copy aria-hidden="true" />
                      کپی لینک
                    </Button>
                    <Button
                      type="button"
                      variant="ghost"
                      onClick={() => void copy(link.code, "کد معرف")}
                    >
                      کپی کد
                    </Button>
                  </div>
                </>
              ) : null}
            </article>
          ))}
        </div>
      </section>
      <section className="panel">
        <h2>کیف پول فروش</h2>
        {wallet.loading ? (
          <Loading />
        ) : wallet.error ? (
          <ErrorState error={wallet.error} />
        ) : wallet.data ? (
          <>
            <div className="agent-balance">
              <span>موجودی قابل برداشت</span>
              <strong>{rial(wallet.data.available_rial)}</strong>
            </div>
            <p>
              پس از تأیید پرداخت، ۹۰٪ مبلغ خرید پرو به کیف پول شما اضافه می‌شود
              اگر اولین خرید اشتراک آن حساب باشد و با لینک یا کد شما ثبت شده
              باشد. تمدید اشتراک پورسانت ندارد.
            </p>
            <h3>احراز هویت و حساب بانکی</h3>
            <p>
              وضعیت:{" "}
              {(
                {
                  missing: "تکمیل نشده",
                  pending: "در حال استعلام",
                  verified: "تأیید شده",
                  rejected: "نیاز به اصلاح",
                } as Record<string, string>
              )[wallet.data.kyc.state] || wallet.data.kyc.state}
            </p>
            <form
              className="form-stack"
              onSubmit={(e) => {
                e.preventDefault();
                void submit("/agent/identity", identity);
              }}
            >
              {(
                [
                  ["first_name", "نام"],
                  ["last_name", "نام خانوادگی"],
                  ["national_code", "کد ملی"],
                  ["birthday", "تاریخ تولد شمسی (۱۳۷۰/۰۱/۰۱)"],
                  ["iban", "شماره شبا (IR...)"],
                ] as const
              ).map(([key, label]) => (
                <label key={key}>
                  {label}
                  <Input
                    required
                    value={identity[key]}
                    onChange={(e) =>
                      setIdentity({ ...identity, [key]: e.target.value })
                    }
                  />
                </label>
              ))}
              <Button disabled={busy || !wallet.data.kyc_enabled}>
                استعلام هویت و مالکیت شبا
              </Button>
            </form>
            <h3>برداشت به حساب بانکی</h3>
            <form
              className="form-stack"
              onSubmit={(e) => {
                e.preventDefault();
                try {
                  const latin = amount.replace(/[۰-۹]/g, (c) =>
                    String(c.charCodeAt(0) - 1776),
                  );
                  void submit("/agent/withdraw", {
                    amount_rial: String(BigInt(latin) * 10n),
                  });
                } catch {
                  setError(new Error("مبلغ تومان را به عدد وارد کنید."));
                }
              }}
            >
              <label>
                مبلغ برداشت (تومان)
                <Input
                  value={amount}
                  inputMode="numeric"
                  onChange={(e) => setAmount(e.target.value)}
                  required
                />
              </label>
              <Button
                disabled={
                  busy ||
                  !wallet.data.payouts_enabled ||
                  wallet.data.kyc.state !== "verified"
                }
              >
                درخواست واریز به شبا
              </Button>
            </form>
            <div className="management-list">
              {wallet.data.outgoing.map((item) => (
                <article key={item.id}>
                  <strong>{rial(item.amount_rial)}</strong>
                  <span>{item.state}</span>
                  <bdi>{item.id}</bdi>
                </article>
              ))}
            </div>
            <h3>گردش درآمد</h3>
            <div className="management-list">
              {wallet.data.transactions.map((item) => (
                <article key={item.id}>
                  <strong>{rial(item.amount_rial)}</strong>
                  <span>
                    {item.kind === "subscription.commission"
                      ? "کمیسیون فروش اشتراک"
                      : item.kind}
                  </span>
                </article>
              ))}
            </div>
          </>
        ) : null}
      </section>
      <StepUp />
      {error ? <ErrorState error={error} /> : null}
      <p role="status">{message}</p>
      <Button variant="outline" onClick={() => setVersion((v) => v + 1)}>
        به‌روزرسانی
      </Button>
    </div>
  );
}
