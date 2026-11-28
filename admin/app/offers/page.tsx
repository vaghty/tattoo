"use client";

import { commandKey } from "@/lib/api";
import { useRef, useState } from "react";
import { useSession } from "@/components/providers";
import { ErrorState, Loading } from "@/components/states";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent } from "@/components/ui/dialog";
import { Input, Textarea } from "@/components/ui/input";
import { useRemote } from "@/hooks/use-remote";
import { api, ApiError, command } from "@/lib/api";
import { date, latinDigits, money, number } from "@/lib/format";

type Controls = {
  enabled: boolean;
  fixed_enabled: boolean;
  max_percentage: number;
  default_customer_limit: number;
};
type Configuration = {
  controls: Controls;
  templates: {
    id: string;
    title: string;
    description: string;
    enabled: boolean;
  }[];
};
type Control =
  | { action: "configure"; controls: Controls }
  | { action: "template"; template_id: string; enabled: boolean }
  | { action: "disable"; offer_id: string };
type Inspection = {
  id: string;
  name: string;
  business_id: string;
  status: string;
  category: string;
  template_id: string;
  version: number;
  discount: { type: string; value: string };
  schedule: { starts_at: string | null; expires_at: string | null };
  rule_types: string[];
  performance: {
    assignments: number;
    bookings: number;
    completed: number;
    discount_rial: string;
  };
  events: { kind: string; resource_id: string; created_at: string }[];
};

export default function Page() {
  const p = useSession();
  return p.permissions.includes("offers.read") ? (
    <Offers canManage={p.permissions.includes("offers.manage")} />
  ) : (
    <ErrorState error={new ApiError("مجوز مدیریت پیشنهادها را ندارید.", 403)} />
  );
}

