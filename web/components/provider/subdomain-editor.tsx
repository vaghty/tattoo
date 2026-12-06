"use client";

import { useEffect, useId, useRef, useState } from 'react';
import { Copy, ExternalLink, Globe } from 'lucide-react';
import Link from 'next/link';
import { Button } from '@/components/ui/button';
import { RequestState } from '@/components/ui/request-state';
import { commandKey, RequestError, type Options } from '@/lib/api/client';
import type { ProviderSubdomain, ProviderSubdomainAvailability, ProviderSubdomainClaim, ProviderSubdomainToggle, Workspace } from '@/lib/api/contract';
import { getPublicSite, trustedTenantProfileURL, validSiteUsername } from '@/lib/public-site';
import type { ProviderContext } from './shell';
import { useLeaveGuard } from './use-leave-guard';
import './subdomain-editor.css';

const path = '/v1/provider/workspace/subdomain';
type Check =
  | { name: string; version: number; result: ProviderSubdomainAvailability }
  | { name: string; version: number; error: Error };

function readableError(reason: unknown): Error {
  if (reason instanceof Error && reason.name !== 'AbortError') return reason;
  return new Error('نتیجهٔ درخواست مشخص نیست. همان درخواست را دوباره بررسی کن.');
}

function expiryDate(value?: string): string | undefined {
  if (!value) return;
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? undefined : date.toLocaleDateString('fa-IR', { timeZone: 'Asia/Tehran' });
}

export function SubdomainEditor({ ctx }: { ctx: ProviderContext }) {
  // Opening the settings is a read. No request fires merely from visiting the profile.
  const [opened, setOpened] = useState(false);
  const panel = useRef<HTMLDetailsElement>(null);
  useEffect(() => {
    function revealFromLink() {
      if (location.hash === '#custom-subdomain' && panel.current) panel.current.open = true;
    }
    revealFromLink();
    window.addEventListener('hashchange', revealFromLink);
    return () => window.removeEventListener('hashchange', revealFromLink);
  }, []);
  return <details id="custom-subdomain" ref={panel} className="subdomain-card" dir="rtl"
    onToggle={event => { if (event.currentTarget.open) setOpened(true); }}>
    <summary className="subdomain-summary">
      <Globe size={20} aria-hidden="true"/>
      <span>زیردامنهٔ اختصاصی</span>
      <span className="subdomain-pro" dir="ltr">PRO</span>
    </summary>
    {opened ? <SubdomainForm ctx={ctx}/> : null}
  </details>;
}

