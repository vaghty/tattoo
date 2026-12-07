"use client";

import './landing.css';
import { useEffect, useRef, useState, type KeyboardEvent } from 'react';
import { ArrowLeft, CalendarDays, Check, ChevronLeft, ChevronRight, Clock3, Grid3X3, Info, MapPin, Plus, RotateCcw, Scissors, Share2 } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Dialog, DialogContent, DialogDescription, DialogTitle } from '@/components/ui/dialog';
import { SamplePhoto } from './marketing/sample-photo';
import { StartLink } from './marketing/session-actions';
import { availableSlots, clock, demoBusiness, fa, posts, quote, services, stories, toman, type DemoPhoto } from '@/lib/demo';
import { cn } from '@/lib/utils';

const tabs = [
  { key: 'posts', label: 'نمونه‌کار', Icon: Grid3X3 },
  { key: 'services', label: 'خدمات', Icon: Scissors },
  { key: 'calendar', label: 'تقویم', Icon: CalendarDays },
  { key: 'about', label: 'درباره', Icon: Info },
] as const;
type View = typeof tabs[number]['key'];
type Media = { photo: DemoPhoto; kind: 'post' | 'story' };

export function ProductDemo() {
  const [view, setView] = useState<View>('posts');
  const [selected, setSelected] = useState(['hair']);
  const [day, setDay] = useState(0), [slot, setSlot] = useState<number | null>(null);
  const [checkout, setCheckout] = useState(false), [completed, setCompleted] = useState(false);
  const [media, setMedia] = useState<Media | null>(null), [imageAttempt, setImageAttempt] = useState(0);
  const [copyStatus, setCopyStatus] = useState('');
  const mediaOpener = useRef<HTMLElement | null>(null);
  const reviewOpener = useRef<HTMLElement | null>(null);
  const mediaDestination = useRef<View | null>(null);
  const reviewDestination = useRef<View | null>(null);
  const reviewPanel = useRef<HTMLDivElement>(null);
  useEffect(() => {
    // Completion replaces the focused confirmation button.
    if (checkout && completed) reviewPanel.current?.focus({ preventScroll: true });
  }, [checkout, completed]);
  const chosen = services.filter(service => selected.includes(service.id));
  const summary = quote(chosen), slots = availableSlots(summary.minutes, day);
  const mediaItems = media?.kind === 'story' ? stories : posts;
  const mediaIndex = mediaItems.findIndex(photo => photo.id === media?.photo.id);
  function changeView(next: View) { setView(next); setCompleted(false); }
  function focusTab(next: View) { document.getElementById('demo-tab-' + next)?.focus(); }
  function goTo(next: View) { changeView(next); focusTab(next); }
  function restoreDialogFocus(event: Event, destination: View | null, trigger: HTMLElement | null) {
    event.preventDefault();
    if (destination) focusTab(destination);
    else if (trigger?.isConnected) trigger.focus({ preventScroll: true });
    else focusTab(view);
  }
  function toggle(id: string) { setSelected(current => current.includes(id) ? current.filter(value => value !== id) : [...current, id]); setSlot(null); }
  function reset() { setView('posts'); setSelected(['hair']); setDay(0); setSlot(null); setCheckout(false); setCompleted(false); setMedia(null); setCopyStatus(''); }
  function openMedia(photo: DemoPhoto, kind: Media['kind'], trigger: HTMLElement) { mediaOpener.current = trigger; mediaDestination.current = null; setMedia({ photo, kind }); setImageAttempt(0); }
  function tabKey(event: KeyboardEvent<HTMLButtonElement>, current: View) {
    const direction = event.key === 'ArrowLeft' ? 1 : event.key === 'ArrowRight' ? -1 : 0;
    if (!direction && event.key !== 'Home' && event.key !== 'End') return;
    event.preventDefault();
    const index = event.key === 'Home' ? 0 : event.key === 'End' ? tabs.length - 1 : (tabs.findIndex(tab => tab.key === current) + direction + tabs.length) % tabs.length;
    goTo(tabs[index].key);
  }
  async function share() {
    try { await navigator.clipboard.writeText(window.location.origin + '/landing/#demo'); setCopyStatus('لینک پیش‌نمایش کپی شد.'); }
    catch { setCopyStatus('برای معرفی نمونه، لینک همین صفحه را کپی کن.'); }
  }
  function moveMedia(offset: number) {
    const photo = mediaItems[mediaIndex + offset];
    if (photo && media) { setMedia({ photo, kind: media.kind }); setImageAttempt(0); }
  }

  return <>
    <div className="profile-stage">
      <div className="demo-label"><span>صفحهٔ نمایشی</span><span>نوبت یا پرداخت واقعی ثبت نمی‌شود.</span></div>
      <div className="profile-window">
        <div className="profile-top"><bdi dir="ltr">@{demoBusiness.username}</bdi><div><Button variant="ghost" size="icon" aria-label="شروع دوبارهٔ نمونه" onClick={reset}><RotateCcw size={17}/></Button><Button variant="ghost" size="icon" aria-label="اشتراک لینک نمونه" onClick={() => void share()}><Share2 size={17}/></Button></div></div>
        {copyStatus ? <p className="copy-notice" role="status">{copyStatus}</p> : null}
        <div className="profile-info">
          <button className="avatar-ring" onClick={event => openMedia(stories[0], 'story', event.currentTarget)} aria-label="دیدن استوری نمونهٔ آراد"><SamplePhoto photo={demoBusiness.avatar} avatar eager/></button>
          <div><h3>{demoBusiness.name}</h3><p>{demoBusiness.bio}</p><span><MapPin size={13} aria-hidden="true"/>{demoBusiness.neighborhood}</span></div>
        </div>
        <div className="demo-counts"><span><b>{fa(posts.length)}</b> نمونه‌کار</span><span><b>{fa(services.length)}</b> خدمت</span><button onClick={() => goTo('calendar')}><CalendarDays size={15} aria-hidden="true"/>وقت‌های آزاد</button></div>
        <div className="profile-actions"><Button size="sm" onClick={() => goTo('services')}>رزرو نوبت نمونه<ArrowLeft size={16}/></Button><Button variant="outline" size="sm" onClick={() => goTo('calendar')}><CalendarDays size={16}/>دیدن تقویم</Button></div>
        <div className="stories" aria-label="استوری‌های نمونه">{stories.map(photo => <button key={photo.id} onClick={event => openMedia(photo, 'story', event.currentTarget)}><span className="story-circle"><SamplePhoto photo={photo} sizes="54px"/></span><span>{photo.id === 'studio' ? 'استودیو' : 'تازه‌ترین کار'}</span></button>)}</div>
        <div className="profile-tabs" role="tablist" aria-label="بخش‌های پروفایل نمونه">{tabs.map(({ key, label, Icon }) => <button key={key} role="tab" id={'demo-tab-' + key} aria-controls={'demo-panel-' + key} aria-selected={view === key} tabIndex={view === key ? 0 : -1} onKeyDown={event => tabKey(event, key)} onClick={() => changeView(key)}><Icon size={16} aria-hidden="true"/>{label}</button>)}</div>
        {tabs.filter(tab => tab.key !== view).map(tab => (
          <div key={tab.key} id={'demo-panel-' + tab.key} role="tabpanel" aria-labelledby={'demo-tab-' + tab.key} hidden/>
        ))}
        <div key={view} className="profile-content" id={'demo-panel-' + view} role="tabpanel" aria-labelledby={'demo-tab-' + view} tabIndex={0}>
          {view === 'posts' ? <><div className="post-grid">{posts.map(photo => <button key={photo.id} aria-label={'دیدن ' + photo.title} onClick={event => openMedia(photo, 'post', event.currentTarget)}><SamplePhoto photo={photo}/><span>{photo.title}</span></button>)}</div><p className="demo-hint">تصاویر با هوش مصنوعی ساخته شده‌اند و نمونه‌کار واقعی نیستند.</p></> : null}
          {view === 'services' ? <div className="service-list"><p className="panel-caption">خدمات دلخواهت را انتخاب کن</p>{services.map(service => <button className={cn('service-row', selected.includes(service.id) && 'selected')} aria-pressed={selected.includes(service.id)} onClick={() => toggle(service.id)} key={service.id}><span className="service-check">{selected.includes(service.id) ? <Check size={14}/> : <Plus size={14}/>}</span><span className="grow text-start"><b>{service.name}</b><small>{fa(service.minutes)} دقیقه · بیعانه {fa(service.depositPercent)}٪</small></span><span className="service-price">{toman(service.priceRial)}<small>تومان</small></span></button>)}<div className="selection-summary" aria-live="polite"><span>{fa(summary.minutes)} دقیقه</span><b>{toman(summary.total)} تومان</b></div><Button className="w-full" disabled={!selected.length} onClick={() => goTo('calendar')}>انتخاب زمان<ArrowLeft/></Button></div> : null}
          {view === 'calendar' ? <div className="calendar-panel"><div className="demo-booking-progress"><button onClick={() => goTo('services')}>۱. خدمات</button><span aria-current="step">۲. زمان</span><span>۳. مرور</span></div>{selected.length ? <><p className="panel-caption">زمان کافی برای {fa(summary.minutes)} دقیقه خدمات</p><div className="day-options">{['شنبه', 'یکشنبه'].map((title, index) => <button aria-pressed={day === index} className={cn(day === index && 'active')} key={title} onClick={() => { setDay(index); setSlot(null); }}>{title}<small>روز نمونه</small></button>)}</div><div className="time-options">{slots.map(start => <button aria-pressed={slot === start} className={cn(slot === start && 'active')} onClick={() => setSlot(start)} key={start}>{clock(start)}</button>)}</div>{!slots.length ? <p role="status" className="demo-hint">برای این مدت، وقت آزادی در روز نمونه نیست.</p> : null}<Button className="w-full" disabled={slot === null} onClick={event => { reviewOpener.current = event.currentTarget; reviewDestination.current = null; setCheckout(true); }}>دیدن جزئیات رزرو<ChevronLeft/></Button></> : <div className="demo-empty"><Scissors size={30}/><p>اول یک خدمت انتخاب کن.</p><Button variant="outline" onClick={() => goTo('services')}>دیدن خدمات</Button></div>}<p className="demo-hint">به وقت تهران؛ زمان‌ها و نوبت‌ها نمایشی‌اند.</p></div> : null}
          {view === 'about' ? <div className="demo-about"><SamplePhoto photo={demoBusiness.studio} sizes="400px"/><h4>{demoBusiness.name}</h4><p>{demoBusiness.address}</p><p>آرایشگر: {demoBusiness.owner}</p><dl><div><dt>ساعت کاری نمونه</dt><dd>۹:۰۰ تا ۱۹:۰۰</dd></div><div><dt>رزرو</dt><dd>با انتخاب خدمت و زمان</dd></div></dl><p className="demo-hint">این نشانی و کسب‌وکار ساختگی‌اند؛ رزرو واقعی در این نمونه انجام نمی‌شود.</p></div> : null}
        </div>
      </div>
    </div>
    <Dialog open={media !== null} onOpenChange={open => { if (!open) setMedia(null); }}><DialogContent className="demo-media-viewer" data-variant="media" onCloseAutoFocus={event => restoreDialogFocus(event, mediaDestination.current, mediaOpener.current)} onKeyDown={event => { if (event.key === 'ArrowLeft') moveMedia(1); if (event.key === 'ArrowRight') moveMedia(-1); }}><DialogTitle className="pe-8">{media?.photo.title ?? ''}</DialogTitle><DialogDescription>تصویر نمایشی ساخته‌شده با هوش مصنوعی؛ متعلق به کسب‌وکار واقعی نیست.</DialogDescription>{media ? <SamplePhoto key={media.photo.id + ':' + imageAttempt} photo={media.photo} large eager attempt={imageAttempt}/> : null}<div className="demo-viewer-controls"><Button variant="outline" size="icon" aria-label="تصویر قبلی" disabled={mediaIndex <= 0} onClick={() => moveMedia(-1)}><ChevronRight size={19}/></Button><span>{fa(mediaIndex + 1)} از {fa(mediaItems.length)}</span><Button variant="outline" size="icon" aria-label="تصویر بعدی" disabled={mediaIndex >= mediaItems.length - 1} onClick={() => moveMedia(1)}><ChevronLeft size={19}/></Button><button className="demo-image-retry" onClick={() => setImageAttempt(value => value + 1)}>بازخوانی تصویر</button></div><Button className="w-full" onClick={() => { mediaDestination.current = 'services'; setMedia(null); changeView('services'); }}>دیدن خدمات این صفحه</Button></DialogContent></Dialog>
    <Dialog open={checkout} onOpenChange={open => { setCheckout(open); if (!open) setCompleted(false); }}><DialogContent ref={reviewPanel} className="demo-checkout" onCloseAutoFocus={event => restoreDialogFocus(event, reviewDestination.current, reviewOpener.current)}><DialogTitle className="pe-8">{completed ? 'این، مسیر یک نوبت بود.' : 'مرور نوبت نمونه'}</DialogTitle><DialogDescription>رزرو آزمایشی است؛ پرداخت یا نوبت واقعی ثبت نمی‌شود.</DialogDescription>{completed ? <div className="demo-complete"><span className="demo-complete-check"><Check size={28}/></span><p>نوبت نمونه ثبت شد؛ هیچ رزرو یا پرداخت واقعی انجام نشد.</p><StartLink/><Button variant="ghost" onClick={() => { reviewDestination.current = 'posts'; reset(); }}>شروع دوبارهٔ نمونه<RotateCcw size={16}/></Button></div> : <><div className="booking-detail"><span>{demoBusiness.name} · {day === 0 ? 'شنبه' : 'یکشنبه'}</span><b>{slot === null ? '' : clock(slot)} تا {slot === null ? '' : clock(slot + summary.minutes)}</b></div><p className="demo-selected-services">{chosen.map(service => service.name).join(' + ')}</p><dl className="quote-list"><div><dt>جمع خدمات</dt><dd>{toman(summary.total)} تومان</dd></div><div><dt>بیعانهٔ خدمات انتخابی</dt><dd>{toman(summary.deposit)} تومان</dd></div><div><dt>باقی‌ماندهٔ خدمات</dt><dd>{toman(summary.total - summary.deposit)} تومان</dd></div><div className="quote-total"><dt>پرداخت هنگام رزرو</dt><dd>{toman(summary.payable)} تومان</dd></div></dl><p className="demo-hint">بیعانه بخشی از قیمت خدمت است. اینجا هیچ پولی پرداخت نمی‌شود.</p><Button className="mt-5 w-full" onClick={() => setCompleted(true)}>پایان تجربهٔ آزمایشی<Check/></Button></>}</DialogContent></Dialog>
  </>;
}
