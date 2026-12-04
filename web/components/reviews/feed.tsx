"use client";
import { useCallback, useEffect, useState } from "react";
import { Star } from "lucide-react";
import { Button } from "@/components/ui/button";
import { RequestState } from "@/components/ui/request-state";
import type { BusinessReview, BusinessReviewPage } from "@/lib/api/contract";
import "./reviews.css";

export const fa = new Intl.NumberFormat("fa-IR");
const average = new Intl.NumberFormat("fa-IR", { maximumFractionDigits: 1 });
const date = new Intl.DateTimeFormat("fa-IR", { dateStyle: "medium", timeZone: "Asia/Tehran" });
type ReadPage = (cursor: string, signal: AbortSignal) => Promise<BusinessReviewPage>;

export function useReviewFeed(read: ReadPage) {
  const [page, setPage] = useState<BusinessReviewPage | null>(null);
  const [cursor, setCursor] = useState("");
  const [epoch, setEpoch] = useState(0);
  const [pending, setPending] = useState(true);
  const [error, setError] = useState<Error | null>(null);
  const refresh = useCallback(() => { setCursor(""); setEpoch(i => i + 1); }, []);
  const retry = useCallback(() => setEpoch(i => i + 1), []);
  useEffect(() => {
    const controller = new AbortController();
    setPending(true); setError(null);
    void read(cursor, controller.signal).then(result => {
      if (!controller.signal.aborted) setPage(result);
    }).catch(error => {
      if (!controller.signal.aborted && error instanceof Error) setError(error);
    }).finally(() => { if (!controller.signal.aborted) setPending(false); });
    return () => controller.abort();
  }, [read, cursor, epoch]);
  return { page, pending, error, retry, refresh, cursor, setCursor };
}

export function ReviewFeed({ feed, actions }: { feed: ReturnType<typeof useReviewFeed>; actions?: (item: BusinessReview) => React.ReactNode }) {
  const { page, pending, error, retry, cursor, setCursor } = feed;
  return <>
    <RequestState pending={pending} error={error} retry={retry}/>
    {page && !pending && !error ? <>
      {page.count ? <div className="review-summary"><Star size={24} aria-hidden="true"/><strong>{average.format(page.average)} از ۵</strong><span>بر پایهٔ {fa.format(page.count)} امتیاز</span></div>
        : <p className="review-empty">هنوز امتیازی ثبت نشده. می‌تونی اولین نفر باشی.</p>}
      <div className="review-items">{page.items.map(item => <article key={item.id} className="review-item">
        <div className="review-top">
          <strong aria-label={fa.format(item.rating) + " از ۵ ستاره"}><span aria-hidden="true">★</span> {fa.format(item.rating)} از ۵</strong>
          <time dateTime={item.created_at}>{date.format(new Date(item.created_at))}</time>
        </div>
        {item.verified_booking ? <small className="review-badge">نوبت تأییدشده</small> : null}
        {item.comment_hidden ? <p className="review-muted">متن این نظر پنهان شده است. امتیاز همچنان شمرده می‌شود.</p>
         : item.comment ? <p className="review-comment" dir="auto">{item.comment}</p> : <p className="review-muted">بدون متن</p>}
        {actions?.(item)}
      </article>)}</div>
      {(cursor || page.next_cursor) ? <nav className="review-actions" aria-label="صفحه‌های نظرها">
        {cursor && <Button variant="outline" type="button" onClick={() => setCursor("")}>تازه‌ترین نظرها</Button>}
        {page.next_cursor && <Button variant="outline" type="button" onClick={() => setCursor(page.next_cursor)}>نظرهای قدیمی‌تر</Button>}
      </nav> : null}
    </> : null}
  </>;
}
