import type { Metadata, Viewport } from "next";
import { Suspense } from "react";
import { Providers } from "@/components/providers";
import "./globals.css";
import { appearanceBootstrap } from "../../web/lib/appearance";
import { AppearanceRuntime } from "@/hooks/use-appearance";
import { sessionBootstrap } from "@/lib/session-bootstrap";
import { AdminPWA } from "@/components/pwa";
export const metadata: Metadata = {
  title: { default: "مدیریت وقتی", template: "%s | مدیریت وقتی" },
  description: "کنسول خصوصی عملیات وقتی",
  robots: { index: false, follow: false },
  icons: {
    icon: { url: "/logo.svg", type: "image/svg+xml", sizes: "any" },
    apple: { url: "/apple-touch-icon.png", sizes: "180x180", type: "image/png" },
  },
  manifest: "/manifest.webmanifest",
  appleWebApp: {
    capable: true,
    title: "مدیریت وقتی",
    statusBarStyle: "default",
  },
};
export const viewport: Viewport = {
  themeColor: [
    { media: "(prefers-color-scheme: light)", color: "#faf7f6" },
    { media: "(prefers-color-scheme: dark)", color: "#15171c" },
  ],
};
export default function RootLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <html lang="fa" dir="rtl" suppressHydrationWarning>
      <head>
        <script dangerouslySetInnerHTML={{ __html: appearanceBootstrap }} />
        <script dangerouslySetInnerHTML={{ __html: sessionBootstrap }} />
        <script dangerouslySetInnerHTML={{ __html: "window.addEventListener('beforeinstallprompt',function(e){e.preventDefault();window.__vaghtyInstall=e},{once:true})" }} />
      </head>
      <body>
        <a className="skip-link" href="#main">
          رفتن به محتوای اصلی
        </a>
        <Suspense
          fallback={
            <div className="state-panel" role="status">
              در حال آماده‌سازی…
            </div>
          }
        >
          <Providers>{children}</Providers>
        </Suspense>
        <AppearanceRuntime />
        <AdminPWA />
      </body>
    </html>
  );
}
