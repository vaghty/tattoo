"use client";

import { useRemote } from "@/hooks/use-remote";
import { useSession } from "@/components/providers";
import { StepUp } from "@/components/management";
import { Button } from "@/components/ui/button";
import { ErrorState, Loading } from "@/components/states";
import { date } from "@/lib/format";

type Overview = {
  observed_at: string;
  status: "fresh" | "stale" | "unavailable";
  metrics: Partial<Record<string, number>>;
};

export default function Page() {
  const session = useSession();
  return session.permissions.includes("observability.read") ? <Monitoring /> : <p>دسترسی محدود است</p>;
}

function Monitoring() {
  const {data, error, loading, refresh} = useRemote<Overview>("/monitoring/overview");
  if (loading) return <Loading />;
  if (error || !data) return <><StepUp /><ErrorState error={error} retry={refresh} /></>;
  const labels = {errors_pct: "خطاهای ۵xx (درصد)", rps: "درخواست در ثانیه", p50: "صدک ۵۰ (ثانیه)", p95: "صدک ۹۵ (ثانیه)", p99: "صدک ۹۹ (ثانیه)"};
  return <section className="detail-panel">
    <h1>پایش سامانه</h1>
    <p role="status">{{fresh:"دادهٔ پایش به‌روز است", stale:"دادهٔ پایش قدیمی است", unavailable:"دادهٔ پایش در دسترس نیست"}[data.status]}</p>
    <p>زمان بررسی به وقت تهران‌ {date(data.observed_at, true)}</p>
    {data.metrics.last_sample !== undefined && <p>آخرین نمونهٔ برنامه {date(new Date(data.metrics.last_sample * 1000).toISOString(), true)}</p>}
    <h2>درخواست‌های API در پنج دقیقهٔ اخیر</h2>
    <dl className="details">{Object.entries(labels).map(([key,label]) => <div key={key}><dt>{label}</dt><dd>{data.metrics[key]?.toLocaleString("fa-IR", {maximumFractionDigits: 3}) ?? "داده‌ای نیست"}</dd></div>)}</dl>
    <Button variant="outline" onClick={refresh}>تازه‌سازی</Button>
  </section>;
}
