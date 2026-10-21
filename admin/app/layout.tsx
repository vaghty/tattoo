import type { Metadata } from "next";
import { Suspense } from "react";
import { Providers } from "@/components/providers";
import "./globals.css";
export const metadata: Metadata = {
  title: { default: "مدیریت وقتی", template: "%s | مدیریت وقتی" },
  description: "کنسول خصوصی عملیات وقتی",
  robots: { index: false, follow: false },
};
export default function RootLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <html lang="fa" dir="rtl">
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
      </body>
    </html>
  );
}
