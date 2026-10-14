"use client";
import { useEffect, useRef } from 'react';
import { useProviderLive } from './live';
export function useCalendarLive(onChange: () => void) {
 const { revision, connected } = useProviderLive();
 const callback = useRef(onChange); callback.current = onChange;
 useEffect(() => { if (revision) callback.current(); }, [revision]);
 return connected;
}
