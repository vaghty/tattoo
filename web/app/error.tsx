"use client";
export default function ErrorPage({ reset }: { error: Error & { digest?: string }; reset: () => void }) {
  return <main id="main" className="state-page"><img src="/logo.svg" width={52} height={52} alt="وقتی"/><h1>این صفحه باز نشد</h1><p role="alert">دوباره تلاش کن. اگر مشکل ادامه داشت، اتصال اینترنت را بررسی کن.</p><button className="min-h-12 rounded-xl bg-primary px-5 py-3 text-primary-foreground focus-visible:outline-2 focus-visible:outline-offset-4" onClick={reset}>تلاش دوباره</button><a className="text-action" href="/">بازگشت به خانه</a></main>;
}
