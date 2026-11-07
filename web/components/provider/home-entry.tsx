"use client";
import { useEffect } from 'react';
import dynamic from 'next/dynamic';
import { useSession } from '@/components/auth/session-provider';
import { Loading, SessionLoading } from '@/components/ui/loading';

const Home = dynamic(() => import('./home').then(module => module.HomeScreen), { loading: () => <SessionLoading/> });
const RequestState = dynamic(() => import('@/components/ui/request-state').then(module => module.RequestState), { loading: () => <Loading label="در حال آماده‌سازی پیام…"/> });

// Anonymous visits do not download the appointment/inbox/dialog graph.
export function HomeEntry({ guest }: { guest: React.ReactNode }) {
  const { session, status, error } = useSession('provider');
  useEffect(() => { void session.ensure(); }, [session]);
  if (status === 'anonymous') return <>{guest}</>;
  if (status === 'error') return <main id="main" className="session-error"><RequestState error={error} retry={() => void session.ensure(true)}/></main>;
  if (status !== 'authenticated') return <SessionLoading/>;
  return <Home guest={guest}/>;
}
