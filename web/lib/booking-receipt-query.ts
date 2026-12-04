type ReceiptQuery = Pick<URLSearchParams, 'get' | 'getAll'>;

export function providerReceiptID(search: ReceiptQuery) {
  const id = search.get('id') ?? '';
  return search.getAll('realm').length === 1 && search.get('realm') === 'provider' &&
    search.getAll('id').length === 1 && /^[A-Za-z][A-Za-z0-9_]{1,100}$/.test(id) ? id : null;
}

// A malformed receipt is not a request to switch accounts or start a journey.
export function bookingReceiptRealm(search: ReceiptQuery) {
  const realms = search.getAll('realm');
  if (realms.length === 0 || (realms.length === 1 && realms[0] === 'customer')) {
    const ids = search.getAll('id');
    return ids.length === 0 || (ids.length === 1 && /^[A-Za-z0-9_-]{1,120}$/.test(ids[0])) ? 'customer' : null;
  }
  return providerReceiptID(search) ? 'provider' : null;
}
