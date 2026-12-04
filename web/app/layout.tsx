import type { Metadata, Viewport } from "next";
import { ConnectionStatus } from '@/components/ui/connection-status';
import PWA from "./pwa";
import "./globals.css";
import { SessionProvider } from '@/components/auth/session-provider';
import { InAppNotificationMount } from '@/components/notifications/mount';
import { ViewportObserver } from '@/components/ui/viewport';
import "./experience.css";
import { AppearanceRuntime } from '@/components/ui/appearance';
import { appearanceBootstrap } from '@/lib/appearance';

export const metadata: Metadata = {
  metadataBase: new URL("https://vaghty.com"),
  title: "وقتی | نوبت‌دهی آنلاین برای کسب‌وکارها",
  description: "نوبت‌دهی برای سالن‌ها و کسب‌وکارهای نوبتی؛ صفحهٔ اختصاصی، تقویم و مدیریت مشتری‌ها با اشتراک پایه.",
  icons: { icon: "/logo.svg", apple: "/icon-192.png" },
  manifest: "/manifest.webmanifest",
  appleWebApp: { capable: true, title: "وقتی", statusBarStyle: "default" },
};

export const viewport: Viewport = { themeColor: [{media:'(prefers-color-scheme: light)',color:'#f7f3ec'},{media:'(prefers-color-scheme: dark)',color:'#1b1917'}], viewportFit: "cover", interactiveWidget: 'resizes-content' };

export default function RootLayout({ children }: Readonly<{ children: React.ReactNode }>) {
  return (
    <html lang="fa" dir="rtl" suppressHydrationWarning>
      <head><link rel="preload" href="/fonts/vazirmatn-arabic.woff2" as="font" type="font/woff2" crossOrigin="anonymous"/><script dangerouslySetInnerHTML={{__html:appearanceBootstrap}}/></head>
      <body>
        <a className="skip-link" href="#main">رفتن به محتوای اصلی</a>
        <PWA />
        <script dangerouslySetInnerHTML={{__html:"setTimeout(function(){var n=document.getElementById('startup-recovery');if(n)n.hidden=false},12000)"}}/>
        <SessionProvider><ConnectionStatus/>{children}<InAppNotificationMount/></SessionProvider>
        <AppearanceRuntime/>
        <ViewportObserver/>
      </body>
    </html>
  );
}
