"use client";
import { useEffect, useRef, useState } from 'react';
import { Heart } from 'lucide-react';
import { useSession, type Session } from '@/components/auth/session-provider';
import { Button, buttonVariants } from '@/components/ui/button';
import { RequestState } from '@/components/ui/request-state';
import { commandKey, RequestError } from '@/lib/api/client';
import { getPublicSite } from '@/lib/site-context';
import './favorites.css';

const label = 'ذخیرهٔ کسب‌وکار';
const invalidResponse = () => new Error('وضعیت ذخیره دریافت نشد. دوباره تلاش کن.');
const favoritePath = (id: string) => '/v1/customer/favorites/' + encodeURIComponent(id);
const readSaved = (result: { saved: boolean }): boolean => {
  if (typeof result?.saved !== 'boolean') throw invalidResponse();
  return result.saved;
};

export function ownsFavorites(session: Session, owner: string): boolean {
  const snapshot = session.getSnapshot();
  return snapshot.status === 'authenticated' && !snapshot.suspended && snapshot.profile?.id === owner;
}

export function BusinessFavorite({ businessID, username }: { businessID: string; username: string }) {
  const site = getPublicSite();
  // Tenant auth is host-only. A link may go to the server-attested apex profile;
  // never forward these credentials or load a customer-wide list on a tenant.
  if (site?.tenant) return <Button asChild variant="outline"><a href={site.apex_origin + '/business/@' + encodeURIComponent(username)}>
    <Heart size={17} aria-hidden="true"/>ذخیره در وقتی
  </a></Button>;
  return <FavoriteDisclosure key={businessID} businessID={businessID}/>;
}

function FavoriteDisclosure({ businessID }: { businessID: string }) {
  const [opened, setOpened] = useState(false);
  return <details className="customer-favorite-disclosure" onToggle={event => {
    if (event.currentTarget.open) setOpened(true);
  }}>
    <summary className={buttonVariants({ variant: 'outline' })}>
      <Heart size={17} aria-hidden="true"/>علاقه‌مندی
    </summary>
    {opened && <div className="customer-favorite-panel"><ApexFavorite businessID={businessID}/></div>}
  </details>;
}

function ApexFavorite({ businessID }: { businessID: string }) {
  const { session, profile, status, suspended, error } = useSession('customer');
  useEffect(() => { void session.ensure(); }, [session]);
  if (status === 'unknown' || suspended) {
    return <Button type="button" variant="outline" aria-busy="true" disabled><Heart size={17} aria-hidden="true"/>{label}</Button>;
  }
  if (status === 'anonymous') {
    // The existing /account/ shell runs customer OTP. Do not retain or
    // automatically submit the requested save during/after authentication.
    return <Button asChild variant="outline"><a href="/account/" aria-label="ورود به حساب مشتری برای ذخیرهٔ کسب‌وکار">
      <Heart size={17} aria-hidden="true"/>{label}
    </a></Button>;
  }
  if (status === 'error') return <RequestState error={error} retry={() => void session.ensure(true)}/>;
  if (!profile) return null;
  return <FavoriteStatus key={profile.id + ':' + businessID} businessID={businessID} owner={profile.id} session={session}/>;
}

function FavoriteStatus({ businessID, owner, session }: FavoriteIdentity) {
  const [saved, setSaved] = useState<boolean | null>(null), [error, setError] = useState<Error | null>(null);
  const [retry, setRetry] = useState(0);
  useEffect(() => {
    const read = new AbortController();
    setError(null);
    void session.api.call<{ saved: boolean }>(favoritePath(businessID), { signal: read.signal, fresh: true }).then(result => {
      if (!read.signal.aborted && ownsFavorites(session, owner)) setSaved(readSaved(result));
    }).catch(cause => {
      if (!read.signal.aborted && ownsFavorites(session, owner)) setError(cause instanceof Error && cause.name !== 'AbortError' ? cause : invalidResponse());
    });
    return () => read.abort();
  }, [businessID, owner, session, retry]);
  if (error) return <RequestState error={error} retry={() => setRetry(value => value + 1)}/>;
  if (saved === null) return <Button type="button" variant="outline" aria-busy="true" disabled><Heart size={17} aria-hidden="true"/>{label}</Button>;
  return <FavoriteButton businessID={businessID} owner={owner} session={session} initialSaved={saved}/>;
}

