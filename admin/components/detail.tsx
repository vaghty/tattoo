"use client";
import { useState } from "react";
import { BusinessEditor } from "./business-editor";
import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { useOne } from "@refinedev/core";
import { ArrowRight, RefreshCw } from "lucide-react";
import { ApiError } from "@/lib/api";
import { publicationStatus, date, money, number } from "@/lib/format";
import {
  array,
  object,
  text,
  titles,
  permission,
  type Entity,
  type Resource,
  type Value,
} from "@/lib/types";
import { useSession } from "./providers";
import { Button } from "./ui/button";
import { Badge, label } from "./ui/badge";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "./ui/table";
import { ErrorState, Loading } from "./states";
import { CaseActions, CreateCaseDialog } from "./workflows";
export function Detail({ resource }: { resource: Resource }) {
  const p = useSession(),
    params = useSearchParams(),
    id = params.get("id") || "";
  if (!p.permissions.includes(permission(resource)))
    return (
      <ErrorState
        error={new ApiError("مجوز مشاهدهٔ این بخش را ندارید.", 403)}
      />
    );
  if (!id || id.length > 80)
    return (
      <ErrorState
        error={new ApiError("شناسهٔ رکورد در نشانی معتبر نیست.", 400)}
      />
    );
  return <DetailView key={`${resource}:${id}`} resource={resource} id={id} />;
}
const subdomainRoutingStatus: Record<string, string> = {
  disabled_by_owner: "غیرفعال توسط کسب‌وکار",
  platform_disabled: "فعال‌سازی سراسری انجام نشده",
  configured: "مسیریابی در برنامه فعال است",
  inactive: "غیرفعال؛ شرایط انتشار یا اشتراک را بررسی کنید",
  unverified: "وضعیت مسیریابی تأیید نشد",
};

function CustomSubdomain({ value }: { value?: Value }) {
  const subdomain = object(value);
  if (typeof subdomain.label !== "string" || !subdomain.label) {
    return <Field title="ساب‌دامنهٔ اختصاصی">انتخاب نشده</Field>;
  }
  return (
    <>
      <Field title="ساب‌دامنهٔ اختصاصی">
        <bdi dir="ltr">{subdomain.label}</bdi>
      </Field>
      <Field title="وضعیت ساب‌دامنه">
        {subdomainRoutingStatus[text(subdomain.routing_status)] ||
          subdomainRoutingStatus.unverified}
      </Field>
    </>
  );
}

