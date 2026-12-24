import type { ManualBooking } from '../../lib/api/contract';
import { isDateKey } from '../../lib/persian-date.ts';
import { minute, type Selection } from './model.ts';

type Client = { client_id: string; new_client?: never } |
  { new_client: { name: string; phone: string }; client_id?: never };
export type TattooManualBooking = Extract<ManualBooking, {kind: 'tattoo_manual'}> & Client;
const clock = /^(?:[01]\d|2[0-3]):[0-5]\d$/;
const present = (v: unknown): v is string => typeof v === 'string' && v.trim().length > 0;
const record = (v: unknown): v is Record<string, unknown> => !!v && typeof v === 'object' && !Array.isArray(v);

// The calendar's end is a local preview. The typed server command receives
// duration, not a service, arbitrary price, or end supplied by the browser.
export function tattooManualBooking(selection: Selection, client: Client): TattooManualBooking | null {
  const { date, start, end } = selection;
  if (!isDateKey(date) || !clock.test(start) || !clock.test(end) || minute(start) % 5 !== 0) return null;
  const duration_minutes = minute(end) - minute(start);
  if (duration_minutes < 5 || duration_minutes > 480 || duration_minutes % 5 !== 0) return null;
  const base = { kind: 'tattoo_manual' as const, date, start, duration_minutes };
  if (client.new_client === undefined && present(client.client_id)) return { ...base, client_id: client.client_id };
  if (client.client_id === undefined && present(client.new_client?.name) && present(client.new_client?.phone)) {
    return { ...base, new_client: { name: client.new_client.name, phone: client.new_client.phone } };
  }
  return null;
}

// A malformed 2xx is an uncertain outcome, not a successful appointment.
// Compare to the immutable attempt, not the current editable form.
export function tattooManualReceipt(value: unknown, body: unknown): boolean {
  if (!record(value) || !record(body) || body.kind !== 'tattoo_manual') return false;
  if (typeof body.date !== 'string' || typeof body.start !== 'string' || !isDateKey(body.date) || !clock.test(body.start)) return false;
  const start = Date.parse(body.date + 'T' + body.start + ':00+03:30');
  const duration = body.duration_minutes;
  return Number.isFinite(start) && typeof duration === 'number' && Number.isInteger(duration) && duration >= 5 && duration <= 480 && duration % 5 === 0 &&
    value.kind === 'tattoo_manual' && present(value.id) && present(value.client_id) && present(value.client_name) &&
    (body.client_id === undefined ? record(body.new_client) && body.new_client.name === value.client_name : value.client_id === body.client_id) &&
    value.service_id === '' && value.service_name === 'جلسه تتو' && value.price_rial === '' && value.payment_mode === 'none' &&
    value.customer_booking === false && value.online_rial === '0' && value.offline_rial === '0' &&
    Array.isArray(value.services) && value.services.length === 0 && value.status === 'confirmed' && value.version === 1 &&
    typeof value.starts_at === 'string' && Date.parse(value.starts_at) === start &&
    typeof value.ends_at === 'string' && Date.parse(value.ends_at) === start + duration * 60_000;
}
