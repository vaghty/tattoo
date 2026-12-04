"use client";
import Link from "next/link";
import { useState } from "react";
import { ArrowLeft, ClipboardList } from "lucide-react";
import { useRemote } from "@/hooks/use-remote";
import { ApiError } from "@/lib/api";
import { date, number } from "@/lib/format";
import {
  casePreviewPath,
  parseCasePreview,
  snapshotState,
  type CaseFilter,
  type CasePreview,
} from "@/lib/dashboard-data";
import { Badge } from "@/components/ui/badge";
import { DashboardProblem, RefreshSource, Snapshot } from "./dashboard-source";
import styles from "./dashboard.module.css";

const filters: { value: CaseFilter; label: string }[] = [
  { value: "all", label: "همهٔ فعال" },
  { value: "urgent", label: "فوری" },
  { value: "mine", label: "پرونده‌های من" },
  { value: "unassigned", label: "بدون مسئول" },
];

export function CaseQueue({ staffID, now }: { staffID: string; now: number }) {
  const [filter, setFilter] = useState<CaseFilter>("all");
  const { data, error, loading, refresh } = useRemote<unknown>(
    casePreviewPath(filter, staffID),
  );
  const preview = !loading && !error ? parseCasePreview(data) : null;
  const snapshot = snapshotState(preview?.asOf, now);
  const denied = error instanceof ApiError && error.statusCode === 403;

  return (
    <section className={styles.panel} aria-labelledby="dashboard-cases">
      <div className={styles.panelHeading}>
        <div>
          <h2 id="dashboard-cases">صف پیگیری پرونده‌ها</h2>
          <p>پرونده‌های فعالِ قابل‌مشاهدهٔ شما، به ترتیب اولویت ثبت‌شده.</p>
        </div>
        <RefreshSource
          label="تازه‌سازی پرونده‌ها"
          busy={loading}
          refresh={refresh}
        />
      </div>
      <fieldset className={styles.filters}>
        <legend className="sr-only">فیلتر پرونده‌های فعال</legend>
        {filters.map(({ value, label }) => (
          <label className={styles.filter} key={value}>
            <input
              type="radio"
              name="dashboard-case-filter"
              value={value}
              checked={filter === value}
              onChange={() => setFilter(value)}
            />
            <span>{label}</span>
          </label>
        ))}
      </fieldset>
      <p role="status" aria-atomic="true" className={styles.caseSummary}>
        {loading
          ? "در حال دریافت پرونده‌ها…"
          : preview?.total === 0
            ? "در گزارش این فیلتر پروندهٔ فعالی نیست."
            : preview
              ? `نمایش ${number(preview.rows.length)} از ${number(preview.total)} پرونده در این فیلتر`
              : ""}
      </p>
      {loading ? null : !preview ? (
        <DashboardProblem subject="پرونده‌ها" error={error} />
      ) : (
        <>
          <Snapshot snapshot={snapshot} />
          {preview.rows.length ? (
            <ol className={styles.caseList} role="list">
              {preview.rows.map((row) => (
                <CaseItem
                  key={row.id}
                  row={row}
                  staffID={staffID}
                  asOf={snapshot.at}
                />
              ))}
            </ol>
          ) : null}
        </>
      )}
      {!denied ? (
        <Link href="/inbox/" className={styles.actionLink} prefetch={false}>
          باز کردن کارتابل کامل <ArrowLeft size={17} aria-hidden="true" />
        </Link>
      ) : null}
    </section>
  );
}

function CaseItem({
  row,
  staffID,
  asOf,
}: {
  row: CasePreview["rows"][number];
  staffID: string;
  asOf: string | null;
}) {
  const owner =
    row.ownerID === null
      ? "بدون مسئول"
      : row.ownerID === staffID
        ? "مسئول: شما"
        : row.ownerID && row.ownerName
          ? `مسئول: ${row.ownerName}`
          : "مسئول نامشخص";
  const overdue =
    !!row.dueAt && !!asOf && Date.parse(row.dueAt) < Date.parse(asOf);

  return (
    <li className={styles.caseRow}>
      <div className={styles.caseLead}>
        <span className={styles.iconBox}>
          <ClipboardList size={18} aria-hidden="true" />
        </span>
        <div className={styles.caseBody}>
          <Link
            href={`/cases/show/?id=${encodeURIComponent(row.id)}`}
            className={styles.caseLink}
            prefetch={false}
          >
            <bdi>{row.title}</bdi>
          </Link>
          <p className={styles.meta}>
            <bdi>{owner}</bdi>
          </p>
        </div>
      </div>
      <div className={styles.caseSignals}>
        <div className={styles.badges}>
          <span>
            <span className="sr-only">اولویت: </span>
            <Badge value={row.priority} />
          </span>
          <span>
            <span className="sr-only">وضعیت: </span>
            <Badge value={row.status} />
          </span>
        </div>
        <p className={overdue ? styles.warning : styles.meta}>
          {row.dueAt ? (
            <>
              {overdue ? "موعد گذشته در زمان گزارش: " : "موعد: "}
              <time dateTime={row.dueAt}>{date(row.dueAt)}</time>
            </>
          ) : row.dueAt === null ? (
            "بدون موعد"
          ) : (
            "موعد نامشخص"
          )}
        </p>
      </div>
    </li>
  );
}
