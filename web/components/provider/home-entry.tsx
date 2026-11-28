"use client";
import { useEffect } from 'react';
import dynamic from 'next/dynamic';
import { useSession } from '@/components/auth/session-provider';
import { SessionLoading } from '@/components/ui/loading';

const Home = dynamic(() => import('./home').then(module => module.HomeScreen), { loading: () => <SessionLoading/> });

// Anonymous visits do not download the appointment/inbox/dialog graph.
export function HomeEntry({ guest }: { guest: React.ReactNode }) {
  const { session, status } = useSession('provider');
  useEffect(() => { void session.ensure(); }, [session]);
  if (status !== 'authenticated') return <>{guest}</>;
  return <Home guest={guest}/>;
}
