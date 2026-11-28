const numberFormat = new Intl.NumberFormat("fa-IR");
export const number = (value: number | bigint) => numberFormat.format(value);
export function money(raw: string) {
  if (!/^-?\d+$/.test(raw)) return "نامشخص";
  const amount = BigInt(raw),
    sign = amount < 0n ? "−" : "",
    absolute = amount < 0n ? -amount : amount;
  return `${sign}${number(absolute / 10n)}${absolute % 10n ? `٫${number(absolute % 10n)}` : ""} تومان`;
}
const dateOptions: Intl.DateTimeFormatOptions = {
  timeZone: "Asia/Tehran", year: "numeric", month: "long", day: "numeric",
  hour: "2-digit", minute: "2-digit",
};
const minuteFormat = new Intl.DateTimeFormat("fa-IR-u-ca-persian", dateOptions);
const secondFormat = new Intl.DateTimeFormat("fa-IR-u-ca-persian", { ...dateOptions, second: "2-digit" });

export function date(raw: string | null | undefined, precise = false) {
  const instant = raw ? Date.parse(raw) : NaN;
  if (!Number.isFinite(instant)) return "—";
  return (precise ? secondFormat : minuteFormat).format(instant);
}
export function gregorianDate(jalali: string): string | null {
  const value = latinDigits(jalali).trim();
  const match = /^(1[34]\d{2})\/(0?[1-9]|1[0-2])\/(0?[1-9]|[12]\d|3[01])$/.exec(
    value,
  );
  if (!match) return null;
  const year = +match[1],
    month = +match[2],
    day = +match[3];
  // Bounded calendar conversion through ICU; never guess Persian leap years.
  const fmt = new Intl.DateTimeFormat("en-u-ca-persian", {
    timeZone: "UTC",
    year: "numeric",
    month: "numeric",
    day: "numeric",
  });
  const start =
    Date.UTC(year + 621, 2, 15) + ((month - 1) * 30 + day - 1) * 86400000;
  for (let i = 0; i < 32; i++) {
    const d = new Date(start + i * 86400000),
      parts = fmt.formatToParts(d);
    const get = (key: string) =>
      Number(parts.find((x) => x.type === key)?.value);
    if (get("year") === year && get("month") === month && get("day") === day)
      return d.toISOString().slice(0, 10);
  }
  return null;
}
export function latinDigits(value: string) {
  return value.replace(/[۰-۹٠-٩]/g, (c) =>
    String(
      c.charCodeAt(0) >= 1776 ? c.charCodeAt(0) - 1776 : c.charCodeAt(0) - 1632,
    ),
  );
}
export function tehranNoon(day: string) {
  const target = Date.parse(`${day}T12:00:00Z`);
  const parts = new Intl.DateTimeFormat("en-CA", {
    timeZone: "Asia/Tehran",
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
    second: "2-digit",
    hourCycle: "h23",
  }).formatToParts(new Date(target));
  const get = (key: string) => parts.find((p) => p.type === key)?.value;
  const local = Date.parse(
    `${get("year")}-${get("month")}-${get("day")}T${get("hour")}:${get("minute")}:${get("second")}Z`,
  );
  return new Date(target - (local - target)).toISOString();
}
export function jalaliDay(day: string) {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(day)) return "";
  const parts = new Intl.DateTimeFormat("fa-IR-u-ca-persian", {
    timeZone: "Asia/Tehran",
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
  }).formatToParts(new Date(`${day}T12:00:00Z`));
  return ["year", "month", "day"]
    .map((key) => parts.find((p) => p.type === key)?.value)
    .join("/");
}

export function publicationStatus(value: unknown) {
  if (typeof value !== "boolean") return "unavailable";
  return value ? "published" : "draft";
}
