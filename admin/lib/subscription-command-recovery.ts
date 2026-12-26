/** Tab-scoped opaque receipt locator only. Never persist payload, reason,
 * auth token, CSRF, OTP, price or private response in browser storage. */
export type CommerceRecovery = {
  actor: string;
  operation: "offer" | "promotion" | "sales";
  key: string;
};
const storageKey = "vaghty.commerce.pending.v1";
type StorageLike = Pick<Storage, "getItem" | "setItem" | "removeItem">;
function valid(x: unknown): x is CommerceRecovery {
  if (!x || typeof x !== "object") return false;
  const r = x as Partial<CommerceRecovery>;
  return (
    Object.keys(x).sort().join(",") === "actor,key,operation" &&
    typeof r.actor === "string" &&
    r.actor.length > 0 &&
    r.actor.length <= 128 &&
    (r.operation === "offer" || r.operation === "promotion" || r.operation === "sales") &&
    typeof r.key === "string" &&
    /^[!-~]{8,128}$/.test(r.key)
  );
}
export function readRecovery(storage: StorageLike): CommerceRecovery | null {
  const raw = storage.getItem(storageKey);
  if (raw === null) return null;
  const parsed: unknown = JSON.parse(raw);
  if (!valid(parsed)) throw Error("نشانهٔ درخواست پیشین قابل بررسی نیست.");
  return parsed;
}
export function setRecovery(storage: StorageLike, r: CommerceRecovery) {
  if (!valid(r)) throw Error("شناسهٔ درخواست معتبر نیست.");
  const old = readRecovery(storage);
  if (
    old &&
    (old.actor !== r.actor ||
      old.operation !== r.operation ||
      old.key !== r.key)
  )
    throw Error("ابتدا وضعیت درخواست پیشین را بررسی کنید.");
  storage.setItem(storageKey, JSON.stringify(r));
  const saved = readRecovery(storage);
  if (
    !saved ||
    saved.actor !== r.actor ||
    saved.operation !== r.operation ||
    saved.key !== r.key
  )
    throw Error("ذخیرهٔ امن شناسهٔ درخواست ممکن نیست.");
}
export function clearRecovery(storage: StorageLike, r: CommerceRecovery) {
  const old = readRecovery(storage);
  if (!old) return;
  if (
    old.actor !== r.actor ||
    old.operation !== r.operation ||
    old.key !== r.key
  )
    throw Error("شناسهٔ درخواست پیشین تغییر کرده است.");
  storage.removeItem(storageKey);
}
