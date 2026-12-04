"use client";
import Link from "next/link";
import { ArrowLeft, CalendarDays, ClipboardCheck, Store } from "lucide-react";
import { useRemote } from "@/hooks/use-remote";
import { number } from "@/lib/format";
import {
  asRecord,
  dashboardCount,
  snapshotState,
  tehranDateKey,
} from "@/lib/dashboard-data";
import { DashboardProblem, RefreshSource, Snapshot } from "./dashboard-source";
import styles from "./dashboard.module.css";

export function MarketMetrics({
  now,
  canReadBusinesses,
  canReadBookings,
}: {
  now: number;
  canReadBusinesses: boolean;
  canReadBookings: boolean;
}) {
  const {
    data: raw,
    error,
    loading,
    refresh,
  } = useRemote<unknown>("/overview");
  const data = asRecord(raw);
  const snapshot = snapshotState(data?.as_of, now);
  const day = snapshot.at ? tehranDateKey(snapshot.at) : null;
  const bookingQuery = day ? `from=${day}&to=${day}` : null;
  const cancelled = dashboardCount(data?.cancelled_today);
  const cancellationNote =
    cancelled === null
      ? "شمار لغوشده‌ها نامشخص است"
      : `لغوشده: ${number(cancelled)}`;
  const cards = [
    {
      key: "registered_businesses",
      title: "کسب‌وکارهای ثبت‌شده",
      icon: Store,
      detail: "همهٔ حساب‌های کسب‌وکار؛ مستقل از انتشار",
      href: canReadBusinesses ? "/businesses/" : null,
      link: "فهرست کسب‌وکارها",
    },
    {
      key: "published_businesses",
      title: "پروفایل‌های منتشرشده",
      icon: Store,
      detail: "انتشار، تضمین ظرفیت آزاد یا تأیید کسب‌وکار نیست",
      href: canReadBusinesses ? "/businesses/?status=published" : null,
      link: "فهرست منتشرشده‌ها",
    },
    {
      key: "bookings_today",
      title: "نوبت‌های روز گزارش",
      icon: CalendarDays,
      detail: "تمام وضعیت‌ها؛ بر اساس زمان شروع در تهران",
      href:
        canReadBookings && bookingQuery ? `/bookings/?${bookingQuery}` : null,
      link: "فهرست نوبت‌های این روز",
    },
    {
      key: "completed_today",
      title: "انجام‌شده از نوبت‌های روز گزارش",
      icon: ClipboardCheck,
      detail: cancellationNote,
      href:
        canReadBookings && bookingQuery
          ? `/bookings/?status=completed&${bookingQuery}`
          : null,
      link: "فهرست نوبت‌های انجام‌شده",
    },
  ];
  const hasMetrics = cards.some(
    ({ key }) => dashboardCount(data?.[key]) !== null,
  );

  return (
    <section className={styles.panel} aria-labelledby="dashboard-metrics">
      <div className={styles.panelHeading}>
        <div>
          <h2 id="dashboard-metrics">وضعیت ثبت‌شدهٔ بازار</h2>
          <p>شمارش کسب‌وکارها و نوبت‌ها؛ نه وضعیت زندهٔ سامانه.</p>
        </div>
        <RefreshSource
          label="تازه‌سازی وضعیت بازار"
          busy={loading}
          refresh={refresh}
        />
      </div>
      {loading ? (
        <p role="status" className={styles.meta}>
          در حال دریافت وضعیت بازار…
        </p>
      ) : !data || !hasMetrics || error ? (
        <DashboardProblem subject="بازار" error={error} />
      ) : (
        <>
          <div role="status">
            <Snapshot snapshot={snapshot} />
          </div>
          <dl className={styles.metrics}>
            {cards.map(({ key, title, icon: Icon, detail, href, link }) => {
              const count = dashboardCount(data[key]);
              return (
                <div className={styles.metric} key={key}>
                  <dt>
                    <span>{title}</span>
                    <Icon size={17} aria-hidden="true" />
                  </dt>
                  <dd>
                    <strong>{count === null ? "نامشخص" : number(count)}</strong>
                    <p>{detail}</p>
                    {href && count !== null ? (
                      <Link
                        className={styles.actionLink}
                        href={href}
                        prefetch={false}
                      >
                        {link} <ArrowLeft size={16} aria-hidden="true" />
                      </Link>
                    ) : null}
                  </dd>
                </div>
              );
            })}
          </dl>
          <details className={styles.limits}>
            <summary>محدودهٔ آمار</summary>
            <p>
              ظرفیت قابل رزرو، نرخ عدم حضور، قیف جذب و وضعیت حوادث در این آمار
              سنجیده نمی‌شوند. برای بررسی یک نوبت، سابقه و شرایط ثبت‌شدهٔ همان
              نوبت را مبنا قرار دهید.
            </p>
          </details>
        </>
      )}
    </section>
  );
}
