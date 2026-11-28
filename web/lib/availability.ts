/** Public slots come exclusively from the duration-aware availability endpoint. */
export type AvailableSlot = { start: string; end: string };
export const AVAILABILITY_HORIZON = 60;
export function availabilityDate(date: string, offset: number): string {
  return new Date(Date.parse(date + 'T12:00:00Z') + offset * 86400000).toISOString().slice(0, 10);
}
export function availabilityWindow(today: string, offset: number, size = 7): string[] {
  if (!Number.isInteger(offset) || offset < 0 || offset > AVAILABILITY_HORIZON) return [];
  return Array.from({ length: Math.min(size, AVAILABILITY_HORIZON - offset + 1) }, (_, i) => availabilityDate(today, offset + i));
}
export function futureSlots(date: string, slots: AvailableSlot[], now = Date.now()): AvailableSlot[] {
  const seen = new Set<string>();
  return slots.filter(slot => {
    if (!/^([01]\d|2[0-3]):[0-5]\d$/.test(slot.start) || seen.has(slot.start)) return false;
    if (!(Date.parse(`${date}T${slot.start}:00+03:30`) > now)) return false;
    seen.add(slot.start); return true;
  }).map(({ start, end }) => ({ start, end })).sort((a, b) => a.start.localeCompare(b.start));
}
export async function loadAvailabilityWindow<T>(dates: string[], load: (date: string) => Promise<T>, signal: AbortSignal): Promise<T[]> {
  const results: T[] = new Array(dates.length); let next = 0, failed = false;
  await Promise.all(Array.from({ length: Math.min(3, dates.length) }, async () => {
    while (!failed && next < dates.length) {
      if (signal.aborted) throw new DOMException('Request cancelled', 'AbortError');
      const index = next++;
      try { results[index] = await load(dates[index]); } catch (error) { failed = true; throw error; }
    }
  }));
  if (signal.aborted) throw new DOMException('Request cancelled', 'AbortError');
  return results;
}