function Offers({ canManage }: { canManage: boolean }) {
  const { data, error, loading, refresh } = useRemote<Configuration>(
    "/offers/configuration",
  );
  const [action, setAction] = useState<{
    title: string;
    control: Control;
  } | null>(null);
  const [locked, setLocked] = useState(false);
  return (
    <>
      <div className="page-heading">
        <div>
          <div className="breadcrumb">راهبری / پیشنهادها</div>
          <h1>پیشنهادها و تخفیف‌ها</h1>
          <p>
            حدود مجاز، قالب‌ها و بررسی کمپین؛ تغییرات با دلیل و تأیید تازهٔ
            رمزساز ثبت می‌شوند.
          </p>
        </div>
      </div>
      {loading ? (
        <Loading />
      ) : error ? (
        <ErrorState error={error} retry={refresh} />
      ) : data ? (
        <>
          <Defaults
            key={JSON.stringify(data.controls)}
            initial={data.controls}
            canManage={canManage}
            onSubmit={(controls) =>
              setAction({
                title: "ثبت تنظیمات پیشنهادها",
                control: { action: "configure", controls },
              })
            }
          />
          <section className="detail-panel mt-6">
            <h2>قالب‌های پیشنهاد</h2>
            <p className="muted">
              توقف قالب، استفادهٔ تازه از کمپین‌های آن را متوقف می‌کند. قیمت
              نوبت‌های تأییدشده حفظ می‌شود.
            </p>
            <div className="table-scroll">
              <table className="data-table">
                <thead>
                  <tr>
                    <th>قالب</th>
                    <th>وضعیت</th>
                    <th>اقدام</th>
                  </tr>
                </thead>
                <tbody>
                  {data.templates.map((t) => (
                    <tr key={t.id}>
                      <td>
                        <b>{t.title}</b>
                        <p className="muted text-sm">{t.description}</p>
                      </td>
                      <td>
                        {t.id === "referral"
                          ? "نیازمند سامانهٔ تأیید معرفی"
                          : t.enabled
                            ? "فعال"
                            : "متوقف"}
                      </td>
                      <td>
                        {canManage && t.id !== "referral" ? (
                          <Button
                            variant="outline"
                            onClick={() =>
                              setAction({
                                title: `${t.enabled ? "توقف" : "فعال‌سازی"} ${t.title}`,
                                control: {
                                  action: "template",
                                  template_id: t.id,
                                  enabled: !t.enabled,
                                },
                              })
                            }
                          >
                            {t.enabled ? "توقف قالب" : "فعال‌سازی قالب"}
                          </Button>
                        ) : (
                          "—"
                        )}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </section>
          <Inspect
            canManage={canManage}
            onPause={(id) =>
              setAction({
                title: "توقف کمپین",
                control: { action: "disable", offer_id: id },
              })
            }
          />
        </>
      ) : null}
      <Dialog
        open={!!action}
        onOpenChange={(open) => {
          if (!open && !locked) setAction(null);
        }}
      >
        {action ? (
          <DialogContent
            title={action.title}
            description="این تغییر بر رزروهای تازه اثر دارد و در سابقهٔ مدیریت ثبت می‌شود. اطلاعات خصوصی مشتریان نمایش داده نمی‌شود."
            closable={!locked}
          >
            <ControlForm
              control={action.control}
              onLock={setLocked}
              onSaved={() => {
                setLocked(false);
                setAction(null);
                refresh();
              }}
            />
          </DialogContent>
        ) : null}
      </Dialog>
    </>
  );
}

function Defaults({
  initial,
  canManage,
  onSubmit,
}: {
  initial: Controls;
  canManage: boolean;
  onSubmit: (value: Controls) => void;
}) {
  const [value, setValue] = useState(initial);
  return (
    <section className="detail-panel">
      <h2>تنظیمات سراسری</h2>
      <form
        className="form-stack"
        onSubmit={(e) => {
          e.preventDefault();
          onSubmit(value);
        }}
      >
        <fieldset disabled={!canManage}>
          <label>
            <input
              type="checkbox"
              checked={value.enabled}
              onChange={(e) =>
                setValue({ ...value, enabled: e.target.checked })
              }
            />{" "}
            فعال بودن موتور پیشنهادها
          </label>
          <label>
            <input
              type="checkbox"
              checked={value.fixed_enabled}
              onChange={(e) =>
                setValue({ ...value, fixed_enabled: e.target.checked })
              }
            />{" "}
            تخفیف مبلغ ثابت مجاز باشد
          </label>
          <div className="form-columns">
            <label>
              حداکثر درصد مجاز
              <Input
                type="number"
                min={1}
                max={100}
                required
                value={value.max_percentage}
                onChange={(e) =>
                  setValue({ ...value, max_percentage: Number(e.target.value) })
                }
              />
            </label>
            <label>
              دفعات پیش‌فرض برای هر مشتری
              <Input
                type="number"
                min={1}
                max={10000}
                required
                value={value.default_customer_limit}
                onChange={(e) =>
                  setValue({
                    ...value,
                    default_customer_limit: Number(e.target.value),
                  })
                }
              />
            </label>
          </div>
        </fieldset>
        {canManage ? <Button>بررسی و ثبت تنظیمات</Button> : null}
      </form>
    </section>
  );
}

function ControlForm({
  control,
  onLock,
  onSaved,
}: {
  control: Control;
  onLock: (value: boolean) => void;
  onSaved: () => void;
}) {
  const [reason, setReason] = useState("");
  const [code, setCode] = useState("");
  const [busy, setBusy] = useState(false);
  const [uncertain, setUncertain] = useState(false);
  const [error, setError] = useState<unknown>(null);
  const pending = useRef<{
    key: string;
    body: Control & { reason: string };
  } | null>(null);
  const running = useRef(false);
  async function submit(e: React.FormEvent) {
    e.preventDefault();
    if (running.current) return;
    running.current = true;
    setBusy(true);
    onLock(true);
    setError(null);
    if (!pending.current)
      pending.current = {
        key: commandKey(),
        body: { ...control, reason },
      };
    try {
      if (code)
        await api("/auth/step-up", {
          method: "POST",
          body: JSON.stringify({ code: latinDigits(code) }),
        });
      await command(
        "/offers/controls",
        pending.current.body,
        pending.current.key,
      );
      pending.current = null;
      onSaved();
    } catch (e) {
      setError(e);
      const unknown =
        !(e instanceof ApiError) || e.statusCode === 0 || e.statusCode >= 500;
      setUncertain(unknown);
      onLock(unknown);
      if (!unknown) pending.current = null;
    } finally {
      running.current = false;
      setBusy(false);
      setCode("");
    }
  }
  return (
    <form className="form-stack" onSubmit={submit}>
      <label>
        دلیل تغییر
        <Textarea
          required
          minLength={8}
          maxLength={2000}
          disabled={busy || uncertain}
          value={reason}
          onChange={(e) => setReason(e.target.value)}
        />
      </label>
      <label>
        کد تازهٔ رمزساز (در صورت نیاز)
        <Input
          inputMode="numeric"
          autoComplete="off"
          dir="ltr"
          maxLength={6}
          disabled={busy}
          value={code}
          onChange={(e) => setCode(e.target.value)}
        />
      </label>
      {error ? <ErrorState error={error} /> : null}
      <Button disabled={busy}>
        {busy
          ? "در حال ثبت…"
          : uncertain
            ? "بررسی همان درخواست"
            : "تأیید و ثبت تغییر"}
      </Button>
    </form>
  );
}

function Inspect({
  canManage,
  onPause,
}: {
  canManage: boolean;
  onPause: (id: string) => void;
}) {
  const [id, setID] = useState("");
  const [record, setRecord] = useState<Inspection | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<unknown>(null);
  const epoch = useRef(0);
  async function load(e: React.FormEvent) {
    e.preventDefault();
    const request = ++epoch.current;
    setBusy(true);
    setRecord(null);
    setError(null);
    try {
      const data = await api<Inspection>(
        "/offers/" + encodeURIComponent(id.trim()),
      );
      if (request === epoch.current) setRecord(data);
    } catch (e) {
      if (request === epoch.current) setError(e);
    } finally {
      if (request === epoch.current) setBusy(false);
    }
  }
  return (
    <section className="detail-panel mt-6">
      <h2>بررسی یک کمپین</h2>
      <form className="form-stack" onSubmit={load}>
        <label>
          شناسهٔ پیشنهاد
          <Input
            required
            maxLength={80}
            dir="ltr"
            value={id}
            onChange={(e) => setID(e.target.value)}
          />
        </label>
        <Button variant="outline" disabled={busy}>
          بررسی کمپین
        </Button>
      </form>
      {busy ? (
        <Loading />
      ) : error ? (
        <ErrorState error={error} />
      ) : record ? (
        <>
          <h3 className="mt-6">{record.name}</h3>
          <dl className="details">
            <div>
              <dt>کسب‌وکار</dt>
              <dd>
                <bdi>{record.business_id}</bdi>
              </dd>
            </div>
            <div>
              <dt>وضعیت / نسخه</dt>
              <dd>
                {(
                  {
                    draft: "پیش‌نویس",
                    active: "فعال",
                    paused: "متوقف",
                    archived: "بایگانی",
                  } as Record<string, string>
                )[record.status] || record.status}{" "}
                / {number(record.version)}
              </dd>
            </div>
            <div>
              <dt>تخفیف</dt>
              <dd>
                {record.discount.type === "percentage"
                  ? `${number(Number(record.discount.value))}٪`
                  : money(record.discount.value)}
              </dd>
            </div>
            <div>
              <dt>فعال‌سازی</dt>
              <dd>{date(record.schedule.starts_at)}</dd>
            </div>
            <div>
              <dt>انقضا</dt>
              <dd>{date(record.schedule.expires_at)}</dd>
            </div>
            <div>
              <dt>رزرو / مراجعهٔ انجام‌شده</dt>
              <dd>
                {number(record.performance.bookings)} /{" "}
                {number(record.performance.completed)}
              </dd>
            </div>
            <div>
              <dt>تخفیف مراجعه‌های انجام‌شده</dt>
              <dd>{money(record.performance.discount_rial)}</dd>
            </div>
          </dl>
          {canManage &&
          record.status !== "archived" &&
          record.status !== "paused" ? (
            <Button variant="destructive" onClick={() => onPause(record.id)}>
              توقف این کمپین
            </Button>
          ) : null}
          <details className="mt-6">
            <summary>رویدادهای اخیر</summary>
            {record.events.map((event, index) => (
              <p className="muted text-sm" key={index}>
                <bdi>{event.kind}</bdi> · {date(event.created_at, true)}
              </p>
            ))}
          </details>
        </>
      ) : null}
    </section>
  );
}
