import { Button } from '@/components/ui/button';
export default function NotFound() {
  return <main id="main" className="state-page"><img src="/logo.svg" width={52} height={52} alt="وقتی"/><h1>این صفحه پیدا نشد</h1><p>ممکن است آدرس تغییر کرده باشد. از صفحهٔ اصلی ادامه بده.</p><Button asChild><a href="/">بازگشت به خانه</a></Button><a className="text-action" href="/discover/">دیدن آرایشگاه‌ها</a></main>;
}
