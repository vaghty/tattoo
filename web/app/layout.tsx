import type { Metadata, Viewport } from "next";
import { ConnectionStatus } from '@/components/ui/connection-status';
import PWA from "./pwa";
import "./globals.css";
import { SessionProvider } from '@/components/auth/session-provider';
import { ViewportObserver } from '@/components/ui/viewport';
import "./experience.css";

export const metadata: Metadata = {
  metadataBase: new URL("https://vaghty.com"),
  title: "وقتی | نوبت‌دهی آنلاین برای آرایشگرها",
  description: "صفحهٔ اختصاصی آرایشگاه، رزرو آنلاین، تقویم و مدیریت مشتری‌ها. ابزارهای پایه رایگان؛ خدمات و برنامهٔ کاری در اختیار آرایشگر.",
  icons: { icon: "/logo.svg", apple: "/icon-192.png" },
  manifest: "/manifest.webmanifest",
  appleWebApp: { capable: true, title: "وقتی", statusBarStyle: "default" },
};

export const viewport: Viewport = { themeColor: [{media:'(prefers-color-scheme: light)',color:'#faf7f6'},{media:'(prefers-color-scheme: dark)',color:'#191513'}], viewportFit: "cover", interactiveWidget: 'resizes-content' };

export default function RootLayout({ children }: Readonly<{ children: React.ReactNode }>) {
  return (
    <html lang="fa" dir="rtl" suppressHydrationWarning>
      <head><link rel="preload" href="/fonts/vazirmatn-arabic.woff2" as="font" type="font/woff2" crossOrigin="anonymous"/><script dangerouslySetInnerHTML={{__html:`(()=>{let t;try{t=localStorage.getItem('vaghty-appearance')}catch{}const m=matchMedia('(prefers-color-scheme: dark)');const apply=()=>{document.documentElement.dataset.theme=t==='light'||t==='dark'?t:m.matches?'dark':'light'};apply();m.addEventListener('change',()=>{try{t=localStorage.getItem('vaghty-appearance')}catch{}apply();dispatchEvent(new Event('vaghty-theme'))});addEventListener('storage',e=>{if(e.key==='vaghty-appearance'){t=e.newValue;apply();dispatchEvent(new Event('vaghty-theme'))}})})()`}}/></head>
      <body>
        <a className="skip-link" href="#main">رفتن به محتوای اصلی</a>
        <SessionProvider><ConnectionStatus/>{children}</SessionProvider>
        <PWA />
        <ViewportObserver/>
      </body>
    </html>
  );
}
