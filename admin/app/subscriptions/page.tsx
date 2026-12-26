"use client";
import "./subscription-commerce.css";
import EconomicsPreview from "./economics-preview";
import {
  readRecovery,
  setRecovery,
  clearRecovery,
  type CommerceRecovery,
} from "@/lib/subscription-command-recovery";
import { useEffect, useRef, useState, useSyncExternalStore } from "react";
import type { FormEvent } from "react";
import { useSession } from "@/components/providers";
import { Button } from "@/components/ui/button";
import { Input, Textarea } from "@/components/ui/input";
import { Dialog, DialogContent } from "@/components/ui/dialog";
import { Loading, ErrorState } from "@/components/states";
import {
  api,
  ApiError,
  command,
  commandKey,
  sessionGeneration,
} from "@/lib/api";
import { useRemote } from "@/hooks/use-remote";
import { money, number, date, latinDigits } from "@/lib/format";
import {
  unsigned,
  tomanToRial,
  rialToToman,
  tehranLocal,
  tehranInstant,
} from "@/lib/subscription-commerce";

type Revision = {
  revision: number;
  paid_months: number;
  base_price_rial: string;
  name: string;
  description: string;
  display_priority: number;
  recommended: boolean;
  starts_at: string;
  ends_at: string | null;
};
type Offer = {
  id: string;
  plan: string;
  state: string;
  version: number;
  current_revision: number | null;
  current: Revision | null;
  scheduled_revision?: number | null;
  scheduled?: Revision | null;
  latest: Revision | null;
};
type Overview = {
  as_of: string;
  dynamic_admission: boolean;
  dynamic_admission_version: number;
  total: number;
  active: number;
  archived: number;
  offers: Offer[];
  next_cursor: string;
};
type PromoRevision = {
  revision: number;
  offer_revision: number;
  kind: string;
  discount_value: string;
  payable_rial: string;
  base_price_rial: string;
  label: string;
  starts_at: string;
  ends_at: string;
  eligibility: string;
  total_limit: string | null;
  per_account_limit: string | null;
};
type Publication = {
  revision: number;
  state: string;
  starts_at: string;
  ends_at: string;
  payable_rial: string;
};
type Promotion = {
  id: string;
  offer_id: string;
  version: number;
  latest: PromoRevision | null;
  publications: Publication[];
};
type Promos = { as_of: string; items: Promotion[]; next_cursor: string };
type Change = {
  path: string;
  title: string;
  body: {
    id?: string;
    version: number;
    revision?: number;
    action: string;
    confirmed: boolean;
    draft?: unknown;
    offer_id?: string;
    offer_revision?: number;
  };
  preview?: string;
};
type HistoryItem = {
  revision: number;
  offer_id: string;
  offer_revision?: number;
  name?: string;
  label?: string;
  base_price_rial: string;
  payable_rial?: string;
  starts_at: string;
  ends_at: string | null;
  state?: string;
  publication_state?: string;
  current?: boolean;
};
type HistoryPage = {
  as_of: string;
  id: string;
  version: number;
  items: HistoryItem[];
  next_cursor: string;
};
type Metrics = {
  as_of: string;
  scope: string;
  total_offers: number;
  active_offers: number;
  archived_offers: number;
  scheduled_promotions: number;
  active_promotions: number;
  elapsed_promotions: number;
  terminated_promotions: number;
  financial_evidence_status: string;
  financial_evidence_reason: string;
  successful_sales: number | null;
  active_subscribers: number | null;
  gross_captured_rial: string | null;
  discounts_rial: string | null;
  financial_as_of?: string;
  breakdown_complete?: boolean;
  by_offer?: FinancialGroup[];
  by_revision?: FinancialGroup[];
  refunds_rial: null;
  net_collected_rial: null;
};
type FinancialGroup = {
  offer_id: string; revision?: string; successful_sales: number; active_subscribers: number;
  gross_captured_rial: string; discounts_rial: string;
};
const metricCount=(v:unknown):v is number=>typeof v==="number"&&Number.isSafeInteger(v)&&v>=0;
const metricRial=(v:unknown):v is string=>typeof v==="string"&&/^(0|[1-9][0-9]{0,29})$/.test(v)&&BigInt(v)%10n===0n;
function validFinancialMetric(v:Metrics):boolean {
 return v.scope==="dynamic_catalogue"&&v.financial_evidence_status==="partial_verified"&&
  typeof v.financial_as_of==="string"&&Number.isFinite(Date.parse(v.financial_as_of))&&
  metricCount(v.successful_sales)&&metricCount(v.active_subscribers)&&v.active_subscribers<=v.successful_sales&&
  metricRial(v.gross_captured_rial)&&metricRial(v.discounts_rial)&&v.refunds_rial===null&&v.net_collected_rial===null;
}
function validFinancialGroup(g:unknown,revision:boolean):g is FinancialGroup{
 if(!g||typeof g!=="object"||Array.isArray(g))return false;
 const v=g as Partial<FinancialGroup>;
 return typeof v.offer_id==="string"&&/^[a-z0-9][a-z0-9_-]{0,63}$/.test(v.offer_id)&&
  (revision?typeof v.revision==="string"&&/^[1-9][0-9]{0,18}$/.test(v.revision):v.revision===undefined)&&
  metricCount(v.successful_sales)&&v.successful_sales>0&&metricCount(v.active_subscribers)&&v.active_subscribers<=v.successful_sales&&metricRial(v.gross_captured_rial)&&metricRial(v.discounts_rial);
}
type Pending = {
  actor: string;
  generation: number;
  change: Change;
  key: string;
  body: Change["body"] & { reason: string };
  phase: "running" | "uncertain" | "fresh";
  possiblyCommitted: boolean;
  error?: unknown;
};
let journal: Pending | null = null;
function receiptLocator(p: Pending): CommerceRecovery {
  const operation=p.change.path===offerPath?"offer":p.change.path===promoPath?"promotion":p.change.path===salesPath?"sales":null;
  if(!operation)throw Error("نوع درخواست قابل بررسی نیست.");
  return {
    actor: p.actor,
    operation,
    key: p.key,
  };
}
const subscribers = new Set<() => void>();
const subscribe = (fn: () => void) => {
  subscribers.add(fn);
  return () => {
    subscribers.delete(fn);
  };
};
const snapshot = () => journal;
function leaveGuard(e: BeforeUnloadEvent) {
  e.preventDefault();
  e.returnValue = "";
}
function updateJournal(next: Pending | null) {
  journal = next;
  if (typeof window !== "undefined") {
    window.removeEventListener("beforeunload", leaveGuard);
    if (next && (next.phase === "running" || next.possiblyCommitted))
      window.addEventListener("beforeunload", leaveGuard);
  }
  for (const fn of subscribers) fn();
}
function effectiveState(
  raw: string,
  start: string | null | undefined,
  end: string | null | undefined,
  asOf: string,
) {
  if (raw !== "active" && raw !== "published") return names[raw] ?? "نامشخص";
  const n = Date.parse(asOf);
  if (start && Date.parse(start) > n) return "زمان‌بندی‌شده";
  if (end && Date.parse(end) <= n) return "منقضی";
  return "فعال در بازه";
}
function retainTime(raw: string, original?: string | null) {
  return original && raw === at(original) ? original : tehranInstant(raw);
}
const names: Record<string, string> = {
  draft: "پیش‌نویس",
  active: "فعال",
  inactive: "غیرفعال",
  archived: "بایگانی",
  published: "منتشرشده",
  terminated: "پایان‌یافته",
};
const read = "subscription.catalogue.read",
  manage = "subscription.catalogue.manage",
  publish = "subscription.catalogue.publish",
  promote = "subscription.promotions.manage";
