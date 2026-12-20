import { RequestError } from '@/lib/api/client';

export function unresolvedCommand() {
  return new RequestError(502, {
    code: 'request.invalid_response',
    message: 'نتیجهٔ ثبت روشن نیست. وضعیت همین درخواست را دوباره بررسی کن.',
    request_id: '',
  }, null, true);
}

export function requireCommandId(value: unknown): asserts value is string {
  if (typeof value !== 'string' || !value.trim() || value !== value.trim()) throw unresolvedCommand();
}

// A rejected retry can describe this transport attempt without resolving the first write.
export function recoveryError(error: unknown, retrying: boolean) {
  if (error instanceof Error && error.name === 'AbortError') return unresolvedCommand();
  if (retrying && error instanceof RequestError && (error.status === 0 || [408, 429].includes(error.status))) {
    return new RequestError(error.status, {
      code: error.code, request_id: error.requestID,
      message: 'بررسی انجام نشد. نتیجهٔ درخواست قبلی هنوز مشخص نیست.',
    }, error.retryAfter, true);
  }
  return error;
}
