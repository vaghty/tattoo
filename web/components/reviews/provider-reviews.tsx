"use client";
import { useCallback, useState } from "react";
import type { ProviderContext } from "@/components/provider/shell";
import { useCommand } from "@/components/provider/use-command";
import { Button } from "@/components/ui/button";
import { DialogContent, DialogDescription, DialogTitle } from "@/components/ui/dialog";
import { RequestState } from "@/components/ui/request-state";
import type { BusinessReview, BusinessReviewPage } from "@/lib/api/contract";
import { RequestError } from "@/lib/api/client";
import { ReviewFeed, useReviewFeed } from "./feed";

export function ProviderReviews({ api }: { api: ProviderContext["api"] }) {
  const feed = useReviewFeed(useCallback((cursor, signal) =>
    api.call<BusinessReviewPage>("/v1/provider/reviews?" + new URLSearchParams({ cursor }), { signal, fresh:true }), [api]));
  const [selected, setSelected] = useState<BusinessReview | null>(null);
  const [reason, setReason] = useState("");
  const [notice, setNotice] = useState("");
  const { run, busy, unknown, error, clear } = useCommand(api);
  const locked = busy || unknown;
  const stale = error instanceof RequestError && error.code === "reviews.version_conflict";
  async function hide() {
    if (!selected?.version) return;
    if (await run("/v1/provider/reviews/" + encodeURIComponent(selected.id) + "/hide", {
      method:"POST", version:selected.version, body:{reason:reason.trim()},
    })) {
      setSelected(null); setReason(""); setNotice("متن پنهان شد. امتیاز باقی ماند."); feed.refresh();
    }
  }
  return <DialogContent className="review-dialog"
    onEscapeKeyDown={event => { if (locked) event.preventDefault(); }}
    onPointerDownOutside={event => { if (locked) event.preventDefault(); }}>
    <DialogTitle>مدیریت نظرها</DialogTitle>
    <DialogDescription>می‌توانی متن نامناسب را پنهان کنی. امتیاز مشتری در میانگین باقی می‌ماند.</DialogDescription>
    {notice ? <p role="status">{notice}</p> : null}
    <ReviewFeed feed={feed} actions={item => item.comment && !item.comment_hidden
      ? <Button type="button" variant="outline" disabled={locked} onClick={() => {clear();setSelected(item);setReason("");setNotice("");}}>پنهان‌کردن متن</Button>
      : null}/>
    {selected ? <form className="review-confirm" onSubmit={event => { event.preventDefault(); void hide(); }}>
      <p className="review-comment" dir="auto">{selected.comment}</p>
      <label className="review-field">دلیل پنهان‌کردن متن<textarea autoFocus required rows={2} minLength={8} maxLength={500}
        value={reason} onChange={event => setReason(event.target.value)} disabled={locked}/></label>
      <RequestState error={error} retry={unknown ? () => void hide() : stale ? () => {clear();setSelected(null);feed.refresh();} : undefined}/>
      <div className="review-actions">
        <Button type="submit" disabled={reason.trim().length < 8 || locked || stale}>تأیید پنهان‌کردن</Button>
        <Button type="button" variant="outline" disabled={locked} onClick={() => {clear();setSelected(null);}}>انصراف</Button>
      </div>
    </form> : null}
  </DialogContent>;
}
