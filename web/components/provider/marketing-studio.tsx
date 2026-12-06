"use client";
import { useEffect, useMemo, useRef, useState } from 'react';
import { Button } from '@/components/ui/button';
import { bookingQR } from '@/lib/share-kit';
import { asImage, defaultMessage, goalTitle, marketingTargets, printPDF, renderMarketingArtwork, safeFilename, themeKeys, themes, type Artwork, type ArtworkFormat, type Destination, type Theme } from '@/lib/marketing-kit';
import './marketing-studio.css';

interface Props { profile: string; username: string; name: string; address: string }
type Format = 'mobile' | ArtworkFormat;
type QR = Awaited<ReturnType<typeof bookingQR>>;
function saveFile(file: Blob, name: string) {
  const local = URL.createObjectURL(file), a = document.createElement('a');
  a.href = local; a.download = name; document.body.append(a); a.click(); a.remove();
  // Safari can consume the blob after returning from the click handler.
  window.setTimeout(() => URL.revokeObjectURL(local), 60_000);
}

export function MarketingStudio({ profile, username, name, address }: Props) {
  const [format, setFormat] = useState<Format>('mobile'), [target, setTarget] = useState<Destination>('profile');
  const [theme, setTheme] = useState<Theme>('ribbon'), [message, setMessage] = useState('');
  const [showAddress, setShowAddress] = useState(true), [retry, setRetry] = useState(0);
  const [qr, setQR] = useState<{ url: string; value: QR } | null>(null);
  const [finished, setFinished] = useState<{ key: string; result: Artwork } | null>(null);
  const [error, setError] = useState(''), [notice, setNotice] = useState(''), [busy, setBusy] = useState(false);
  const preview = useRef<HTMLDivElement>(null), revision = useRef(0);
  const targets = useMemo(() => marketingTargets(profile, username), [profile, username]);
  const url = targets[target];
  const printAddress = showAddress ? address : '';
  const signature = JSON.stringify([profile, username, name, printAddress, target, format, theme, message, retry]);
  const currentQR = qr?.url === url ? qr.value : null;
  const currentArt = finished?.key === signature ? finished.result : null;

  useEffect(() => {
    let alive = true; setError('');
    bookingQR(url).then(value => alive && setQR({ url, value }), () => alive && setError('ساخت کد ممکن نشد. دوباره تلاش کن.'));
    return () => { alive = false; };
  }, [url, retry]);
  useEffect(() => {
    const run = ++revision.current; setError(''); setNotice('');
    const pane = preview.current; pane?.replaceChildren();
    setFinished(null);
    if (!currentQR || format === 'mobile') return;
    const timer = window.setTimeout(async () => {
      try {
        const result = await renderMarketingArtwork({ destination: target, name, address: printAddress, message, url, theme, format, qr: currentQR });
        if (run !== revision.current) return;
        result.canvas.setAttribute('role','img');
        result.canvas.setAttribute('aria-label', `پیش‌نمایش ${format === 'print' ? 'پوستر' : 'استوری'}: ${name}، ${goalTitle(target)}`);
        pane?.replaceChildren(result.canvas);
        setFinished({ key: signature, result });
      } catch {
        if (run === revision.current) setError('قالب بارگیری نشد. اتصال را بررسی کن و دوباره بساز.');
      }
    }, 140);
    return () => { ++revision.current; clearTimeout(timer); };
  }, [currentQR, target, format, name, message, printAddress, theme, url, signature]);
  async function download() {
    if (!currentArt || busy || format === 'mobile') return;
    const run = revision.current; setBusy(true); setError('');
    try {
      const file = format === 'print' ? await printPDF(currentArt) : await asImage(currentArt.canvas);
      if (run !== revision.current) return;
      saveFile(file, safeFilename(username, theme, target, format)); setNotice('فایل برای دریافت آماده شد.');
    } catch { if (run === revision.current) setError('دریافت فایل انجام نشد. دوباره تلاش کن.'); }
    finally { setBusy(false); }
  }
  async function copy() {
    try { await navigator.clipboard.writeText(url); setNotice('لینک مقصد کپی شد.'); }
    catch { setNotice('کپی خودکار ممکن نشد؛ لینک بالا را انتخاب و کپی کن.'); }
  }
  return <section className="marketing-studio" aria-label="استودیوی تبلیغات وقتی" dir="rtl">
    <div><small>VAGHTY STUDIO</small><h3>استودیوی تبلیغات وقتی</h3><p>برای صفحهٔ کسب‌وکارت کد بساز، پوستر چاپ کن یا تصویر استوری بگیر. اطلاعات روی همین دستگاه به قالب اضافه می‌شود.</p></div>
    <fieldset><legend>مشتری بعد از اسکن کجا برود؟</legend><div className="studio-choices">
      {(['profile','booking'] as const).map(v => <button type="button" key={v} aria-pressed={target === v} onClick={() => setTarget(v)}>{goalTitle(v)}</button>)}
    </div></fieldset>
    <label>لینک مقصد<input readOnly dir="ltr" value={url} onFocus={e => e.currentTarget.select()}/></label>
    <fieldset><legend>نوع خروجی</legend><div className="studio-choices">
      {([['mobile','کد روی موبایل'],['print','پوستر چاپی A5'],['story','استوری اینستاگرام']] as const).map(([v, title]) =>
        <button type="button" key={v} aria-pressed={format === v} onClick={() => setFormat(v)}>{title}</button>)}
    </div></fieldset>
    {format === 'mobile' ? <div className="studio-mobile-qr">
      {currentQR ? <img alt={`کد اسکن ${goalTitle(target)}`} width={320} height={320} src={'data:image/svg+xml;charset=utf-8,' + encodeURIComponent(currentQR.svg)}/> : <p role="status">در حال ساخت کد…</p>}
      <strong>{name}</strong><p>{goalTitle(target)} با دوربین گوشی</p>
    </div> : <>
      <fieldset><legend>طرح {format === 'print' ? 'پوستر' : 'استوری'}</legend><div className="studio-choices">
        {themeKeys.map(k => <button type="button" aria-pressed={theme === k} key={k} onClick={() => setTheme(k)}><i aria-hidden="true" style={{ backgroundColor: themes[k].accent }}/>{themes[k].title}</button>)}
      </div></fieldset>
      <label>پیام تبلیغاتی<textarea rows={2} maxLength={96} value={message} placeholder={defaultMessage(target)} onChange={e => setMessage(e.target.value)}/><span>اگر خالی بماند، پیام پیشنهادی نمایش داده می‌شود. متن بلند در پیش‌نمایش کوتاه می‌شود.</span></label>
      {address && <label className="studio-address"><input type="checkbox" checked={showAddress} onChange={e => setShowAddress(e.target.checked)}/>نمایش نشانی کسب‌وکار: {address}</label>}
      <div className={'studio-preview ' + format} ref={preview} aria-busy={!currentArt && !error}/>
      {!currentArt && !error && <p role="status">در حال آماده‌کردن پیش‌نمایش…</p>}
      {format === 'print' ? <p>یک صفحهٔ A5 عمودی. در تنظیمات چاپ اندازهٔ واقعی را انتخاب کن و یک نمونه را اسکن کن.</p>
        : <p>تصویر ۱۰۸۰ × ۱۹۲۰ پیکسل است. لینک داخل عکس قابل لمس نیست؛ لینک مقصد را در استیکر لینک اینستاگرام هم قرار بده.</p>}
      <Button type="button" onClick={() => void download()} disabled={!currentArt || busy}>{format === 'print' ? 'دریافت PDF چاپی' : 'دریافت تصویر استوری'}</Button>
    </>}
    <Button type="button" variant="outline" onClick={() => void copy()}>کپی لینک مقصد</Button>
    {error && <div role="alert">{error} <button type="button" onClick={() => setRetry(i=>i+1)}>تلاش دوباره</button></div>}
    {notice && <p role="status">{notice}</p>}
  </section>;
}
