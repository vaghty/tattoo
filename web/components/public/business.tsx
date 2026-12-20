"use client";

import { Activity, useEffect, useRef, useState, type KeyboardEvent } from 'react';
import { useSearchParams } from 'next/navigation';
import { notifiedReview } from '@/lib/notifications/in-app';
import dynamic from 'next/dynamic';
import { ArrowRight, CalendarDays, Check, ChevronLeft, ChevronRight, Clock, Copy, Grid3X3, ImageOff, Info, MapPin, Pause, Play, ListChecks, Plus, Scissors, UserRound, Share2, Star } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Dialog, DialogContent, DialogTitle, DialogDescription } from '@/components/ui/dialog';
import { RequestState } from '@/components/ui/request-state';
import { Skeleton } from '@/components/ui/skeleton';
import { ThemeToggle } from '@/components/ui/theme-toggle';
import { createClient } from '@/lib/api/client';
import type { Workspace, MediaFeed, MediaItem } from '@/lib/api/contract';
import { money, weekdays } from '@/lib/format';
import './business.css';
import type { OfferPrices } from '@/components/offers/business';
import { getPublicSite, publicProfileURL, publicBookingURL, platformURL, absolutePublicURL } from '@/lib/public-site';

const PublicAvailability = dynamic(() => import('@/components/public/availability-calendar').then(m => m.PublicAvailability), { ssr: false, loading: () => <Skeleton label="در حال آماده‌کردن تقویم…"/> });
const BusinessOffers = dynamic(() => import('@/components/offers/business').then(m=>m.BusinessOffers),{ssr:false});
const BusinessReviews = dynamic(() => import('@/components/reviews/business-reviews').then(m=>m.BusinessReviews), { ssr:false, loading:()=> <Skeleton label="در حال باز کردن نظرها…"/> });
const BusinessFavorite = dynamic(() => import('@/components/customer/business-favorite').then(m => m.BusinessFavorite), { ssr: false, loading: () => <span className="block h-11" aria-hidden="true"/> });
const tabs = [
  { id: 'posts', label: 'نمونه‌کارها', Icon: Grid3X3 },
  { id: 'services', label: 'خدمات', Icon: ListChecks },
  { id: 'calendar', label: 'وقت‌های آزاد', Icon: CalendarDays },
  { id: 'info', label: 'اطلاعات', Icon: Info },
  { id: 'reviews', label: 'نظرها', Icon: Star },
] as const;
type Tab = typeof tabs[number]['id'];
const tabFromHash = (): Tab => tabs.find(tab => '#'+tab.id === window.location.hash)?.id ?? 'posts';
const mediaURL = (id: string) => '/v1/public/media/' + encodeURIComponent(id);
function ProfileImage({ id, alt, eager = false, onReady }: { id: string; alt: string; eager?: boolean; onReady?: () => void }) {
  const [failed, setFailed] = useState(false);
  return failed ? <span className="business-image-fallback"><ImageOff size={24}/><span>تصویر در دسترس نیست</span></span> : <img src={mediaURL(id)} alt={alt} loading={eager ? 'eager' : 'lazy'} decoding="async" onLoad={onReady} onError={() => setFailed(true)}/>;
}

