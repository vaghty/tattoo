import Link from 'next/link';
import styles from "./retired.module.css";

export const metadata = {
  title: 'تغییر در خدمات کسب‌وکار | وقتی',
  robots: { index: false, follow: false },
};

export default function Page() {
  return (
    <main id="main" tabIndex={-1} dir="rtl" className={styles.notice}>
      <h1>این بخش دیگر در دسترس نیست</h1>
      <p>برای مشاهده یا تمدید اشتراک کسب‌وکارت به صفحهٔ اشتراک برو.</p>
      <Link href="/provider/subscription/" prefetch={false}>
        مدیریت اشتراک
      </Link>
    </main>
  );
}
