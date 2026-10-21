import { cn } from "@/lib/utils";
const labels: Record<string, string> = {
  published: "منتشرشده",
  draft: "پیش‌نویس",
  confirmed: "تأییدشده",
  held: "رزرو موقت",
  pending: "در انتظار",
  in_progress: "در حال انجام",
  completed: "انجام‌شده",
  cancelled: "لغوشده",
  open: "باز",
  investigating: "در بررسی",
  paused: "متوقف",
  escalated: "ارجاع‌شده",
  resolved: "حل‌شده",
  normal: "عادی",
  high: "بالا",
  urgent: "فوری",
  none: "بدون پرداخت",
  paid: "پرداخت تأییدشده",
  refunded: "آزادشده / بازپرداخت",
  simulated_succeeded: "پرداخت آزمایشی",
  failed: "ناموفق",
  review: "نیازمند بررسی",
  created: "ایجادشده",
  requesting: "درخواست نامشخص",
  ready: "آماده",
  verifying: "در حال استعلام",
  submitting: "در حال ارسال",
  settled: "تسویهٔ تأییدشده",
  accepted: "پذیرفته‌شده",
  delivered: "تحویل‌شده",
  undelivered: "تحویل‌نشده",
  suppressed: "ارسال متوقف",
  rejected: "ردشده",
  queued: "در صف",
  manual: "ثبت دستی",
  customer: "مشتری",
  mock: "آزمایشی",
  wallet: "کیف پول",
  unavailable: "در دسترس نیست",
};
export function label(value: string) {
  return labels[value] || value;
}
export function Badge({ value }: { value: string }) {
  const good = [
      "published",
      "confirmed",
      "completed",
      "resolved",
      "paid",
      "settled",
      "delivered",
    ].includes(value),
    bad = ["urgent", "failed", "rejected"].includes(value);
  return (
    <span
      className={cn(
        "status-badge",
        good ? "status-success" : bad ? "status-danger" : "status-neutral",
      )}
    >
      {label(value)}
    </span>
  );
}
