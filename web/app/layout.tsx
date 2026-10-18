import type { Metadata, Viewport } from "next";
import { ConnectionStatus } from '@/components/ui/connection-status';
import PWA from "./pwa";
import "./globals.css";
import { SessionProvider } from '@/components/auth/session-provider';

export const metadata: Metadata = {
  metadataBase: new URL("https://vaghty.com"),
  title: "وقتی | نوبت‌دهی آنلاین برای آرایشگرها",
  description: "صفحهٔ اختصاصی آرایشگاه، رزرو آنلاین، تقویم و مدیریت مشتری‌ها. ابزارهای پایه رایگان؛ خدمات و برنامهٔ کاری در اختیار آرایشگر.",
  icons: { icon: "/logo.svg", apple: "/icon-192.png" },
  manifest: "/manifest.webmanifest",
  appleWebApp: { capable: true, title: "وقتی", statusBarStyle: "default" },
};

export const viewport: Viewport = { themeColor: "#ca2a02", viewportFit: "cover" };

export default function RootLayout({ children }: Readonly<{ children: React.ReactNode }>) {
  return (
    <html lang="fa" dir="rtl">
      <head><link rel="preload" href="/fonts/vazirmatn-arabic.woff2" as="font" type="font/woff2" crossOrigin="anonymous"/></head>
      <body>
        <a className="skip-link" href="#main">رفتن به محتوای اصلی</a>
        <SessionProvider><ConnectionStatus/>{children}</SessionProvider>
        <PWA />
      </body>
    </html>
  );
}