const salesPath = "/subscriptions/sales/pause";
const offerPath = "/subscriptions/offers/change",
  promoPath = "/subscriptions/promotions/change";
function text(f: FormData, key: string) {
  return String(f.get(key) ?? "").trim();
}
function validID(s: string) {
  if (!/^[a-z0-9][a-z0-9_-]{0,63}$/.test(s))
    throw Error("شناسهٔ انگلیسی معتبر وارد کنید.");
  return s;
}
function at(s?: string | null) {
  return tehranLocal(
    s ? new Date(s) : new Date(Math.ceil(Date.now() / 60000) * 60000),
  );
}
function useCursor() {
  const [pages, set] = useState([""]);
  return {
    cursor: pages[pages.length - 1],
    prev: () => set((p) => (p.length > 1 ? p.slice(0, -1) : p)),
    next: (s: string) => set((p) => (s ? [...p, s] : p)),
    canPrev: pages.length > 1,
    reset: () => set([""]),
  };
}
function Paging({
  p,
  next,
}: {
  p: ReturnType<typeof useCursor>;
  next: string;
}) {
  return (
    <div className="flex gap-2 mt-4">
      <Button variant="outline" disabled={!p.canPrev} onClick={p.prev}>
        صفحهٔ قبل
      </Button>
      <Button variant="outline" disabled={!next} onClick={() => p.next(next)}>
        صفحهٔ بعد
      </Button>
    </div>
  );
}
export default function Page() {
  const p = useSession();
  return p.permissions.includes(read) ? (
    <Catalogue actor={p.id} rights={p.permissions} />
  ) : (
    <ErrorState
      error={new ApiError("مجوز مشاهدهٔ اشتراک‌ها را ندارید.", 403)}
    />
  );
}
function Catalogue({ actor, rights }: { actor: string; rights: string[] }) {
  const op = useCursor(),
    pp = useCursor();
  const offers = useRemote<Overview>(
    "/subscriptions/overview?cursor=" + encodeURIComponent(op.cursor),
  );
  const promos = useRemote<Promos>(
    "/subscriptions/promotions?cursor=" + encodeURIComponent(pp.cursor),
  );
  const [edit, setEdit] = useState<{
      offer?: Offer;
      duplicate?: boolean;
    } | null>(null),
    [promoEdit, setPromoEdit] = useState<{ promo?: Promotion } | null>(null);
  const [change, setChange] = useState<Change | null>(null),
    [history, setHistory] = useState<{
      kind: "offers" | "promotions";
      id: string;
    } | null>(null);
  const [metricsRevision, setMetricsRevision] = useState(0);
  const [recovery, setRecovered] = useState<CommerceRecovery | null>(null);
  const [recoveryReady, setRecoveryReady] = useState(false);
  const [storageError, setStorageError] = useState<unknown>(null);
  const pending = useSyncExternalStore(subscribe, snapshot, () => null);
  const same =
    pending?.actor === actor && pending.generation === sessionGeneration();
  const foreign = !!pending && !same;
  const visibleChange = same ? (pending?.change ?? change) : change;
  const locked =
    !!pending &&
    (pending.phase === "running" || pending.possiblyCommitted || foreign);
  useEffect(() => {
    try {
      setRecovered(readRecovery(window.sessionStorage));
      setStorageError(null);
    } catch (e) {
      setStorageError(e);
    }
    setRecoveryReady(true);
  }, [pending]);
  const previous = useRef(false);
  useEffect(() => {
    if (previous.current && !pending) {
      offers.refresh();
      promos.refresh();
      setMetricsRevision((n) => n + 1);
    }
    previous.current = !!pending;
  }, [pending, offers.refresh, promos.refresh]);

  const canManage = rights.includes(manage),
    canPublish = rights.includes(publish),
    canPromote = rights.includes(promote);
  const items = offers.data?.offers ?? [];
  function refresh() {
    op.reset();
    pp.reset();
    offers.refresh();
    promos.refresh();
    setMetricsRevision((n) => n + 1);
    setHistory(null);
  }
  function offerAction(o: Offer, action: string, title: string) {
    const r = action === "publish" ? o.latest : action === "cancel_schedule" ? o.scheduled : o.current;
    const scheduleNote = action==="cancel_schedule" && o.scheduled ? "لغو فقط پیش از زمان شروع امکان‌پذیر است؛ نسخهٔ فعلی باقی می‌ماند." :
      action==="deactivate"&&o.scheduled ? "زمان‌بندی حفظ می‌شود، اما پیشنهاد غیرفعال می‌ماند." :
      action==="archive"&&o.scheduled ? "بایگانی، جایگزینی آینده را نیز لغو می‌کند." :
      action==="publish"&&o.state==="active"&&r&&Date.parse(r.starts_at)>Date.parse(offers.data!.as_of) ? "قیمت فعلی تا "+date(r.starts_at)+" حفظ می‌شود." : "";
    setChange({
      path: offerPath,
      title,
      body: {
        id: o.id,
        version: o.version,
        revision:
          action === "publish" || action === "activate"
            ? (r?.revision ?? 0)
            : 0,
        action,
        confirmed: true,
        draft: null,
      },
      preview: r
        ? `${r.name}، نسخه ${number(r.revision)}، ${money(r.base_price_rial)}؛ ${number(r.paid_months)} ماه. ${scheduleNote}`
        : scheduleNote || undefined,
    });
  }
  function promoAction(p: Promotion, action: string, revision: number) {
    const q =
      action === "publish"
        ? p.latest
        : p.publications.find((r) => r.revision === revision);
    setChange({
      path: promoPath,
      title: action === "publish" ? "انتشار تخفیف" : "پایان دستی تخفیف",
      body: {
        id: p.id,
        offer_id: p.offer_id,
        offer_revision:
          action === "publish" ? (p.latest?.offer_revision ?? 0) : 0,
        version: p.version,
        revision,
        action,
        confirmed: true,
        draft: null,
      },
      preview: q
        ? `نسخه ${number(revision)}، مبلغ نهایی ${money(q.payable_rial)}، ${date(q.starts_at)} تا ${date(q.ends_at)}`
        : undefined,
    });
  }
  if (!recoveryReady)
    return <Loading label="در حال بررسی وضعیت درخواست پیشین…" />;
  if (storageError)
    return (
      <ErrorState
        error={
          new ApiError(
            "ذخیره‌سازی امن شناسهٔ درخواست قابل بررسی نیست. ثبت تغییرات اشتراک متوقف است.",
            503,
          )
        }
      />
    );
  if (recovery && !pending)
    return (
      <RecoverReceipt
        actor={actor}
        recovery={recovery}
        onResolved={() => {
          setRecovered(null);
          refresh();
        }}
      />
    );
  if (foreign)
    return (
      <ErrorState
        error={
          new ApiError(
            "یک درخواست اشتراک با نتیجهٔ نامشخص در نشست دیگری وجود دارد. برای جلوگیری از ثبت تکراری، ابتدا سابقهٔ عملیات را با حساب مجاز بررسی کنید.",
            409,
          )
        }
      />
    );
  return (
    <div dir="rtl">
      <div className="page-heading">
        <div>
          <div className="breadcrumb">راهبری / اشتراک‌ها</div>
          <h1>مدیریت اشتراک‌ها</h1>
          <p>پیشنهادها، نسخه‌های قیمت و تخفیف‌های زمان‌بندی‌شدهٔ پرو</p>
        </div>
        <Button variant="outline" onClick={refresh} disabled={locked}>
          به‌روزرسانی
        </Button>
      </div>
      <section className="detail-panel">
        <h2>وضعیت کاتالوگ</h2>
        {offers.loading ? (
          <Loading />
        ) : offers.error ? (
          <ErrorState error={offers.error} retry={offers.refresh} />
        ) : (
          offers.data && (
            <>
              <dl className="details">
                <div>
                  <dt>کل پیشنهادها</dt>
                  <dd>{number(offers.data.total)}</dd>
                </div>
                <div>
                  <dt>فعال در زمان بررسی</dt>
                  <dd>{number(offers.data.active)}</dd>
                </div>
                <div>
                  <dt>بایگانی</dt>
                  <dd>{number(offers.data.archived)}</dd>
                </div>
                <div>
                  <dt>پرچم پذیرش پویا</dt>
                  <dd>
                    {offers.data.dynamic_admission
                      ? "باز؛ وضعیت پذیرش درگاه جداگانه است"
                      : "بسته"}
                  </dd>
                </div>
                <div>
                  <dt>زمان بررسی</dt>
                  <dd>{date(offers.data.as_of)}</dd>
                </div>
              </dl>
              <p className="muted">
                پایه رایگان است. انتشار قیمت به معنی فعال شدن خرید یا درگاه
                پرداخت نیست. آمار مالی فقط در بخش شاخص‌های تأییدشده نشان داده می‌شود.
              </p>
              {rights.includes("subscription.sales.manage")&&offers.data.dynamic_admission&&Number.isSafeInteger(offers.data.dynamic_admission_version)&&offers.data.dynamic_admission_version>0&&<div className="mt-4">
                <Button variant="destructive" disabled={locked} onClick={()=>setChange({path:salesPath,title:"توقف پذیرش فروش پویا",body:{version:offers.data!.dynamic_admission_version,action:"pause",confirmed:true},preview:"فقط پذیرش سفارش جدید کاتالوگ پویا متوقف می‌شود. سفارش و پرداخت قبلی، پیشنهادها و فروش قدیمی دست‌نخورده می‌مانند. بازکردن مجدد از این صفحه ممکن نیست."})}>توقف پذیرش فروش پویا</Button>
                <p className="muted">توقف فقط پس از ثبت تأییدشده اعمال می‌شود. اگر نتیجهٔ درخواست دیگری نامشخص باشد، ابتدا رسید همان درخواست را بررسی کنید؛ این رابط ممکن است موقتاً قفل باشد.</p>
              </div>}

            </>
          )
        )}
      </section>
      {rights.includes("subscription.commerce.metrics.read") && (
        <><CatalogueMetrics key={metricsRevision} /><EconomicsPreview key={actor} /></>
      )}
      <section className="detail-panel mt-6">
        <div className="flex flex-wrap justify-between gap-2">
          <h2>پیشنهادهای اشتراک</h2>
          {canManage && (
            <Button
              disabled={locked}
              onClick={() => {
                setPromoEdit(null);
                setEdit({});
              }}
            >
              پیشنهاد جدید
            </Button>
          )}
        </div>
        {offers.loading ? (
          <Loading />
        ) : offers.error ? (
          <ErrorState error={offers.error} retry={offers.refresh} />
        ) : (
          offers.data && (
            <>
              <div className="table-scroll">
                <table className="data-table subscription-table" role="table">
                  <thead role="rowgroup">
                    <tr role="row">
                      <th role="columnheader" scope="col">
                        پیشنهاد
                      </th>
                      <th role="columnheader" scope="col">
                        قیمت نسخهٔ منتشرشده
                      </th>
                      <th role="columnheader" scope="col">
                        آخرین نسخه
                      </th>
                      <th role="columnheader" scope="col">
                        وضعیت
                      </th>
                      <th role="columnheader" scope="col">
                        اقدامات
                      </th>
                    </tr>
                  </thead>
                  <tbody role="rowgroup">
                    {items.map((o) => (
                      <tr role="row" key={o.id}>
                        <td role="cell" data-label="پیشنهاد">
                          <b>{o.current?.name ?? o.latest?.name ?? o.id}</b>
                          <p className="muted">
                            <bdi>{o.id}</bdi>
                          </p>
                        </td>
                        <td role="cell" data-label="قیمت نسخهٔ منتشرشده">
                          {o.current ? money(o.current.base_price_rial) : "—"}
                          <p className="muted">
                            {o.current
                              ? `${number(o.current.paid_months)} ماه / نسخه ${number(o.current.revision)}`
                              : "بدون انتشار"}
                          </p>
                        </td>
                        <td role="cell" data-label="آخرین نسخه">
                          {o.latest
                            ? `${number(o.latest.revision)} / ${money(o.latest.base_price_rial)}`
                            : "—"}
                          {o.scheduled && <p className="muted">جایگزین زمان‌بندی‌شده: نسخه {number(o.scheduled.revision)}، {money(o.scheduled.base_price_rial)} از {date(o.scheduled.starts_at)}. قیمت فعلی تا زمان جایگزینی حفظ می‌شود.</p>}
                          {o.latest && (
                            <p className="muted">
                              از {date(o.latest.starts_at)} تا{" "}
                              {o.latest.ends_at
                                ? date(o.latest.ends_at)
                                : "بدون پایان"}
                            </p>
                          )}
                        </td>
                        <td role="cell" data-label="وضعیت">
                          {o.plan === "basic"
                            ? "پایه رایگان؛ خرید ندارد"
                            : effectiveState(
                                o.state,
                                o.current?.starts_at,
                                o.current?.ends_at,
                                offers.data!.as_of,
                              )}
                        </td>
                        <td role="cell" data-label="اقدامات">
                          <div className="flex flex-wrap gap-2">
                            <Button
                              variant="outline"
                              onClick={() =>
                                setHistory({ kind: "offers", id: o.id })
                              }
                            >
                              سابقه
                            </Button>
                            {o.plan === "pro" &&
                              o.state !== "archived" &&
                              canManage && (
                                <Button
                                  variant="outline"
                                  onClick={() => {
                                    setPromoEdit(null);
                                    setEdit({ offer: o });
                                  }}
                                >
                                  ویرایش پیش‌نویس
                                </Button>
                              )}
                            {o.plan === "pro" && o.latest && canManage && (
                              <Button
                                variant="outline"
                                onClick={() => {
                                  setPromoEdit(null);
                                  setEdit({ offer: o, duplicate: true });
                                }}
                              >
                                ساخت پیشنهاد مستقل
                              </Button>
                            )}
                            {o.plan === "pro" &&
                              o.latest &&
                              o.state !== "archived" &&
                              canPublish &&
                              !o.scheduled_revision &&
                              o.current_revision !== o.latest.revision &&
                              (!o.latest.ends_at ||
                                Date.parse(o.latest.ends_at) >
                                  Date.parse(offers.data!.as_of)) && (
                                <Button
                                  onClick={() =>
                                    offerAction(o, "publish", o.state==="active"&&Date.parse(o.latest!.starts_at)>Date.parse(offers.data!.as_of) ? "انتشار زمان‌بندی‌شدهٔ نسخه" : "انتشار نسخه")
                                  }
                                >
                                  انتشار
                                </Button>
                              )}
                            {o.plan === "pro" && o.scheduled && canPublish && <Button variant="outline" onClick={()=>offerAction(o,"cancel_schedule","لغو جایگزینی زمان‌بندی‌شده")}>لغو زمان‌بندی</Button>}
                            {o.plan === "pro" &&
                              o.state === "inactive" &&
                              o.current &&
                              canPublish &&
                              (!o.current.ends_at ||
                                Date.parse(o.current.ends_at) >
                                  Date.parse(offers.data!.as_of)) && (
                                <Button
                                  onClick={() =>
                                    offerAction(
                                      o,
                                      "activate",
                                      "فعال‌سازی نسخهٔ منتشرشده",
                                    )
                                  }
                                >
                                  فعال‌سازی
                                </Button>
                              )}
                            {o.plan === "pro" &&
                              o.state === "active" &&
                              canPublish && (
                                <Button
                                  variant="outline"
                                  onClick={() =>
                                    offerAction(
                                      o,
                                      "deactivate",
                                      "توقف این پیشنهاد",
                                    )
                                  }
                                >
                                  غیرفعال
                                </Button>
                              )}
                            {o.plan === "pro" &&
                              o.state !== "archived" &&
                              canPublish && (
                                <Button
                                  variant="outline"
                                  onClick={() =>
                                    offerAction(o, "archive", "بایگانی پیشنهاد")
                                  }
                                >
                                  بایگانی
                                </Button>
                              )}
                          </div>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
              {items.length === 0 && <p>پیشنهادی یافت نشد.</p>}
              <Paging p={op} next={offers.data.next_cursor} />
            </>
          )
        )}
      </section>
      {edit && canManage && (
        <OfferEditor
          key={`${edit.offer?.id ?? "new"}:${!!edit.duplicate}`}
          source={edit.duplicate ? undefined : edit.offer}
          defaults={edit.offer?.latest ?? undefined}
          onClose={() => setEdit(null)}
          onNext={(c) => {
            setEdit(null);
            setChange(c);
          }}
        />
      )}
      <section className="detail-panel mt-6">
        <div className="flex flex-wrap justify-between gap-2">
          <h2>تخفیف‌های اشتراک</h2>
          {canPromote && (
            <Button
              onClick={() => {
                setEdit(null);
                setPromoEdit({});
              }}
            >
              تخفیف جدید
            </Button>
          )}
        </div>
        <p className="muted">
          تخفیف روی نسخهٔ مشخص پیشنهاد پرو تعریف می‌شود. در هم‌پوشانی، انتشار رد
          می‌شود. زمان‌ها به وقت تهران هستند. آخرین ۲۰ انتشار هر تخفیف نمایش
          داده می‌شود.
        </p>
        {promos.loading ? (
          <Loading />
        ) : promos.error ? (
          <ErrorState error={promos.error} retry={promos.refresh} />
        ) : (
          promos.data && (
            <>
              <div className="table-scroll">
                <table className="data-table subscription-table" role="table">
                  <thead role="rowgroup">
                    <tr role="row">
                      <th role="columnheader" scope="col">
                        عنوان و پیشنهاد
                      </th>
                      <th role="columnheader" scope="col">
                        آخرین پیش‌نویس
                      </th>
                      <th role="columnheader" scope="col">
                        انتشارها
                      </th>
                      <th role="columnheader" scope="col">
                        عملیات
                      </th>
                    </tr>
                  </thead>
                  <tbody role="rowgroup">
                    {promos.data.items.map((p) => (
                      <tr role="row" key={p.id}>
                        <td role="cell" data-label="عنوان و پیشنهاد">
                          <b>{p.latest?.label ?? p.id}</b>
                          <p className="muted">
                            <bdi>{p.offer_id}</bdi>
                          </p>
                        </td>
                        <td role="cell" data-label="آخرین پیش‌نویس">
                          {p.latest ? money(p.latest.payable_rial) : "—"}
                          <p className="muted">
                            {p.latest
                              ? `${date(p.latest.starts_at)} تا ${date(p.latest.ends_at)}`
                              : "—"}
                          </p>
                        </td>
                        <td role="cell" data-label="انتشارها">
                          {p.publications.map((q) => (
                            <div key={q.revision} className="mb-2">
                              {effectiveState(
                                q.state,
                                q.starts_at,
                                q.ends_at,
                                promos.data!.as_of,
                              )}{" "}
                              / نسخهٔ {number(q.revision)} /{" "}
                              {money(q.payable_rial)}
                              <p className="muted">
                                {date(q.starts_at)} تا {date(q.ends_at)}
                              </p>
                              {q.state === "published" && canPromote && (
                                <Button
                                  variant="outline"
                                  onClick={() =>
                                    promoAction(p, "terminate", q.revision)
                                  }
                                >
                                  پایان دستی
                                </Button>
                              )}
                            </div>
                          ))}
                        </td>
                        <td role="cell" data-label="عملیات">
                          <Button
                            variant="outline"
                            onClick={() =>
                              setHistory({ kind: "promotions", id: p.id })
                            }
                          >
                            سابقهٔ کامل
                          </Button>
                          {canPromote && (
                            <div className="flex flex-wrap gap-2">
                              <Button
                                variant="outline"
                                onClick={() => {
                                  setEdit(null);
                                  setPromoEdit({ promo: p });
                                }}
                              >
                                ویرایش پیش‌نویس
                              </Button>
                              {p.latest &&
                                !p.publications.some(
                                  (q) => q.revision === p.latest?.revision,
                                ) && (
                                  <Button
                                    onClick={() =>
                                      promoAction(
                                        p,
                                        "publish",
                                        p.latest!.revision,
                                      )
                                    }
                                  >
                                    انتشار تخفیف
                                  </Button>
                                )}
                            </div>
                          )}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
              {promos.data.items.length === 0 && <p>تخفیفی یافت نشد.</p>}
              <Paging p={pp} next={promos.data.next_cursor} />
            </>
          )
        )}
      </section>
      {promoEdit && canPromote && (
        <PromotionEditor
          key={promoEdit.promo?.id ?? "new"}
          source={promoEdit.promo}
          offers={items}
          onClose={() => setPromoEdit(null)}
          onNext={(c) => {
            setPromoEdit(null);
            setChange(c);
          }}
        />
      )}
      {history && (
        <History
          key={history.kind + history.id}
          target={history}
          canPromote={canPromote}
          onClose={() => setHistory(null)}
          onTerminate={(page, item) => {
            setHistory(null);
            setChange({
              path: promoPath,
              title: "پایان دستی تخفیف",
              body: {
                id: page.id,
                offer_id: item.offer_id,
                offer_revision: 0,
                version: page.version,
                revision: item.revision,
                action: "terminate",
                confirmed: true,
                draft: null,
              },
              preview: `نسخه ${number(item.revision)}، مبلغ نهایی ${money(item.payable_rial ?? "")}، ${date(item.starts_at)} تا ${date(item.ends_at)}`,
            });
          }}
        />
      )}
      <Dialog
        open={visibleChange !== null && visibleChange !== undefined}
        onOpenChange={(open) => {
          if (!open && !locked) {
            if (pending?.phase === "fresh") updateJournal(null);
            setChange(null);
          }
        }}
      >
        {visibleChange && (
          <DialogContent
            title={visibleChange.title}
            description={
              visibleChange.preview ??
              "تغییر فقط بر خریدهای جدید اثر دارد؛ تاریخچه و پرداخت‌های قبلی بدون تغییر می‌مانند."
            }
            closable={!locked}
          >
            <ConfirmChange
              key={`${visibleChange.path}:${visibleChange.body.id}:${visibleChange.body.action}:${visibleChange.body.version}`}
              actor={actor}
              change={visibleChange}
              onSaved={() => {
                setChange(null);
                refresh();
              }}
            />
          </DialogContent>
        )}
      </Dialog>
    </div>
  );
}
function OfferEditor({
  source,
  defaults,
  onClose,
  onNext,
}: {
  source?: Offer;
  defaults?: Revision;
  onClose: () => void;
  onNext: (c: Change) => void;
}) {
  const [error, setError] = useState<unknown>(null);
  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    try {
      const f = new FormData(e.currentTarget);
      const id = source?.id ?? validID(text(f, "id"));
      const draft = {
        paid_months: unsigned(text(f, "months"), 24, 1),
        price_rial: tomanToRial(text(f, "price")),
        name: text(f, "name"),
        description: text(f, "description"),
        display_priority: unsigned(text(f, "priority"), 1000000),
        recommended: f.has("recommended"),
        starts_at: retainTime(text(f, "starts"), defaults?.starts_at),
        ends_at: text(f, "ends")
          ? retainTime(text(f, "ends"), defaults?.ends_at)
          : null,
      };
      if (
        !draft.name ||
        (draft.ends_at &&
          Date.parse(draft.ends_at) <= Date.parse(draft.starts_at))
      )
        throw Error("عنوان و بازهٔ زمانی معتبر لازم است.");
      onNext({
        path: offerPath,
        title: source ? "ثبت نسخهٔ پیش‌نویس جدید" : "ساخت پیش‌نویس",
        body: {
          id,
          version: source?.version ?? 0,
          revision: 0,
          action: "draft",
          confirmed: false,
          draft,
        },
        preview: `${draft.name}، ${money(draft.price_rial)} / ${number(draft.paid_months)} ماه`,
      });
    } catch (e) {
      setError(e);
    }
  }
  return (
    <section className="detail-panel mt-6">
      <h2>{source ? "نسخهٔ جدید " + source.id : "پیشنهاد جدید"}</h2>
      <form className="form-stack" onSubmit={submit}>
        {!source && (
          <label>
            شناسهٔ پایدار
            <Input name="id" dir="ltr" required maxLength={64} />
          </label>
        )}
        <label>
          عنوان فارسی
          <Input
            name="name"
            required
            maxLength={100}
            defaultValue={defaults?.name}
          />
        </label>
        <label>
          شرح
          <Textarea
            name="description"
            maxLength={2000}
            defaultValue={defaults?.description}
          />
        </label>
        <label>
          مدت (ماه)
          <Input
            name="months"
            inputMode="numeric"
            required
            defaultValue={defaults?.paid_months}
          />
        </label>
        <label>
          قیمت کل (تومان)
          <Input
            name="price"
            inputMode="numeric"
            required
            defaultValue={
              defaults ? rialToToman(defaults.base_price_rial) : undefined
            }
          />
        </label>
        <label>
          ترتیب نمایش
          <Input
            name="priority"
            inputMode="numeric"
            required
            defaultValue={defaults?.display_priority ?? 0}
          />
        </label>
        <label>
          <input
            type="checkbox"
            name="recommended"
            defaultChecked={defaults?.recommended}
          />{" "}
          پیشنهاد ویژه
        </label>
        <label>
          شروع (تاریخ میلادی، ساعت تهران)
          <Input
            type="datetime-local"
            name="starts"
            required
            defaultValue={at(defaults?.starts_at)}
          />
        </label>
        <label>
          پایان اختیاری (تاریخ میلادی، ساعت تهران)
          <Input
            type="datetime-local"
            name="ends"
            defaultValue={defaults?.ends_at ? at(defaults.ends_at) : ""}
          />
        </label>
        {error ? <ErrorState error={error} /> : null}
        <div className="flex gap-2">
          <Button type="submit">پیش‌نمایش و ثبت</Button>
          <Button type="button" variant="outline" onClick={onClose}>
            انصراف
          </Button>
        </div>
      </form>
    </section>
  );
}
function PromotionEditor({
  source,
  offers,
  onClose,
  onNext,
}: {
  source?: Promotion;
  offers: Offer[];
  onClose: () => void;
  onNext: (c: Change) => void;
}) {
  const d = source?.latest;
  const [error, setError] = useState<unknown>(null),
    [kind, setKind] = useState(d?.kind ?? "fixed_price");
  const active = offers.filter(
    (o) => o.plan === "pro" && o.state === "active" && o.current_revision,
  );
  const selected = active.find((o) => o.id === source?.offer_id);
  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    try {
      const f = new FormData(e.currentTarget);
      const offerID = source?.offer_id ?? validID(text(f, "offer"));
      const draft = {
        kind,
        amount_rial:
          kind === "percentage_bps" ? "0" : tomanToRial(text(f, "amount")),
        basis_points:
          kind === "percentage_bps" ? unsigned(text(f, "amount"), 9999, 1) : 0,
        audience: text(f, "audience"),
        total_limit: unsigned(text(f, "total") || "0", 1000000000),
        account_limit: unsigned(text(f, "account") || "0", 1000000000),
        label: text(f, "label"),
        starts_at: retainTime(text(f, "starts"), d?.starts_at),
        ends_at: retainTime(text(f, "ends"), d?.ends_at),
      };
      if (
        !draft.label ||
        Date.parse(draft.ends_at) <= Date.parse(draft.starts_at) ||
        (draft.total_limit > 0 && draft.account_limit > draft.total_limit)
      )
        throw Error("عنوان، زمان یا سقف تخفیف نامعتبر است.");
      onNext({
        path: promoPath,
        title: "ثبت پیش‌نویس تخفیف",
        body: {
          id: source?.id ?? validID(text(f, "id")),
          offer_id: offerID,
          offer_revision: unsigned(
            text(f, "offer_revision"),
            Number.MAX_SAFE_INTEGER,
            1,
          ),
          version: source?.version ?? 0,
          revision: 0,
          action: "draft",
          confirmed: false,
          draft,
        },
        preview: `${draft.label}؛ مبلغ نهایی را سرور محاسبه و بعد از ثبت پیش‌نویس نمایش می‌دهد.`,
      });
    } catch (e) {
      setError(e);
    }
  }
  return (
    <section className="detail-panel mt-6">
      <h2>{source ? "نسخهٔ جدید تخفیف" : "تخفیف جدید"}</h2>
      <form className="form-stack" onSubmit={submit}>
        {!source && (
          <>
            <label>
              شناسهٔ پایدار
              <Input name="id" dir="ltr" required maxLength={64} />
            </label>
            <label>
              شناسهٔ پیشنهاد فعال
              <Input
                name="offer"
                dir="ltr"
                required
                list="active-commercial-offers"
              />
              <datalist id="active-commercial-offers">
                {active.map((o) => (
                  <option key={o.id} value={o.id}>
                    {o.current?.name}
                  </option>
                ))}
              </datalist>
            </label>
          </>
        )}
        {source && (
          <p>
            پیشنهاد: <bdi>{source.offer_id}</bdi>
          </p>
        )}
        <label>
          شمارهٔ نسخهٔ منتشرشدهٔ پیشنهاد
          <Input
            name="offer_revision"
            inputMode="numeric"
            required
            defaultValue={selected?.current_revision ?? d?.offer_revision}
          />
        </label>
        <label>
          عنوان فارسی
          <Input
            name="label"
            required
            maxLength={100}
            defaultValue={d?.label}
          />
        </label>
        <label>
          نوع تخفیف
          <select
            name="kind"
            value={kind}
            onChange={(e) => setKind(e.target.value)}
          >
            <option value="fixed_price">قیمت نهایی ثابت</option>
            <option value="fixed_amount">کاهش مبلغ ثابت</option>
            <option value="percentage_bps">
              درصد تخفیف (واحد یک‌صدم درصد)
            </option>
          </select>
        </label>
        <label>
          {kind === "percentage_bps"
            ? "واحد یک‌صدم درصد (۵۰۰۰ = ۵۰٪)"
            : "مبلغ (تومان)"}
          <Input
            key={kind}
            name="amount"
            inputMode="numeric"
            required
            defaultValue={
              d && d.kind === kind
                ? kind === "percentage_bps"
                  ? d.discount_value
                  : rialToToman(d.discount_value)
                : undefined
            }
          />
        </label>
        <label>
          مخاطبان
          <select name="audience" defaultValue={d?.eligibility ?? "all"}>
            <option value="all">همه</option>
            <option value="new">خریداران جدید</option>
            <option value="existing">خریداران قبلی</option>
          </select>
        </label>
        <label>
          سقف کل (صفر = نامحدود)
          <Input
            name="total"
            inputMode="numeric"
            defaultValue={d?.total_limit ?? "0"}
          />
        </label>
        <label>
          سقف هر حساب (صفر = نامحدود)
          <Input
            name="account"
            inputMode="numeric"
            defaultValue={d?.per_account_limit ?? "0"}
          />
        </label>
        <label>
          شروع (تاریخ میلادی، ساعت تهران)
          <Input
            type="datetime-local"
            name="starts"
            required
            defaultValue={at(d?.starts_at)}
          />
        </label>
        <label>
          پایان (تاریخ میلادی، ساعت تهران)
          <Input
            type="datetime-local"
            name="ends"
            required
            defaultValue={d?.ends_at ? at(d.ends_at) : ""}
          />
        </label>
        {error ? <ErrorState error={error} /> : null}
        <div className="flex gap-2">
          <Button type="submit">پیش‌نمایش و ثبت</Button>
          <Button type="button" variant="outline" onClick={onClose}>
            انصراف
          </Button>
        </div>
      </form>
    </section>
  );
}
function RecoverReceipt({
  actor,
  recovery,
  onResolved,
}: {
  actor: string;
  recovery: CommerceRecovery;
  onResolved: () => void;
}) {
  const [busy, setBusy] = useState(false),
    [error, setError] = useState<unknown>(null),
    [unknown, setUnknown] = useState(false);
  if (actor !== recovery.actor)
    return (
      <ErrorState
        error={
          new ApiError(
            "درخواست پیشین متعلق به نشست دیگری است. فقط همان حساب مجاز می‌تواند نتیجه را بررسی کند.",
            409,
          )
        }
      />
    );
  async function check() {
    setBusy(true);
    setError(null);
    setUnknown(false);
    try {
      const r = await api<{ state: "committed" | "unknown"; as_of: string }>(
        "/subscriptions/command-status",
        {
          method: "POST",
          body: JSON.stringify({
            operation: recovery.operation,
            key: recovery.key,
          }),
        },
      );
      if (r.state === "committed") {
        clearRecovery(window.sessionStorage, recovery);
        onResolved();
      } else setUnknown(true);
    } catch (e) {
      setError(e);
    } finally {
      setBusy(false);
    }
  }
  return (
    <section className="detail-panel" dir="rtl">
      <h1>بررسی درخواست پیشین</h1>
      <p>
        نتیجهٔ ثبت قبلی پس از خروج از صفحه مشخص نیست. فقط شناسهٔ درخواست در این
        زبانه نگهداری شده است؛ تا تأیید ثبت، تغییر تازه‌ای ارسال نمی‌شود. حتی توقف فروش پویا از این صفحه تا بررسی رسید قفل می‌ماند.
      </p>
      <Button disabled={busy} onClick={check}>
        {busy ? "در حال بررسی…" : "بررسی وضعیت ثبت"}
      </Button>
      {unknown && (
        <p role="status">
          هنوز ثبت موفق تأیید نشده است. برای جلوگیری از درخواست تکراری، تغییر
          تازه متوقف است.
        </p>
      )}
      {error ? <ErrorState error={error} /> : null}
    </section>
  );
}
function CatalogueMetrics() {
  const data = useRemote<Metrics>("/subscriptions/metrics");
  const m=data.data;
  const hasFinancial=m&&validFinancialMetric(m);
  return (
    <section className="detail-panel mt-6">
      <h2>شاخص‌های کاتالوگ پویا</h2>
      {data.loading ? (
        <Loading />
      ) : data.error ? (
        <ErrorState error={data.error} retry={data.refresh} />
      ) : (
        data.data && (
          <>
            <dl className="details">
              <div><dt>کل پیشنهادها</dt><dd>{number(data.data.total_offers)}</dd></div>
              <div><dt>پیشنهادهای فعال</dt><dd>{number(data.data.active_offers)}</dd></div>
              <div><dt>پیشنهادهای بایگانی</dt><dd>{number(data.data.archived_offers)}</dd></div>
              <div>
                <dt>تخفیف‌های آینده (منتشرشده)</dt>
                <dd>{number(data.data.scheduled_promotions)}</dd>
              </div>
              <div>
                <dt>بازهٔ فعال</dt>
                <dd>{number(data.data.active_promotions)}</dd>
              </div>
              <div>
                <dt>بازهٔ سپری‌شده</dt>
                <dd>{number(data.data.elapsed_promotions)}</dd>
              </div>
              <div>
                <dt>پایان دستی</dt>
                <dd>{number(data.data.terminated_promotions)}</dd>
              </div>
            </dl>
            <p className="muted">زمان بررسی: {date(data.data.as_of)}</p>
            <p className="muted">
              شمارش نسخه‌های انتشار؛ به معنی ظرفیت مصرف یا واجد شرایط بودن مشتری
              نیست.
            </p>
            {hasFinancial ? <div className="mt-4">
              <h3>شواهد مالی تأییدشدهٔ کاتالوگ پویا</h3>
              <dl className="details">
                <div><dt>فروش موفق</dt><dd>{number(m.successful_sales!)}</dd></div>
                <div><dt>مشترک پرداختی فعال (یکتا)</dt><dd>{number(m.active_subscribers!)}</dd></div>
                <div><dt>درآمد ناخالص وصول‌شده</dt><dd>{money(m.gross_captured_rial!)}</dd></div>
                <div><dt>تخفیف ثبت‌شده</dt><dd>{money(m.discounts_rial!)}</dd></div>
              </dl>
              <p className="muted">زمان شواهد مالی: {date(m.financial_as_of)}. کاتالوگ‌های قدیمی در این اعداد نیستند؛ بازپرداخت و درآمد خالص هنوز قابل تأیید نیست.</p>
              {m.breakdown_complete===true&&Array.isArray(m.by_offer)&&m.by_offer.length<=100&&m.by_offer.every(g=>validFinancialGroup(g,false))&&Array.isArray(m.by_revision)&&m.by_revision.length<=100&&m.by_revision.every(g=>validFinancialGroup(g,true)) ? <>
                <h3>تفکیک پیشنهاد</h3>
                <p className="muted">تعداد مشترکان هر پیشنهاد قابل جمع‌زدن به تعداد یکتای کل نیست.</p>
                {m.by_offer.map(g=><dl className="details" key={g.offer_id}><div><dt>پیشنهاد</dt><dd><bdi>{g.offer_id}</bdi></dd></div><div><dt>فروش / مشترک فعال</dt><dd>{number(g.successful_sales)} / {number(g.active_subscribers)}</dd></div><div><dt>ناخالص / تخفیف</dt><dd>{money(g.gross_captured_rial)} / {money(g.discounts_rial)}</dd></div></dl>)}
                <details><summary>تفکیک نسخهٔ تاریخی پیشنهاد</summary>{m.by_revision.map(g=><dl className="details" key={g.offer_id+":"+g.revision}><div><dt>پیشنهاد و نسخه</dt><dd><bdi>{g.offer_id} / {g.revision}</bdi></dd></div><div><dt>فروش / مشترک فعال</dt><dd>{number(g.successful_sales)} / {number(g.active_subscribers)}</dd></div><div><dt>ناخالص / تخفیف</dt><dd>{money(g.gross_captured_rial)} / {money(g.discounts_rial)}</dd></div></dl>)}</details>
              </> : m.successful_sales===0&&m.breakdown_complete===true ? <p>هنوز فروش تأییدشده‌ای در کاتالوگ پویا ثبت نشده است.</p> : <p className="muted">تفکیک کامل پیشنهادها در این نما در دسترس نیست.</p>}
            </div> : <p className="muted">آمار فروش موفق، مشترک فعال، درآمد، تخفیف مصرف‌شده، بازپرداخت و درآمد خالص هنوز قابل تأیید نیست.</p>}
          </>
        )
      )}
    </section>
  );
}
function History({
  target,
  canPromote,
  onClose,
  onTerminate,
}: {
  target: { kind: "offers" | "promotions"; id: string };
  canPromote: boolean;
  onClose: () => void;
  onTerminate: (p: HistoryPage, i: HistoryItem) => void;
}) {
  const page = useCursor();
  const h = useRemote<HistoryPage>(
    `/subscriptions/${target.kind}/${encodeURIComponent(target.id)}/history?cursor=${encodeURIComponent(page.cursor)}`,
  );
  return (
    <section className="detail-panel mt-6">
      <div className="flex justify-between gap-2">
        <h2>
          سابقهٔ نسخه‌ها: <bdi>{target.id}</bdi>
        </h2>
        <Button variant="outline" onClick={onClose}>
          بستن سابقه
        </Button>
      </div>
      {h.loading ? (
        <Loading />
      ) : h.error ? (
        <ErrorState error={h.error} retry={h.refresh} />
      ) : (
        h.data && (
          <>
            <p className="muted">
              وضعیت در {date(h.data.as_of)}؛ نسخهٔ عملیات{" "}
              {number(h.data.version)}
            </p>
            <div className="table-scroll">
              <table className="data-table subscription-table" role="table">
                <thead role="rowgroup">
                  <tr role="row">
                    <th role="columnheader" scope="col">
                      نسخه
                    </th>
                    <th role="columnheader" scope="col">
                      مبلغ پایه
                    </th>
                    <th role="columnheader" scope="col">
                      بازه
                    </th>
                    <th role="columnheader" scope="col">
                      وضعیت
                    </th>
                    <th role="columnheader" scope="col">
                      اقدامات
                    </th>
                  </tr>
                </thead>
                <tbody role="rowgroup">
                  {h.data.items.map((i) => (
                    <tr role="row" key={i.revision}>
                      <td role="cell" data-label="نسخه">
                        {number(i.revision)} / {i.name ?? i.label}
                      </td>
                      <td role="cell" data-label="مبلغ پایه">
                        {money(i.base_price_rial)}
                        {i.payable_rial && (
                          <p>نهایی: {money(i.payable_rial)}</p>
                        )}
                      </td>
                      <td role="cell" data-label="بازه">
                        {date(i.starts_at)} تا{" "}
                        {i.ends_at ? date(i.ends_at) : "بدون پایان"}
                      </td>
                      <td role="cell" data-label="وضعیت">
                        {i.state
                          ? effectiveState(
                              i.state,
                              i.starts_at,
                              i.ends_at,
                              h.data!.as_of,
                            )
                          : i.publication_state === "published"
                            ? i.current
                              ? "نسخهٔ جاری منتشرشده"
                              : "منتشرشدهٔ قبلی"
                            : "پیش‌نویس"}
                      </td>
                      <td role="cell" data-label="اقدامات">
                        {target.kind === "promotions" &&
                          canPromote &&
                          i.state === "published" && (
                            <Button
                              variant="outline"
                              onClick={() => onTerminate(h.data!, i)}
                            >
                              پایان دستی نسخهٔ {number(i.revision)}
                            </Button>
                          )}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
            <Paging p={page} next={h.data.next_cursor} />
          </>
        )
      )}
    </section>
  );
}
function ConfirmChange({
  actor,
  change,
  onSaved,
}: {
  actor: string;
  change: Change;
  onSaved: () => void;
}) {
  const stored = useSyncExternalStore(subscribe, snapshot, () => null);
  const [reason, setReason] = useState(stored?.body.reason ?? ""),
    [code, setCode] = useState(""),
    [error, setError] = useState<unknown>(null);
  const busy = stored?.phase === "running",
    frozen = !!stored,
    uncertain = !!stored?.possiblyCommitted;
  async function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    if (journal?.phase === "running") return;
    if (
      journal &&
      (journal.actor !== actor || journal.generation !== sessionGeneration())
    )
      return;
    const p: Pending = journal ?? {
      actor,
      change,
      key: commandKey(),
      body: { ...change.body, reason: reason.trim() },
      generation: sessionGeneration(),
      phase: "running",
      possiblyCommitted: false,
    };
    updateJournal({ ...p, phase: "running", error: undefined });
    setError(null);
    let started = false;
    try {
      if (code)
        await api("/auth/step-up", {
          method: "POST",
          body: JSON.stringify({ code: latinDigits(code) }),
        });
      if (p.generation !== sessionGeneration())
        throw new ApiError(
          "نشست تغییر کرده است.",
          401,
          "admin.session_changed",
        );
      // Marker contains only opaque receipt locator. If storage is unavailable
      // or holds another unresolved command, do not send a new mutation.
      setRecovery(window.sessionStorage, receiptLocator(p));
      started = true;
      await command(p.change.path, p.body, p.key, p.body.version || undefined);
      clearRecovery(window.sessionStorage, receiptLocator(p));
      updateJournal(null);
      onSaved();
    } catch (e) {
      setError(e);
      const unknown =
        started &&
        (!(e instanceof ApiError) ||
          e.statusCode === 0 ||
          e.statusCode >= 500 ||
          e.code === "idempotency.in_flight" ||
          e.code === "idempotency.key_reused" ||
          e.code === "admin.session_changed" ||
          e.statusCode === 401);
      let possible = p.possiblyCommitted || unknown;
      if (!possible && started) {
        try {
          clearRecovery(window.sessionStorage, receiptLocator(p));
        } catch {
          possible = true;
        }
      }
      const fresh =
        e instanceof ApiError && e.code === "admin.fresh_auth_required";
      updateJournal(
        possible || fresh
          ? {
              ...p,
              phase: possible ? "uncertain" : "fresh",
              possiblyCommitted: possible,
              error: e,
            }
          : null,
      );
    } finally {
      setCode("");
    }
  }
  const shown = stored?.error ?? error;
  return (
    <form className="form-stack" onSubmit={submit}>
      <p className="muted">
        پیش از انتشار مطمئن شوید زمان و قیمت درست هستند. مبلغ از سرور اعتبارسنجی
        می‌شود؛ پرداخت قبلی تغییر نمی‌کند.
      </p>
      {uncertain && (
        <p role="status">
          نتیجهٔ درخواست قبلی نامشخص است. فقط همان درخواست را بررسی کنید؛ عملیات
          جدید نسازید.
        </p>
      )}
      <label>
        دلیل تغییر
        <Textarea
          required
          minLength={8}
          maxLength={500}
          disabled={busy || frozen}
          value={stored?.body.reason ?? reason}
          onChange={(e) => setReason(e.target.value)}
        />
      </label>
      <label>
        کد رمزساز تازه (در صورت نیاز)
        <Input
          dir="ltr"
          inputMode="numeric"
          autoComplete="off"
          maxLength={6}
          disabled={busy}
          value={code}
          onChange={(e) => setCode(e.target.value)}
        />
      </label>
      {shown ? <ErrorState error={shown} /> : null}
      <Button type="submit" disabled={busy}>
        {busy ? "در حال ثبت…" : frozen ? "بررسی همان درخواست" : "تأیید و ثبت"}
      </Button>
    </form>
  );
}
