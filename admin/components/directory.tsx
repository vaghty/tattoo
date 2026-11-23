"use client";
import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { useMemo, useState } from "react";
import { useList, type CrudFilters } from "@refinedev/core";
import { ArrowLeft, ArrowRight, RefreshCw, Search } from "lucide-react";
import { ApiError } from "@/lib/api";
import { publicationStatus, date, gregorianDate, jalaliDay, money, number } from "@/lib/format";
import {
  text,
  titles,
  permission,
  type Entity,
  type Resource,
} from "@/lib/types";
import { useSession } from "./providers";
import { Button } from "./ui/button";
import { Input } from "./ui/input";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "./ui/table";
import { Badge } from "./ui/badge";
import { Empty, ErrorState, Loading } from "./states";
import { CreateCaseDialog, RevokeButton } from "./workflows";

const statusOptions: Partial<Record<Resource, string[]>> = {
  businesses: ["published", "draft"],
  bookings: [
    "held",
    "pending",
    "confirmed",
    "in_progress",
    "completed",
    "cancelled",
  ],
  cases: ["active", "open", "investigating", "paused", "escalated", "resolved"],
  notifications: [
    "queued",
    "submitting",
    "accepted",
    "delivered",
    "undelivered",
    "review",
    "suppressed",
    "rejected",
  ],
  transactions: [
    "created",
    "requesting",
    "ready",
    "verifying",
    "paid",
    "failed",
    "review",
  ],
  outgoing: ["created", "submitting", "pending", "settled", "failed", "review"],
};
const descriptions: Record<Resource, string> = {
  businesses: "وضعیت انتشار، خدمات و سابقهٔ نوبت هر کسب‌وکار را بررسی کنید.",
  customers:
    "حساب‌های مستقل مشتریان؛ اطلاعات خصوصی دفتر مشتریان کسب‌وکارها نمایش داده نمی‌شود.",
  bookings: "نوبت‌ها و شرایط ثبت‌شدهٔ آن‌ها، بدون تغییر ظرفیت یا سابقهٔ مالی.",
  cases: "پیگیری مستند مشکلات؛ هر پرونده یک مسئول و سابقهٔ تصمیم دارد.",
  activity:
    "رویدادهای ثبت‌شدهٔ نوبت‌ها و پرونده‌های مجاز شما؛ همراه پیوند به سابقهٔ اصلی.",
  audit:
    "سابقهٔ محافظت‌شدهٔ دسترسی و اقدام کارکنان. امکان ویرایش یا حذف وجود ندارد.",
  staff: "حساب‌های دعوت‌شده و دسترسی فعال کارکنان.",
  notifications:
    "وضعیت ثبت‌شدهٔ پیامک‌های عملیاتی؛ پذیرش پیام با تحویل آن تفاوت دارد.",
  transactions:
    "پرداخت‌ها و نتیجهٔ تأییدشدهٔ استعلام؛ این بخش فقط خواندنی است.",
  outgoing:
    "وضعیت ثبت‌شدهٔ بازپرداخت‌ها و برداشت‌ها؛ نتیجهٔ نامشخص به معنی موفقیت نیست.",
};
type Column = {
  key: string;
  label: string;
  render?: (row: Entity) => React.ReactNode;
};
const ref = (resource: string, id: unknown, title?: unknown) =>
  id ? (
    <RecordLink
      resource={resource}
      id={String(id)}
      title={String(title || id)}
    />
  ) : (
    "—"
  );
function RecordLink({
  resource,
  id,
  title,
}: {
  resource: string;
  id: string;
  title: string;
}) {
  const p = useSession();
  return p.permissions.includes(permission(resource)) ? (
    <Link
      className="record-link"
      href={`/${resource}/show/?id=${encodeURIComponent(String(id))}`}
    >
      <bdi>{String(title || id)}</bdi>
    </Link>
  ) : (
    <bdi className="technical" title="دسترسی به جزئیات محدود است">
      {title}
    </bdi>
  );
}
const stamp = (row: Entity, key: string) =>
  date(typeof row[key] === "string" ? row[key] : undefined);
