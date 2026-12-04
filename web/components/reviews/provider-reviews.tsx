"use client";
import type { ProviderContext } from "@/components/provider/shell";
import { DialogContent, DialogDescription, DialogTitle } from "@/components/ui/dialog";
import { ProviderComments } from "./business-comments";

export function ProviderReviews({ api, reviewFromNotice }: { api: ProviderContext["api"]; reviewFromNotice?: string }) {
  return <DialogContent className="review-dialog">
    <DialogTitle>مدیریت نظرها</DialogTitle>
    <DialogDescription>به‌عنوان کسب‌وکار پاسخ بده یا کامنت نامناسب را پنهان کن. هیچ‌کدام امتیاز مشتری را تغییر نمی‌دهد.</DialogDescription>
    <ProviderComments api={api} reviewFromNotice={reviewFromNotice}/>
  </DialogContent>;
}
