"use client";
import { useEffect, useRef, useState } from 'react';
import type { Session } from '@/components/auth/session-provider';
import { Button } from '@/components/ui/button';
import { RequestState } from '@/components/ui/request-state';
import { FavoriteButton, ownsFavorites } from './business-favorite';
import './favorites.css';

type FavoriteBusiness = { business_id: string; username: string; name: string };
type FavoritesPage = { items: FavoriteBusiness[]; next_cursor: string };

export function SavedBusinesses({ session, owner }: { session: Session; owner: string }) {
  const [items, setItems] = useState<FavoriteBusiness[]>([]), [cursor, setCursor] = useState('');
  const [busy, setBusy] = useState(true), [error, setError] = useState<Error | null>(null);
  const [notice, setNotice] = useState('');
  const heading = useRef<HTMLHeadingElement>(null), read = useRef<AbortController | null>(null);
  const failedCursor = useRef('');
  // A list read in flight must not reintroduce a just-removed row.
  const removed = useRef(new Set<string>());
  async function load(after: string) {
    if (!ownsFavorites(session, owner)) return;
    read.current?.abort();
    const request = new AbortController();
    read.current = request;
    const current = () => !request.signal.aborted && ownsFavorites(session, owner);
    setBusy(true);
    setError(null);
    try {
      const path = '/v1/customer/favorites' + (after ? '?' + new URLSearchParams({ cursor: after }) : '');
      const result = await session.api.call<FavoritesPage>(path, { signal: request.signal, fresh: true });
      if (!current()) return;
      if (!Array.isArray(result?.items) || typeof result.next_cursor !== 'string') throw new Error('فهرست ذخیره‌شده‌ها دریافت نشد.');
      const page = result.items.filter(item => item && typeof item.business_id === 'string' && typeof item.username === 'string' && typeof item.name === 'string');
      setItems(previous => {
        const merged = new Map((after ? previous : []).map(item => [item.business_id, item]));
        for (const item of page) if (!removed.current.has(item.business_id)) merged.set(item.business_id, item);
        return [...merged.values()];
      });
      setCursor(result.next_cursor);
    } catch (cause) {
      if (!current()) return;
      failedCursor.current = after;
      setError(cause instanceof Error && cause.name !== 'AbortError' ? cause : new Error('فهرست ذخیره‌شده‌ها دریافت نشد. دوباره تلاش کن.'));
    } finally {
      if (read.current === request) {
        read.current = null;
        if (current()) setBusy(false);
      }
    }
  }
  useEffect(() => {
    void load('');
    return () => read.current?.abort();
  }, [session, owner]); // eslint-disable-line react-hooks/exhaustive-deps
  function remove(item: FavoriteBusiness) {
    removed.current.add(item.business_id);
    setItems(rows => rows.filter(row => row.business_id !== item.business_id));
    setNotice(item.name + ' از ذخیره‌شده‌ها برداشته شد.');
    heading.current?.focus({ preventScroll: true });
  }
  return <section className="customer-saved-businesses" aria-labelledby="customer-saved-businesses-title">
    <h2 id="customer-saved-businesses-title" tabIndex={-1} ref={heading}>کسب‌وکارهای ذخیره‌شده</h2>
    <p>این فهرست فقط برای خودت نمایش داده می‌شود.</p>
    <span className="sr-only" role="status">{notice}</span>
    <RequestState pending={busy} error={error} retry={() => void load(failedCursor.current)}/>
    {!busy && !error && !items.length && !cursor ? <p>هنوز کسب‌وکاری ذخیره نکرده‌ای. <a href="/discover/">دیدن کسب‌وکارها</a></p> : null}
    {items.length > 0 ? <ul>
      {items.map(item => <li key={item.business_id}>
        <a href={'/business/@' + encodeURIComponent(item.username)}><bdi>{item.name}</bdi></a>
        <FavoriteButton businessID={item.business_id} owner={owner} session={session} initialSaved removeName={item.name}
          onCommit={saved => { if (!saved) remove(item); }}/>
      </li>)}
    </ul> : null}
    {cursor && !error ? <Button type="button" variant="outline" size="sm" disabled={busy} onClick={() => void load(cursor)}>نمایش بیشتر</Button> : null}
  </section>;
}
