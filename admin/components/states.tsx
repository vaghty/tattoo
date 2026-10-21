"use client";
import { AlertCircle, LockKeyhole, SearchX, LoaderCircle } from "lucide-react";
import { ApiError } from "@/lib/api";
import { Button } from "./ui/button";
export function Loading({
  label = "در حال دریافت اطلاعات…",
}: {
  label?: string;
}) {
  return (
    <div className="state-panel" role="status">
      <LoaderCircle className="loader" size={23} />
      <p>{label}</p>
    </div>
  );
}
export function ErrorState({
  error,
  retry,
}: {
  error: unknown;
  retry?: () => void;
}) {
  const e = error instanceof ApiError ? error : null;
  return (
    <div className="state-panel error-state" role="alert">
      {e?.statusCode === 403 ? <LockKeyhole /> : <AlertCircle />}
      <h2>
        {e?.statusCode === 403 ? "دسترسی محدود است" : "اطلاعات دریافت نشد"}
      </h2>
      <p>
        {error instanceof Error ? error.message : "لطفاً دوباره بررسی کنید."}
      </p>
      {e?.requestId ? <bdi className="text-xs">{e.requestId}</bdi> : null}
      {retry ? (
        <Button variant="outline" onClick={retry}>
          بررسی دوباره
        </Button>
      ) : null}
    </div>
  );
}
export function Empty({ filtered = false }: { filtered?: boolean }) {
  return (
    <div className="state-panel">
      <SearchX />
      <h2>
        {filtered ? "نتیجه‌ای برای این فیلتر نیست" : "رکوردی ثبت نشده است"}
      </h2>
      <p>
        {filtered
          ? "عبارت جست‌وجو یا فیلتر را تغییر دهید."
          : "پس از ثبت رکورد، اطلاعات اینجا نمایش داده می‌شود."}
      </p>
    </div>
  );
}
