"use client";
import { useEffect, useState } from "react";
import Link from "next/link";
import Image from "next/image";
import { Fingerprint, ShieldCheck } from "lucide-react";
import { api, ApiError } from "@/lib/api";
import { authProvider } from "@/lib/providers";
import { currentSession } from "@/lib/api";
import { latinDigits, number } from "@/lib/format";
import type { Challenge, Session } from "@/lib/types";
import { Button } from "./ui/button";
import { Input, Textarea } from "./ui/input";
import { AuthenticatorEnrollment } from "./authenticator-enrollment";

export function Login({
  onAuthenticated,
}: {
  onAuthenticated: (p: Session) => void;
}) {
  const [method, setMethod] = useState<"password" | "phone">("password"),
    [step, setStep] = useState<"credentials" | "otp" | "enroll" | "totp">(
      "credentials",
    ),
    [username, setUsername] = useState(""),
    [password, setPassword] = useState(""),
    [phone, setPhone] = useState(""),
    [code, setCode] = useState(""),
    [purpose, setPurpose] = useState("مدیریت حساب کاری"),
    [challenge, setChallenge] = useState<Challenge | null>(null),
    [busy, setBusy] = useState(false),
    [error, setError] = useState(""),
    [retryAt, setRetryAt] = useState(0),
    [now, setNow] = useState(() => Date.now());
  useEffect(() => {
    const timer = setInterval(() => setNow(Date.now()), 1000);
    return () => clearInterval(timer);
  }, []);
  async function submit(e: React.FormEvent) {
    e.preventDefault();
    if (busy || Date.now() < retryAt) return;
    setBusy(true);
    setError("");
    try {
      if (step === "credentials") {
        const c = await api<Challenge>(
          method === "password" ? "/auth/password/verify" : "/auth/otp/request",
          {
            method: "POST",
            body: JSON.stringify(
              method === "password"
                ? { username, password }
                : { phone: latinDigits(phone) },
            ),
          },
        );
        setChallenge(c);
        setPassword("");
        setStep(
          method === "password"
            ? c.enrollment_secret
              ? "enroll"
              : "totp"
            : "otp",
        );
        setCode("");
      } else if (step === "otp") {
        await api("/auth/otp/verify", {
          method: "POST",
          body: JSON.stringify({
            challenge_id: challenge?.challenge_id,
            code: latinDigits(code),
          }),
        });
        setStep("totp");
        setCode("");
      } else {
        await authProvider.login({
          challenge_id: challenge?.challenge_id,
          code: latinDigits(code),
          purpose,
        });
        const p = currentSession();
        if (p) onAuthenticated(p);
      }
    } catch (e) {
      setError(e instanceof Error ? e.message : "ورود انجام نشد.");
      if (e instanceof ApiError && e.retryAfter)
        setRetryAt(Date.now() + e.retryAfter * 1000);
    } finally {
      setBusy(false);
    }
  }
  const wait = Math.max(0, Math.ceil((retryAt - now) / 1000)),
    resend = Math.max(
      0,
      Math.ceil(
        ((challenge ? Date.parse(challenge.resend_at) : 0) - now) / 1000,
      ),
    );
  return (
    <main className="login-layout" id="main">
      <div className="login-context">
        <Link className="wordmark" href="/">
          <span className="brand-mark">
            <Image src="/logo.svg" alt="" width={48} height={48} priority />
          </span>
          وقتی
          <span className="brand-meta">مدیریت پلتفرم</span>
        </Link>
        <div>
          <div className="login-icon">
            <Fingerprint size={40} strokeWidth={1.2} />
          </div>
          <h1>
            هر تصمیم،
            <br />
            با یک رد روشن.
          </h1>
          <p>
            مرکز عملیات وقتی برای بررسی نوبت‌ها، پیگیری پرونده‌ها و مراقبت از
            اعتماد مشتری و کسب‌وکار.
          </p>
        </div>
        <div className="login-security">
          <ShieldCheck size={20} />
          <span>ورود اختصاصی کارکنان · دسترسی ثبت‌شده</span>
        </div>
      </div>
      <section className="login-form-panel">
        <div className="login-form-wrap">
          <span className="login-step">
            {step === "credentials"
              ? "ورود کارکنان"
              : step === "otp"
                ? "تأیید شمارهٔ موبایل"
                : step === "enroll"
                  ? "راه‌اندازی برای اولین ورود"
                  : "تأیید دومرحله‌ای"}
          </span>
          <h2>
            {step === "credentials"
              ? "به مرکز عملیات وارد شوید"
              : step === "otp"
                ? "کد پیامک را وارد کنید"
                : step === "enroll"
                  ? "راه‌اندازی رمزساز"
                  : "کد برنامهٔ رمزساز"}
          </h2>
          <p className="muted">
            {step === "credentials"
              ? "فقط حساب‌های دعوت‌شده امکان ورود دارند."
              : step === "otp"
                ? "اگر حساب فعالی با این شماره وجود داشته باشد، کد ورود ارسال می‌شود."
                : step === "enroll"
                  ? "QR را اسکن کنید یا کلید را به برنامهٔ رمزساز اضافه کنید."
                  : "کد شش‌رقمی حساب وقتی را از برنامهٔ رمزساز وارد کنید."}
          </p>
          {step === "enroll" && challenge?.enrollment_secret ? (
            <AuthenticatorEnrollment
              secret={challenge.enrollment_secret}
              username={username}
              onContinue={() => setStep("totp")}
              onBack={() => {
                setStep("credentials");
                setChallenge(null);
                setCode("");
                setError("");
              }}
            />
          ) : null}
          {step !== "enroll" ? (
            <form onSubmit={submit} className="form-stack">
              {step === "credentials" && method === "password" ? (
                <>
                  <label>
                    نام کاربری
                    <Input
                      autoFocus
                      autoComplete="username"
                      dir="ltr"
                      value={username}
                      onChange={(e) => setUsername(e.target.value)}
                      required
                      maxLength={64}
                      spellCheck={false}
                      autoCapitalize="none"
                    />
                  </label>
                  <label>
                    گذرواژه
                    <Input
                      type="password"
                      autoComplete="current-password"
                      dir="ltr"
                      value={password}
                      onChange={(e) => setPassword(e.target.value)}
                      required
                      maxLength={256}
                    />
                  </label>
                </>
              ) : step === "credentials" ? (
                <label>
                  شمارهٔ موبایل
                  <Input
                    autoFocus
                    type="tel"
                    inputMode="tel"
                    autoComplete="tel"
                    dir="ltr"
                    placeholder="09•• ••• ••••"
                    value={phone}
                    onChange={(e) => setPhone(e.target.value)}
                    required
                    maxLength={20}
                  />
                </label>
              ) : (
                <label>
                  {step === "otp" ? "کد پیامک" : "کد دومرحله‌ای"}
                  <Input
                    autoFocus
                    key={step}
                    dir="ltr"
                    inputMode="numeric"
                    autoComplete={step === "otp" ? "one-time-code" : "off"}
                    value={code}
                    onChange={(e) =>
                      setCode(
                        latinDigits(e.target.value)
                          .replace(/\D/g, "")
                          .slice(0, 6),
                      )
                    }
                    required
                    pattern="[0-9]{6}"
                    maxLength={6}
                    className="code-input"
                  />
                </label>
              )}
              {step === "totp" ? (
                <label>
                  هدف دسترسی
                  <Textarea
                    value={purpose}
                    onChange={(e) => setPurpose(e.target.value)}
                    minLength={8}
                    maxLength={500}
                    placeholder="موضوعی که امروز بررسی می‌کنید"
                    required
                  />
                  <small className="muted">
                    این هدف همراه دسترسی‌های شما در سابقه ثبت می‌شود. اطلاعات
                    محرمانه وارد نکنید.
                  </small>
                </label>
              ) : null}
              {error ? (
                <p className="form-error" role="alert">
                  {error}
                </p>
              ) : null}
              <Button disabled={busy || wait > 0}>
                {busy
                  ? "در حال بررسی…"
                  : wait
                    ? `${number(wait)} ثانیه تا تلاش بعدی`
                    : step === "credentials"
                      ? method === "password"
                        ? "تأیید اطلاعات ورود"
                        : "دریافت کد ورود"
                      : step === "otp"
                        ? "تأیید و ادامه"
                        : "ورود به مدیریت"}
              </Button>
              {step !== "credentials" ? (
                <Button
                  type="button"
                  variant="ghost"
                  disabled={busy || resend > 0}
                  onClick={() => {
                    setStep("credentials");
                    setPassword("");
                    setChallenge(null);
                    setCode("");
                    setError("");
                  }}
                >
                  {resend
                    ? `دریافت دوباره پس از ${number(resend)} ثانیه`
                    : "شروع دوبارهٔ ورود"}
                </Button>
              ) : null}
              {step === "credentials" ? (
                <Button
                  type="button"
                  variant="ghost"
                  disabled={busy}
                  onClick={() => {
                    setMethod(method === "password" ? "phone" : "password");
                    setPassword("");
                    setCode("");
                    setError("");
                  }}
                >
                  {method === "password"
                    ? "ورود با پیامک و رمزساز"
                    : "ورود با نام کاربری و گذرواژه"}
                </Button>
              ) : null}
            </form>
          ) : null}
          {step === "totp" && challenge?.enrollment_secret ? (
            <Button
              type="button"
              variant="outline"
              onClick={() => {
                setStep("enroll");
                setCode("");
                setError("");
              }}
            >
              نمایش دوبارهٔ QR و کلید
            </Button>
          ) : null}
          <p className="login-footnote">
            حساب مشتری یا ارائه‌دهنده به این پنل دسترسی ندارد.
            <br />
            برای دریافت دسترسی با مسئول تیم تماس بگیرید.
          </p>
        </div>
      </section>
    </main>
  );
}
