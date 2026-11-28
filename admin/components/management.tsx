"use client";
import { commandKey } from "@/lib/api";
import { useState } from "react";
import { api, command } from "@/lib/api";
import { useSession } from "./providers";
import { useRemote } from "@/hooks/use-remote";
import { Button } from "./ui/button";
import { Input } from "./ui/input";
import { ErrorState, Loading } from "./states";
import { number } from "@/lib/format";
import { AgentCommerce } from "./agent-commerce";

// Keep the same idempotency key after an ambiguous response; payloads stay in memory only.
const pendingCommands = new Map<string, { body: string; key: string }>();
async function saveCommand<T>(path: string, input: unknown): Promise<T> {
  const body = JSON.stringify(input);
  const old = pendingCommands.get(path);
  const key = old?.body === body ? old.key : commandKey();
  pendingCommands.set(path, { body, key });
  const result = await command<T>(path, input, key);
  pendingCommands.delete(path);
  return result;
}
type Agent = {
  id: string;
  name: string;
  username: string;
  phone: string;
  active: boolean;
  version: number;
  businesses: number;
};
type Service = {
  id: string;
  name: string;
  price_rial: string;
  duration_minutes: number;
  deposit_percent: number;
  archived: boolean;
};
type Day = { day: number; intervals: { start: string; end: string }[] };
type Workspace = {
  id: string;
  version: number;
  username: string;
  published: boolean;
  agent_id?: string;
  document: {
    name: string;
    owner_name: string;
    address: string;
    neighborhood: string;
    bio?: string;
    services: Service[];
    week: Day[];
    exceptions: { date: string; intervals: { start: string; end: string }[] }[];
  };
};
const blank = (): Workspace => ({
  id: "",
  version: 1,
  username: "",
  published: false,
  document: {
    name: "",
    owner_name: "",
    address: "",
    neighborhood: "",
    services: [],
    week: [],
    exceptions: [],
  },
});
function Field({
  label,
  value,
  onChange,
  type = "text",
  required = false,
}: {
  label: string;
  value: string;
  onChange: (v: string) => void;
  type?: string;
  required?: boolean;
}) {
  return (
    <label>
      {label}
      <Input
        type={type}
        value={value}
        onChange={(e) => onChange(e.target.value)}
        required={required}
      />
    </label>
  );
}
export function AccountSettings() {
  const [current, setCurrent] = useState(""),
    [next, setNext] = useState(""),
    [confirm, setConfirm] = useState(""),
    [message, setMessage] = useState(""),
    [busy, setBusy] = useState(false);
  return (
    <section className="panel management-panel">
      <h1>امنیت حساب</h1>
      <p>گذرواژهٔ خود را تغییر دهید. نشست‌های دیگر حساب بسته می‌شوند.</p>
      <form
        className="form-stack"
        onSubmit={async (e) => {
          e.preventDefault();
          if (busy) return;
          if (next !== confirm) {
            setMessage("تکرار گذرواژه یکسان نیست.");
            return;
          }
          setBusy(true);
          try {
            await api("/auth/password/change", {
              method: "POST",
              body: JSON.stringify({
                current_password: current,
                new_password: next,
              }),
            });
            setCurrent("");
            setNext("");
            setConfirm("");
            setMessage("گذرواژه تغییر کرد.");
          } catch (e) {
            setMessage(e instanceof Error ? e.message : "انجام نشد");
          } finally {
            setBusy(false);
          }
        }}
      >
        <Field
          label="گذرواژهٔ فعلی"
          type="password"
          value={current}
          onChange={setCurrent}
          required
        />
        <Field
          label="گذرواژهٔ جدید (حداقل ۸ نویسه)"
          type="password"
          value={next}
          onChange={setNext}
          required
        />
        <Field
          label="تکرار گذرواژهٔ جدید"
          type="password"
          value={confirm}
          onChange={setConfirm}
          required
        />
        <Button disabled={busy || next.length < 8}>تغییر گذرواژه</Button>
        <p role="status">{message}</p>
      </form>
    </section>
  );
}
export function StepUp() {
  const [code, setCode] = useState(""),
    [message, setMessage] = useState(""),
    [busy, setBusy] = useState(false);
  return (
    <details className="panel management-panel">
      <summary>تأیید دوبارهٔ دسترسی حساس</summary>
      <p>اگر از آخرین تأیید بیش از پنج دقیقه گذشته، کد رمزساز را وارد کنید.</p>
      <form
        className="form-stack"
        onSubmit={async (e) => {
          e.preventDefault();
          setBusy(true);
          try {
            await api("/auth/step-up", {
              method: "POST",
              body: JSON.stringify({ code }),
            });
            setCode("");
            setMessage("دسترسی تأیید شد.");
          } catch (e) {
            setMessage(e instanceof Error ? e.message : "انجام نشد");
          } finally {
            setBusy(false);
          }
        }}
      >
        <Field label="کد رمزساز" value={code} onChange={setCode} />
        <Button disabled={busy}>تأیید</Button>
        <p role="status">{message}</p>
      </form>
    </details>
  );
}
export function Management() {
  const p = useSession();
  const [tab, setTab] = useState("businesses");
  if (p.role !== "super_admin") return <p>مجوز این بخش را ندارید.</p>;
  return (
    <>
      <div className="page-heading">
        <div>
          <div className="breadcrumb">راهبری پلتفرم</div>
          <h1>مدیریت و ساخت حساب‌ها</h1>
          <p>کسب‌وکار، خدمات، مشتریان و نمایندگان بازاریابی</p>
        </div>
      </div>
      <nav className="management-tabs" aria-label="بخش مدیریت">
        {[
          ["businesses", "کسب‌وکار و خدمات"],
          ["customers", "مشتریان"],
          ["agents", "نمایندگان بازاریابی"],
        ].map(([id, title]) => (
          <Button
            key={id}
            variant={tab === id ? "default" : "outline"}
            onClick={() => setTab(id)}
          >
            {title}
          </Button>
        ))}
      </nav>
      <StepUp />
      {tab === "agents" ? (
        <Agents />
      ) : tab === "customers" ? (
        <Customers />
      ) : (
        <Businesses />
      )}
    </>
  );
}
function Agents() {
  const [items, setItems] = useState<Agent[]>([]),
    [loaded, setLoaded] = useState(false),
    [error, setError] = useState<unknown>(null),
    [busy, setBusy] = useState(false),
    [message, setMessage] = useState("");
  const empty = () => ({
    id: "",
    name: "",
    username: "",
    phone: "",
    password: "",
    active: true,
    version: 0,
    reason: "",
  });
  const [form, setForm] = useState(empty);
  async function load() {
    try {
      const r = await api<{ items: Agent[] }>("/agents");
      setItems(r.items);
      setLoaded(true);
      setError(null);
    } catch (e) {
      setError(e);
    }
  }
  return (
    <section className="panel management-panel">
      <h2>نمایندگان بازاریابی</h2>
      <p>
        نماینده از همین صفحهٔ ورود استفاده می‌کند و فقط داشبورد خودش را می‌بیند.
      </p>
      <Button variant="outline" onClick={() => void load()}>
        دریافت فهرست
      </Button>
      {error ? <ErrorState error={error} /> : null}
      {loaded ? (
        <div className="management-list">
          {items.map((a) => (
            <button
              key={a.id}
              type="button"
              onClick={() => {
                setForm({ ...a, password: "", reason: "" });
                setMessage("");
              }}
            >
              <strong>{a.name}</strong>
              <span dir="ltr">{a.username}</span>
              <span>
                {a.active ? "فعال" : "غیرفعال"} · {number(a.businesses)}{" "}
                کسب‌وکار
              </span>
            </button>
          ))}
        </div>
      ) : null}
      <h3>{form.id ? "ویرایش نماینده" : "نمایندهٔ جدید"}</h3>
      <p className="muted">
        نام کاربری انگلیسی، حداقل ۳ نویسه و شروع با حرف؛ گذرواژه حداقل ۸ نویسه.
        شمارهٔ موبایل را کامل وارد کنید.
      </p>
      <form
        className="form-stack"
        onSubmit={async (e) => {
          e.preventDefault();
          if (busy) return;
          setBusy(true);
          setError(null);
          try {
            await saveCommand("/agents", form);
            setForm(empty());
            setMessage("اطلاعات نماینده ذخیره شد.");
            await load();
          } catch (e) {
            setError(e);
          } finally {
            setBusy(false);
          }
        }}
      >
        {(
          [
            ["name", "نام"],
            ["username", "نام کاربری"],
            ["phone", "شمارهٔ موبایل"],
          ] as const
        ).map(([key, label]) => (
          <Field
            key={key}
            label={label}
            value={form[key]}
            onChange={(v) => setForm({ ...form, [key]: v })}
            required
          />
        ))}
        <Field
          label={
            form.id ? "گذرواژهٔ جدید (خالی = بدون تغییر)" : "گذرواژهٔ اولیه"
          }
          type="password"
          value={form.password}
          onChange={(v) => setForm({ ...form, password: v })}
          required={!form.id}
        />
        <label>
          <input
            type="checkbox"
            checked={form.active}
            onChange={(e) => setForm({ ...form, active: e.target.checked })}
          />{" "}
          دسترسی فعال
        </label>
        <Field
          label="دلیل تغییر (حداقل ۸ نویسه)"
          value={form.reason}
          onChange={(v) => setForm({ ...form, reason: v })}
          required
        />
        <Button disabled={busy || form.reason.length < 8}>
          ذخیرهٔ نماینده
        </Button>
        <Button
          type="button"
          variant="outline"
          onClick={() => setForm(empty())}
        >
          فرم جدید
        </Button>
        <p role="status">{message}</p>
      </form>
    </section>
  );
}
function Customers() {
  const [items, setItems] = useState<
      { id: string; name: string; version: number }[]
    >([]),
    [name, setName] = useState(""),
    [phone, setPhone] = useState(""),
    [id, setID] = useState(""),
    [version, setVersion] = useState(1),
    [reason, setReason] = useState(""),
    [busy, setBusy] = useState(false),
    [error, setError] = useState<unknown>(null),
    [message, setMessage] = useState("");
  async function load() {
    try {
      setItems(
        (await api<{ items: typeof items }>("/customers?limit=100")).items,
      );
    } catch (e) {
      setError(e);
    }
  }
  return (
    <section className="panel management-panel">
      <h2>مدیریت مشتریان</h2>
      <Button variant="outline" onClick={() => void load()}>
        دریافت مشتریان
      </Button>
      <div className="management-list">
        {items.map((c) => (
          <button
            key={c.id}
            onClick={() => {
              setID(c.id);
              setName(c.name);
              setVersion(c.version);
              setMessage("");
            }}
          >
            {c.name || "بدون نام"}
            <small>{c.id}</small>
          </button>
        ))}
      </div>
      {error ? <ErrorState error={error} /> : null}
      <form
        className="form-stack"
        onSubmit={async (e) => {
          e.preventDefault();
          if (busy) return;
          setBusy(true);
          setError(null);
          try {
            await saveCommand("/customers/manage", {
              id,
              name,
              phone,
              version,
              reason,
            });
            setMessage("مشتری ذخیره شد.");
            setID("");
            setName("");
            setPhone("");
            setReason("");
            await load();
          } catch (e) {
            setError(e);
          } finally {
            setBusy(false);
          }
        }}
      >
        <Field label="نام مشتری" value={name} onChange={setName} required />
        {!id ? (
          <Field
            label="شمارهٔ موبایل"
            value={phone}
            onChange={setPhone}
            required
          />
        ) : (
          <p>شمارهٔ ورود مشتری در این فرم تغییر نمی‌کند.</p>
        )}
        <Field
          label="دلیل تغییر"
          value={reason}
          onChange={setReason}
          required
        />
        <Button disabled={busy || reason.length < 8}>ذخیرهٔ مشتری</Button>
        <Button
          type="button"
          variant="outline"
          onClick={() => {
            setID("");
            setName("");
            setPhone("");
          }}
        >
          مشتری جدید
        </Button>
        <p role="status">{message}</p>
      </form>
    </section>
  );
}
export function ProGrant({ business }: { business: { id: string; document: { name: string } } }) {
  const [end, setEnd] = useState("");
  const [reason, setReason] = useState("");
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState("");
  const [error, setError] = useState<unknown>(null);
  return <form className="form-stack" onSubmit={async (event) => {
    event.preventDefault();
    if (busy) return;
    setError(null);
    setMessage("");
    setBusy(true);
    try {
      await saveCommand("/businesses/" + encodeURIComponent(business.id) + "/pro-grants", {
        ends_at: new Date(end).toISOString(), reason: reason.trim(),
      });
      setMessage("دسترسی پرو برای این کسب‌وکار ثبت شد.");
      setEnd("");
      setReason("");
    } catch (cause) {
      setError(cause);
    } finally {
      setBusy(false);
    }
  }}>
    <h3>اعطای دسترسی پرو به {business.document.name}</h3>
    <label>پایان دسترسی به وقت محلی دستگاه<Input type="datetime-local" required value={end} onChange={e => setEnd(e.target.value)} /></label>
    <label>دلیل اعطای دسترسی<Input required minLength={8} maxLength={500} value={reason} onChange={e => setReason(e.target.value)} /></label>
    <Button type="submit" disabled={busy}>ثبت دسترسی پرو</Button>
    {error ? <ErrorState error={error} /> : null}
    {message ? <p role="status">{message}</p> : null}
  </form>;
}

