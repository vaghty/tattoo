type QuoteAmounts = { deposit_rial: string; total_rial: string; prepayment_rial: string };

export function isReviewPrepaymentValid(amount: string, quote: QuoteAmounts) {
  if (![amount, quote.deposit_rial, quote.total_rial].every(value => /^[0-9]{1,14}$/.test(value))) return false;
  const rials = BigInt(amount);
  if (rials < BigInt(quote.deposit_rial) || rials > BigInt(quote.total_rial)) return false;
  // A signed/default amount may contain a fractional Toman. Only a new
  // optional override must use whole Tomans.
  return amount === quote.prepayment_rial || amount === quote.deposit_rial || rials % 10n === 0n;
}

export function bookingPrepaymentOverride(amount: string, quote: QuoteAmounts) {
  // When the user chooses the default, let the server calculate it.
  return amount !== quote.deposit_rial && /^[0-9]{0,13}0$/.test(amount)
    && isReviewPrepaymentValid(amount, quote) ? amount : undefined;
}
