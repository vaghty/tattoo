/** A small projection of the two existing, independently audited dashboard reads. */
export const CASE_PREVIEW_LIMIT = 5;
export const DASHBOARD_STALE_MS = 5 * 60 * 1000;
const FUTURE_CLOCK_TOLERANCE_MS = 60 * 1000;

export type CaseFilter = "all" | "urgent" | "mine" | "unassigned";

export function casePreviewPath(filter: CaseFilter, staffID: string) {
  const params = new URLSearchParams({
    limit: String(CASE_PREVIEW_LIMIT),
    status: "active",
  });
  if (filter === "urgent") params.set("priority", "urgent");
  if (filter === "mine") params.set("owner", staffID);
  if (filter === "unassigned") params.set("owner", "unassigned");
  return `/cases?${params}`;
}

export function asRecord(value: unknown): Record<string, unknown> | null {
  return typeof value === "object" && value !== null && !Array.isArray(value)
    ? (value as Record<string, unknown>)
    : null;
}

export function dashboardCount(value: unknown): number | null {
  return typeof value === "number" && Number.isSafeInteger(value) && value >= 0
    ? value
    : null;
}

export function sourceTimestamp(value: unknown): string | null {
  if (typeof value !== "string") return null;
  const match =
    /^(\d{4})-(\d{2})-(\d{2})T(?:[01]\d|2[0-3]):[0-5]\d:[0-5]\d(?:\.\d+)?(?:Z|[+-](?:[01]\d|2[0-3]):[0-5]\d)$/.exec(
      value,
    );
  if (!match) return null;
  const [year, month, day] = match.slice(1).map(Number);
  const leap = year % 4 === 0 && (year % 100 !== 0 || year % 400 === 0);
  const monthDays = [
    31,
    leap ? 29 : 28,
    31,
    30,
    31,
    30,
    31,
    31,
    30,
    31,
    30,
    31,
  ];
  // Date.parse can silently turn Feb 31 into a March dashboard drill-through.
  if (!year || month < 1 || month > 12 || day < 1 || day > monthDays[month - 1])
    return null;
  return Number.isFinite(Date.parse(value)) ? value : null;
}

export function snapshotState(raw: unknown, now: number) {
  const at = sourceTimestamp(raw);
  if (!at || Date.parse(at) - now > FUTURE_CLOCK_TOLERANCE_MS)
    return { kind: "unknown", at: null } as const;
  if (now - Date.parse(at) >= DASHBOARD_STALE_MS)
    return { kind: "stale", at } as const;
  return { kind: "current", at } as const;
}

const tehranDay = new Intl.DateTimeFormat("en", {
  timeZone: "Asia/Tehran",
  calendar: "gregory",
  numberingSystem: "latn",
  year: "numeric",
  month: "2-digit",
  day: "2-digit",
});

export function tehranDateKey(at: string): string {
  const parts = tehranDay.formatToParts(new Date(at));
  return ["year", "month", "day"]
    .map((key) =>
      parts
        .find((part) => part.type === key)!
        .value.padStart(key === "year" ? 4 : 2, "0"),
    )
    .join("-");
}

type CasePriority = "urgent" | "high" | "normal";
type CaseStatus = "open" | "investigating" | "paused" | "escalated";
type CaseRow = {
  id: string;
  title: string;
  priority: CasePriority;
  status: CaseStatus;
  ownerID: string | null | undefined;
  ownerName: string | null;
  dueAt: string | null | undefined;
};
export type CasePreview = {
  total: number;
  rows: CaseRow[];
  asOf: unknown;
};

function isPriority(value: unknown): value is CasePriority {
  return value === "urgent" || value === "high" || value === "normal";
}

function isActiveCase(value: unknown): value is CaseStatus {
  // The backend's active filter is status != resolved, including paused cases.
  return (
    value === "open" ||
    value === "investigating" ||
    value === "paused" ||
    value === "escalated"
  );
}

export function parseCasePreview(raw: unknown): CasePreview | null {
  const data = asRecord(raw);
  const total = dashboardCount(data?.total);
  if (
    total === null ||
    !Array.isArray(data?.items) ||
    data.items.length !== Math.min(CASE_PREVIEW_LIMIT, total)
  ) {
    return null;
  }

  const rows: CaseRow[] = [];
  const ids = new Set<string>();
  for (const rawRow of data.items) {
    const row = asRecord(rawRow);
    if (
      !row ||
      typeof row.id !== "string" ||
      !row.id ||
      ids.has(row.id) ||
      typeof row.title !== "string" ||
      !row.title.trim() ||
      !isPriority(row.priority) ||
      !isActiveCase(row.status)
    ) {
      return null;
    }
    ids.add(row.id);
    rows.push({
      id: row.id,
      title: row.title,
      status: row.status,
      priority: row.priority,
      ownerID:
        row.owner_id === null ||
        (typeof row.owner_id === "string" && row.owner_id)
          ? row.owner_id
          : undefined,
      ownerName:
        typeof row.owner_name === "string" && row.owner_name.trim()
          ? row.owner_name
          : null,
      // Null is a known "no deadline"; an absent/corrupt field isn't.
      dueAt:
        row.due_at === null ? null : (sourceTimestamp(row.due_at) ?? undefined),
    });
  }
  return { rows, total, asOf: data.as_of };
}
