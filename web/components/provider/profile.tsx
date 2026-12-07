"use client";

import { Suspense, useCallback, useEffect, useId, useRef, useState, type MouseEvent } from 'react';
import { useSearchParams } from 'next/navigation';
import dynamic from 'next/dynamic';
import Link from 'next/link';
import { Camera, CircleUserRound, ExternalLink, Grid3X3, ImagePlus, MapPin, Pencil, Play, Plus, Share2, Store } from 'lucide-react';
import type { MediaFeed, MediaItem } from '@/lib/api/contract';
import { publicProfileURL } from '@/lib/public-site';
import { notifiedReview } from '@/lib/notifications/in-app';
import { Button } from '@/components/ui/button';
import { LoadingPanel } from '@/components/ui/loading';
import { RequestState } from '@/components/ui/request-state';
import { Skeleton } from '@/components/ui/skeleton';
import type { ProfileEdit } from './profile-editor';
import { ProviderGate, type ProviderContext } from './shell';
import './provider-profile.css';

const ShareKit = dynamic(() => import('./share-kit').then(module => module.ShareKit), {
  ssr: false,
  loading: () => <LoadingPanel label="در حال آماده‌کردن ابزار معرفی صفحه…"/>,
});
const SubdomainEditor = dynamic(() => import('./subdomain-editor').then(module => module.SubdomainEditor), {
  ssr: false,
});
const ProfileEditor = dynamic(() => import('./profile-editor').then(module => module.ProfileEditor), {
  ssr: false,
  loading: () => <LoadingPanel label="در حال باز کردن ویرایشگر…"/>,
});

const ProviderReviews = dynamic(() => import('@/components/reviews/provider-reviews').then(m => m.ProviderReviews), { ssr:false });
type ContentKind = 'post' | 'story';
const contentTabs = [
  { id: 'post', label: 'نمونه‌کارها', icon: Grid3X3 },
  { id: 'story', label: 'استوری‌ها', icon: CircleUserRound },
] as const;
const mediaURL = (id: string) => '/v1/provider/media/' + encodeURIComponent(id);

export function ProfileScreen() {
  return <ProviderGate title="صفحهٔ من" active="/provider/profile/" ownHeading>
    {ctx => <Profile key={ctx.workspace.id} ctx={ctx}/>}
  </ProviderGate>;
}

function PortfolioItem({ item, onEdit }: { item: MediaItem; onEdit: (event: MouseEvent<HTMLButtonElement>) => void }) {
  const [unavailable, setUnavailable] = useState(false);
  const isVideo = item.mime === 'video/mp4';
  const expired = item.expires_at && Date.parse(item.expires_at) < Date.now();
  const badgeLabel = item.archived ? 'بایگانی' : expired ? 'پایان‌یافته' : '';
  const statusID = useId();
  return <button type="button" className="portfolio-item profile-media-item" onClick={onEdit}
    aria-describedby={badgeLabel || isVideo ? statusID : undefined}
    aria-label={`ویرایش ${item.kind === 'post' ? 'نمونه‌کار' : 'استوری'} ${item.caption || 'بدون توضیح'}`}>
    {isVideo || unavailable
      ? <div className="profile-media-fallback" aria-hidden="true">
        {isVideo ? <Play size={24}/> : <ImagePlus size={24}/>}
        <small>{isVideo ? 'ویدیو' : 'تصویر در دسترس نیست'}</small>
      </div>
      : <img src={mediaURL(item.media_id)} alt="" loading="lazy" decoding="async" onError={() => setUnavailable(true)}/>}
    {badgeLabel ? <span className="profile-media-badge" aria-hidden="true">{badgeLabel}</span> : null}
    {badgeLabel || isVideo ? <span className="sr-only" id={statusID}>{[isVideo ? 'ویدیو' : '', badgeLabel].filter(Boolean).join('، ')}</span> : null}
  </button>;
}

function OpenNotifiedDiscussion({ open }: { open: (id: string) => void }) {
  const review = notifiedReview(useSearchParams().get('review'));
  useEffect(() => { if (review) open(review); }, [review, open]);
  return null;
}