function DetailView({ resource, id }: { resource: Resource; id: string }) {
  const p = useSession(),
    { query, result: r } = useOne<Entity, ApiError>({ resource, id });
  const [editing, setEditing] = useState(false);
  if (query.isLoading) return <Loading />;
  if (query.isError)
    return (
      <ErrorState error={query.error} retry={() => void query.refetch()} />
    );
  if (!r) return null;
  const title = text(r.name || r.title || r.service_name || r.id);
  return (
    <>
      <div className="page-heading">
        <div>
          <Link className="back-link" href={`/${resource}/`}>
            <ArrowRight size={16} />
            {titles[resource]}
          </Link>
          <h1>{title}</h1>
          <p className="technical">
            <bdi>{r.id}</bdi>
          </p>
        </div>
        <div className="flex gap-2">
          {resource === "businesses" && p.permissions.includes("businesses.profile.write") && (
            <Button variant="outline" aria-expanded={editing} onClick={() => setEditing(!editing)}>
              {editing ? "بستن ویرایش" : "ویرایش کسب‌وکار"}
            </Button>
          )}
          {resource !== "cases" && p.permissions.includes("cases.write") ? (
            <CreateCaseDialog entityType={resource} entityId={id} />
          ) : null}
          <Button
            variant="outline"
            size="icon"
            aria-label="تازه‌سازی جزئیات"
            disabled={query.isFetching}
            onClick={() => void query.refetch()}
          >
            <RefreshCw />
          </Button>
        </div>
      </div>
      {editing && resource === "businesses" && p.permissions.includes("businesses.profile.write") && (
        <BusinessEditor record={r} onSaved={() => void query.refetch()} />
      )}
      <div className="detail-grid">
        <div className="detail-primary">
          <section className="detail-panel">
            <h2>اطلاعات اصلی</h2>
            <dl className="details">
              {resource === "businesses" ? (
                <>
                  <Field title="شناسهٔ عمومی">
                    <bdi dir="ltr">@{text(r.username)}</bdi>
                  </Field>
                  <Field title="انتشار">
                    <Badge value={publicationStatus(r.published)} />
                  </Field>
                  <CustomSubdomain value={r.custom_subdomain} />
                  {Object.entries(object(r.profile)).map(([key, value]) => (
                    <Field
                      key={key}
                      title={
                        (
                          {
                            owner_name: "نام صاحب کسب‌وکار",
                            address: "نشانی",
                            neighborhood: "محله",
                            bio: "معرفی",
                          } as Record<string, string>
                        )[key] || key
                      }
                    >
                      {text(value)}
                    </Field>
                  ))}
                  <Field title="تأیید کسب‌وکار">
                    فرایند تأیید و نشان اعتماد هنوز فعال نیست
                  </Field>
                  <Field title="قابلیت رزرو">
                    انتشار به تنهایی وجود ظرفیت آزاد را تأیید نمی‌کند
                  </Field>
                </>
              ) : null}
              {resource === "customers" ? (
                <>
                  <Field title="نام حساب">{text(r.name)}</Field>
                  <Field title="شمارهٔ موبایل">
                    <bdi>{text(r.phone_masked)}</bdi>
                  </Field>
                  <Field title="وضعیت محدودیت">
                    سرویس محدودیت حساب هنوز فعال نیست
                  </Field>
                  <Field title="رضایت بازاریابی">
                    مستقل برای هر کسب‌وکار؛ از حساب استنباط نمی‌شود
                  </Field>
                </>
              ) : null}
              {resource === "bookings" ? (
                <>
                  <Field title="وضعیت">
                    <Badge value={text(r.status)} />
                  </Field>
                  <Field title="کسب‌وکار">
                    <Related
                      resource="businesses"
                      id={r.business_id}
                      name={r.business_name}
                    />
                  </Field>
                  <Field title="مشتری">
                    {r.customer_id ? (
                      <Related
                        resource="customers"
                        id={r.customer_id}
                        name={r.customer_name}
                      />
                    ) : (
                      "ثبت دستی؛ حساب مستقل مشتری ثبت نشده"
                    )}
                  </Field>
                  <Field title="شروع">{date(text(r.starts_at))}</Field>
                  <Field title="پایان">{date(text(r.ends_at))}</Field>
                  <Field title="منبع ثبت">
                    {label(text(r.source))}؛ نسبت‌دادن به کاتالوگ یا پیوند
                    مستقیم در دسترس نیست
                  </Field>
                  <Field title="مهلت رزرو موقت">
                    {date(text(r.hold_expires_at))}
                  </Field>
                </>
              ) : null}
              {resource === "cases" ? (
                <>
                  <Field title="وضعیت">
                    <Badge value={text(r.status)} />
                  </Field>
                  <Field title="اولویت">
                    <Badge value={text(r.priority)} />
                  </Field>
                  <Field title="مسئول">
                    {r.owner_name ? text(r.owner_name) : "تخصیص‌نیافته"}
                  </Field>
                  <Field title="موعد پیگیری">{date(text(r.due_at))}</Field>
                  <Field title="رکورد مرتبط">
                    {r.entity_type !== "none" ? (
                      <Related
                        resource={text(r.entity_type)}
                        id={r.entity_id}
                      />
                    ) : (
                      "بدون پیوند"
                    )}
                  </Field>
                  <Field title="آخرین اقدام">
                    {date(text(r.updated_at), true)}
                  </Field>
                </>
              ) : null}
              <Field title="زمان ثبت">{date(text(r.created_at), true)}</Field>
            </dl>
          </section>
          {resource === "businesses" || resource === "bookings" ? (
            <Services value={r.services} />
          ) : null}
          {resource === "businesses" ? (
            <Hours week={r.week} exceptions={r.exceptions} />
          ) : null}
          {resource === "bookings" ? (
            <section className="detail-panel">
              <h2>شرایط و پرداخت ثبت‌شده</h2>
              <dl className="details">
                <MoneyField title="ارزش خدمت" value={r.price_rial} />
                <MoneyField title="وجوه آنلاین ثبت‌شده" value={r.online_rial} />
                <MoneyField
                  title="دریافت حضوری ثبت‌شده"
                  value={r.offline_rial}
                />
                <Field title="وضعیت پرداخت">
                  <Badge value={text(r.payment_status)} />
                </Field>
                <Field title="روش پرداخت">
                  <Badge value={text(r.payment_mode)} />
                </Field>
                <Field title="نسخهٔ سیاست در زمان رزرو">
                  <bdi>{text(object(r.terms).policy_version)}</bdi>
                </Field>
                <MoneyField
                  title="بیعانهٔ ثبت‌شده"
                  value={object(r.terms).deposit_rial}
                />
                <MoneyField
                  title="پیش‌پرداخت انتخاب‌شده"
                  value={object(r.terms).prepayment_rial}
                />
                <MoneyField
                  title="هزینهٔ ضمانت در سابقه"
                  value={object(r.terms).guarantee_rial}
                />
              </dl>
              <p className="muted text-sm mt-4">
                دریافت حضوری و پرداخت آزمایشی، اعتبار کیف پول یا درآمد آنلاین
                ایجاد نمی‌کنند. برای شرایط فاقد تصویر تاریخی، محاسبهٔ تازه انجام
                نمی‌شود.
              </p>
            </section>
          ) : null}
          {resource === "cases" ? (
            <CaseActions record={r} refresh={() => void query.refetch()} />
          ) : null}
          <Timeline
            items={array(resource === "cases" ? r.events : r.timeline)}
          />
        </div>
        <aside className="detail-secondary">
          {resource !== "cases" ? (
            <section className="detail-panel">
              <h2>پیگیری مرتبط</h2>
              {p.permissions.includes("cases.read") ? (
                <Link
                  className="record-link"
                  href={`/cases/?entity=${encodeURIComponent(id)}`}
                >
                  مشاهدهٔ پرونده‌ها
                </Link>
              ) : null}
              {["businesses", "customers"].includes(resource) &&
              p.permissions.includes("bookings.read") ? (
                <Link
                  className="record-link"
                  href={`/bookings/?entity=${encodeURIComponent(id)}`}
                >
                  مشاهدهٔ نوبت‌ها
                </Link>
              ) : null}
              {resource === "bookings" &&
              p.permissions.includes("notifications.read") ? (
                <Link
                  className="record-link"
                  href={`/notifications/?q=${encodeURIComponent(id)}`}
                >
                  تاریخچهٔ پیامک‌ها
                </Link>
              ) : null}
            </section>
          ) : null}
          <section className="detail-panel">
            <h2>راهنمای بررسی</h2>
            <p className="muted text-sm">
              اطلاعات شخصی فقط در محدودهٔ این بررسی قابل استفاده است. مشاهدهٔ
              این رکورد و اقدامات شما در سابقه ثبت می‌شود.
            </p>
            <Link href="/policies/" className="record-link">
              سیاست‌های جاری
            </Link>
          </section>
        </aside>
      </div>
    </>
  );
}
function Field({
  title,
  children,
}: {
  title: string;
  children: React.ReactNode;
}) {
  return (
    <div>
      <dt>{title}</dt>
      <dd>{children}</dd>
    </div>
  );
}
function MoneyField({
  title,
  value,
}: {
  title: string;
  value: Value | undefined;
}) {
  return (
    <Field title={title}>
      {typeof value === "string" && /^-?\d+$/.test(value) ? (
        <span>
          {money(value)}
          <small className="row-subtitle">
            <bdi>{number(BigInt(value))}</bdi> ریال
          </small>
        </span>
      ) : (
        "در سابقه موجود نیست"
      )}
    </Field>
  );
}
function Related({
  resource,
  id,
  name,
}: {
  resource: string;
  id: Value | undefined;
  name?: Value;
}) {
  const p = useSession();
  return id ? (
    p.permissions.includes(permission(resource)) ? (
      <Link
        className="record-link"
        href={`/${resource}/show/?id=${encodeURIComponent(String(id))}`}
      >
        <bdi>{text(name || id)}</bdi>
      </Link>
    ) : (
      <span>{text(name)} · دسترسی به جزئیات محدود است</span>
    )
  ) : (
    "—"
  );
}
function Services({ value }: { value: Value | undefined }) {
  const rows = array(value);
  return (
    <section className="detail-panel">
      <h2>خدمات ثبت‌شده</h2>
      {rows.length ? (
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>خدمت</TableHead>
              <TableHead>مدت</TableHead>
              <TableHead>قیمت</TableHead>
              <TableHead>بیعانه</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {rows.map((s, i) => (
              <TableRow key={i}>
                <TableCell>
                  {text(s.name)}
                  {s.archived ? " (بایگانی)" : ""}
                </TableCell>
                <TableCell>
                  {number(Number(s.duration_minutes))} دقیقه
                </TableCell>
                <TableCell title={`${text(s.price_rial)} ریال`}>
                  {money(text(s.price_rial))}
                </TableCell>
                <TableCell>{number(Number(s.deposit_percent))}٪</TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      ) : (
        <p className="muted">خدمتی در این سابقه وجود ندارد.</p>
      )}
    </section>
  );
}
function Hours({
  week,
  exceptions,
}: {
  week: Value | undefined;
  exceptions: Value | undefined;
}) {
  const days = [
    "یکشنبه",
    "دوشنبه",
    "سه‌شنبه",
    "چهارشنبه",
    "پنجشنبه",
    "جمعه",
    "شنبه",
  ];
  return (
    <section className="detail-panel">
      <h2>ساعات کاری و استثناها</h2>
      <dl className="details">
        {array(week)
          .sort((a, b) => ((Number(a.day) + 1) % 7) - ((Number(b.day) + 1) % 7))
          .map((day) => (
            <Field title={days[Number(day.day)]} key={text(day.day)}>
              {array(day.intervals).map((i, k) => (
                <bdi dir="ltr" key={k} className="hours-interval">
                  {text(i.start)}–{text(i.end)}
                </bdi>
              ))}
            </Field>
          ))}
      </dl>
      <p className="muted text-sm mt-4">
        {number(array(exceptions).length)} استثنای تاریخ‌دار ثبت شده است. تغییر
        تقویم از این پنل فعال نیست.
      </p>
      {array(exceptions).map((e, i) => (
        <p key={i}>
          <bdi>{text(e.date)}</bdi> ·{" "}
          {array(e.intervals).length
            ? array(e.intervals)
                .map((x) => `${text(x.start)}–${text(x.end)}`)
                .join("، ")
            : "تعطیل"}
        </p>
      ))}
    </section>
  );
}
function Timeline({ items }: { items: Record<string, Value>[] }) {
  return (
    <section className="detail-panel">
      <h2>خط زمانی ثبت‌شده</h2>
      {items.length ? (
        <ol className="timeline">
          {items.map((e, i) => (
            <li key={i}>
              <span className="timeline-dot" />
              <div>
                <strong>
                  <bdi>{text(e.action)}</bdi>
                </strong>
                {e.reason ? <p>{text(e.reason)}</p> : null}
                <small>
                  {e.actor_name ? `${text(e.actor_name)} · ` : ""}
                  {date(text(e.created_at), true)}
                </small>
              </div>
            </li>
          ))}
        </ol>
      ) : (
        <p className="muted">رویدادی از منبع فعلی در دسترس نیست.</p>
      )}
    </section>
  );
}
