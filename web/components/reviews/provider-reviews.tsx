"use client";
import type { ProviderContext } from "@/components/provider/shell";
import { Dialog, DialogContent, DialogDescription, DialogTitle } from "@/components/ui/dialog";
import { ProviderComments } from "./business-comments";

// Keep the focus-trap and review UI out of the profile's initial asset graph.
export function ProviderReviews({ api, onClose, restoreFocus, reviewFromNotice }: {
  api: ProviderContext["api"];
  onClose: () => void;
  restoreFocus: () => void;
  reviewFromNotice?: string;
}) {
  return <Dialog open onOpenChange={open => { if (!open) onClose(); }}>
    <DialogContent className="review-dialog" onCloseAutoFocus={event => {
      event.preventDefault();
      restoreFocus();
    }}>
      <DialogTitle>مدیریت نظرها</DialogTitle>
      <DialogDescription>به‌عنوان کسب‌وکار پاسخ بده یا کامنت نامناسب را پنهان کن. هیچ‌کدام امتیاز مشتری را تغییر نمی‌دهد.</DialogDescription>
      <ProviderComments api={api} reviewFromNotice={reviewFromNotice}/>
    </DialogContent>
  </Dialog>;
}
