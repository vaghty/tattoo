"use client";
import Link from "next/link";
import { useRemote } from "@/hooks/use-remote";
import { ApiError } from "@/lib/api";
import { date, number } from "@/lib/format";
import { object, text, type Entity } from "@/lib/types";
import { useSession } from "./providers";
import { ErrorState, Loading } from "./states";
import { Badge } from "./ui/badge";
import { Button } from "./ui/button";

export function SystemStatus() {
  const p = useSession();
  if (!p.permissions.includes("system.read"))
    return (
      <ErrorState
        error={new ApiError("مجوز مشاهدهٔ وضعیت سامانه را ندارید.", 403)}
      />
    );
  return <SystemEvidence />;
}
function SystemEvidence() {
  const p = useSession();
  const { data, error, loading, refresh } = useRemote<Entity>("/system");
  if (loading) return <Loading />;
  if (error) return <ErrorState error={error} retry={refresh} />;
  if (!data) return null;
  const runtime = object(data.runtime),
    evidence = object(data.evidence),
    sms = object(evidence.sms),
    payments = object(evidence.payments),
    outgoing = object(evidence.outgoing);
  const states: Record<string, string> = {
    ready: "آماده",
    degraded: "اختلال",
    unavailable: "در دسترس نیست",
    unchecked: "بررسی نشده",
    running: "فعال",
    disabled: "غیرفعال",
    stopped: "متوقف",
  };
  return (
    <>
      <div className="page-heading">
        <div>
          <div className="breadcrumb">مرکز مدیریت / راهبری</div>
          <h1>وضعیت سامانه</h1>
          <p>
            آمادگی اجزای داخلی و شواهد پردازش ثبت‌شده؛ سلامت لحظه‌ای
            سرویس‌دهندهٔ بیرونی تأیید نشده است.
          </p>
        </div>
        <Button variant="outline" onClick={refresh}>
          بررسی دوباره
        </Button>
      </div>
      <section className="data-panel">
        <div className="panel-heading">
          <h2>آمادگی داخلی</h2>
        </div>
        <div className="metric-band">
          {(["status", "database", "schema", "cache"] as const).map((key) => (
            <div className="metric" key={key}>
              <span className="metric-label">
                {
                  {
                    status: "سامانه",
                    database: "پایگاه داده",
                    schema: "نسخهٔ ساختار داده",
                    cache: "حافظهٔ موقت",
                  }[key]
                }
              </span>
              <strong>{states[text(runtime[key])] || "بررسی نشده"}</strong>
            </div>
          ))}
        </div>
      </section>
      <div className="notice">
        موفقیت یک پردازش گذشته، تضمین سلامت فعلی درگاه یا تحویل پیام‌های جدید
        نیست. هیچ پرداخت یا پیام آزمایشی با این صفحه ارسال نمی‌شود.
      </div>
      <section className="data-panel">
        <div className="panel-heading">
          <h2>شواهد عملیاتی</h2>
          <span className="muted">{date(text(evidence.as_of), true)}</span>
        </div>
        <div className="metric-band">
          <Link className="metric" href="/notifications/?status=review">
            <span>پیامک نیازمند بررسی</span>
            <strong>{number(Number(sms.review))}</strong>
            <small>
              در صف: {number(Number(sms.queued))} · تحویل‌نشده:{" "}
              {number(Number(sms.undelivered))}
            </small>
            <small>
              آخرین پذیرش ثبت‌شده: {date(text(sms.last_accepted_at), true)}
            </small>
          </Link>
          <EvidenceLink
            href="/transactions/?status=review"
            allowed={p.permissions.includes("finance.read")}
          >
            <span>پرداخت نیازمند بررسی</span>
            <strong>{number(Number(payments.review))}</strong>
            <small>
              آخرین پرداخت تأییدشده: {date(text(payments.last_paid_at), true)}
            </small>
          </EvidenceLink>
          <EvidenceLink
            href="/outgoing/?status=review"
            allowed={p.permissions.includes("finance.read")}
          >
            <span>خروجی مالی نیازمند بررسی</span>
            <strong>{number(Number(outgoing.review))}</strong>
            <small>
              آخرین تسویهٔ ثبت‌شده: {date(text(outgoing.last_settled_at), true)}
            </small>
          </EvidenceLink>
        </div>
      </section>
      <section className="data-panel">
        <div className="panel-heading">
          <h2>پردازش‌های پس‌زمینه</h2>
        </div>
        <div className="metric-band">
          {Object.entries(object(runtime.workers)).map(([key, value]) => (
            <div className="metric" key={key}>
              <bdi>{key}</bdi>
              <Badge value={states[text(value)] || "بررسی نشده"} />
            </div>
          ))}
        </div>
      </section>
      <p className="muted">
        برای اختلال، <Link href="/cases/">پروندهٔ فنی</Link> بسازید و زمان، اثر
        و مسئول پیگیری را ثبت کنید. اعلان عمومی و توقف اضطراری نیازمند اختیار و
        رویهٔ مصوب است.
      </p>
    </>
  );
}
function EvidenceLink({
  href,
  allowed,
  children,
}: {
  href: string;
  allowed: boolean;
  children: React.ReactNode;
}) {
  return allowed ? (
    <Link className="metric" href={href}>
      {children}
    </Link>
  ) : (
    <div className="metric">
      {children}
      <small>جزئیات با دسترسی امور مالی قابل مشاهده است.</small>
    </div>
  );
}
