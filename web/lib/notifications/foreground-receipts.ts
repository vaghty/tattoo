import type { Realm } from '../api/client';
import type { NotificationAcknowledgment, NotificationDeviceList } from '../api/contract';
import type { SessionAPI } from '@/components/auth/session-provider';
import type { Notice } from './in-app';

// Transient, per-realm/session proof captured at the successful inbox read,
// not sampled from a possibly replaced session at the later toast gesture.
export type ReceiptOwner = Readonly<{ scope: string; csrf: string }>;
export const sameReceiptOwner = (a: ReceiptOwner | null, b: ReceiptOwner | null) =>
  !!a && !!b && a.scope === b.scope && a.csrf === b.csrf;

type Batch = { owner: ReceiptOwner; installation: string; ids: string[] };
const maxBatch = 16;
const maxSeen = 240;
const validID = /^[1-9][0-9]{0,18}$/;

// No notification payload, ID, binding or retry intent is persisted. A missing
// or failed receipt is conservative: the independently eligible push may
// still be delivered. Don't replay an ambiguous ACK in a later context.
export function createForegroundReceipts(
  api: Pick<SessionAPI, 'call'>,
  realm: Realm,
  currentOwner: () => ReceiptOwner | null,
  installation: () => string | null,
) {
  let offers = new WeakMap<Notice, ReceiptOwner>();
  const seen = new Set<string>();
  let queue: Batch | undefined;
  let timer: ReturnType<typeof setTimeout> | undefined;
  let inFlight: AbortController | undefined;
  let closed = false;

  function valid(batch: Batch) {
    return !closed && sameReceiptOwner(batch.owner, currentOwner()) && installation() === batch.installation;
  }
  function schedule() {
    if (!closed && queue && !timer && !inFlight) timer = setTimeout(() => {
      timer = undefined;
      void flush();
    }, 60);
  }
  async function flush() {
    const batch = queue;
    queue = undefined;
    if (!batch || !valid(batch)) return;
    const controller = new AbortController();
    inFlight = controller;
    try {
      const prefix = '/v1/' + realm;
      // Only a genuinely surfaced batch with an already stored installation
      // reaches this authorized GET. Never create or renew an installation here.
      const state = await api.call<NotificationDeviceList>(prefix + '/notification-devices',
        { fresh: true, signal: controller.signal, timeoutMs: 3000 });
      if (controller.signal.aborted || !valid(batch) || state?.remote_enabled !== true || !Array.isArray(state.devices)) return;
      const matches = state.devices.filter(row => row?.installation_id === batch.installation);
      if (matches.length !== 1) return;
      const device = matches[0], generation = device.binding_generation;
      if (device.transport !== 'fcm' || device.permission !== 'granted' ||
          typeof generation !== 'number' || !Number.isSafeInteger(generation) || generation < 1) return;
      const body: NotificationAcknowledgment = {
        ids: batch.ids, installation_id: batch.installation, binding_generation: generation,
      };
      // The server also verifies exact realm, session, installation, generation
      // and notification ownership atomically. A refreshed binding isn't revived.
      await api.call(prefix + '/notifications/ack', { method: 'POST', body, signal: controller.signal, timeoutMs: 3000 });
    } catch { /* No receipt guarantee on a failed or uncertain request. */ }
    finally {
      if (inFlight === controller) inFlight = undefined;
      schedule();
    }
  }

  return {
    offer(items: readonly Notice[], owner: ReceiptOwner | null) {
      if (closed || !sameReceiptOwner(owner, currentOwner()) || !owner) return;
      for (const item of items) if (!item.read_at && validID.test(item.id)) offers.set(item, owner);
    },
    surface(item: Notice) {
      const owner = offers.get(item);
      offers.delete(item);
      if (!owner || closed || seen.has(item.id) || !sameReceiptOwner(owner, currentOwner())) return;
      const id = installation();
      if (!id) return;
      if (queue && (!sameReceiptOwner(queue.owner, owner) || queue.installation !== id)) queue = undefined;
      queue ??= { owner, installation: id, ids: [] };
      if (queue.ids.length >= maxBatch) return;
      seen.add(item.id);
      if (seen.size > maxSeen) seen.delete(seen.values().next().value!);
      queue.ids.push(item.id);
      schedule();
    },
    cancel() {
      offers = new WeakMap();
      queue = undefined;
      clearTimeout(timer);
      timer = undefined;
      inFlight?.abort();
    },
    close() {
      closed = true;
      this.cancel();
      seen.clear();
    },
  };
}
