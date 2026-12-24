import { copyJSON, requestDeadline, siteOnline } from '../browser-request.ts';
import type { RotationState } from './auth-retry.ts';
export { commandKey } from '../browser-request.ts';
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

export const changedSession = () => new RequestError(401,{code:'auth.session_changed',message:'حساب تغییر کرده؛ دوباره وارد شو.',request_id:''});

export type Options = {
  method?: "GET" | "POST" | "PUT" | "PATCH" | "DELETE";
  body?: unknown;
  key?: string;
  version?: number;
  csrf?: string;
  signal?: AbortSignal;
  timeoutMs?: number;
  // Server's public actor, not a local actor selector or a credential.
  onReadOwner?: (id: string | null) => void;
};

// A wrapper instance belongs to one mounted realm session. It holds no durable
// credentials. Dispose on logout; late results from that session are discarded.
export function createClient(fetcher: typeof fetch = fetch) {
  let generation = 0;
  const rotation: RotationState = { current: null };
  const active = new Set<AbortController>();
  const reads = new Map<string, Promise<unknown>>();
  let readGeneration = 0;
  const invalidateReads = () => { readGeneration++; reads.clear(); };

  function dispose() {
    generation++;
    invalidateReads();
    for (const controller of active) controller.abort();
    active.clear();
    rotation.current = null;
  }

  // Coalesce only simultaneous reads owned by this client. No response survives
  // the request burst, mutation, logout or realm-client lifetime. Explicit abort
  // signals stay independent so one consumer never cancels another consumer.
  function request<T>(path: string, options: Options = {}): Promise<T> {
    if ((options.method ?? 'GET') !== 'GET' || options.signal || options.onReadOwner) return perform<T>(path, options);
    const key = JSON.stringify([path, options.csrf ?? '', options.timeoutMs ?? 15000, readGeneration]);
    const existing = reads.get(key);
    if (existing) return existing.then(value => copyJSON(value) as T);
    const pending = perform<T>(path, options);
    reads.set(key, pending);
    void pending.finally(() => { if (reads.get(key) === pending) reads.delete(key); }).catch(() => {});
    // Duplicate callers copy the private result before the first consumer resumes.
    return pending.then(value => value);
  }

  async function perform<T>(path: string, options: Options = {}): Promise<T> {
    // Reject normalization out of /v1/ (including percent-encoded dot segments).
    if (!path.startsWith("/v1/") || path.includes("\\") || path.includes("#") ||
        !new URL(path, "https://same-origin.invalid").pathname.startsWith("/v1/")) throw new Error("Invalid API path");
    const ownGeneration = generation;
    const method = options.method ?? "GET";
    const mutation = method !== "GET";
    // No command has left the browser yet: this is a known failure, not an
    // uncertain server commit. Never queue private writes for an automatic replay.
    if (mutation && !siteOnline()) {
      throw new RequestError(0, { code: 'network.offline', message: 'آفلاین هستی؛ تغییرات ارسال نشد. پس از اتصال دوباره ذخیره کن.', request_id: '' });
    }
    if (mutation) invalidateReads();
    const ownReadGeneration = readGeneration;
    const deadline = requestDeadline(options.timeoutMs ?? 15_000, options.signal);
    const { controller } = deadline;
    const { signal } = controller;
    active.add(controller);
    const headers: Record<string, string> = { Accept: "application/json" };
    if (!mutation && options.onReadOwner) headers['X-Vaghty-View'] = 'summary';
    const multipart = typeof FormData !== "undefined" && options.body instanceof FormData;
    if (options.body !== undefined && !multipart) headers["Content-Type"] = "application/json";
    if (options.csrf) headers["X-CSRF-Token"] = options.csrf;
    if (options.key) headers["Idempotency-Key"] = options.key;
    if (options.version !== undefined) headers["If-Match"] = `"${options.version}"`;
    try {
      const response = await fetcher(path, { method, headers, credentials: "same-origin", cache: "no-store", redirect: "error", body: multipart ? options.body as FormData : options.body === undefined ? undefined : JSON.stringify(options.body), signal });
      if (ownGeneration !== generation) throw new DOMException("Request discarded", "AbortError");
      let body: unknown;
      if (response.status !== 204) {
        if (response.headers.get("Content-Type")?.includes("application/json")) {
          try { body = await response.json(); }
          catch (error) { if (response.ok || signal.aborted) throw error; }
        } else if (response.ok) {
          throw new RequestError(response.status, { code: "request.invalid_response", message: "پاسخ وقتی قابل خواندن نبود. دوباره تلاش کن.", request_id: "" }, null, mutation);
        }
      }
      if (signal.aborted || ownGeneration !== generation) throw new DOMException("Request discarded", "AbortError");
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
      if (!mutation && ownReadGeneration !== readGeneration) throw new DOMException("Request discarded", "AbortError");
      if (!mutation) options.onReadOwner?.(response.headers.get('X-Vaghty-View-Owner'));
      return body as T;
    } catch (error) {
      if (ownGeneration !== generation || options.signal?.aborted || (!mutation && ownReadGeneration !== readGeneration)) throw new DOMException("Request discarded", "AbortError");
      if (error instanceof RequestError) throw error;
      const timedOut = signal.aborted;
      throw new RequestError(0, { code: timedOut ? "network.timeout" : "network.unavailable", message: mutation ? "نتیجهٔ درخواست مشخص نیست. پیش از تلاش دوباره وضعیت را بررسی کنید." : timedOut ? "پاسخ وقتی دیر رسید. دوباره تلاش کن." : "پاسخی از وقتی دریافت نشد. دوباره تلاش کن.", request_id: "" }, null, mutation);
    } finally {
      if (mutation) invalidateReads();
      deadline.close();
      active.delete(controller);
    }
  }

  // Callers provide realm-specific rotation. A rejected command is repeated only
  // after a 401, with the original body/key/version; never on timeout or 5xx.
  async function authenticated<T>(path: string, options: Options, rotate: () => Promise<string>): Promise<T> {
    const ownGeneration = generation;
    // Own the submitted wire intent for the lifetime of a possible 401 retry.
    // Upload files are immutable; copy the FormData fields, never persist them.
    options = { ...options };
    if (typeof FormData !== 'undefined' && options.body instanceof FormData) {
      const body = new FormData();
      options.body.forEach((value, key) => body.append(key, value));
      options.body = body;
    } else options.body = copyJSON(options.body);
    const current = () => {
      if (ownGeneration !== generation || options.signal?.aborted) throw new DOMException("Request discarded", "AbortError");
    };
    current();
    try { return await request<T>(path, options); }
    catch (error) {
      if (!(error instanceof RequestError) || error.status !== 401) throw error;
      current();
      const {retry401}=await import('./auth-retry.ts');
      current();
      return retry401(rotation,options.csrf,rotate,current,csrf=>request<T>(path,{...options,csrf}));
    }
  }
  return { request, authenticated, dispose };
}
