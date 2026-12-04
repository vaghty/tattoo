import Link from "next/link";
import {
  Activity,
  ArrowLeft,
  BookOpen,
  FileClock,
  MessageSquareText,
  ReceiptText,
  ShieldCheck,
  Tags,
  Wallet,
} from "lucide-react";
import styles from "./dashboard.module.css";

const destinations = [
  {
    permission: "finance.read",
    href: "/transactions/?status=review",
    label: "پرداخت‌های نیازمند بررسی",
    detail: "نتیجهٔ ثبت‌شدهٔ استعلام پرداخت را بررسی کنید.",
    icon: ReceiptText,
  },
  {
    permission: "finance.read",
    href: "/outgoing/?status=review",
    label: "بازپرداخت و برداشتِ نیازمند بررسی",
    detail: "وضعیت ثبت‌شده را ببینید؛ عملیات مالی اینجا فقط خواندنی است.",
    icon: Wallet,
  },
  {
    permission: "notifications.read",
    href: "/notifications/?status=review",
    label: "پیامک‌های نیازمند بررسی",
    detail: "وضعیت ثبت‌شدهٔ ارسال را ببینید؛ پذیرش با تحویل یکسان نیست.",
    icon: MessageSquareText,
  },
  {
    permission: "system.read",
    href: "/system/",
    label: "وضعیت سامانه",
    detail: "نتیجهٔ بررسی‌های در دسترس و محدودیت هر منبع را ببینید.",
    icon: Activity,
  },
  {
    permission: "observability.read",
    href: "/monitoring/",
    label: "پایش سامانه",
    detail: "زمان آخرین نمونه و شاخص‌های پایش را بررسی کنید.",
    icon: Activity,
  },
  {
    permission: "reviews.manage",
    href: "/reviews/",
    label: "مدیریت نظرها",
    detail: "قواعد مسدودسازی و اقدامات ثبت‌شده را در بخش نظرها بررسی کنید.",
    icon: ShieldCheck,
  },
  {
    permission: "offers.read",
    href: "/offers/",
    label: "پیشنهادها و تخفیف‌ها",
    detail: "پیشنهادها و وضعیت ثبت‌شدهٔ آن‌ها را بررسی کنید.",
    icon: Tags,
  },
  {
    permission: "audit.read",
    href: "/audit/",
    label: "تاریخچهٔ دسترسی",
    detail: "سابقهٔ ثبت‌شدهٔ دسترسی و اقدام کارکنان را ببینید.",
    icon: FileClock,
  },
  {
    permission: "policies.read",
    href: "/policies/",
    label: "سیاست‌های جاری",
    detail: "سیاست پلتفرم را ببینید؛ شرایط هر نوبت در سابقهٔ همان نوبت است.",
    icon: BookOpen,
  },
];

export function FollowUpLinks({ permissions }: { permissions: string[] }) {
  const allowed = destinations.filter(({ permission }) =>
    permissions.includes(permission),
  );
  if (!allowed.length) return null;
  return (
    <section className={styles.panel} aria-labelledby="dashboard-follow-up">
      <div className={styles.panelHeading}>
        <div>
          <h2 id="dashboard-follow-up">مسیرهای پیگیری</h2>
          <p>
            دسترسی مستقیم به بخش‌های مجاز؛ وضعیت هر مورد را در فهرست اصلی بررسی
            کنید.
          </p>
        </div>
      </div>
      <ul className={styles.destinations} role="list">
        {allowed.map(({ href, label, detail, icon: Icon }) => (
          <li key={href}>
            <Link href={href} className={styles.destination} prefetch={false}>
              <span className={styles.iconBox}>
                <Icon size={18} aria-hidden="true" />
              </span>
              <span>
                <strong>{label}</strong>
                <small>{detail}</small>
              </span>
              <ArrowLeft
                className={styles.destinationArrow}
                size={17}
                aria-hidden="true"
              />
            </Link>
          </li>
        ))}
      </ul>
    </section>
  );
}
