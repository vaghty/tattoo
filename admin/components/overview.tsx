"use client";
import { useEffect, useState } from "react";
import { ClipboardCheck } from "lucide-react";
import { sessionGeneration } from "@/lib/api";
import { useSession } from "./providers";
import { AgentDashboard, ManagementStats } from "./management";
import { CaseQueue } from "./dashboard/case-queue";
import { FollowUpLinks } from "./dashboard/follow-up-links";
import { MarketMetrics } from "./dashboard/market-metrics";
import styles from "./dashboard/dashboard.module.css";

export function Overview() {
  const session = useSession();
  if (session.role === "marketing_agent") return <AgentDashboard />;
  return <OperationsOverview key={sessionGeneration()} />;
}

function OperationsOverview() {
  const session = useSession();
  const can = (permission: string) => session.permissions.includes(permission);
  const [now, setNow] = useState(Date.now);
  useEffect(() => {
    // Update the age label, not the underlying audited reads.
    const timer = window.setInterval(() => setNow(Date.now()), 30_000);
    return () => window.clearInterval(timer);
  }, []);

  return (
    <div className={styles.dashboard}>
      <header className={styles.hero}>
        <div>
          <div className="breadcrumb">مرکز مدیریت / عملیات</div>
          <h1>نمای عملیات</h1>
          <p>صف‌های قابل‌دسترسی و آخرین داده‌های ثبت‌شدهٔ وقتی.</p>
        </div>
        <span className={styles.readOnly}>
          <ClipboardCheck size={17} aria-hidden="true" /> نمای خواندنی
        </span>
      </header>
      {can("cases.read") ? <CaseQueue staffID={session.id} now={now} /> : null}
      <FollowUpLinks permissions={session.permissions} />
      {can("overview.read") ? (
        <MarketMetrics
          now={now}
          canReadBusinesses={can("businesses.read")}
          canReadBookings={can("bookings.read")}
        />
      ) : (
        <p className={styles.meta}>
          سایر بخش‌های مجاز در منوی مدیریت در دسترس‌اند.
        </p>
      )}
      {session.role === "super_admin" && can("businesses.manage") ? (
        <ManagementStats />
      ) : null}
    </div>
  );
}
