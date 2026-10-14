export function normalizeAmount(value: string) {
  return value.replace(/[۰-۹]/g, digit => String(digit.charCodeAt(0) - 1776)).replace(/[٠-٩]/g, digit => String(digit.charCodeAt(0) - 1632)).replace(/[,٬\s]/g, '').replace(/٫/g, '.');
}
export function rialToTomanInput(value: string) {
  if (!/^\d+$/.test(value)) return '';
  const amount = BigInt(value);
  return String(amount / 10n) + (amount % 10n ? '.' + String(amount % 10n) : '');
}
export function tomanInputToRial(value: string) {
  const normalized = normalizeAmount(value);
  if (!normalized) return '';
  if (!/^\d+(\.\d?)?$/.test(normalized)) throw new Error('مبلغ را به تومان وارد کن.');
  const [whole, fraction = '0'] = normalized.split('.');
  return String(BigInt(whole) * 10n + BigInt(fraction || '0'));
}
