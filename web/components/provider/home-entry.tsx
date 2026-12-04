"use client";
import { useEffect } from 'react';
import dynamic from 'next/dynamic';
import { useSession } from '@/components/auth/session-provider';
import { useOfflineRead } from '@/components/auth/use-offline-read';
import { SessionLoading } from '@/components/ui/loading';

const Home = dynamic(() => import('./home').then(module => module.HomeScreen), { loading: () => <SessionLoading/> });

// Anonymous visits do not download the appointment/inbox/dialog graph.
export function HomeEntry({ guest }: { guest: React.ReactNode }) {
  const { session, status, profile } = useSession('provider');
  const offline = useOfflineRead(session);
  useEffect(() => { void session.ensure(); }, [session]);
  // Keep the landing page and its scoped retry mounted for unresolved accounts.
  // Only a previously confirmed provider can return to this tab's offline home.
  if (status !== 'authenticated' && !(offline.unavailable && profile)) return <>{guest}</>;
  return <Home guest={guest}/>;
}
