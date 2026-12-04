"use client";
import { RefreshCw } from "lucide-react";
import { ApiError } from "@/lib/api";
import { date } from "@/lib/format";
import type { snapshotState } from "@/lib/dashboard-data";
import styles from "./dashboard.module.css";

export function RefreshSource({
  label,
  busy,
  refresh,
}: {
  label: string;
  busy: boolean;
  refresh: () => void;
}) {
  return (
    <button
      type="button"
      className={styles.refresh}
      aria-disabled={busy}
      onClick={() => {
        if (!busy) refresh();
      }}
    >
      <RefreshCw size={17} aria-hidden="true" />
      {label}
    </button>
  );
}

export function Snapshot({
  snapshot,
}: {
  snapshot: ReturnType<typeof snapshotState>;
}) {
  if (!snapshot.at) {
    return <p className={styles.warning}>زمان گزارش نامشخص است.</p>;
  }
  return (
    <p className={snapshot.kind === "stale" ? styles.warning : styles.meta}>
      {snapshot.kind === "stale" ? "گزارش قدیمی · " : ""}
      ثبت گزارش: <time dateTime={snapshot.at}>{date(snapshot.at)}</time> (تهران)
    </p>
  );
}

export function DashboardProblem({
  subject,
  error,
}: {
  subject: string;
  error?: unknown;
}) {
  const apiError = error instanceof ApiError ? error : null;
  return (
    <div role="alert" className={styles.problem}>
      <strong>
        {apiError?.statusCode === 403
          ? `دسترسی به ${subject} تأیید نشد.`
          : `دادهٔ ${subject} در دسترس نیست.`}
      </strong>
      <p>
        {!apiError
          ? "پاسخ کامل نبود. از دکمهٔ تازه‌سازی استفاده کنید."
          : apiError.statusCode === 403
            ? "در صورت تغییر دسترسی، دوباره بررسی کنید."
            : "از دکمهٔ تازه‌سازی استفاده کنید؛ فعلاً شمارشی نمایش داده نمی‌شود."}
      </p>
      {apiError?.requestId ? (
        <p>
          شناسهٔ پیگیری: <bdi>{apiError.requestId}</bdi>
        </p>
      ) : null}
    </div>
  );
}
