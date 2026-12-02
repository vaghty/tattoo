// Exact display only: preserve single-Rial precision without Number conversion.
export function tomanAmount(rial: string): string | null {
  if (!/^[0-9]+$/.test(rial)) return null;
  const amount = BigInt(rial);
  const fraction = amount % 10n;
  return (amount / 10n).toLocaleString('fa-IR') + (fraction ? '٫' + fraction.toLocaleString('fa-IR') : '');
}

export function money(rial: string): string {
  const amount = tomanAmount(rial);
  return amount === null ? 'قیمت نامعتبر' : amount + ' تومان';
}
