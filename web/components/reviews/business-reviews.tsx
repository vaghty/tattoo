"use client";
import { useCallback, useEffect, useState } from "react";
import { CustomerAuth } from "@/components/booking/customer-auth";
import { useSession, type SessionAPI } from "@/components/auth/session-provider";
import { useCommand } from "@/components/provider/use-command";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogTitle, DialogTrigger } from "@/components/ui/dialog";
import { RequestState } from "@/components/ui/request-state";
import { createClient, RequestError } from "@/lib/api/client";
import type { BusinessReviewPage, OwnBusinessReview } from "@/lib/api/contract";
import { fa, ReviewFeed, useReviewFeed } from "./feed";

export function BusinessReviews({ username }: { username: string }) {
  const [api] = useState(createClient);
  const path = "/v1/public/businesses/" + encodeURIComponent(username) + "/reviews";
  const feed = useReviewFeed(useCallback((cursor, signal) =>
    api.request<BusinessReviewPage>(path + "?" + new URLSearchParams({ cursor }), { signal }), [api, path]));
  useEffect(() => () => api.dispose(), [api]);
  return <section className="reviews-panel business-panel-inset" aria-labelledby="public-reviews-title">
    <div className="review-top">
      <div><h2 id="public-reviews-title">نظرهای این کسب‌وکار</h2><p className="review-muted">برای ثبت نظر نیازی به رزرو قبلی نیست.</p></div>
      <ReviewDialog username={username} refresh={feed.refresh}/>
    </div>
    <ReviewFeed feed={feed}/>
  </section>;
}

function ReviewDialog({ username, refresh }: { username: string; refresh: () => void }) {
  const [open, setOpen] = useState(false);
  return <Dialog open={open} onOpenChange={setOpen}>
    <DialogTrigger asChild><Button type="button">ثبت نظر</Button></DialogTrigger>
    {open && <CustomerReview username={username} refresh={refresh} close={() => setOpen(false)}/>}
  </Dialog>;
}

function CustomerReview({ username, refresh, close }: { username: string; refresh: () => void; close: () => void }) {
  const { session, profile, status, suspended, error } = useSession("customer");
  useEffect(() => { void session.ensure(); }, [session]);
  return <>
    {profile && status === "authenticated" && !suspended
      ? <ReviewEditor key={profile.id + ":" + username} api={session.api} path={"/v1/customer/businesses/" + encodeURIComponent(username) + "/review"} refresh={refresh} close={close}/>
      : <DialogContent>
        <DialogTitle>ثبت نظر</DialogTitle>
        <DialogDescription>برای ثبت یا مدیریت نظر، شمارهٔ خودت را تأیید کن. شماره‌ات نمایش داده نمی‌شود.</DialogDescription>
        <RequestState pending={status === "unknown" || suspended} error={error} retry={() => void session.ensure(true)}/>
        {status === "anonymous" && !suspended ? <CustomerAuth allowUnnamed onReady={() => void session.ensure(true)}/> : null}
      </DialogContent>}
  </>;
}

function ReviewEditor({ api, path, refresh, close }: { api: SessionAPI; path: string; refresh: () => void; close: () => void }) {
  const [mine, setMine] = useState<OwnBusinessReview | null>(null);
  const [rating, setRating] = useState(0);
  const [text, setText] = useState("");
  const [error, setError] = useState<Error | null>(null);
  const [epoch, setEpoch] = useState(0);
  const [confirm, setConfirm] = useState(false);
  const command = useCommand(api);
  useEffect(() => {
    const ctrl = new AbortController();
    setMine(null); setError(null);
    void api.call<OwnBusinessReview>(path, { signal:ctrl.signal, fresh:true })
      .then(data => { if (!ctrl.signal.aborted) { setMine(data); setRating(data.review?.rating ?? 0); setText(data.review?.comment ?? ""); } })
      .catch(error => { if (!ctrl.signal.aborted && error instanceof Error) setError(error); });
    return () => ctrl.abort();
  }, [path, api, epoch]);
  async function save(method: "PUT"|"DELETE") {
    if (!mine) return;
    if (await command.run(path, { method, version:mine.version, ...(method === "PUT" ? {body:{rating, comment:text}} : {}) })) {
      refresh();
      close();
    }
  }
  const lock = command.busy || command.unknown;
  const stale = command.error instanceof RequestError && command.error.code === "reviews.version_conflict";
  const updateEnabled = mine?.review?.state !== "admin_hidden";
  return <DialogContent className="review-dialog" onEscapeKeyDown={event => { if (lock) event.preventDefault(); }}
    onPointerDownOutside={event => { if (lock) event.preventDefault(); }} onInteractOutside={event => { if (lock) event.preventDefault(); }}>
    <DialogTitle>نظر من</DialogTitle>
    <DialogDescription>امتیاز و متن بدون نام و شماره منتشر می‌شوند.</DialogDescription>
    <RequestState pending={!mine && !error} error={error} retry={() => setEpoch(i => i + 1)}/>
    <RequestState error={command.error} retry={command.unknown ? () => void save("PUT")
      : stale ? () => { command.clear(); setEpoch(i => i + 1); } : undefined}/>
    {mine && updateEnabled ? <form onSubmit={event => { event.preventDefault(); void save("PUT"); }}>
      <fieldset disabled={lock} className="review-rating">
        <legend>امتیاز از ۵ ستاره</legend>
        <div>{[1,2,3,4,5].map(value => <label key={value} data-filled={rating >= value}>
          <input type="radio" name="business-review-rating" value={value} checked={value === rating} onChange={() => setRating(value)} aria-label={fa.format(value) + " ستاره"}/>
          <span aria-hidden="true">★</span>
        </label>)}</div>
      </fieldset>
      <label className="review-field">متن نظر (اختیاری)<textarea rows={4} maxLength={1000} value={text} onChange={event => setText(event.target.value)} disabled={lock}/></label>
      {mine.review?.comment_hidden ? <p className="review-muted">متن نظر توسط کسب‌وکار پنهان شده و ویرایش آن دوباره منتشرش نمی‌کند.</p> : null}
      <div className="review-actions">
        <Button type="submit" disabled={!rating || lock || stale}>{mine.review ? "ذخیرهٔ تغییرات" : "ثبت امتیاز"}</Button>
        {mine.review ? <Button type="button" variant="outline" disabled={lock || stale} onClick={() => setConfirm(true)}>حذف نظر و امتیاز</Button> : null}
      </div>
      {confirm ? <div className="review-confirm">
        <p>نظر و امتیازت از صفحه و میانگین کسب‌وکار برداشته می‌شوند.</p>
        <div className="review-actions">
          <Button type="button" disabled={lock || stale} onClick={() => void save("DELETE")}>تأیید حذف نظر</Button>
          <Button type="button" variant="outline" disabled={lock} onClick={() => setConfirm(false)}>انصراف</Button>
        </div>
      </div> : null}
    </form> : mine ? <p role="status">این نظر توسط مدیریت وقتی از صفحه برداشته شده است.</p> : null}
  </DialogContent>;
}
