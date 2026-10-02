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
  method?: "GET" | "POST" | "PATCH" | "DELETE";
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

  function dispose() {
    generation++;
    for (const controller of active) controller.abort();
    active.clear();
    refresh = null;
  }

  async function request<T>(path: string, options: Options = {}): Promise<T> {
    if (!path.startsWith("/v1/") || path.includes("\\") || path.includes("#")) throw new Error("API path must be same-origin /v1/");
    // Reject normalization out of /v1/ (including percent-encoded dot segments).
    const normalized = new URL(path, "https://same-origin.invalid");
    if (!normalized.pathname.startsWith("/v1/")) throw new Error("Invalid API path");
    const ownGeneration = generation;
    const method = options.method ?? "GET";
    const mutation = method !== "GET";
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
      return body as T;
    } catch (error) {
      if (ownGeneration !== generation || options.signal?.aborted) throw new DOMException("Request discarded", "AbortError");
      if (error instanceof RequestError) throw error;
      throw new RequestError(0, { code: "network.unavailable", message: mutation ? "نتیجهٔ درخواست مشخص نیست. پیش از تلاش دوباره وضعیت را بررسی کنید." : "ارتباط برقرار نشد. اتصال را بررسی کنید و دوباره تلاش کنید.", request_id: "" }, null, mutation);
    } finally {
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
