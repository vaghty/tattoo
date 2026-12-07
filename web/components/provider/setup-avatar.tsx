"use client";

import { useEffect, useRef, useState } from 'react';
import { Button } from '@/components/ui/button';
import { Dialog, DialogContent, DialogDescription, DialogTitle } from '@/components/ui/dialog';
import { RequestState } from '@/components/ui/request-state';
import type { MediaFeed, ShopService } from '@/lib/api/contract';
import { ProfileEditor } from './profile-editor';
import type { ProviderContext } from './shell';

// This component mounts only after an explicit click for a saved workspace.
export function SetupBusinessPhoto({ api, services, onClose, onSaved, restoreFocus }: {
  api: ProviderContext['api'];
  services: ShopService[];
  onClose: () => void;
  onSaved: () => void;
  restoreFocus: () => void;
}) {
  const [feed, setFeed] = useState<MediaFeed | null>(null);
  const [error, setError] = useState<Error | null>(null);
  const [attempt, setAttempt] = useState(0);
  const [refreshed, setRefreshed] = useState(false);
  const handedOff = useRef(false);

  useEffect(() => {
    const controller = new AbortController();
    void api.call<MediaFeed>('/v1/provider/content', { fresh: true, signal: controller.signal }).then(value => {
      if (controller.signal.aborted) return;
      if (!value || !Number.isSafeInteger(value.version) || typeof value.avatar_media_id !== 'string' || !Array.isArray(value.items)) {
        throw new Error('اطلاعات عکس دریافت نشد. دوباره تلاش کن.');
      }
      handedOff.current = true;
      setFeed(value);
    }).catch(reason => {
      if (controller.signal.aborted) return;
      const fallback = new Error('اطلاعات عکس دریافت نشد. دوباره تلاش کن.');
      setError(reason instanceof Error && reason.name !== 'AbortError' ? reason : fallback);
    });
    return () => controller.abort();
  }, [api, attempt]);

  function reload() {
    handedOff.current = false;
    setFeed(null);
    setError(null);
    setAttempt(value => value + 1);
  }

  if (feed) return <ProfileEditor api={api} feed={feed} services={services} edit={{ kind: 'avatar', item: null }}
    confirmPhoto onSaved={onSaved} restoreFocus={restoreFocus}
    onClose={refresh => { if (refresh) { setRefreshed(true); reload(); } else onClose(); }}/>;

  return <Dialog open onOpenChange={open => { if (!open) onClose(); }}>
    <DialogContent className="workspace-dialog" onCloseAutoFocus={event => {
      event.preventDefault();
      if (!handedOff.current) restoreFocus();
    }}>
      <DialogTitle>عکس کسب‌وکار (اختیاری)</DialogTitle>
      <DialogDescription>می‌توانی بدون انتخاب عکس به آماده‌سازی صفحه ادامه بدهی.</DialogDescription>
      {refreshed ? <p className="field-note">در حال خواندن نسخهٔ تازهٔ عکس هستی.</p> : null}
      <RequestState pending={!error} error={error} retry={reload}/>
      <Button type="button" variant="outline" onClick={onClose}>بعداً</Button>
    </DialogContent>
  </Dialog>;
}
