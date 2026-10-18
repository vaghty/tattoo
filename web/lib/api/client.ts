import type { APIError } from "./contract";

export type Realm = "customer" | "provider";
export class RequestError extends Error {
  readonly status: number;
  readonly code: string;
  readonly requestID: string;
  readonly details: Record<string, string>;
  readonly retryAfter: number | null;
  readonly outcomeUnknown: boolean;

  constructor(status: number, body: APIError, retryAfter: number | null = null, unknown = false) {
    super(body.message);
    this.name = "RequestError";
    this.status = status;
    this.code = body.code;
    this.requestID = body.request_id;
    this.details = body.details ?? {};
    this.retryAfter = retryAfter;
    this.outcomeUnknown = unknown;
  }
}

export type Options = {
  method?: "GET" | "POST" | "PUT" | "PATCH" | "DELETE";
  body?: unknown;
  key?: string;
  version?: number;
  csrf?: string;
  signal?: AbortSignal;
  timeoutMs?: number;
};

// A wrapper instance belongs to one mounted realm session. It holds no durable
// credentials. Dispose on logout; late results from that session are discarded.
export function createClient(fetcher: typeof fetch = fetch) {
  let generation = 0;
  let refresh: Promise<string> | null = null;
  const active = new Set<AbortController>();
  const reads = new Map<string, Promise<unknown>>();
  let readGeneration = 0;
  const invalidateReads = () => { readGeneration++; reads.clear(); };

  function dispose() {
    generation++;
    invalidateReads();
    for (const controller of active) controller.abort();
    active.clear();
    refresh = null;
  }

  // Coalesce only simultaneous reads owned by this client. No response survives
  // the request burst, mutation, logout or realm-client lifetime. Explicit abort
  // signals stay independent so one consumer never cancels another consumer.
  function request<T>(path: string, options: Options = {}): Promise<T> {
    if ((options.method ?? 'GET') !== 'GET' || options.signal) return perform<T>(path, options);
    const key = JSON.stringify([path, options.csrf ?? '', options.timeoutMs ?? 15000, readGeneration]);
    const existing = reads.get(key);
    if (existing) return existing.then(value => structuredClone(value) as T);
    const pending = perform<T>(path, options);
    reads.set(key, pending);
    void pending.finally(() => { if (reads.get(key) === pending) reads.delete(key); }).catch(() => {});
    return pending.then(value => structuredClone(value));
  }

  async function perform<T>(path: string, options: Options = {}): Promise<T> {
    if (!path.startsWith("/v1/") || path.includes("\\") || path.includes("#")) throw new Error("API path must be same-origin /v1/");
    // Reject normalization out of /v1/ (including percent-encoded dot segments).
    const normalized = new URL(path, "https://same-origin.invalid");
    if (!normalized.pathname.startsWith("/v1/")) throw new Error("Invalid API path");
    const ownGeneration = generation;
    const method = options.method ?? "GET";
    const mutation = method !== "GET";
    // No command has left the browser yet: this is a known failure, not an
    // uncertain server commit. Never queue private writes for an automatic replay.
    if (mutation && typeof navigator !== 'undefined' && navigator.onLine === false) {
      throw new RequestError(0, { code: 'network.offline', message: 'آفلاین هستی؛ تغییرات ارسال نشد. پس از اتصال دوباره ذخیره کن.', request_id: '' });
    }
    if (mutation) invalidateReads();
    const ownReadGeneration = readGeneration;
    const controller = new AbortController();
    active.add(controller);
    const signal = options.signal ? AbortSignal.any([options.signal, controller.signal]) : controller.signal;
    const timer = setTimeout(() => controller.abort(), options.timeoutMs ?? 15_000);
    const headers: Record<string, string> = { Accept: "application/json" };
    const multipart = typeof FormData !== "undefined" && options.body instanceof FormData;
    if (options.body !== undefined && !multipart) headers["Content-Type"] = "application/json";
    if (options.csrf) headers["X-CSRF-Token"] = options.csrf;
    if (options.key) headers["Idempotency-Key"] = options.key;
    if (options.version !== undefined) headers["If-Match"] = `"${options.version}"`;
    try {
      const response = await fetcher(path, { method, headers, credentials: "same-origin", cache: "no-store", redirect: "error", body: multipart ? options.body as FormData : options.body === undefined ? undefined : JSON.stringify(options.body), signal });
      if (ownGeneration !== generation) throw new DOMException("Session changed", "AbortError");
      let body: unknown;
      if (response.status !== 204) {
        if (!response.headers.get("Content-Type")?.includes("application/json")) throw new Error("Invalid API response");
        body = await response.json();
      }
      if (ownGeneration !== generation) throw new DOMException("Session changed", "AbortError");
      if (!response.ok) {
        const value = body as Partial<APIError> | undefined;
        const retry = response.headers.get("Retry-After");
        throw new RequestError(response.status, {
          code: typeof value?.code === "string" ? value.code : "request.failed",
          message: typeof value?.message === "string" ? value.message : "درخواست انجام نشد. دوباره بررسی کنید.",
          request_id: response.headers.get("X-Request-ID") ?? "",
          details: value?.details,
        }, retry && /^\d+$/.test(retry) ? Number(retry) : null, mutation && response.status >= 500);
      }
      if (!mutation && ownReadGeneration !== readGeneration) throw new DOMException("Data changed during read", "AbortError");
      return body as T;
    } catch (error) {
      if (ownGeneration !== generation || options.signal?.aborted || (!mutation && ownReadGeneration !== readGeneration)) throw new DOMException("Request discarded", "AbortError");
      if (error instanceof RequestError) throw error;
      throw new RequestError(0, { code: "network.unavailable", message: mutation ? "نتیجهٔ درخواست مشخص نیست. پیش از تلاش دوباره وضعیت را بررسی کنید." : "ارتباط برقرار نشد. اتصال را بررسی کنید و دوباره تلاش کنید.", request_id: "" }, null, mutation);
    } finally {
      if (mutation) invalidateReads();
      clearTimeout(timer);
      active.delete(controller);
    }
  }

  // Callers provide realm-specific rotation. A rejected command is repeated only
  // after a 401, with the original body/key/version; never on timeout or 5xx.
  async function authenticated<T>(path: string, options: Options, rotate: () => Promise<string>): Promise<T> {
    const ownGeneration = generation;
    try { return await request<T>(path, options); }
    catch (error) {
      if (!(error instanceof RequestError) || error.status !== 401) throw error;
      if (!refresh) {
        const pending = rotate(); refresh = pending;
        void pending.finally(() => { if (refresh === pending) refresh = null; }).catch(() => {});
      }
      const csrf = await refresh;
      if (ownGeneration !== generation) throw new DOMException("Session changed", "AbortError");
      return request<T>(path, { ...options, csrf });
    }
  }
  return { request, authenticated, dispose };
}

// Generate once per user intent, preserve alongside that exact request on retry.
export const commandKey = () => crypto.randomUUID();
