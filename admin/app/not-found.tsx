import Link from "next/link";
export default function NotFound() {
  return (
    <div className="state-panel">
      <h1>صفحه پیدا نشد</h1>
      <Link href="/">بازگشت به مرکز عملیات</Link>
    </div>
  );
}