export function PublicBusiness() {
  const search = useSearchParams(), id = search.get('id') ?? '';
  const reviewFromNotice = notifiedReview(search.get('review'));
  const [api] = useState(createClient), read = useRef<AbortController | null>(null), loadedPath = useRef('');
  const header = useRef<HTMLElement>(null), actions = useRef<HTMLDivElement>(null), sections = useRef<HTMLDivElement>(null);
  const [offerPrices,setOfferPrices]=useState<OfferPrices>({});
  const [shop, setShop] = useState<Workspace | null>(null), [feed, setFeed] = useState<MediaFeed | null>(null);
  const [error, setError] = useState<Error | null>(null), [mediaError, setMediaError] = useState<Error | null>(null);
  const [loading, setLoading] = useState(true), [mediaLoading, setMediaLoading] = useState(true);
  const [calendarVisited, setCalendarVisited] = useState(false), [siteReady,setSiteReady] = useState(false);
  useEffect(()=>setSiteReady(true),[]);
  const [tab, setTab] = useState<Tab>('posts'), [notice, setNotice] = useState(''), [sticky, setSticky] = useState(false);
  const [viewerService, setViewerService] = useState('');
  const [selected, setSelected] = useState<MediaItem | null>(null), [paused, setPaused] = useState(false), [hidden, setHidden] = useState(false);
  const [imageAttempt, setImageAttempt] = useState(0), [mediaReady, setMediaReady] = useState(false);
  const [bioExpanded, setBioExpanded] = useState(false);
  const [selectedServiceIds, setSelectedServiceIds] = useState<string[]>([]);
  const [holding, setHolding] = useState(false);
  const swipe = useRef<{ x: number; y: number; id: number; motion: boolean } | null>(null);
  const viewerHistory = useRef(false);
  const opener = useRef<HTMLElement | null>(null), remaining = useRef(6000);
  const services = shop?.document.services.filter(service => !service.archived) ?? [];
  const posts = feed?.items.filter(item => item.kind === 'post' && !item.archived) ?? [];
  const stories = feed?.items.filter(item => item.kind === 'story' && !item.archived) ?? [];
  const postsByID = new Map(posts.map(post=>[post.id,post]));
  const portfolios = new Map((feed?.service_portfolios??[]).map(gallery=>[gallery.service_id,gallery]));
  const serviceName = services.find(service=>service.id===viewerService)?.name;
  const servicePosts = (serviceID:string) => (portfolios.get(serviceID)?.post_ids??[]).flatMap(id=>postsByID.get(id)??[]);

  const chosenServices = services.filter(service => selectedServiceIds.includes(service.id));
  const selectedDuration = chosenServices.reduce((sum, service) => sum + service.duration_minutes, 0);
  const selectedPrice = chosenServices.some(s=>!s.price_rial)?null:chosenServices.reduce((sum, service) => sum + BigInt(service.price_rial), 0n);
  const currentWeekday = new Date(new Date().toLocaleString('en-US', {timeZone:'Asia/Tehran'})).getDay();
  const canBook = Boolean(shop?.username && services.length);
  const bookingHref = canBook && shop?.username
    ? publicBookingURL(shop.username, selectedServiceIds.length ? { services: selectedServiceIds.join(',') } : {})
    : undefined;
  const viewerItems = selected?.kind === 'story' ? stories : viewerService ? servicePosts(viewerService) : posts;
  const selectedIndex = viewerItems.findIndex(item => item.id === selected?.id);
  const selectedVideo = selected?.mime === 'video/mp4';

  function requestPath() {
    const site = getPublicSite();
    if (site?.tenant && site.username) return '/v1/public/businesses/' + encodeURIComponent(site.username);
    const match = decodeURIComponent(window.location.pathname).match(/^\/business\/@([^/]+)\/?$/);
    return match ? '/v1/public/businesses/' + encodeURIComponent(match[1]) : '/v1/public/business?id=' + encodeURIComponent(id);
  }
  async function loadMedia(workspace: Workspace, signal?: AbortSignal) {
    setMediaLoading(true); setMediaError(null);
    try {
      const result = await api.request<MediaFeed>('/v1/public/content?id=' + encodeURIComponent(workspace.id), { signal });
      if (!signal?.aborted) setFeed(result);
    } catch (cause) { if (!signal?.aborted && cause instanceof Error && cause.name !== 'AbortError') setMediaError(cause); }
    finally { if (!signal?.aborted) setMediaLoading(false); }
  }
  async function load() {
    read.current?.abort(); const controller = new AbortController(); read.current = controller;
    setLoading(true); setError(null); setShop(null); setFeed(null); setMediaError(null);
    try {
      const path = requestPath(); loadedPath.current = path;
      const workspace = await api.request<Workspace>(path, { signal: controller.signal });
      if (controller.signal.aborted) return;
      if (workspace.published === false || (workspace.business_type !== undefined && !['salon', 'tattoo'].includes(workspace.business_type))) {
        throw new Error('این صفحه در دسترس نیست');
      }
      setShop(workspace); setLoading(false);
      setSelectedServiceIds([...new Set((search.get('services') ?? '').split(','))].filter(id => workspace.document.services.some(service => service.id === id && !service.archived)));
      if (workspace.username) {
        loadedPath.current = '/v1/public/businesses/' + encodeURIComponent(workspace.username);
        // The verified handle replaces the legacy lookup ID. Preserve service
        // selection, campaign parameters and the open tab without retaining id.
        const canonical = new URL(window.location.href);
        canonical.pathname = getPublicSite()?.tenant ? '/' : '/business/@' + encodeURIComponent(workspace.username);
        canonical.searchParams.delete('id');
        window.history.replaceState(null, '', canonical.pathname + canonical.search + canonical.hash);
      }
      await loadMedia(workspace, controller.signal);
    } catch (cause) { if (!controller.signal.aborted && cause instanceof Error && cause.name !== 'AbortError') setError(cause); }
    finally { if (!controller.signal.aborted) setLoading(false); }
  }
  useEffect(() => { if (loadedPath.current !== requestPath()) void load(); }, [id]); // eslint-disable-line react-hooks/exhaustive-deps
  useEffect(() => { return () => { read.current?.abort(); loadedPath.current = ''; api.dispose(); }; }, [api]);
  useEffect(() => { const update = () => {const next=tabFromHash();setTab(next);if(next==='calendar')setCalendarVisited(true);}; update(); window.addEventListener('hashchange', update); window.addEventListener('popstate', update); return () => {window.removeEventListener('hashchange', update); window.removeEventListener('popstate', update);}; }, []);
  useEffect(() => { if (reviewFromNotice) setTab('reviews'); }, [reviewFromNotice]);
  useEffect(() => {
    const target = actions.current;
    const topBar = header.current;
    if (!target || !topBar || typeof IntersectionObserver !== 'function') return;
    let observer: IntersectionObserver | undefined;
    function observe() {
      if (!target || !topBar) return;
      observer?.disconnect();
      const top = Math.ceil(topBar.getBoundingClientRect().height);
      observer = new IntersectionObserver(([entry]) => {
        setSticky(!entry.isIntersecting && entry.boundingClientRect.top < (entry.rootBounds?.top ?? top));
      }, { rootMargin: `-${top}px 0px 0px 0px` });
      observer.observe(target);
    }
    observe();
    const resize = typeof ResizeObserver === 'function' ? new ResizeObserver(observe) : undefined;
    resize?.observe(topBar);
    return () => { resize?.disconnect(); observer?.disconnect(); };
  }, [shop]);
  useEffect(() => { if (!notice) return; const timer = setTimeout(() => setNotice(''), 5000); return () => clearTimeout(timer); }, [notice]);
  useEffect(() => { setPaused(false); setHolding(false); swipe.current=null; setImageAttempt(0); setMediaReady(false); remaining.current = 6000; }, [selected?.id]);
  useEffect(() => { const update = () => setHidden(document.hidden); document.addEventListener('visibilitychange', update); return () => document.removeEventListener('visibilitychange', update); }, []);
  useEffect(() => {
    const restore = () => {
      const item = feed?.items.find(item => item.id === window.history.state?.vaghtyMedia && !item.archived) ?? null;
      viewerHistory.current = Boolean(item); setViewerService(window.history.state?.vaghtyServiceGallery ?? ''); setSelected(item);
    };
    window.addEventListener('popstate', restore);
    return () => window.removeEventListener('popstate', restore);
  }, [feed]);
  useEffect(() => {
    if (selected?.kind !== 'story' || selected.mime === 'video/mp4' || paused || holding || hidden || !mediaReady || window.matchMedia('(prefers-reduced-motion: reduce)').matches) return;
    const started = performance.now();
    const timer = setTimeout(() => { const next=stories[selectedIndex + 1]; if(next) setSelected(next); else closeMedia(); }, remaining.current);
    return () => { clearTimeout(timer); remaining.current = Math.max(0, remaining.current - (performance.now() - started)); };
  }, [selected, paused, holding, hidden, mediaReady, feed, selectedIndex]); // eslint-disable-line react-hooks/exhaustive-deps

  function releaseSwipe(element: HTMLDivElement) {
    swipe.current=null; setHolding(false); element.removeAttribute('data-dragging'); element.style.removeProperty('--media-drag');
  }

  function openMedia(item: MediaItem, trigger: HTMLElement, serviceID = '') {
    opener.current = trigger; viewerHistory.current = true;
    window.history.pushState({ ...window.history.state, vaghtyMedia: item.id, vaghtyServiceGallery: serviceID }, '', window.location.href);
    setViewerService(serviceID); setSelected(item);
  }
  function closeMedia() {
    setSelected(null);
    if (viewerHistory.current && window.history.state?.vaghtyMedia) { viewerHistory.current = false; window.history.back(); }
  }
  function changeTab(next: Tab, reveal = false) {
    setTab(next); if(next==='calendar')setCalendarVisited(true); if (window.location.hash !== '#' + next) window.history.pushState(null, '', window.location.pathname + window.location.search + '#' + next);
    if (reveal) document.getElementById('business-tab-' + next)?.focus({preventScroll:true});
    if (reveal) sections.current?.scrollIntoView({ block: 'start', behavior: window.matchMedia('(prefers-reduced-motion: reduce)').matches ? 'instant' : 'smooth' });
  }
  function tabKey(event: KeyboardEvent<HTMLButtonElement>, index: number) {
    const direction = event.key === 'ArrowRight' ? -1 : event.key === 'ArrowLeft' ? 1 : 0;
    const next = event.key === 'Home' ? 0 : event.key === 'End' ? tabs.length - 1 : (index + direction + tabs.length) % tabs.length;
    if (!direction && !['Home', 'End'].includes(event.key)) return;
    event.preventDefault(); changeTab(tabs[next].id); document.getElementById('business-tab-' + tabs[next].id)?.focus();
  }
  async function share() {
    try {
      const url = absolutePublicURL(shop?.username ? publicProfileURL(shop.username, shop.public_url, shop.public_subdomain) : location.pathname + location.search);
      if (navigator.share) await navigator.share({ title: shop?.document.name ?? 'وقتی', url });
      else { await navigator.clipboard.writeText(url); setNotice('لینک صفحه کپی شد.'); }
    } catch (cause) { if (!(cause instanceof Error && cause.name === 'AbortError')) setNotice('لینک صفحه را از نوار آدرس کپی کن.'); }
  }
  async function copyAddress() {
    if (!shop) return;
    try { await navigator.clipboard.writeText(shop.document.address); setNotice('نشانی کپی شد.'); }
    catch { setNotice('نشانی را از همین صفحه انتخاب و کپی کن.'); }
  }

  const studio = shop?.business_type === 'tattoo';
  const form = shop?.document.studio_form;
  const portfolio = shop && (mediaError ? <div className="business-panel-inset"><RequestState error={mediaError} retry={() => void loadMedia(shop)}/></div> : mediaLoading && !feed ? <Skeleton variant="grid" label="در حال خواندن نمونه‌کارها…"/> : posts.length ? <div className="business-gallery">{posts.map((item, index) => <button key={item.id} onClick={event => openMedia(item, event.currentTarget)} aria-label={item.caption || 'دیدن نمونه‌کار ' + (index + 1).toLocaleString('fa-IR')}>{item.mime === 'video/mp4' ? <span className="business-video-thumbnail"><Play size={26}/><span>ویدیو</span></span> : <ProfileImage id={item.media_id} alt={item.caption || 'نمونه‌کار کسب‌وکار'} eager={index < 3}/>}<span className="business-post-caption"><Grid3X3 size={16}/><span>{item.caption || 'دیدن نمونه‌کار'}</span></span></button>)}</div> : <div className="business-empty"><Grid3X3 size={34}/><h2>هنوز نمونه‌کاری منتشر نشده</h2>
    {!studio && <><p>تا آن موقع، خدمات و زمان‌های آزاد را ببین.</p><Button variant="outline" onClick={() => changeTab('services')}>دیدن خدمات</Button></>}
  </div>);

  return <div className="business-page">
    <header className="business-header" ref={header}><div className="business-header-inner">
      <a href={siteReady ? platformURL('/discover/') : '/discover/'} className="business-back" aria-label="بازگشت به کسب‌وکارها">
        <ArrowRight size={20} aria-hidden="true"/><span>کسب‌وکارها</span>
      </a>
      <span className="business-handle"><bdi>{shop?.username ? '@' + shop.username : 'صفحهٔ کسب‌وکار'}</bdi></span>
      <div className="business-header-actions">
        <ThemeToggle/>
        <button className="business-icon" onClick={() => void share()} aria-label="اشتراک صفحه"><Share2 size={19} aria-hidden="true"/></button>
      </div>
    </div></header>
    <main id="main" className="business-main">
      {loading ? <><h1 className="sr-only">صفحهٔ کسب‌وکار</h1><Skeleton label="در حال خواندن صفحهٔ کسب‌وکار…" variant="profile"/></> : null}
      <RequestState error={error} retry={() => void load()}/>
      {error && !shop ? <div className="business-empty"><h1>این صفحه در دسترس نیست</h1><p>لینک صفحه را بررسی کن یا کسب‌وکارهای دیگر را ببین.</p><Button asChild variant="outline"><a href={platformURL('/discover/')}>دیدن کسب‌وکارها</a></Button></div> : null}
      {shop && studio ? <>
        <section className="business-identity studio-intro" aria-labelledby="business-name">
          <div>
            <span>استودیوی تتو</span>
            <h1 id="business-name">{shop.document.name}</h1>
            {shop.document.bio && <p>{shop.document.bio}</p>}
            {shop.document.address && <p>{shop.document.address}</p>}
          </div>
          <div>
            {shop.username && form?.confirmed === true && Array.isArray(form.questions) ? <>
              <p>تصویر نمونه و پاسخ‌هایت خصوصی‌اند. بعد از بررسی طرح، هنرمند زمانی پیشنهاد می‌دهد که باید تأییدش کنی.</p>
              <Button asChild><a href={publicBookingURL(shop.username, { custom: '1' })}>ارسال طرح<ChevronLeft size={17}/></a></Button>
            </> : <p>فعلاً امکان ارسال طرح وجود ندارد.</p>}
          </div>
        </section>
        <section aria-label="نمونه‌کارهای استودیو">{portfolio}</section>
      </> : shop ? <>
        <section className="business-identity" aria-labelledby="business-name">
          <div className="business-identity-main">
            <div className="business-nameplate">
              <div className="business-avatar-wrap">
                <button className="business-avatar" data-has-stories={stories.length > 0} disabled={!stories.length}
                  aria-label={stories.length ? 'دیدن استوری‌های کسب‌وکار' : 'عکس کسب‌وکار'}
                  onClick={event => openMedia(stories[0], event.currentTarget)}>
                  {feed?.avatar_media_id ? <ProfileImage key={feed.avatar_media_id} id={feed.avatar_media_id} alt={shop.document.name} eager/> :
                    <span className="business-initial" aria-hidden="true">{shop.document.name.slice(0, 1)}</span>}
                </button>
              </div>
              <div className="business-heading">
                <h1 id="business-name">{shop.document.name}</h1>
                {shop.document.owner_name ? <span>{shop.document.owner_name}</span> : null}
                {shop.document.neighborhood ? <p><MapPin size={14} aria-hidden="true"/>{shop.document.neighborhood}</p> : null}
              </div>
            </div>
            {shop.document.bio || shop.document.address ? <div className="business-bio">
              {shop.document.bio ? <>
                <p id="business-bio-text" className={!bioExpanded && shop.document.bio.length > 180 ? 'business-bio-collapsed' : undefined}>{shop.document.bio}</p>
                {shop.document.bio.length > 180 ? <button className="business-bio-expand" aria-expanded={bioExpanded} aria-controls="business-bio-text" onClick={() => setBioExpanded(value => !value)}>{bioExpanded ? 'کمتر' : 'بیشتر بخوان'}</button> : null}
              </> : null}
              {shop.document.address ? <button className="business-address-link" onClick={() => changeTab('info', true)}>
                <MapPin size={16} aria-hidden="true"/><span>{shop.document.address}</span><ChevronLeft size={16} aria-hidden="true"/>
              </button> : null}
            </div> : null}
          </div>
          <div className="business-booking-panel">
            <div className="business-actions" ref={actions}>
              {canBook ? <>
                <Button asChild><a href={bookingHref}>رزرو نوبت<ChevronLeft size={18} aria-hidden="true"/></a></Button>
                <Button variant="outline" onClick={() => changeTab('calendar', true)}><CalendarDays size={18} aria-hidden="true"/>وقت‌های آزاد</Button>
              </> : <p className="business-unavailable">هنوز خدمتی برای رزرو منتشر نشده است.</p>}
            </div>
            <div className="business-counts" role="group" aria-label="خلاصهٔ صفحه">
              <button onClick={() => changeTab('posts', true)}>
                <Grid3X3 size={17} aria-hidden="true"/><strong>{feed ? posts.length.toLocaleString('fa-IR') : '—'}</strong><span>نمونه‌کار</span>
              </button>
              <button onClick={() => changeTab('services', true)}>
                <Scissors size={17} aria-hidden="true"/><strong>{services.length.toLocaleString('fa-IR')}</strong><span>خدمت</span>
              </button>
            </div>
            {shop.username&&shop.document.custom_requests_enabled===true&&<Button asChild variant="outline" className="business-custom-request"><a href={'/booking/?'+new URLSearchParams({business:shop.username,custom:'1'})}>درخواست سرویس اختصاصی</a></Button>}
            {siteReady && shop.id && shop.username && <BusinessFavorite businessID={shop.id} username={shop.username}/>}
          </div>
        </section>
        {shop.username?<BusinessOffers username={shop.username} services={services} onPrices={setOfferPrices}/>:null}
        {stories.length ? <section className="business-stories" aria-label="استوری‌ها">{stories.map((item, index) => <button key={item.id} onClick={event => openMedia(item, event.currentTarget)}><span className="business-story-ring">{item.mime === 'video/mp4' ? <span className="business-video-thumbnail"><Play size={22}/><span className="sr-only">ویدیو</span></span> : <ProfileImage id={item.media_id} alt=""/>}</span><span>{item.caption || 'استوری ' + (index + 1).toLocaleString('fa-IR')}</span></button>)}</section> : null}
        <div className="business-sections" ref={sections}>
          <div className="business-tabs" role="tablist" aria-label="بخش‌های صفحه">{tabs.map(({ id, label, Icon }, index) => <button key={id} id={'business-tab-' + id} role="tab" aria-selected={tab === id} aria-controls={'business-panel-' + id} tabIndex={tab === id ? 0 : -1} onClick={() => changeTab(id)} onKeyDown={event => tabKey(event, index)}><Icon size={20} aria-hidden="true"/><span>{label}</span></button>)}</div>
          {tabs.map(panel => <Activity key={panel.id} mode={tab === panel.id ? 'visible' : 'hidden'}><section className={'business-panel business-panel-' + panel.id} id={'business-panel-' + panel.id} role="tabpanel" aria-labelledby={'business-tab-' + panel.id} tabIndex={0}>
            {panel.id === 'posts' ? portfolio : null}
            {panel.id === 'services' ? <div className="business-panel-inset">
              {services.length ? <>
                <div className="business-section-heading">
                  <div><h2>خدمات</h2><p>خدمتت را انتخاب کن و وقت‌های آزاد را ببین.</p></div>
                </div>
                <div className="business-services">
                  {services.map(service => {
                    const active = selectedServiceIds.includes(service.id);
                    const offer = offerPrices[service.id];
                    const gallery = portfolios.get(service.id);
                    const galleryItems = servicePosts(service.id);
                    const cover = gallery?.cover_post_id ? postsByID.get(gallery.cover_post_id) : undefined;
                    return <article key={service.id} data-selected={active}>
                      <span className="business-service-icon">{cover?.media_id ? <ProfileImage key={cover.media_id} id={cover.media_id} alt=""/> : <Scissors size={20} aria-hidden="true"/>}</span>
                      <div className="business-service-copy">
                        <h3>{service.name}</h3>
                        <p><Clock size={14} aria-hidden="true"/>{service.duration_minutes.toLocaleString('fa-IR')} دقیقه
                        </p>
                        <strong className="offer-inline-price">{offer && service.price_rial ? <>
                          <del>{money(service.price_rial)}</del>{money(offer.final_rial)}<small>پیشنهاد ویژه برای شما</small>
                        </> : service.price_rial?money(service.price_rial):'قیمت با هماهنگی'}</strong>
                      </div>
                      {canBook ? <button className="business-service-select" aria-pressed={active} aria-label={'انتخاب ' + service.name}
                        onClick={() => setSelectedServiceIds(ids => active ? ids.filter(id => id !== service.id) : [...ids, service.id])}>
                        {active ? <Check size={17} aria-hidden="true"/> : <Plus size={17} aria-hidden="true"/>}
                        <span>{active ? 'انتخاب شد' : 'انتخاب'}</span>
                      </button> : null}
                      {galleryItems.length ? <button type="button" className="business-service-gallery" aria-label={'نمونه‌کارهای '+service.name}
                        onClick={event=>openMedia(galleryItems[0],event.currentTarget,service.id)}>
                        <Grid3X3 size={16} aria-hidden="true"/> نمونه‌کارها <span>{galleryItems.length.toLocaleString('fa-IR')}</span>
                      </button> : null}
                    </article>;
                  })}
                </div>
                {chosenServices.length ? <div className="business-selection-summary">
                  <p>{chosenServices.length.toLocaleString('fa-IR')} خدمت · {selectedDuration.toLocaleString('fa-IR')} دقیقه
                    <strong>{selectedPrice===null?'قیمت با هماهنگی':money(selectedPrice.toString())}</strong>
                    <small>مبلغ نهایی پس از بررسی پیشنهادها مشخص می‌شود.</small>
                  </p>
                  <Button onClick={() => changeTab('calendar', true)}>مشاهده وقت‌های آزاد<ChevronLeft size={18} aria-hidden="true"/></Button>
                </div> : null}
              </> : <div className="business-empty"><ListChecks size={34} aria-hidden="true"/><h2>خدمات هنوز منتشر نشده‌اند</h2><p>بعد از ثبت خدمات، قیمت و زمان هرکدام را اینجا می‌بینی.</p></div>}
            </div> : null}
            {panel.id === 'calendar' && calendarVisited ? <div className="business-panel-inset">
              <div className="business-section-heading">
                <div><h2>کدام وقت برایت بهتر است؟</h2><p>خدمات، روز و ساعت مناسب را انتخاب کن.</p></div>
                <span><Clock size={14} aria-hidden="true"/>به وقت تهران</span>
              </div>
              {canBook ? <PublicAvailability username={shop.username} services={services} selectedServiceIds={selectedServiceIds}
                onSelectServices={setSelectedServiceIds} onContinue={({serviceIds, date, start}) => window.location.assign(publicBookingURL(shop.username, { services: serviceIds.join(','), date, start }))}/>
                : <div className="business-empty"><CalendarDays size={34} aria-hidden="true"/><h2>رزرو هنوز آماده نیست</h2><p>بعد از انتشار خدمات، زمان‌های قابل رزرو اینجا دیده می‌شوند.</p></div>}
            </div> : null}
            {panel.id === 'reviews' && tab === 'reviews' && shop.username ? <BusinessReviews key={shop.username} username={shop.username} reviewFromNotice={reviewFromNotice}/> : null}
            {panel.id === 'info' ? <div className="business-details"><section className="business-location"><span className="business-detail-icon"><MapPin size={24}/></span><h2>اینجا پیدایمان کن</h2><p>{shop.document.address || 'نشانی هنوز ثبت نشده است.'}</p>{shop.document.neighborhood ? <small>{shop.document.neighborhood}</small> : null}{shop.document.address ? <Button variant="outline" onClick={() => void copyAddress()}><Copy size={16}/>کپی نشانی</Button> : null}{shop.document.address ? <a className="business-text-action" href={'https://www.google.com/maps/search/?api=1&query='+encodeURIComponent(shop.document.address)} target="_blank" rel="noopener noreferrer">جست‌وجوی نشانی در نقشه<ChevronLeft size={16}/></a> : null}<div className="business-host"><UserRound size={20}/><div><span>ارائه‌دهنده</span><strong>{shop.document.owner_name || shop.document.name}</strong></div></div></section><section className="business-hours"><div className="business-section-heading"><h2>ساعت کاری معمول</h2><Clock size={20}/></div><dl>{weekdays.map(({ day, name }) => { const intervals = shop.document.week.find(item => item.day === day)?.intervals ?? []; return <div key={day} data-today={day===currentWeekday}><dt>{name}{day===currentWeekday ? ' · امروز' : ''}</dt><dd className={!intervals.length ? 'is-closed' : ''}>{intervals.length ? intervals.map(interval => <bdi key={interval.start}>{interval.start} – {interval.end}</bdi>) : 'تعطیل'}</dd></div>; })}</dl><p>برنامهٔ بعضی روزها ممکن است متفاوت باشد.</p><button className="business-text-action" onClick={() => changeTab('calendar')}>دیدن وقت‌های آزاد<ChevronLeft size={16}/></button></section></div> : null}
          </section></Activity>)}
        </div>
        <footer className="business-footer"><a href={platformURL('/landing/')} className="business-powered"><img src="/logo.svg" width={26} height={26} alt=""/>رزرو با وقتی</a><nav aria-label="ناوبری مشتری"><a href={platformURL('/discover/')}>کسب‌وکارها</a><a href={platformURL('/wallet/')}>نوبت‌های من</a><a href={platformURL('/offers/')}>پیشنهادهای من</a><a href={platformURL('/account/')}>حساب من</a></nav></footer>
        {sticky && canBook && tab !== 'calendar' && !(tab === 'services' && chosenServices.length) ? <div className="business-booking-bar"><div><strong>{shop.document.name}</strong><span>انتخاب خدمات و زمان دلخواهت</span></div><Button asChild><a href={bookingHref}>رزرو نوبت<ChevronLeft size={17}/></a></Button></div> : null}
      </> : null}
    </main>
    {notice ? <p role="status" className="business-toast">{notice}</p> : null}
    <Dialog open={Boolean(selected)} onOpenChange={open => { if (!open) closeMedia(); }}><DialogContent className="business-viewer" data-variant="media" onCloseAutoFocus={event => { event.preventDefault(); opener.current?.focus(); }} onKeyDown={event => { if (event.target instanceof HTMLVideoElement) return; if (event.key === 'ArrowLeft' && selectedIndex < viewerItems.length - 1) setSelected(viewerItems[selectedIndex + 1]); if (event.key === 'ArrowRight' && selectedIndex > 0) setSelected(viewerItems[selectedIndex - 1]); }}>
      <div className="business-viewer-heading"><DialogTitle>{serviceName ? 'نمونه‌کارهای '+serviceName : shop?.document.name}</DialogTitle><span>{selected?.kind === 'story' ? 'استوری' : 'نمونه‌کار'}</span></div>
      <DialogDescription className="sr-only">{selected?.caption || 'رسانهٔ منتشرشده توسط کسب‌وکار'}</DialogDescription>
      {selected ? <>
        {selected.kind === 'story' && !selectedVideo ? <div className="business-story-progress" aria-hidden="true">{stories.map((item, index) => <span key={item.id} data-complete={index < selectedIndex}><i key={item.id + ':' + selected.id} data-active={index === selectedIndex} style={{ animationPlayState: paused || holding || hidden || !mediaReady ? 'paused' : 'running' }}/></span>)}</div> : null}
        {selectedVideo ? <video className="business-viewer-video" key={selected.id + ':' + imageAttempt} src={mediaURL(selected.media_id)}
          aria-label={selected.caption || 'ویدیوی کسب‌وکار'} controls playsInline preload="metadata" onEnded={() => {
          if (selected.kind !== 'story') return;
          const next = stories[selectedIndex + 1];
          if (next) setSelected(next); else closeMedia();
        }}/> : <div className="business-viewer-image" onDragStart={event=>event.preventDefault()} onPointerDown={event=>{
          if(!event.isPrimary){releaseSwipe(event.currentTarget);return}
          if(event.clientX<24||event.clientX>window.innerWidth-24)return;
          swipe.current={x:event.clientX,y:event.clientY,id:event.pointerId,motion:!window.matchMedia('(prefers-reduced-motion: reduce)').matches};setHolding(true);
        }} onPointerMove={event=>{
          const origin=swipe.current;if(!origin||origin.id!==event.pointerId||!origin.motion)return;
          const distance=event.clientX-origin.x;if(Math.abs(distance)<10||Math.abs(event.clientY-origin.y)>Math.abs(distance))return;
          event.currentTarget.setAttribute('data-dragging','');event.currentTarget.style.setProperty('--media-drag',Math.max(-96,Math.min(96,distance*.32))+'px');
        }} onPointerCancel={event=>releaseSwipe(event.currentTarget)} onPointerLeave={event=>releaseSwipe(event.currentTarget)} onPointerUp={event=>{
          const origin=swipe.current;releaseSwipe(event.currentTarget);
          if(!origin||origin.id!==event.pointerId||Math.abs(event.clientY-origin.y)>60||Math.abs(event.clientX-origin.x)<60)return;
          const next=selectedIndex+(event.clientX<origin.x?1:-1);
          if(next>=0&&next<viewerItems.length)setSelected(viewerItems[next]);
        }}><ProfileImage key={selected.id + ':' + imageAttempt} id={selected.media_id} alt={selected.caption || 'نمونه‌کار کسب‌وکار'} eager onReady={() => setMediaReady(true)}/></div>}
        <div className="business-viewer-caption">{selected.caption ? <p>{selected.caption}</p> : null}<time dateTime={selected.created_at}>{new Date(selected.created_at).toLocaleDateString('fa-IR', { timeZone: 'Asia/Tehran', day: 'numeric', month: 'long' })}</time></div>
        <div className="business-viewer-controls"><Button variant="outline" aria-label={selected.kind === 'story' ? 'استوری قبلی' : 'نمونه‌کار قبلی'} disabled={selectedIndex <= 0} onClick={() => setSelected(viewerItems[selectedIndex - 1])}><ChevronRight size={20}/></Button><span>{(selectedIndex + 1).toLocaleString('fa-IR')} از {viewerItems.length.toLocaleString('fa-IR')}</span>{selected.kind === 'story' && !selectedVideo ? <Button variant="outline" aria-label={paused ? 'ادامهٔ استوری' : 'مکث استوری'} onClick={() => setPaused(!paused)}>{paused ? <Play size={18}/> : <Pause size={18}/>}</Button> : null}<Button variant="outline" aria-label={selected.kind === 'story' ? 'استوری بعدی' : 'نمونه‌کار بعدی'} disabled={selected.kind === 'post' && selectedIndex === viewerItems.length - 1} onClick={() => { const next=viewerItems[selectedIndex + 1]; if(next) setSelected(next); else closeMedia(); }}><ChevronLeft size={20}/></Button><button className="business-image-retry" onClick={() => { setMediaReady(false); setImageAttempt(value => value + 1); }}>{selectedVideo?'بازخوانی ویدیو':'بازخوانی تصویر'}</button></div>
      </> : null}
    </DialogContent></Dialog>
  </div>;
}
