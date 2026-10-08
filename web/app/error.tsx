"use client";
export default function ErrorPage({ reset }: { error: Error & { digest?: string }; reset: () => void }) {
  return <main id="main" className="session-error"><h1>این صفحه باز نشد</h1><p role="alert">دوباره تلاش کن. اگر مشکل ادامه داشت، اتصال اینترنت را بررسی کن.</p><button className="min-h-11 rounded-xl bg-primary px-5 py-3 text-primary-foreground focus-visible:outline-2 focus-visible:outline-offset-4" onClick={reset}>تلاش دوباره</button><a href="/">بازگشت به خانه</a></main>;
}