function Profile({ ctx }: { ctx: ProviderContext }) {
  const { api, workspace } = ctx;
  const { document, id, published, username, public_url, public_subdomain } = workspace;
  const [sharing, setSharing] = useState(false);
  const [feed, setFeed] = useState<MediaFeed | null>(null);
  const [error, setError] = useState<Error | null>(null);
  const [loading, setLoading] = useState(Boolean(id));
  const [tab, setTab] = useState<ContentKind>('post');
  const [reviewOpen, setReviewOpen] = useState(false);
  const reviewTrigger = useRef<HTMLButtonElement>(null);
  const [reviewFromNotice, setReviewFromNotice] = useState<string>();
  const openReviewFromNotice = useCallback((review: string) => { setReviewFromNotice(review); setReviewOpen(true); }, []);
  const [editor, setEditor] = useState<ProfileEdit | null>(null);
  const [notice, setNotice] = useState('');
  const readVersion = useRef(0);
  const editorTrigger = useRef<HTMLButtonElement | null>(null);
  const newContent = useRef<HTMLButtonElement>(null);
  const startedFromService = useRef(false);

  useEffect(() => {
    if (!feed || startedFromService.current) return;
    startedFromService.current = true;
    const url = new URL(window.location.href);
    const serviceID = url.searchParams.get('portfolio_service');
    if (!serviceID || !document.services.some(service => service.id === serviceID && !service.archived)) return;
    url.searchParams.delete('portfolio_service');
    window.history.replaceState(window.history.state, '', url.pathname + url.search + url.hash);
    setEditor({kind: 'post', item: null, initialServiceID:serviceID});
  }, [feed, document.services]);

  const load = useCallback(async (fresh = false) => {
    if (!id) return;
    const version = ++readVersion.current;
    setLoading(true);
    setError(null);
    try {
      const result = await api.call<MediaFeed>('/v1/provider/content', { fresh });
      if (version === readVersion.current) setFeed(result);
    } catch (reason) {
      if (version === readVersion.current && !(reason instanceof Error && reason.name === 'AbortError')) {
        setError(reason instanceof Error ? reason : new Error('دریافت محتوا ممکن نبود.'));
      }
    } finally {
      if (version === readVersion.current) setLoading(false);
    }
  }, [api, id]);

  useEffect(() => {
    void load();
    return () => { readVersion.current++; };
  }, [load]);

  function openEditor(trigger: HTMLButtonElement, kind: ProfileEdit['kind'], item: MediaItem | null = null) {
    editorTrigger.current = trigger;
    setEditor({ kind, item });
    setNotice('');
  }

  function closeEditor(refresh = false) {
    setEditor(null);
    if (refresh) void load(true);
  }

  const avatar = feed?.avatar_media_id;
  if (!id) {
    return <section className="empty-workspace provider-profile-empty" aria-labelledby="provider-profile-title">
      <CircleUserRound size={36} aria-hidden="true"/>
      <h1 id="provider-profile-title">اول آرایشگاهت را معرفی کن</h1>
      <p>بعد عکس پروفایل، نمونه‌کار و استوری‌ها را اضافه کن.</p>
      <Button asChild><Link href="/provider/setup/">تکمیل پروفایل</Link></Button>
    </section>;
  }

  const items = feed?.items.filter(item => item.kind === tab) ?? [];
  const createLabel = tab === 'post' ? 'نمونه‌کار تازه' : 'استوری تازه';
  return <div className="provider-profile-page">
    <section className="provider-profile-card" aria-labelledby="provider-profile-title">
      <div className="provider-profile-identity">
        <button type="button" className="social-avatar provider-profile-avatar"
          aria-label="تغییر عکس پروفایل" onClick={event => openEditor(event.currentTarget, 'avatar')} disabled={!feed}>
          <span aria-hidden="true">{document.name.trim().slice(0, 1) || 'و'}</span>
          {avatar ? <img key={avatar} src={mediaURL(avatar)} alt="" onError={event => { event.currentTarget.hidden = true; }}/> : null}
          <Camera size={17} aria-hidden="true"/>
        </button>
        <div className="provider-profile-identity-copy">
          <h1 id="provider-profile-title">{document.name}</h1>
          {document.owner_name ? <p>{document.owner_name}</p> : null}
          <span className="profile-publish-status" data-published={published}>{published ? 'صفحه منتشر شده' : 'پیش‌نویس صفحه'}</span>
        </div>
      </div>

      {document.bio || document.neighborhood || document.address || published
        ? <div className="provider-profile-details">
          {document.bio ? <p className="provider-profile-bio">{document.bio}</p> : null}
          {document.neighborhood || document.address ? <p className="provider-profile-location">
            <MapPin size={16} aria-hidden="true"/>
            <span>{[document.neighborhood, document.address].filter(Boolean).join('، ')}</span>
          </p> : null}
          {published ? <a className="provider-profile-public" href={publicProfileURL(username, public_url, public_subdomain)}>
            <ExternalLink size={16} aria-hidden="true"/><span>صفحهٔ عمومی</span>
          </a> : null}
        </div> : null}

      <div className="provider-profile-actions">
        <Button asChild variant="outline"><Link href="/provider/setup/"><Pencil size={16} aria-hidden="true"/>ویرایش صفحه</Link></Button>
        <Suspense fallback={null}><OpenNotifiedDiscussion open={openReviewFromNotice}/></Suspense>
        <Button type="button" variant="outline" ref={reviewTrigger} aria-haspopup="dialog" aria-expanded={reviewOpen} onClick={() => setReviewOpen(true)}>مدیریت نظرها</Button>
        {reviewOpen ? <ProviderReviews api={api} reviewFromNotice={reviewFromNotice} onClose={() => {
          setReviewOpen(false);
          setReviewFromNotice(undefined);
          const url = new URL(window.location.href);
          if (url.searchParams.has('review')) {
            url.searchParams.delete('review');
            window.history.replaceState(window.history.state, '', url.pathname + url.search + url.hash);
          }
        }} restoreFocus={() => reviewTrigger.current?.focus({ preventScroll: true })}/> : null}
        {published ? <Button type="button" variant="outline" aria-expanded={sharing} aria-controls="provider-profile-share"
          aria-label="لینک رزرو و ابزار معرفی صفحه" onClick={() => setSharing(value => !value)}>
          <Share2 size={16} aria-hidden="true"/>اشتراک صفحه
        </Button> : null}
      </div>
    </section>

    {published ? <div hidden={!sharing} id="provider-profile-share" className="provider-profile-share">
      {sharing ? <ShareKit username={username} name={document.name} address={document.address} publicURL={public_url} publicSubdomain={public_subdomain}/> : null}
    </div> : null}

    <SubdomainEditor ctx={ctx}/>

    <section className="provider-profile-portfolio" aria-label="ویترین محتوا">
      <div className="provider-profile-toolbar">
        <div className="provider-profile-tabs" role="group" aria-label="نوع محتوا">
          {contentTabs.map(({ id: kind, label, icon: Icon }) =>
            <button type="button" key={kind} aria-pressed={tab === kind} aria-controls="provider-profile-media"
              onClick={() => { setTab(kind); setNotice(''); }}>
              <Icon size={18} aria-hidden="true"/>{label}
            </button>)}
        </div>
        <Button type="button" ref={newContent} variant="outline" disabled={!feed}
          onClick={event => openEditor(event.currentTarget, tab)}>
          <Plus size={17} aria-hidden="true"/>{createLabel}
        </Button>
      </div>

      <RequestState error={error} retry={() => void load(true)}/>
      {notice ? <p role="status" className="autosave-toast">{notice}</p> : null}

      <div id="provider-profile-media" aria-busy={loading}>
        {loading && !feed ? <Skeleton label="در حال خواندن محتوا…" variant="grid"/> : null}
        {items.length > 0 ? <div className="portfolio-grid provider-profile-grid">
          {items.map(item => <PortfolioItem key={item.id + ':' + item.media_id} item={item}
            onEdit={event => openEditor(event.currentTarget, item.kind, item)}/>)}
        </div> : null}
        {!loading && !error && feed && items.length === 0
          ? <div className="provider-profile-empty-content">
            {tab === 'post' ? <ImagePlus size={32} aria-hidden="true"/> : <Store size={32} aria-hidden="true"/>}
            <h2>{tab === 'post' ? 'نمونه‌کارت را نشان بده' : 'یک لحظه از روزت'}</h2>
            <p>{tab === 'post' ? 'یک عکس روشن و توضیح کوتاه برای معرفی کارت کافی است.' : 'استوری پس از ۲۴ ساعت از صفحهٔ عمومی کنار می‌رود.'}</p>
          </div> : null}
      </div>
    </section>

    {editor && feed
      ? <ProfileEditor key={editor.kind + ':' + (editor.item?.id ?? 'new')} api={api} feed={feed} confirmPhoto
        edit={editor} services={document.services} onClose={closeEditor} onSaved={() => {
          closeEditor();
          setNotice('تغییرات ذخیره شد.');
          void load(true);
        }} restoreFocus={() => {
          const trigger = editorTrigger.current;
          (trigger?.isConnected ? trigger : newContent.current)?.focus({ preventScroll: true });
        }}/>
      : null}
  </div>;
}
