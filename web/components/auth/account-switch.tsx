"use client";

import { useEffect, useState } from 'react';
import Link from 'next/link';
import { ChevronLeft, Store, UserRound } from 'lucide-react';
import type { Realm } from '@/lib/api/client';
import type { AuthProfile } from '@/lib/api/contract';
import { realmFromFence } from '@/lib/api/session-fence';
import { reachabilityEvent, siteOnline } from '@/lib/browser-request';
import { getPublicSite } from '@/lib/site-context';
import { useSession, type Session } from './session-provider';

const destinations = {
  customer: { href: '/account/', label: 'رفتن به حساب مشتری', Icon: UserRound },
  provider: { href: '/', label: 'رفتن به پنل کسب‌وکار', Icon: Store },
} as const;

function matches(session: Session, realm: Realm, id: string) {
  const snapshot = session.getSnapshot();
  return !snapshot.suspended && (snapshot.status === 'unknown'
    || (snapshot.status === 'authenticated' && snapshot.profile?.realm === realm && snapshot.profile.id === id));
}

async function verifiedProfile(session: Session, realm: Realm, signal: AbortSignal) {
  // A menu only checks availability. A raw GET never attempts refresh or
  // re-authentication, and none of the profile contents are displayed here.
  const profile = await session.api.request<AuthProfile>('/v1/' + realm + '/profile', { signal, timeoutMs: 8000 });
  return typeof profile?.id === 'string' && profile.id && profile.realm === realm
    && matches(session, realm, profile.id) ? profile.id : null;
}

type Proof = { source: string; target: string };

// Mount this row only while its menu is open. The destination's own auth
// gate still decides access; this proof controls only whether to offer a link.
export function AccountSwitch({ current, onNavigate }: { current: Realm; onNavigate: () => void }) {
  const other = current === 'customer' ? 'provider' : 'customer';
  const from = useSession(current), to = useSession(other);
  const { session: source, status, suspended, profile } = from;
  const { session: target } = to;
  const knownSource = status === 'authenticated' && profile?.realm === current ? profile.id : null;
  const [proof, setProof] = useState<Proof | null>(null);

  useEffect(() => {
    let pending: AbortController | null = null;
    const invalidate = () => {
      pending?.abort();
      pending = null;
      setProof(null);
    };
    const check = () => {
      invalidate();
      if (document.hidden || !siteOnline() || getPublicSite()?.tenant || suspended
        || status === 'anonymous' || status === 'error') return;
      const controller = new AbortController();
      pending = controller;
      const signal = controller.signal;
      void (async () => {
        // The current protected page already owns its verified profile. Only
        // a public page such as Discover needs a current-realm GET as well.
        const ownID = knownSource ?? await verifiedProfile(source, current, signal);
        if (!ownID || signal.aborted || !matches(source, current, ownID)) return;
        const otherID = await verifiedProfile(target, other, signal);
        if (otherID && !signal.aborted && !document.hidden && siteOnline()
          && matches(source, current, ownID) && matches(target, other, otherID)) {
          setProof({ source: ownID, target: otherID });
        }
      })().catch(() => { /* An unknown, expired, or inaccessible realm stays hidden. */ });
    };
    const storage = (event: StorageEvent) => {
      if (event.key === null || realmFromFence(event.key)) invalidate();
    };
    const channel = 'BroadcastChannel' in window ? new BroadcastChannel('barbers-session') : null;
    if (channel) channel.onmessage = invalidate;
    check();
    window.addEventListener('storage', storage);
    window.addEventListener('barbers-session', invalidate);
    window.addEventListener('offline', invalidate);
    window.addEventListener('online', check);
    window.addEventListener(reachabilityEvent, check);
    document.addEventListener('visibilitychange', check);
    return () => {
      pending?.abort();
      channel?.close();
      window.removeEventListener('storage', storage);
      window.removeEventListener('barbers-session', invalidate);
      window.removeEventListener('offline', invalidate);
      window.removeEventListener('online', check);
      window.removeEventListener(reachabilityEvent, check);
      document.removeEventListener('visibilitychange', check);
    };
  }, [source, target, current, other, status, suspended, knownSource]);

  function allowed() {
    return proof && !document.hidden && siteOnline()
      && matches(source, current, proof.source) && matches(target, other, proof.target);
  }
  if (!allowed()) return null;

  const { href, label, Icon } = destinations[other];
  return <li><Link href={href} prefetch={false}
    onClick={event => { if (!allowed()) event.preventDefault(); }} onNavigate={onNavigate}>
    <Icon size={20} aria-hidden="true"/><span>{label}</span><ChevronLeft size={17} aria-hidden="true"/>
  </Link></li>;
}
