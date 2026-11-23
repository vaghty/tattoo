export type Value =
  null | string | number | boolean | Value[] | { [key: string]: Value };
export interface Entity {
  id: string;
  [key: string]: Value;
}
export interface Session {
  profile_corrections_enabled?: boolean;
  id: string;
  name: string;
  role: string;
  permissions: string[];
  expires_at: string;
  fresh_at: string;
  csrf_token: string;
  purpose: string;
}
export interface ListResult {
  items: Entity[];
  total: number;
  next_cursor: string;
  as_of: string;
}
export interface Challenge {
  enrollment_secret?: string;
  challenge_id: string;
  expires_at: string;
  resend_at: string;
}
export const resources = [
  "businesses",
  "customers",
  "bookings",
  "cases",
  "audit",
  "staff",
  "notifications",
  "transactions",
  "outgoing",
  "activity",
] as const;
export type Resource = (typeof resources)[number];
export const titles: Record<string, string> = {
  businesses: "کسب‌وکارها",
  customers: "مشتریان",
  bookings: "نوبت‌ها",
  cases: "پرونده‌های پشتیبانی",
  audit: "تاریخچهٔ دسترسی",
  staff: "تیم مدیریت",
  notifications: "تاریخچهٔ پیامک‌ها",
  transactions: "تراکنش‌ها",
  outgoing: "بازپرداخت و برداشت",
  activity: "رویدادهای عملیات",
  system: "وضعیت سامانه",
  inbox: "کارتابل اقدام",
  policies: "سیاست‌های جاری",
  search: "جست‌وجوی سراسری",
};
export function permission(resource: string) {
  return ["transactions", "outgoing"].includes(resource)
    ? "finance.read"
    : `${resource}.read`;
}
export function text(value: Value | undefined) {
  return value === null || value === undefined || value === ""
    ? "—"
    : String(value);
}
export function object(value: Value | undefined): Record<string, Value> {
  return value && typeof value === "object" && !Array.isArray(value)
    ? value
    : {};
}
export function array(value: Value | undefined): Record<string, Value>[] {
  return Array.isArray(value)
    ? value.filter(
        (x): x is Record<string, Value> =>
          !!x && typeof x === "object" && !Array.isArray(x),
      )
    : [];
}
