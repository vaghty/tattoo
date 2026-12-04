import { dateKey } from '../../lib/format.ts';

type Visit =
  | { kind: 'none' }
  | { kind: 'unavailable' }
  | { kind: 'recorded'; timestamp: string; date: string };

type CRMRecord = {
  client: { id: string; archived: boolean };
  last_visit: string | null;
  next_visit: string | null;
  completed_appointments: number;
};

const timestampPattern = /^\d{4}-\d{2}-\d{2}T(?:[01]\d|2[0-3]):[0-5]\d:[0-5]\d(?:\.\d{1,9})?(?:Z|[+-](?:[01]\d|2[0-3]):[0-5]\d)$/;

function readVisit(input: string | null): Visit {
  if (input === null) return { kind: 'none' };
  if (typeof input !== 'string' || !timestampPattern.test(input)) return { kind: 'unavailable' };
  const day = input.slice(0, 10), dateOnly = new Date(day + 'T00:00:00Z');
  const timestamp = new Date(input);
  if (!Number.isFinite(dateOnly.getTime()) || dateOnly.toISOString().slice(0, 10) !== day || !Number.isFinite(timestamp.getTime())) {
    return { kind: 'unavailable' };
  }
  return { kind: 'recorded', timestamp: input, date: dateKey(timestamp) };
}

export function clientLifecycle(record: CRMRecord) {
  const last = readVisit(record.last_visit), next = readVisit(record.next_visit);
  const completed = Number.isSafeInteger(record.completed_appointments) && record.completed_appointments >= 0
    ? record.completed_appointments : null;
  if (record.client.archived) return { kind: 'archived', last, next, completed, action: null } as const;

  // Server next_visit can include an in-progress appointment whose start has passed.
  // Never infer its state from the device clock or guess an appointment ID.
  if (next.kind === 'recorded') {
    return { kind: 'scheduled', last, next, completed, action: {
      kind: 'calendar', href: '/provider/calendar/?' + new URLSearchParams({ date: next.date }),
    } } as const;
  }
  if (next.kind === 'unavailable') return { kind: 'unavailable', last, next, completed, action: null } as const;

  const kind = completed === 0 && last.kind === 'none' ? 'first' : 'unscheduled';
  return { kind, last, next, completed, action: {
    kind: 'book', href: '/provider/calendar/?' + new URLSearchParams({ book: '1', client: record.client.id }),
  } } as const;
}
