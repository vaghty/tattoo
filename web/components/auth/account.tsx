"use client";
import dynamic from 'next/dynamic';
import { SessionLoading } from '@/components/ui/loading';
const Account = dynamic(() => import('./account-panel'), { ssr: false, loading: () => <SessionLoading/> });
export default Account;
