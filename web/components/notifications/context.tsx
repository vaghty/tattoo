"use client";
import { useSyncExternalStore } from 'react';
import type { Realm } from '@/lib/api/client';
import type { Notice, NoticePage } from '@/lib/notifications/in-app';

const idle = () => {};
export const initialNotificationSnapshot = {
  realm: null as Realm | null,
  scope: '',
  page: { items: [], unread_count: 0, next_cursor: '' } as NoticePage,
  loading: true,
  error: null as Error | null,
  revision: 0,
  connected: false,
  online: true,
  toasts: [] as Notice[],
  toastEnabled: true,
};
export type InAppSnapshot = typeof initialNotificationSnapshot;
export type InAppState = InAppSnapshot & {
  refresh: () => void;
  dismiss: (id: string) => void;
  mark: (ids: string[], all?: boolean) => Promise<void>;
  toggleToasts: (on: boolean) => void;
};
const initial = { ...initialNotificationSnapshot, refresh: idle, dismiss: idle, mark: async () => {}, toggleToasts: idle };
let value: InAppState = initial;
const callbacks = new Set<() => void>();
const subscribe = (fn: () => void) => { callbacks.add(fn); return () => { callbacks.delete(fn); }; };
export function publishNotifications(next: InAppState) {
  value = next;
  callbacks.forEach(fn => fn());
}
export const useInAppNotifications = () => useSyncExternalStore(subscribe, () => value, () => initial);
