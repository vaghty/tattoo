import { latinDigits } from "./format.ts";

/** Exact bounded integer form input; no floating-point money or coercion. */
export function unsigned(raw: string, maximum: number, minimum = 0): number {
  const value = latinDigits(raw).trim();
  if (!/^\d+$/.test(value)) throw Error("عدد صحیح معتبر وارد کنید.");
  const n = Number(value);
  if (!Number.isSafeInteger(n) || n < minimum || n > maximum)
    throw Error("مقدار خارج از محدوده است.");
  return n;
}
export function tomanToRial(raw: string): string {
  return (BigInt(unsigned(raw, 1_000_000_000, 1)) * 10n).toString();
}
export function rialToToman(raw: string): string {
  if (
    !/^(0|[1-9]\d*)$/.test(raw) ||
    BigInt(raw) % 10n !== 0n ||
    BigInt(raw) > 10_000_000_000n
  )
    throw Error("مبلغ ریال معتبر نیست.");
  return (BigInt(raw) / 10n).toString();
}
const tehran = new Intl.DateTimeFormat("en-CA", {
  timeZone: "Asia/Tehran",
  year: "numeric",
  month: "2-digit",
  day: "2-digit",
  hour: "2-digit",
  minute: "2-digit",
  hourCycle: "h23",
});
export function tehranLocal(instant: Date): string {
  const parts = tehran.formatToParts(instant);
  const g = (key: string) => parts.find((p) => p.type === key)?.value;
  return `${g("year")}-${g("month")}-${g("day")}T${g("hour")}:${g("minute")}`;
}
/** A Tehran wall-clock time, never an implicit browser-local time. Reject
 * impossible/normalized dates and ambiguous transitions instead of guessing. */
export function tehranInstant(raw: string): string {
  if (!/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}$/.test(raw))
    throw Error("تاریخ و ساعت تهران را وارد کنید.");
  const target = Date.parse(raw + ":00Z");
  if (!Number.isFinite(target)) throw Error("زمان نامعتبر است.");
  let candidate = target;
  for (let i = 0; i < 4; i++) {
    const observed = Date.parse(tehranLocal(new Date(candidate)) + ":00Z");
    const delta = target - observed;
    candidate += delta;
    if (delta === 0) break;
  }
  if (tehranLocal(new Date(candidate)) !== raw)
    throw Error("زمان نامعتبر در تهران.");
  // Historical one-hour DST transitions can map one wall time to two UTC
  // instants. Current Iran scheduling has no DST; never guess historical folds.
  if (
    [-3600000, 3600000].some(
      (offset) => tehranLocal(new Date(candidate + offset)) === raw,
    )
  )
    throw Error("زمان در تهران مبهم است.");
  return new Date(candidate).toISOString();
}