const columns: Record<Resource, Column[]> = {
  businesses: [
    {
      key: "name",
      label: "کسب‌وکار",
      render: (r) => (
        <div>
          {ref("businesses", r.id, r.name || "بدون نام")}
          <small className="row-subtitle">
            <bdi dir="ltr">@{text(r.username)}</bdi>
          </small>
        </div>
      ),
    },
    { key: "neighborhood", label: "محله" },
    {
      key: "published",
      label: "انتشار",
      render: (r) => <Badge value={publicationStatus(r.published)} />,
    },
    {
      key: "created_at",
      label: "ثبت حساب",
      render: (r) => stamp(r, "created_at"),
    },
  ],
  customers: [
    {
      key: "name",
      label: "مشتری",
      render: (r) => ref("customers", r.id, r.name || r.id),
    },
    {
      key: "id",
      label: "شناسه",
      render: (r) => <bdi className="technical">{r.id}</bdi>,
    },
    { key: "phone_masked", label: "شمارهٔ محافظت‌شده" },
    {
      key: "created_at",
      label: "ثبت حساب",
      render: (r) => stamp(r, "created_at"),
    },
  ],
  bookings: [
    {
      key: "id",
      label: "نوبت",
      render: (r) => (
        <div>
          {ref("bookings", r.id, r.service_name)}
          <small className="row-subtitle technical">
            <bdi>{r.id}</bdi>
          </small>
        </div>
      ),
    },
    {
      key: "business_name",
      label: "کسب‌وکار",
      render: (r) => ref("businesses", r.business_id, r.business_name),
    },
    {
      key: "starts_at",
      label: "زمان نوبت · تهران",
      render: (r) => stamp(r, "starts_at"),
    },
    {
      key: "status",
      label: "وضعیت",
      render: (r) => <Badge value={text(r.status)} />,
    },
    {
      key: "price_rial",
      label: "ارزش خدمت",
      render: (r) => (
        <span title={`${text(r.price_rial)} ریال`}>
          {money(text(r.price_rial))}
        </span>
      ),
    },
    {
      key: "payment_status",
      label: "پرداخت",
      render: (r) => <Badge value={text(r.payment_status)} />,
    },
  ],
  cases: [
    {
      key: "title",
      label: "پرونده",
      render: (r) => (
        <div>
          {ref("cases", r.id, r.title)}
          <small className="row-subtitle technical">
            <bdi>{r.id}</bdi>
          </small>
        </div>
      ),
    },
    {
      key: "priority",
      label: "اولویت",
      render: (r) => <Badge value={text(r.priority)} />,
    },
    {
      key: "status",
      label: "وضعیت",
      render: (r) => <Badge value={text(r.status)} />,
    },
    {
      key: "owner_name",
      label: "مسئول",
      render: (r) => (r.owner_name ? text(r.owner_name) : "تخصیص‌نیافته"),
    },
    {
      key: "due_at",
      label: "موعد",
      render: (r) => (
        <span
          className={
            typeof r.due_at === "string" &&
            Date.parse(r.due_at) < Date.now() &&
            r.status !== "resolved"
              ? "text-destructive"
              : ""
          }
        >
          {stamp(r, "due_at")}
        </span>
      ),
    },
    {
      key: "updated_at",
      label: "آخرین اقدام",
      render: (r) => stamp(r, "updated_at"),
    },
  ],
  activity: [
    {
      key: "created_at",
      label: "زمان · تهران",
      render: (r) => date(text(r.created_at), true),
    },
    {
      key: "title",
      label: "موضوع",
      render: (r) => ref(text(r.entity_type), r.entity_id, r.title),
    },
    {
      key: "action",
      label: "اقدام",
      render: (r) => <Badge value={text(r.action)} />,
    },
    { key: "actor_name", label: "عامل" },
  ],
  audit: [
    {
      key: "created_at",
      label: "زمان · تهران",
      render: (r) => date(text(r.created_at), true),
    },
    {
      key: "actor_id",
      label: "عامل",
      render: (r) => <bdi className="technical">{text(r.actor_id)}</bdi>,
    },
    {
      key: "action",
      label: "رویداد",
      render: (r) => <bdi>{text(r.action)}</bdi>,
    },
    {
      key: "resource_id",
      label: "مرجع",
      render: (r) => <bdi className="technical">{text(r.resource_id)}</bdi>,
    },
    { key: "reason", label: "دلیل / نتیجه" },
    {
      key: "request_id",
      label: "درخواست",
      render: (r) => <bdi className="technical">{text(r.request_id)}</bdi>,
    },
  ],
  staff: [
    { key: "name", label: "همکار" },
    { key: "role", label: "نقش", render: (r) => <bdi>{text(r.role)}</bdi> },
    {
      key: "active",
      label: "دسترسی",
      render: (r) => <Badge value={r.active ? "confirmed" : "paused"} />,
    },
    {
      key: "active_sessions",
      label: "نشست‌های معتبر",
      render: (r) => number(Number(r.active_sessions)),
    },
    { key: "id", label: "عملیات", render: (r) => <RevokeButton record={r} /> },
  ],
  notifications: [
    { key: "id", label: "شناسه", render: (r) => <bdi>{r.id}</bdi> },
    {
      key: "booking_id",
      label: "نوبت",
      render: (r) => ref("bookings", r.booking_id),
    },
    { key: "kind", label: "رویداد", render: (r) => <bdi>{text(r.kind)}</bdi> },
    {
      key: "state",
      label: "وضعیت",
      render: (r) => <Badge value={text(r.state)} />,
    },
    {
      key: "attempts",
      label: "تلاش",
      render: (r) => number(Number(r.attempts)),
    },
    { key: "created_at", label: "ثبت", render: (r) => stamp(r, "created_at") },
  ],
  transactions: [
    {
      key: "id",
      label: "شناسهٔ پرداخت",
      render: (r) => <bdi className="technical">{r.id}</bdi>,
    },
    {
      key: "booking_id",
      label: "نوبت",
      render: (r) => ref("bookings", r.booking_id),
    },
    {
      key: "amount_rial",
      label: "مبلغ",
      render: (r) => (
        <span title={`${text(r.amount_rial)} ریال`}>
          {money(text(r.amount_rial))}
        </span>
      ),
    },
    {
      key: "state",
      label: "وضعیت",
      render: (r) => <Badge value={text(r.state)} />,
    },
    { key: "kind", label: "کاربرد", render: (r) => <bdi>{text(r.kind)}</bdi> },
    {
      key: "created_at",
      label: "ایجاد",
      render: (r) => stamp(r, "created_at"),
    },
  ],
  outgoing: [
    {
      key: "id",
      label: "شناسه",
      render: (r) => <bdi className="technical">{r.id}</bdi>,
    },
    {
      key: "kind",
      label: "نوع",
      render: (r) => (r.kind === "refund" ? "بازپرداخت" : "برداشت"),
    },
    {
      key: "amount_rial",
      label: "مبلغ",
      render: (r) => (
        <span title={`${text(r.amount_rial)} ریال`}>
          {money(text(r.amount_rial))}
        </span>
      ),
    },
    {
      key: "state",
      label: "وضعیت",
      render: (r) => <Badge value={text(r.state)} />,
    },
    {
      key: "updated_at",
      label: "آخرین بررسی",
      render: (r) => stamp(r, "updated_at"),
    },
  ],
};
export function Directory({
  resource,
  inbox = false,
}: {
  resource: Resource;
  inbox?: boolean;
}) {
  const p = useSession();
  if (!p.permissions.includes(permission(resource)))
    return (
      <ErrorState
        error={new ApiError("مجوز مشاهدهٔ این بخش را ندارید.", 403)}
      />
    );
  return (
    <DirectoryView
      key={`${resource}:${inbox}`}
      resource={resource}
      inbox={inbox}
    />
  );
}
function DirectoryView({
  resource,
  inbox,
}: {
  resource: Resource;
  inbox: boolean;
}) {
  const params = useSearchParams(),
    p = useSession();
  const [draft, setDraft] = useState(params.get("q") || ""),
    [search, setSearch] = useState(params.get("q") || ""),
    [status, setStatus] = useState(
      inbox ? "active" : params.get("status") || "",
    ),
    [priority, setPriority] = useState(""),
    [owner, setOwner] = useState(""),
    [from, setFrom] = useState(jalaliDay(params.get("from") || "")),
    [to, setTo] = useState(jalaliDay(params.get("to") || "")),
    [dateError, setDateError] = useState(""),
    [range, setRange] = useState({
      from: params.get("from") || "",
      to: params.get("to") || "",
    }),
    [cursors, setCursors] = useState([""]);
  const filters = useMemo<CrudFilters>(
    () =>
      Object.entries({
        q: search,
        status,
        entity: params.get("entity") || "",
        priority,
        owner,
        ...range,
      }).map(([field, value]) => ({ field, operator: "eq", value })),
    [search, status, params, priority, owner, range],
  );
  const { query, result } = useList<Entity, ApiError>({
    resource,
    pagination: { pageSize: 20, currentPage: cursors.length },
    filters,
    meta: { cursor: cursors.at(-1) },
    queryOptions: { refetchInterval: 30000 },
  });
  const reset = () => setCursors([""]);
  const filtered = !!(
    search ||
    status ||
    range.from ||
    range.to ||
    priority ||
    owner ||
    params.get("entity")
  );
  function apply(e: React.FormEvent) {
    e.preventDefault();
    const f = from ? gregorianDate(from) : "",
      t = to ? gregorianDate(to) : "";
    if (f === null || t === null || (f && t && f > t)) {
      setDateError("بازهٔ جلالی معتبر مانند ۱۴۰۵/۰۷/۰۱ وارد کنید.");
      return;
    }
    setDateError("");
    setRange({ from: f || "", to: t || "" });
    setSearch(draft.trim());
    reset();
  }
  return (
    <>
      <div className="page-heading">
        <div>
          <div className="breadcrumb">
            مرکز مدیریت / {titles[inbox ? "inbox" : resource]}
          </div>
          <h1>{titles[inbox ? "inbox" : resource]}</h1>
          <p>
            {inbox
              ? "پرونده‌های باز، ارجاع‌شده و نیازمند پیگیری؛ اولویت‌ها و موعدها را بررسی کنید."
              : descriptions[resource]}
          </p>
        </div>
        <div className="flex gap-2">
          {resource === "cases" && p.permissions.includes("cases.write") ? (
            <CreateCaseDialog />
          ) : null}
          <Button
            aria-label="تازه‌سازی فهرست"
            variant="outline"
            size="icon"
            disabled={query.isFetching}
            onClick={() => void query.refetch()}
          >
            <RefreshCw className={query.isFetching ? "loader" : ""} />
          </Button>
        </div>
      </div>
      {["transactions", "outgoing"].includes(resource) ? (
        <div className="notice">
          عملیات مالی فقط قابل مشاهده است. اجرای بازپرداخت، برداشت و اصلاح مالی
          تا تکمیل تأییدهای عملیاتی فعال نمی‌شود.
        </div>
      ) : null}
      <section className="data-panel" aria-label={titles[resource]}>
        <form onSubmit={apply} className="filter-bar">
          <label className="search-field">
            <Search size={17} />
            <Input
              aria-label="جست‌وجو در فهرست"
              placeholder="جست‌وجوی نام یا شناسه"
              maxLength={120}
              value={draft}
              onChange={(e) => setDraft(e.target.value)}
            />
          </label>
          {statusOptions[resource] ? (
            <label className="filter-label">
              <span className="sr-only">وضعیت</span>
              <select
                aria-label="وضعیت"
                value={status}
                onChange={(e) => {
                  setStatus(e.target.value);
                  reset();
                }}
              >
                <option value="">همهٔ وضعیت‌ها</option>
                {statusOptions[resource]?.map((v) => (
                  <option key={v} value={v}>
                    {(
                      {
                        active: "همهٔ پرونده‌های باز",
                        published: "منتشرشده",
                        draft: "پیش‌نویس",
                      } as Record<string, string>
                    )[v] || statusLabel(v)}
                  </option>
                ))}
              </select>
            </label>
          ) : null}
          {resource === "cases" ? (
            <>
              <select
                aria-label="اولویت"
                value={priority}
                onChange={(e) => {
                  setPriority(e.target.value);
                  reset();
                }}
              >
                <option value="">همهٔ اولویت‌ها</option>
                <option value="urgent">فوری</option>
                <option value="high">بالا</option>
                <option value="normal">عادی</option>
              </select>
              <select
                aria-label="مسئول پرونده"
                value={owner}
                onChange={(e) => {
                  setOwner(e.target.value);
                  reset();
                }}
              >
                <option value="">همهٔ مسئول‌ها</option>
                <option value={p.id}>پرونده‌های من</option>
                <option value="unassigned">تخصیص‌نیافته</option>
              </select>
            </>
          ) : null}
          {[
            "businesses",
            "bookings",
            "audit",
            "transactions",
            "outgoing",
            "activity",
          ].includes(resource) ? (
            <div className="date-range">
              <Input
                aria-label="از تاریخ جلالی"
                placeholder="از ۱۴۰۵/۰۷/۰۱"
                dir="ltr"
                value={from}
                onChange={(e) => setFrom(e.target.value)}
                maxLength={10}
              />
              <span>تا</span>
              <Input
                aria-label="تا تاریخ جلالی"
                placeholder="۱۴۰۵/۰۷/۳۰"
                dir="ltr"
                value={to}
                onChange={(e) => setTo(e.target.value)}
                maxLength={10}
              />
            </div>
          ) : null}
          <Button variant="outline" type="submit">
            اعمال
          </Button>
        </form>
        {dateError ? (
          <p className="form-error" role="alert">
            {dateError}
          </p>
        ) : null}
        {query.isLoading ? (
          <Loading />
        ) : query.isError ? (
          <ErrorState error={query.error} retry={() => void query.refetch()} />
        ) : !result.data.length ? (
          <Empty filtered={filtered} />
        ) : (
          <Table aria-busy={query.isFetching}>
            <TableHeader>
              <TableRow>
                {columns[resource].map((c) => (
                  <TableHead key={c.key}>{c.label}</TableHead>
                ))}
              </TableRow>
            </TableHeader>
            <TableBody>
              {result.data.map((row) => (
                <TableRow key={row.id}>
                  {columns[resource].map((c) => (
                    <TableCell key={c.key}>
                      {c.render ? c.render(row) : text(row[c.key])}
                    </TableCell>
                  ))}
                </TableRow>
              ))}
            </TableBody>
          </Table>
        )}
        <div className="table-footer">
          <span>
            {result.total !== undefined ? `${number(result.total)} رکورد` : "—"}
            {result.as_of ? ` · دریافت ${date(String(result.as_of))}` : ""}
          </span>
          <div className="flex items-center gap-2">
            <Button
              variant="ghost"
              size="icon"
              aria-label="صفحهٔ قبل"
              disabled={cursors.length === 1 || query.isFetching}
              onClick={() => setCursors((c) => c.slice(0, -1))}
            >
              <ArrowRight />
            </Button>
            <span>صفحهٔ {number(cursors.length)}</span>
            <Button
              variant="ghost"
              size="icon"
              aria-label="صفحهٔ بعد"
              disabled={!result.next_cursor || query.isFetching}
              onClick={() =>
                setCursors((c) => [...c, String(result.next_cursor)])
              }
            >
              <ArrowLeft />
            </Button>
          </div>
        </div>
      </section>
    </>
  );
}
import { label as statusLabel } from "./ui/badge";
