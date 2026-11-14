"use client";
import Link from "next/link";
import { useList } from "@refinedev/core";
import {
  ArrowLeft,
  BookOpen,
  CalendarDays,
  ClipboardList,
  Store,
} from "lucide-react";
import { useRemote } from "@/hooks/use-remote";
import { date, number } from "@/lib/format";
import { text, type Entity } from "@/lib/types";
import { useSession } from "./providers";
import { Badge } from "./ui/badge";
import { Empty, ErrorState, Loading } from "./states";

import { AgentDashboard, ManagementStats } from "./management";

export function Overview() {
  const p = useSession();
  if (p.role === "marketing_agent") return <AgentDashboard />;
  return (
    <>
      <div className="page-heading">
        <div>
          <div className="breadcrumb">مرکز مدیریت</div>
          <h1>نمای عملیات</h1>
          <p>وضعیت ثبت‌شدهٔ بازار و کارهایی که نیاز به پیگیری دارند.</p>
        </div>
        <div className="read-only-label">
          <span />
          دادهٔ عملیاتی
        </div>
      </div>
      {p.permissions.includes("overview.read") ? (
        <Metrics />
      ) : (
        <div className="notice">
          بخش‌های مجاز شما از منوی مدیریت در دسترس‌اند.
        </div>
      )}
      {p.role === "super_admin" ? <ManagementStats /> : null}
      <div className="overview-grid">
        {p.permissions.includes("cases.read") ? <InboxPreview /> : null}
        <section className="context-panel">
          <BookOpen size={22} />
          <h2>یک مرجع برای هر تصمیم</h2>
          <p>
            برای بررسی مشکل، ابتدا سابقهٔ نوبت و شرایط ثبت‌شده را ببینید. پیگیری
            را در پرونده ثبت کنید تا مسئول بعدی مسیر را ادامه دهد.
          </p>
          <Link href="/policies/" className="record-link">
            مشاهدهٔ سیاست‌های جاری <ArrowLeft size={16} />
          </Link>
          <div className="policy-summary">
            <strong>ابزارهای اصلی وقتی رایگان‌اند</strong>
            <p>
              بدون کمیسیون، هزینهٔ رزرو یا جریمهٔ مشتری. شرایط تاریخی هر نوبت
              محفوظ است.
            </p>
          </div>
        </section>
      </div>
      <section className="coverage-panel">
        <h2>محدودهٔ دادهٔ قابل اتکا</h2>
        <p>
          تعداد کسب‌وکارهای قابل رزرو، نرخ عدم حضور، قیف جذب و وضعیت حوادث هنوز
          منبع تأییدشده ندارند. این شاخص‌ها در محاسبات نمایش داده نمی‌شوند.
        </p>
      </section>
    </>
  );
}
function Metrics() {
  const { data, error, loading, refresh } =
    useRemote<Record<string, string | number>>("/overview");
  if (loading) return <Loading />;
  if (error) return <ErrorState error={error} retry={refresh} />;
  if (!data) return null;
  const cards = [
    {
      key: "registered_businesses",
      title: "کسب‌وکار ثبت‌شده",
      icon: Store,
      href: "/businesses/",
      help: "تمام کسب‌وکارهای ثبت‌شده؛ مستقل از انتشار",
    },
    {
      key: "published_businesses",
      title: "پروفایل منتشرشده",
      icon: Store,
      href: "/businesses/?status=published",
      help: "انتشار به معنی وجود ظرفیت آزاد یا نشان تأیید نیست",
    },
    {
      key: "bookings_today",
      title: "نوبت‌های امروز",
      icon: CalendarDays,
      href: `/bookings/?from=${dayKey(String(data.as_of))}&to=${dayKey(String(data.as_of))}`,
      help: "تمام وضعیت‌ها؛ بر اساس زمان شروع در تهران",
    },
    {
      key: "completed_today",
      title: "انجام‌شدهٔ امروز",
      icon: ClipboardList,
      href: `/bookings/?status=completed&from=${dayKey(String(data.as_of))}&to=${dayKey(String(data.as_of))}`,
      help: `لغوشدهٔ امروز: ${number(Number(data.cancelled_today))}`,
    },
  ];
  return (
    <>
      <div className="metric-band">
        {cards.map((c) => (
          <Link href={c.href} className="metric" key={c.key}>
            <span className="metric-label">
              {c.title}
              <c.icon size={17} />
            </span>
            <strong>{number(Number(data[c.key]))}</strong>
            <span className="metric-help">{c.help}</span>
          </Link>
        ))}
      </div>
      <p className="data-freshness">
        زمان دریافت: {date(String(data.as_of))} · منطقهٔ زمانی تهران · تعریف هر
        شاخص زیر آن آمده است
      </p>
    </>
  );
}
function InboxPreview() {
  const { query, result } = useList<Entity>({
    resource: "cases",
    pagination: { pageSize: 5 },
    filters: [{ field: "status", operator: "eq", value: "active" }],
  });
  return (
    <section className="inbox-preview">
      <div className="panel-heading">
        <h2>نیازمند پیگیری</h2>
        <Link href="/inbox/">
          همهٔ پرونده‌ها <ArrowLeft size={16} />
        </Link>
      </div>
      {query.isLoading ? (
        <Loading />
      ) : query.isError ? (
        <ErrorState error={query.error} retry={() => void query.refetch()} />
      ) : result.data.length ? (
        result.data.map((row) => (
          <Link
            href={`/cases/show/?id=${row.id}`}
            className="inbox-preview-row"
            key={row.id}
          >
            <span className="case-icon">
              <ClipboardList size={20} />
            </span>
            <div>
              <strong>{text(row.title)}</strong>
              <small>
                {row.owner_name ? text(row.owner_name) : "بدون مسئول"} ·{" "}
                {date(text(row.created_at))}
              </small>
            </div>
            <Badge value={text(row.priority)} />
          </Link>
        ))
      ) : (
        <Empty />
      )}
    </section>
  );
}

function dayKey(at: string) {
  return new Intl.DateTimeFormat("en-CA", {
    timeZone: "Asia/Tehran",
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
  }).format(new Date(at));
}
