"use client";

import { RequestError } from "@/lib/api/client";
import { LoadingOrb } from "./loading-orb";
import { Button } from "./button";

export function RequestState({ pending, error, retry }: { pending?: boolean; error?: Error | null; retry?: () => void }) {
  if (pending) return <LoadingOrb label="در حال دریافت اطلاعات…" compact/>;
  if (!error) return null;
  const unknown = error instanceof RequestError && error.outcomeUnknown;
  return <div className="request-state" role="alert">
    <p>{error.message}</p>
    {error instanceof RequestError && error.status === 412 ? <p>اطلاعات تغییر کرده است. نسخهٔ تازه را دریافت و با تغییرات خود مقایسه کنید.</p> : null}
    {error instanceof RequestError && error.status === 429 ? <p>کمی صبر کنید و دوباره تلاش کنید.</p> : null}
    {retry ? <Button variant="outline" type="button" onClick={retry}>{unknown ? "بررسی وضعیت" : "تلاش دوباره"}</Button> : null}
  </div>;
}