function Businesses() {
  const [w, setW] = useState<Workspace>(blank),
    [phone, setPhone] = useState(""),
    [reason, setReason] = useState(""),
    [items, setItems] = useState<{ id: string; name: string }[]>([]),
    [cursor, setCursor] = useState(""),
    [listing, setListing] = useState(false),
    [agents, setAgents] = useState<Agent[]>([]),
    [busy, setBusy] = useState(false),
    [error, setError] = useState<unknown>(null),
    [message, setMessage] = useState("");
  async function load(after = "") {
    setListing(true);
    try {
      const [b, a] = await Promise.all([
        api<{ items: typeof items; next_cursor?: string }>("/businesses?limit=100&cursor=" + encodeURIComponent(after)),
        api<{ items: Agent[] }>("/agents"),
      ]);
      setItems(previous => after ? [...previous, ...b.items] : b.items);
      setCursor(b.next_cursor || "");
      setAgents(a.items);
    } catch (e) {
      setError(e);
    } finally {
      setListing(false);
    }
  }
  function field(
    key: "name" | "owner_name" | "address" | "neighborhood" | "bio",
    v: string,
  ) {
    setW({ ...w, document: { ...w.document, [key]: v } });
  }
  function service(
    i: number,
    key: keyof Service,
    value: string | number | boolean,
  ) {
    setW({
      ...w,
      document: {
        ...w.document,
        services: w.document.services.map((s, j) =>
          i === j ? { ...s, [key]: value } : s,
        ),
      },
    });
  }
  return (
    <section className="panel management-panel">
      <h2>کسب‌وکار و خدمات</h2>
      <p>
        ساخت پروفایل با شمارهٔ مالک؛ مالک پس از ورود با پیامک، همین اطلاعات را
        می‌بیند.
      </p>
      <Button variant="outline" disabled={listing} onClick={() => void load()}>
        دریافت کسب‌وکارها
      </Button>
      <div className="management-list">
        {items.map((b) => (
          <button
            key={b.id}
            onClick={async () => {
              try {
                setW(await api<Workspace>(`/businesses/${b.id}/workspace`));
                setMessage("");
                setError(null);
              } catch (e) {
                setError(e);
              }
            }}
          >
            {b.name || b.id}
          </button>
        ))}
      </div>
      {cursor ? <Button variant="outline" disabled={listing} onClick={() => void load(cursor)}>کسب‌وکارهای بیشتر</Button> : null}
      {w.id ? <ProGrant key={w.id} business={w} /> : null}
      {error ? <ErrorState error={error} /> : null}
      <form
        className="form-stack"
        onSubmit={async (e) => {
          e.preventDefault();
          if (busy) return;
          setBusy(true);
          setError(null);
          try {
            setW(
              await saveCommand<Workspace>("/businesses/manage", {
                ...w,
                phone,
                reason,
              }),
            );
            setMessage("کسب‌وکار ذخیره شد.");
            await load();
          } catch (e) {
            setError(e);
          } finally {
            setBusy(false);
          }
        }}
      >
        {!w.id ? (
          <Field
            label="شمارهٔ موبایل مالک"
            value={phone}
            onChange={setPhone}
            required
          />
        ) : null}
        {(
          [
            ["name", "نام کسب‌وکار"],
            ["owner_name", "نام مالک"],
            ["address", "نشانی"],
            ["neighborhood", "محله"],
            ["bio", "معرفی کوتاه"],
          ] as const
        ).map(([k, label]) => (
          <Field
            key={k}
            label={label}
            value={w.document[k] || ""}
            onChange={(v) => field(k, v)}
          />
        ))}
        <Field
          label="شناسهٔ عمومی (حروف انگلیسی، عدد و خط تیره)"
          value={w.username}
          onChange={(v) => setW({ ...w, username: v })}
        />
        <label>
          نمایندهٔ معرف
          <select
            value={w.agent_id || ""}
            disabled={!!w.agent_id}
            onChange={(e) => setW({ ...w, agent_id: e.target.value })}
          >
            <option value="">بدون نماینده</option>
            {agents.map((a) => (
              <option key={a.id} value={a.id}>
                {a.name}
              </option>
            ))}
          </select>
        </label>
        <h3>خدمات</h3>
        {w.document.services.map((s, i) => (
          <fieldset key={s.id || i} className="management-service">
            <Field
              label="نام خدمت"
              value={s.name}
              onChange={(v) => service(i, "name", v)}
              required
            />
            <Field
              label="قیمت (ریال)"
              value={s.price_rial}
              onChange={(v) => service(i, "price_rial", v)}
              required
            />
            <Field
              label="مدت (دقیقه)"
              type="number"
              value={String(s.duration_minutes)}
              onChange={(v) => service(i, "duration_minutes", Number(v))}
            />
            <Field
              label="پیش‌پرداخت (درصد)"
              type="number"
              value={String(s.deposit_percent)}
              onChange={(v) => service(i, "deposit_percent", Number(v))}
            />
            <label>
              <input
                type="checkbox"
                checked={s.archived}
                onChange={(e) => service(i, "archived", e.target.checked)}
              />{" "}
              بایگانی خدمت
            </label>
          </fieldset>
        ))}
        <Button
          type="button"
          variant="outline"
          onClick={() =>
            setW({
              ...w,
              document: {
                ...w.document,
                services: [
                  ...w.document.services,
                  {
                    id: "",
                    name: "",
                    price_rial: "0",
                    duration_minutes: 30,
                    deposit_percent: 0,
                    archived: false,
                  },
                ],
              },
            })
          }
        >
          افزودن خدمت
        </Button>
        <h3>ساعت کاری</h3>
        {[
          "یکشنبه",
          "دوشنبه",
          "سه‌شنبه",
          "چهارشنبه",
          "پنجشنبه",
          "جمعه",
          "شنبه",
        ].map((label, day) => {
          const entry = w.document.week.find((d) => d.day === day);
          return (
            <div key={day} className="management-hours">
              <label>
                <input
                  type="checkbox"
                  checked={!!entry?.intervals.length}
                  onChange={(e) =>
                    setW({
                      ...w,
                      document: {
                        ...w.document,
                        week: [
                          ...w.document.week.filter((d) => d.day !== day),
                          {
                            day,
                            intervals: e.target.checked
                              ? [{ start: "09:00", end: "18:00" }]
                              : [],
                          },
                        ].sort((a, b) => a.day - b.day),
                      },
                    })
                  }
                />
                {label}
              </label>
              {entry?.intervals.map((range, i) => (
                <span key={i}>
                  {(["start", "end"] as const).map((k) => (
                    <Input
                      key={k}
                      aria-label={`${label} ${k === "start" ? "شروع" : "پایان"}`}
                      type="time"
                      value={range[k]}
                      onChange={(e) =>
                        setW({
                          ...w,
                          document: {
                            ...w.document,
                            week: w.document.week.map((d) =>
                              d.day === day
                                ? {
                                    ...d,
                                    intervals: d.intervals.map((v, j) =>
                                      i === j
                                        ? { ...v, [k]: e.target.value }
                                        : v,
                                    ),
                                  }
                                : d,
                            ),
                          },
                        })
                      }
                    />
                  ))}
                </span>
              ))}
            </div>
          );
        })}
        <label>
          <input
            type="checkbox"
            checked={w.published}
            onChange={(e) => setW({ ...w, published: e.target.checked })}
          />{" "}
          انتشار پروفایل و پذیرش رزرو
        </label>
        <Field
          label="دلیل تغییر (حداقل ۸ نویسه)"
          value={reason}
          onChange={setReason}
          required
        />
        <Button disabled={busy || reason.length < 8}>ذخیرهٔ کسب‌وکار</Button>
        <Button
          type="button"
          variant="outline"
          onClick={() => {
            setW(blank());
            setPhone("");
            setReason("");
            setMessage("");
          }}
        >
          کسب‌وکار جدید
        </Button>
        <p role="status">{message}</p>
      </form>
    </section>
  );
}
export function AgentDashboard() {
  const remote = useRemote<{
    name: string;
    assigned_businesses: number;
    commission_status: string;
  }>("/agent/overview");
  return (
    <>
      <div className="page-heading">
        <div>
          <div className="breadcrumb">نمایندهٔ بازاریابی</div>
          <h1>داشبورد من</h1>
          <p>آمار اختصاصی حساب شما در وقتی</p>
        </div>
      </div>
      {remote.loading ? (
        <Loading />
      ) : remote.error ? (
        <ErrorState error={remote.error} />
      ) : remote.data ? (
        <section className="panel management-panel">
          <h2>{remote.data.name}</h2>
          <div className="metric-value">
            {number(remote.data.assigned_businesses)}
          </div>
          <p>کسب‌وکارهای منتسب به شما</p>
          <p className="notice">
            درآمد فروش و لینک‌های معرفی شما در همین داشبورد قرار دارند.
          </p>
        </section>
      ) : null}
      <AgentCommerce />
    </>
  );
}