interface FavoriteIdentity { businessID: string; owner: string; session: Session }
interface FavoriteAttempt { key: string; saved: boolean }

// One change at a time for this row. Results are memory-only and bound to the
// current identity. A timeout is not a failed save and cannot become a toggle.
export function FavoriteButton({ businessID, owner, session, initialSaved, removeName, onCommit }: FavoriteIdentity & {
  initialSaved: boolean;
  removeName?: string;
  onCommit?: (saved: boolean) => void;
}) {
  const [confirmed, setConfirmed] = useState(initialSaved), [optimistic, setOptimistic] = useState<boolean | null>(null);
  const [error, setError] = useState<Error | null>(null), [notice, setNotice] = useState('');
  const pending = useRef<FavoriteAttempt | null>(null), active = useRef<AbortController | null>(null);
  const busy = optimistic !== null;
  const uncertain = pending.current !== null && !busy;
  useEffect(() => () => active.current?.abort(), []);
  async function write(saved: boolean) {
    if (active.current || !ownsFavorites(session, owner)) return;
    const previous = pending.current, attempt = previous ?? { saved, key: commandKey() };
    const request = new AbortController();
    pending.current = attempt;
    active.current = request;
    setOptimistic(attempt.saved);
    setError(null);
    setNotice('');
    const current = () => !request.signal.aborted && ownsFavorites(session, owner);
    // A malformed acknowledgement does not tell us whether the DB committed.
    let responseArrived = false;
    try {
      const result = await session.api.call<{ saved: boolean }>(favoritePath(businessID), {
        method: 'PUT', body: { saved: attempt.saved }, key: attempt.key, signal: request.signal,
      });
      if (!current()) return;
      responseArrived = true;
      const canonical = readSaved(result);
      pending.current = null;
      setConfirmed(canonical);
      setNotice(canonical ? 'کسب‌وکار ذخیره شد.' : 'از ذخیره‌شده‌ها برداشته شد.');
      onCommit?.(canonical);
    } catch (cause) {
      if (!current()) return;
      const knownError = cause instanceof RequestError;
      const outcomeUnknown = responseArrived || !knownError || cause.outcomeUnknown || cause.code === 'command.in_flight';
      if (outcomeUnknown || previous) {
        setError(new RequestError(knownError ? cause.status : 0, {
          code: 'favorites.unresolved',
          message: 'نتیجهٔ درخواست روشن نیست. همان درخواست را دوباره بررسی کن.',
          request_id: knownError ? cause.requestID : '',
        }, knownError ? cause.retryAfter : null, true));
      } else {
        pending.current = null;
        setError(cause);
      }
    } finally {
      if (active.current === request) active.current = null;
      if (current()) setOptimistic(null);
    }
  }
  const displayed = optimistic ?? confirmed;
  return <div className="customer-favorite-control">
    {removeName !== undefined ? <Button type="button" variant="outline" size="sm" disabled={busy || uncertain || Boolean(error)}
      aria-label={'برداشتن از ذخیره‌شده‌ها: ' + removeName} onClick={() => void write(false)}>برداشتن</Button>
      : <Button type="button" variant="outline" aria-pressed={displayed} aria-busy={busy} disabled={busy || uncertain || Boolean(error)}
        onClick={() => void write(!confirmed)}>
        <Heart size={17} aria-hidden="true" fill={displayed ? 'currentColor' : 'none'}/>{label}
      </Button>}
    {removeName === undefined && <span className="sr-only" role="status">{notice}</span>}
    <RequestState error={error} retry={error ? () => void write(pending.current?.saved ?? (removeName === undefined ? !confirmed : false)) : undefined}/>
  </div>;
}
