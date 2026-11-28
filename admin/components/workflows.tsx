"use client";
import { commandKey } from "@/lib/api";
import { useRef, useState } from "react";
import { useRouter } from "next/navigation";
import { useCreate, useUpdate, useInvalidate } from "@refinedev/core";
import { Plus } from "lucide-react";
import { api, ApiError, command } from "@/lib/api";
import { gregorianDate, latinDigits, tehranNoon } from "@/lib/format";
import { text, type Entity } from "@/lib/types";
import { useSession } from "./providers";
import { Button } from "./ui/button";
import { Input, Textarea } from "./ui/input";
import { Dialog, DialogContent } from "./ui/dialog";
import { ErrorState } from "./states";
const categories: Record<string, string> = {
  booking: "نوبت",
  payment: "پرداخت",
  refund: "بازپرداخت",
  payout: "برداشت",
  verification: "بررسی کسب‌وکار",
  login: "ورود",
  safety: "اعتماد و ایمنی",
  technical: "فنی",
  marketing: "بازاریابی",
  privacy: "درخواست حریم خصوصی",
  other: "سایر",
};
export function CreateCaseDialog({
  entityType = "none",
  entityId = "",
}: {
  entityType?: string;
  entityId?: string;
}) {
  const [open, setOpen] = useState(false),
    [locked, setLocked] = useState(false);
  return (
    <>
      <Button onClick={() => setOpen(true)}>
        <Plus />
        ثبت پرونده
      </Button>
      <Dialog
        open={open}
        onOpenChange={(value) => {
          if (!locked) setOpen(value);
        }}
      >
        {open ? (
          <DialogContent
            title="ثبت پروندهٔ پیگیری"
            description="موضوع، شواهد اولیه و مسئولیت پیگیری ثبت می‌شود. این کار تغییری در نوبت یا پول ایجاد نمی‌کند."
            closable={!locked}
          >
            <CreateCase
              entityType={entityType}
              entityId={entityId}
              onLockChange={setLocked}
            />
          </DialogContent>
        ) : null}
      </Dialog>
    </>
  );
}
function CreateCase({
  entityType,
  entityId,
  onLockChange,
}: {
  entityType: string;
  entityId: string;
  onLockChange: (locked: boolean) => void;
}) {
  const router = useRouter(),
    { mutateAsync, mutation } = useCreate<
      Entity,
      ApiError,
      Record<string, unknown>
    >();
  const [title, setTitle] = useState(""),
    [category, setCategory] = useState(
      entityType === "bookings" ? "booking" : "other",
    ),
    [priority, setPriority] = useState("normal"),
    [reason, setReason] = useState(""),
    [due, setDue] = useState(""),
    [error, setError] = useState<unknown>(null),
    [uncertain, setUncertain] = useState(false);
  const pending = useRef<{ key: string; body: Record<string, unknown> } | null>(
    null,
  );
  async function submit(e: React.FormEvent) {
    e.preventDefault();
    if (mutation.isPending) return;
    setError(null);
    if (!pending.current) {
      const d = due ? gregorianDate(due) : null;
      if (due && !d) {
        setError(new Error("موعد جلالی معتبر وارد کنید."));
        return;
      }
      pending.current = {
        key: commandKey(),
        body: {
          title,
          category,
          priority,
          reason,
          entity_type: entityType,
          entity_id: entityId,
          due_at: d ? tehranNoon(d) : null,
        },
      };
    }
    onLockChange(true);
    try {
      const r = await mutateAsync({
        resource: "cases",
        values: pending.current.body,
        meta: { key: pending.current.key },
        successNotification: false,
        errorNotification: false,
      });
      router.push(`/cases/show/?id=${encodeURIComponent(String(r.data.id))}`);
    } catch (e) {
      setError(e);
      const unknown =
        !(e instanceof ApiError) || e.statusCode === 0 || e.statusCode >= 500;
      setUncertain(unknown);
      onLockChange(unknown);
      if (!unknown) pending.current = null;
    }
  }
  return (
    <form className="form-stack" onSubmit={submit}>
      <fieldset disabled={mutation.isPending || uncertain}>
        <label>
          عنوان
          <Input
            value={title}
            onChange={(e) => setTitle(e.target.value)}
            required
            minLength={3}
            maxLength={160}
          />
        </label>
        <div className="form-columns">
          <label>
            موضوع
            <select
              value={category}
              onChange={(e) => setCategory(e.target.value)}
            >
              {Object.entries(categories).map(([value, label]) => (
                <option key={value} value={value}>
                  {label}
                </option>
              ))}
            </select>
          </label>
          <label>
            اولویت
            <select
              value={priority}
              onChange={(e) => setPriority(e.target.value)}
            >
              <option value="normal">عادی</option>
              <option value="high">بالا</option>
              <option value="urgent">فوری</option>
            </select>
          </label>
        </div>
        <label>
          موعد پیگیری (اختیاری، ساعت ۱۲ تهران)
          <Input
            dir="ltr"
            value={due}
            placeholder="۱۴۰۵/۰۸/۱۰"
            maxLength={10}
            onChange={(e) => setDue(e.target.value)}
          />
        </label>
        <label>
          شرح و دلیل پیگیری
          <Textarea
            value={reason}
            onChange={(e) => setReason(e.target.value)}
            required
            minLength={8}
            maxLength={2000}
          />
          <small className="muted">
            رمز، کد ورود، شمارهٔ کامل کارت یا اطلاعات خصوصی دفتر مشتریان را وارد
            نکنید.
          </small>
        </label>
      </fieldset>
      <p className="muted text-sm">
        پرونده ابتدا به نام شما ثبت می‌شود. ارسال پیام به مشتری انجام نمی‌شود.
      </p>
      {error ? <ErrorState error={error} /> : null}
      <Button disabled={mutation.isPending}>
        {mutation.isPending
          ? "در حال ثبت…"
          : uncertain
            ? "بررسی نتیجه با همان درخواست"
            : "تأیید و ثبت پرونده"}
      </Button>
    </form>
  );
}
export function CaseActions({
  record,
  refresh,
}: {
  record: Entity;
  refresh: () => void;
}) {
  const p = useSession(),
    { mutateAsync, mutation } = useUpdate<
      Entity,
      ApiError,
      Record<string, string>
    >();
  const [action, setAction] = useState(record.owner_id ? "comment" : "claim"),
    [reason, setReason] = useState(""),
    [owner, setOwner] = useState(""),
    [error, setError] = useState<unknown>(null),
    [uncertain, setUncertain] = useState(false),
    [success, setSuccess] = useState("");
  const pending = useRef<{
    key: string;
    body: Record<string, string>;
    version: number;
  } | null>(null);
  if (!p.permissions.includes("cases.write")) return null;
  const canManage =
    record.owner_id === p.id || p.permissions.includes("cases.assign");
  if (!canManage && (record.owner_id || record.status === "resolved"))
    return (
      <section className="detail-panel">
        <h2>مسئولیت پیگیری</h2>
        <p className="muted">
          اقدام در این پرونده در اختیار مسئول آن یا سرپرست تیم است.
        </p>
      </section>
    );
  const actions: Record<string, string> = {
    ...(!canManage
      ? { claim: "پذیرش مسئولیت" }
      : {
          comment: "ثبت یادداشت داخلی",
          ...(!record.owner_id ? { claim: "پذیرش مسئولیت" } : {}),
          ...(record.status === "resolved"
            ? { reopen: "بازگشایی پرونده" }
            : {
                pause: "توقف با دلیل",
                escalate: "ارجاع برای بررسی",
                resolve: "ثبت نتیجه و حل پرونده",
              }),
          ...(p.permissions.includes("cases.assign")
            ? { assign: "تغییر مسئول" }
            : {}),
        }),
  };
  async function submit(e: React.FormEvent) {
    e.preventDefault();
    if (mutation.isPending) return;
    setError(null);
    setSuccess("");
    if (!pending.current)
      pending.current = {
        key: commandKey(),
        body: {
          action,
          reason,
          ...(action === "assign" ? { owner_id: owner } : {}),
        },
        version: Number(record.version),
      };
    try {
      await mutateAsync({
        resource: "cases",
        id: record.id,
        values: pending.current.body,
        meta: { key: pending.current.key, version: pending.current.version },
        mutationMode: "pessimistic",
        successNotification: false,
        errorNotification: false,
      });
      pending.current = null;
      setUncertain(false);
      setReason("");
      setAction("comment");
      setSuccess("اقدام در سابقهٔ پرونده ثبت شد.");
      refresh();
    } catch (e) {
      setError(e);
      const unknown =
        !(e instanceof ApiError) || e.statusCode === 0 || e.statusCode >= 500;
      setUncertain(unknown);
      if (!unknown) pending.current = null;
    }
  }
  return (
    <section className="detail-panel">
      <h2>اقدام و پیگیری</h2>
      <form onSubmit={submit} className="form-stack">
        <fieldset disabled={mutation.isPending || uncertain}>
          <label>
            اقدام
            <select value={action} onChange={(e) => setAction(e.target.value)}>
              {Object.entries(actions).map(([v, label]) => (
                <option value={v} key={v}>
                  {label}
                </option>
              ))}
            </select>
          </label>
          {action === "assign" ? (
            <label>
              شناسهٔ همکار (خالی برای رفع تخصیص)
              <Input
                dir="ltr"
                value={owner}
                onChange={(e) => setOwner(e.target.value)}
                maxLength={40}
              />
            </label>
          ) : null}
          <label>
            دلیل، شواهد یا نتیجه
            <Textarea
              minLength={8}
              maxLength={2000}
              required
              value={reason}
              onChange={(e) => setReason(e.target.value)}
            />
          </label>
        </fieldset>
        <p className="muted text-sm">
          این اقدام فقط وضعیت پیگیری را تغییر می‌دهد. نتیجهٔ مالی یا ارسال پیام
          از آن استنباط نمی‌شود.
        </p>
        {error ? (
          <ErrorState
            error={error}
            retry={
              error instanceof ApiError && error.statusCode === 409
                ? refresh
                : undefined
            }
          />
        ) : null}
        {success ? <p role="status">{success}</p> : null}
        <Button disabled={mutation.isPending}>
          {mutation.isPending
            ? "در حال ثبت…"
            : uncertain
              ? "بررسی نتیجه با همان درخواست"
              : "تأیید و ثبت اقدام"}
        </Button>
      </form>
    </section>
  );
}
export function RevokeButton({ record }: { record: Entity }) {
  const invalidate = useInvalidate();
  const p = useSession(),
    router = useRouter();
  const [open, setOpen] = useState(false),
    [reason, setReason] = useState(""),
    [code, setCode] = useState(""),
    [busy, setBusy] = useState(false),
    [error, setError] = useState<unknown>(null),
    [done, setDone] = useState(false),
    [locked, setLocked] = useState(false);
  const pending = useRef<{ key: string; reason: string } | null>(null);
  if (
    !p.permissions.includes("staff.revoke") ||
    record.id === p.id ||
    !record.active ||
    done
  )
    return <span className="muted">{done ? "دسترسی قطع شد" : "—"}</span>;
  async function submit(e: React.FormEvent) {
    e.preventDefault();
    if (busy) return;
    setBusy(true);
    setError(null);
    if (!pending.current) {
      pending.current = { key: commandKey(), reason };
      setLocked(true);
    }
    try {
      if (code)
        await api("/auth/step-up", {
          method: "POST",
          body: JSON.stringify({ code: latinDigits(code) }),
        });
      await command(
        `/staff/${encodeURIComponent(record.id)}/revoke`,
        { reason: pending.current.reason },
        pending.current.key,
      );
      setDone(true);
      setOpen(false);
      await invalidate({ resource: "staff", invalidates: ["list"] });
      router.refresh();
    } catch (e) {
      setError(e);
    } finally {
      setBusy(false);
      setCode("");
    }
  }
  return (
    <>
      <Button variant="outline" onClick={() => setOpen(true)}>
        قطع دسترسی
      </Button>
      <Dialog
        open={open}
        onOpenChange={(v) => {
          if (!busy) setOpen(v);
        }}
      >
        {open ? (
          <DialogContent
            title={`قطع دسترسی ${text(record.name)}`}
            description="تمام نشست‌های این همکار لغو می‌شود و ورود دوباره متوقف خواهد شد. سابقهٔ اقدامات او حفظ می‌شود."
          >
            <form className="form-stack" onSubmit={submit}>
              <label>
                دلیل قطع دسترسی
                <Textarea
                  value={reason}
                  disabled={locked}
                  onChange={(e) => setReason(e.target.value)}
                  required
                  minLength={8}
                  maxLength={500}
                />
              </label>
              <label>
                کد تازهٔ رمزساز (اگر تأیید قبلی منقضی شده)
                <Input
                  dir="ltr"
                  autoComplete="off"
                  value={code}
                  onChange={(e) => setCode(e.target.value)}
                  inputMode="numeric"
                  maxLength={6}
                />
              </label>
              {error ? <ErrorState error={error} /> : null}
              <Button variant="destructive" disabled={busy}>
                {busy ? "در حال بررسی…" : "تأیید قطع دسترسی"}
              </Button>
            </form>
          </DialogContent>
        ) : null}
      </Dialog>
    </>
  );
}