function SubdomainForm({ ctx }: { ctx: ProviderContext }) {
  const { api, workspace, setWorkspace } = ctx;
  const inputID = useId();
  const helpID = useId();
  const feedbackID = useId();
  const [status, setStatus] = useState<ProviderSubdomain | null>(null);
  const [value, setValue] = useState('');
  const [readRetry, setReadRetry] = useState(0);
  const [checkRetry, setCheckRetry] = useState(0);
  const [loading, setLoading] = useState(true);
  const [readError, setReadError] = useState<Error | null>(null);
  const [check, setCheck] = useState<Check | null>(null);
  const [saveError, setSaveError] = useState<Error | null>(null);
  const [syncError, setSyncError] = useState<Error | null>(null);
  const [copyError, setCopyError] = useState<Error | null>(null);
  const [copied, setCopied] = useState(false);
  const [note, setNote] = useState('');
  const [saving, setSaving] = useState(false);
  const [uncertain, setUncertain] = useState(false);
  const [needsRefresh, setNeedsRefresh] = useState(false);
  const lock = useRef(false);
  const mounted = useRef(false);
  const attempt = useRef<Options | null>(null);
  const workspaceVersion = useRef(workspace.version);
  useEffect(() => { workspaceVersion.current = workspace.version; }, [workspace.version]);
  useEffect(() => {
    mounted.current = true;
    return () => { mounted.current = false; };
  }, []);

  useEffect(() => {
    const controller = new AbortController();
    setLoading(true);
    setReadError(null);
    void api.call<ProviderSubdomain>(path, { fresh: true, signal: controller.signal }).then(next => {
      if (controller.signal.aborted) return;
      setStatus(next);
      setValue(next.subdomain ?? '');
      setCheck(null);
      setSaveError(null);
      setNeedsRefresh(false);
    }).catch(reason => {
      if (!controller.signal.aborted) setReadError(readableError(reason));
    }).finally(() => {
      if (!controller.signal.aborted) setLoading(false);
    });
    return () => controller.abort();
  }, [api, readRetry]);

  const name = value.trim().toLowerCase();
  const eligible = status?.eligible === true;
  const savedName = status?.subdomain ?? '';
  const version = status?.version ?? 0;
  const changed = name !== savedName;
  const valid = validSiteUsername(name);
  const checking = eligible && changed && valid && !loading && !readError && !needsRefresh;
  useLeaveGuard(eligible && (changed || saving || uncertain));

  useEffect(() => {
    if (!checking) return;
    const controller = new AbortController();
    const timer = setTimeout(() => {
      void api.call<ProviderSubdomainAvailability>(path + '/availability?name=' + encodeURIComponent(name), {
        signal: controller.signal,
        fresh: true,
      }).then(result => {
        if (controller.signal.aborted) return;
        if (result.name !== name) throw new Error('پاسخ بررسی این نام معتبر نیست. دوباره تلاش کن.');
        setCheck({ name, version, result });
      }).catch(reason => {
        if (!controller.signal.aborted) setCheck({ name, version, error: readableError(reason) });
      });
    }, 375);
    return () => { clearTimeout(timer); controller.abort(); };
  }, [api, name, version, checking, checkRetry]);

  // Even before effect cleanup has run, a result for another input or version is inert.
  const currentCheck = checking && check?.name === name && check.version === version ? check : null;
  const result = currentCheck && 'result' in currentCheck ? currentCheck.result : undefined;
  const available = !!(result?.valid && result.available && result.eligible);
  const inputsLocked = loading || !!readError || saving || uncertain || needsRefresh;
  const canActivate = eligible && (changed ? available : !!savedName && !status?.enabled);
  const expiry = expiryDate(status?.expires_at);
  const activeURL = status?.active ? trustedTenantProfileURL(status.url, status.subdomain) : undefined;
  const suffix = getPublicSite()?.tenant_base_domain ?? 'vaghty.com';

  async function syncWorkspace() {
    setSyncError(null);
    try {
      const next = await api.call<Workspace>('/v1/provider/workspace', { fresh: true });
      if (mounted.current && next.id === workspace.id && next.version >= workspaceVersion.current) {
        workspaceVersion.current = next.version;
        setWorkspace(next);
      }
    } catch (reason) {
      if (mounted.current) setSyncError(readableError(reason));
    }
  }

  async function save(enabled: boolean, retry = false) {
    if (lock.current || (retry ? !attempt.current : inputsLocked || !eligible)) return;
    if (!retry && (enabled ? !canActivate : !status?.enabled || changed)) return;

    const body: ProviderSubdomainClaim | ProviderSubdomainToggle = changed ? { subdomain: name, enabled } : { enabled };
    const options: Options = attempt.current ?? {
      method: changed ? 'PUT' : 'PATCH',
      body,
      key: commandKey(),
      version,
    };
    attempt.current = options;
    lock.current = true;
    setSaving(true);
    setSaveError(null);
    setNote('');
    setCopyError(null);
    setCopied(false);
    try {
      const next = await api.call<ProviderSubdomain>(path, options);
      attempt.current = null;
      if (!mounted.current) return;
      setStatus(next);
      setValue(next.subdomain ?? '');
      setCheck(null);
      setUncertain(false);
      setNote(next.active ? 'زیردامنهٔ اختصاصی فعال است.' : next.enabled ? 'تنظیم فعال‌سازی ذخیره شد.' : 'زیردامنه غیرفعال شد و نام آن برای تو محفوظ است.');
      await syncWorkspace();
    } catch (reason) {
      const unknown = !(reason instanceof RequestError) || reason.outcomeUnknown || reason.code === 'command.in_flight';
      if (!unknown) attempt.current = null;
      if (!mounted.current) return;
      setUncertain(unknown);
      setSaveError(readableError(reason));
      if (reason instanceof RequestError && (reason.status === 412 || reason.code === 'workspace.stale' || reason.code === 'subdomain.pro_required')) {
        setNeedsRefresh(true);
      }
      if (reason instanceof RequestError && reason.code === 'subdomain.taken') {
        setCheck({ name, version, result: { name, valid: true, available: false, eligible: true } });
      }
    } finally {
      lock.current = false;
      if (mounted.current) setSaving(false);
    }
  }

  async function copy() {
    if (!activeURL) return;
    setCopyError(null);
    try {
      await navigator.clipboard.writeText(activeURL);
      setCopied(true);
    } catch {
      setCopyError(new Error('کپی انجام نشد. آدرس را انتخاب و دستی کپی کن.'));
    }
  }

  return <div className="subdomain-form">
    <p>یک نام برای آدرس اختصاصی کسب‌وکارت انتخاب کن. نام کاربری و لینک اصلی صفحه تغییر نمی‌کنند.</p>
    <RequestState pending={loading} error={readError} retry={() => setReadRetry(value => value + 1)}/>
    {!loading && status && !readError ? <>
      {expiry ? <p className="field-note">تاریخ پایان اشتراک پرو: {expiry}</p> : null}
      {!eligible ? <>
        <p>انتخاب و مدیریت زیردامنه به اشتراک فعال پرو نیاز دارد. {savedName ? 'نام ثبت‌شده برای تو محفوظ است.' : ''}</p>
        <Button type="button" asChild variant="outline"><Link href="/provider/subscription/">مشاهدهٔ اشتراک پرو</Link></Button>
      </> : <form onSubmit={event => { event.preventDefault(); void save(true); }}>
        <label htmlFor={inputID}>نام زیردامنه</label>
        <div className="subdomain-input" dir="ltr">
          <input id={inputID} value={value} onChange={event => {
            setValue(event.target.value);
            setCheck(null);
            setSaveError(null);
            setNote('');
          }} placeholder="raha" spellCheck={false} autoCapitalize="none" autoCorrect="off" autoComplete="off"
            maxLength={30} disabled={inputsLocked} aria-invalid={Boolean(name && changed && !valid)}
            aria-describedby={helpID + ' ' + feedbackID}/>
          <bdi>.{suffix}</bdi>
        </div>
        <p id={helpID} className="field-note">۳ تا ۳۰ حرف انگلیسی، عدد یا خط تیره؛ با حرف شروع و با حرف یا عدد تمام شود.</p>
        <div id={feedbackID} aria-live="polite">
          {name && changed && !valid ? <p>این نام معتبر نیست یا برای وقتی رزرو شده است.</p> : null}
          {checking && !currentCheck ? <p>در حال بررسی آزاد بودن نام…</p> : null}
          {result ? <p>{!result.eligible ? 'اشتراک پرو دیگر فعال نیست.' : !result.valid ? 'این نام معتبر نیست یا رزرو شده است.' :
            result.reason === 'subdomain.cooldown' ? 'نام زیردامنه را روزی یک بار می‌توانی تغییر بدهی.' :
            available ? 'این نام آزاد است؛ فقط پس از ثبت برای تو محفوظ می‌شود.' : 'این نام در دسترس نیست.'}</p> : null}
        </div>
        {currentCheck && 'error' in currentCheck ? <RequestState error={currentCheck.error} retry={() => {
          setCheck(null); setCheckRetry(value => value + 1);
        }}/> : null}
        {!status.available_on_platform ? <p className="field-note">زیردامنه هنوز روی دامنهٔ عمومی فعال نیست. می‌توانی نام را از حالا ثبت کنی.</p>
          : !status.published ? <p className="field-note">زیردامنه بعد از انتشار صفحه در دسترس مشتری‌ها قرار می‌گیرد.</p> : null}
        <div className="action-row">
          {!uncertain ? <Button type="submit" disabled={inputsLocked || !canActivate} loading={saving}>
            {changed && savedName ? 'تغییر و فعال‌سازی' : 'فعال‌سازی زیردامنه'}
          </Button> : null}
          {status.enabled ? <Button type="button" variant="outline" disabled={inputsLocked || changed} onClick={() => void save(false)}>غیرفعال‌سازی</Button> : null}
          {changed && !inputsLocked ? <Button type="button" variant="ghost" onClick={() => { setValue(savedName); setCheck(null); setSaveError(null); }}>انصراف از تغییر نام</Button> : null}
          {needsRefresh ? <Button type="button" variant="outline" onClick={() => setReadRetry(value => value + 1)}>خواندن وضعیت تازه</Button> : null}
          {uncertain ? <Button type="button" variant="outline" loading={saving} onClick={() => void save(false, true)}>بررسی نتیجهٔ درخواست</Button> : null}
        </div>
      </form>}
      {savedName ? <p>نام ثبت‌شده: <bdi dir="ltr">{savedName}.{suffix}</bdi> · {status.active ? 'فعال' : !eligible ? 'غیرفعال تا تمدید پرو' : status.enabled ? 'در انتظار فعال شدن' : 'غیرفعال'}</p> : null}
      {activeURL ? <div className="subdomain-live">
        <a href={activeURL} dir="ltr" target="_blank" rel="noopener noreferrer">{activeURL}<ExternalLink size={16} aria-hidden="true"/></a>
        <Button type="button" variant="outline" onClick={() => void copy()}><Copy size={16} aria-hidden="true"/>{copied ? 'کپی شد' : 'کپی لینک اختصاصی'}</Button>
      </div> : null}
    </> : null}
    <RequestState error={saveError}/>
    <RequestState error={syncError} retry={() => void syncWorkspace()}/>
    <RequestState error={copyError}/>
    <p className="field-note" role="status">{note}</p>
  </div>;
}