export function ManagementStats() {
  const { data, error, loading } = useRemote<{
    customers: number;
    providers: number;
    active_agents: number;
    bookings_total: number;
    paid_rial: string;
    daily: { day: string; bookings: number }[];
  }>("/management/stats");
  if (loading) return <Loading />;
  if (error) return <ErrorState error={error} />;
  if (!data) return null;
  const max = Math.max(1, ...data.daily.map((d) => d.bookings));
  return (
    <section className="panel management-panel">
      <h2>آمار پلتفرم</h2>
      <div className="metric-band">
        {[
          ["مشتری", data.customers],
          ["ارائه‌دهنده", data.providers],
          ["نمایندهٔ فعال", data.active_agents],
          ["کل نوبت‌ها", data.bookings_total],
        ].map(([label, value]) => (
          <div className="metric" key={label}>
            <span className="metric-label">{label}</span>
            <strong>{number(Number(value))}</strong>
          </div>
        ))}
      </div>
      <h3>نوبت‌های ۱۴ روز اخیر</h3>
      <p>بر اساس تاریخ شروع در تهران؛ شامل همهٔ وضعیت‌ها</p>
      <div
        className="management-chart"
        role="img"
        aria-label="نمودار تعداد نوبت‌ها در چهارده روز اخیر"
      >
        {data.daily.map((d) => (
          <div key={d.day} title={`${d.day}: ${d.bookings}`}>
            <strong>{number(d.bookings)}</strong>
            <span
              style={{ height: `${Math.max(2, (d.bookings / max) * 120)}px` }}
            />
            <small>
              {new Intl.DateTimeFormat("fa-IR", {
                day: "numeric",
                month: "short",
                timeZone: "Asia/Tehran",
              }).format(new Date(d.day + "T12:00:00Z"))}
            </small>
          </div>
        ))}
      </div>
      <p>
        مجموع پرداخت‌های تأییدشده:{" "}
        <bdi>
          {new Intl.NumberFormat("fa-IR").format(BigInt(data.paid_rial))}
        </bdi>{" "}
        ریال
      </p>
      <small>
        جمع مبلغ پرداخت‌های با وضعیت پرداخت‌شده؛ این عدد درآمد خالص یا ماندهٔ
        کیف پول نیست.
      </small>
    </section>
  );
}
