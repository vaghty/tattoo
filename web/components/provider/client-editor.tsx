"use client";
import { digits } from '@/lib/setup/fields';
import { useState } from 'react';
import type { ShopClient } from '@/lib/api/contract';
import type { ProviderContext } from './shell';
import { Button } from '@/components/ui/button';
import { RequestState } from '@/components/ui/request-state';
import { Dialog, DialogContent, DialogTitle, DialogDescription } from '@/components/ui/dialog';
import { useCommand } from './use-command';
import { useLeaveGuard } from './use-leave-guard';

export function ClientEditor({ client, api, onClose, onSaved, onRefresh }: {
  client: ShopClient; api: ProviderContext['api']; onClose: () => void; onSaved: () => void; onRefresh: () => void;
}) {
  const [editing, setEditing] = useState(client), [archiveConfirm, setArchiveConfirm] = useState(false);
  const cmd = useCommand(api);
  const dirty = Boolean(editing.id ? JSON.stringify(editing) !== JSON.stringify(client) : editing.name || editing.phone);
  useLeaveGuard(dirty);
  return <Dialog open onOpenChange={open => { if (!open && !cmd.busy && !cmd.unknown && (!dirty || window.confirm('تغییرات مشتری ذخیره نشده است. پنجره بسته شود؟'))) onClose(); }}>
    <DialogContent className="workspace-dialog" allowBackdropClose={!dirty && !archiveConfirm && !cmd.busy && !cmd.unknown} onEscapeKeyDown={e => { if (cmd.busy || cmd.unknown) e.preventDefault(); }}>
      <DialogTitle className="dialog-title">{editing.id ? 'ویرایش مشتری' : 'مشتری تازه'}</DialogTitle>
      <DialogDescription>این شماره برای تماس خودت است؛ ثبت مشتری پیامک یا حساب کاربری ایجاد نمی‌کند.</DialogDescription>
      <RequestState error={cmd.error}/>
      <form onSubmit={async e => { e.preventDefault(); if (cmd.unknown ? await cmd.retry() : await cmd.run('/v1/provider/clients', { method: 'POST', body: { ...editing, phone: digits(editing.phone) }, version: editing.id ? editing.version : undefined })) onSaved(); }}>
        <fieldset disabled={cmd.busy || cmd.unknown}>
          <label>نام مشتری<input dir="auto" required maxLength={100} autoComplete="off" value={editing.name} onChange={e => setEditing({ ...editing, name: e.target.value })}/></label>
          <label>شمارهٔ مشتری<input type="tel" required maxLength={32} dir="ltr" autoComplete="off" value={editing.phone} onChange={e => setEditing({ ...editing, phone: e.target.value })}/></label>
          {client.archived ? <label className="toggle-label"><input type="checkbox" checked={!editing.archived} onChange={e => setEditing({ ...editing, archived: !e.target.checked })}/>بازگرداندن از بایگانی</label> : null}
        </fieldset>
        <Button type="submit" loading={cmd.busy} disabled={cmd.busy}>{cmd.busy ? 'در حال ذخیره…' : cmd.unknown ? 'بررسی نتیجهٔ همان درخواست' : 'ذخیرهٔ مشتری'}</Button>
        {editing.id && !editing.archived && !cmd.unknown ? <Button type="button" variant="outline" disabled={cmd.busy} onClick={() => setArchiveConfirm(true)}>بایگانی مشتری</Button> : null}
        {archiveConfirm && !cmd.unknown ? <div className="delete-confirm"><p>مشتری از انتخاب نوبت تازه کنار می‌رود؛ نوبت‌های قبلی حفظ می‌شوند.</p><Button type="button" disabled={cmd.busy} onClick={async () => { if (await cmd.run(`/v1/provider/clients/${editing.id}`, { method: 'DELETE', version: editing.version })) onSaved(); }}>تأیید بایگانی مشتری</Button></div> : null}
        {cmd.error && !cmd.unknown ? <><Button type="button" variant="outline" onClick={onRefresh}>خواندن نسخهٔ تازه</Button><p className="field-note">در صورت تغییر اطلاعات در صفحهٔ دیگر، پنجره را ببند و فهرست را تازه کن.</p></> : null}
      </form>
    </DialogContent>
  </Dialog>;
}
