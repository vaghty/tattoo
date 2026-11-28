import { requestDeadline } from "../../web/lib/browser-request.ts";
export { commandKey } from "../../web/lib/browser-request.ts";
import type { Session } from "./types";
export class ApiError extends Error {
  statusCode: number;
  code: string;
  requestId: string;
  retryAfter: number;
  constructor(
    message: string,
    status = 0,
    code = "network.unknown",
    id = "",
    retryAfter = 0,
  ) {
    super(message);
    this.name = "ApiError";
    this.statusCode = status;
    this.code = code;
    this.requestId = id;
    this.retryAfter = retryAfter;
  }
}
let session: Session | null = null;
let generation = 0;
declare global {
  interface Window {
    __vaghtySessionBootstrap?: {
      startedAt: number;
      result: Promise<{ response?: Response; failed?: boolean }>;
    };
  }
}
let sessionCheck: { generation: number; promise: Promise<Session> } | undefined;
// Visibility, focus and the dashboard auth provider share one pending inquiry.
// Successful checks are never persisted or used to slide server-side expiry.
export function checkSession(): Promise<Session> {
  if (sessionCheck?.generation === generation) return sessionCheck.promise;
  const promise = api<Session>("/session");
  sessionCheck = { generation, promise };
  void promise
    .finally(() => {
      if (sessionCheck?.promise === promise) sessionCheck = undefined;
    })
    .catch(() => {});
  return promise;
}
export function currentSession() {
  return session;
}
export function sessionGeneration() {
  return generation;
}
export function setCurrentSession(value: Session | null) {
  if (
    value?.id !== session?.id ||
    value?.expires_at !== session?.expires_at ||
    value?.csrf_token !== session?.csrf_token ||
    value?.role !== session?.role ||
    value?.purpose !== session?.purpose ||
    JSON.stringify(value?.permissions) !== JSON.stringify(session?.permissions)
  ) {
    generation++;
    if (typeof window !== "undefined") delete window.__vaghtySessionBootstrap;
  }
  session = value;
}
export async function api<T>(
  path: string,
  options: RequestInit = {},
): Promise<T> {
  if (!path.startsWith("/") || path.startsWith("//") || path.includes("..") ||
      path.includes("\\") || path.includes("#") ||
      !new URL("/v1/admin" + path, "https://admin.invalid").pathname.startsWith("/v1/admin/"))
    throw new ApiError("مسیر درخواست معتبر نیست.");
  const epoch = generation;
  const headers = new Headers(options.headers);
  if (options.body) headers.set("Content-Type", "application/json");
  if (session && options.method && options.method !== "GET")
    headers.set("X-CSRF-Token", session.csrf_token);
  let response: Response;
  let body;
  const deadline = requestDeadline(path === "/session" ? 5000 : 12000, options.signal);
  try {
    const preload =
      path === "/session" && typeof window !== "undefined"
        ? window.__vaghtySessionBootstrap
        : undefined;
    if (preload) delete window.__vaghtySessionBootstrap;
    const early =
      preload && Date.now() - preload.startedAt < 10000
        ? await preload.result
        : undefined;
    if (early?.failed) throw new Error("session inquiry timed out");
    response =
      early?.response ||
      (await fetch(`/v1/admin${path}`, {
        ...options,
        headers,
        credentials: "same-origin",
        cache: "no-store",
        redirect: "error",
        signal: deadline.controller.signal,
      }));
    body = await response.json().catch(() => null);
    if (deadline.controller.signal.aborted) throw new Error("request aborted");
  } catch {
    throw new ApiError(
      options.method && options.method !== "GET"
        ? "نتیجهٔ درخواست مشخص نیست. برای بررسی، همان درخواست را دوباره بفرستید."
        : "ارتباط برقرار نشد. اتصال شبکه را بررسی کنید.",
    );
  } finally {
    deadline.close();
  }
  if (epoch !== generation)
    throw new ApiError("نشست تغییر کرده است.", 401, "admin.session_changed");
  if (!response.ok) {
    if (response.status === 401 && session) {
      setCurrentSession(null);
      window.dispatchEvent(new Event("admin:expired"));
    }
    throw new ApiError(
      body?.message || "پاسخ معتبر دریافت نشد.",
      response.status,
      body?.code || "admin.unavailable",
      body?.request_id || response.headers.get("X-Request-ID") || "",
      Number(response.headers.get("Retry-After")) || 0,
    );
  }
  if (body === null) {
    throw new ApiError(
      "پاسخ قابل بررسی دریافت نشد. همان درخواست را دوباره بررسی کنید.",
      503,
      "admin.invalid_response",
    );
  }
  return body as T;
}
export async function command<T>(
  path: string,
  body: unknown,
  key: string,
  version?: number,
) {
  return api<T>(path, {
    method: "POST",
    body: JSON.stringify(body),
    headers: {
      "Idempotency-Key": key,
      ...(version ? { "If-Match": `"${version}"` } : {}),
    },
  });
}
