"use client";
import { ErrorState } from "@/components/states";
export default function RouteError({ reset }: { reset: () => void }) {
  return (
    <ErrorState
      error={new Error("نمایش صفحه ممکن نشد. صفحه را دوباره بارگیری کنید.")}
      retry={reset}
    />
  );
}
