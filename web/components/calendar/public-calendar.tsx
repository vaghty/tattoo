"use client";
import { LoadingPanel } from "@/components/ui/loading";
import { useCallback, useEffect, useRef, useState } from 'react';
import { createClient } from '@/lib/api/client';
import type { CalendarRange } from '@/lib/api/contract';
import { today } from '@/lib/format';
import dynamic from 'next/dynamic';
const Schedule = dynamic(() => import('@/components/calendar/schedule').then(m => m.Schedule), { ssr: false, loading: () => <LoadingPanel label="در حال آماده‌کردن تقویم…" size="sm" minHeight={80}/> });
export function PublicCalendar({ username }: { username: string }) {
 const [date, setDate] = useState(today), api = useRef(createClient());
 useEffect(() => { const client = api.current; return () => client.dispose(); }, []);
 const load = useCallback((from: string, to: string, signal: AbortSignal) => api.current.request<CalendarRange>(`/v1/public/businesses/${encodeURIComponent(username)}/calendar?from=${from}&to=${to}`, { signal }), [username]);
 return <section className="public-calendar"><h2>تقویم و زمان‌های آزاد</h2><Schedule date={date} onDateChange={setDate} load={load} onSelect={s => window.location.assign(`/booking/?business=${encodeURIComponent(username)}&date=${s.date}&start=${s.start}`)}/></section>;
}
