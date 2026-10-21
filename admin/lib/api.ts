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
export function currentSession() {
  return session;
}
export function setCurrentSession(value: Session | null) {
  if (value?.id !== session?.id || value?.expires_at !== session?.expires_at)
    generation++;
  session = value;
}
export async function api<T>(
  path: string,
  options: RequestInit = {},
): Promise<T> {
  if (!path.startsWith("/") || path.startsWith("//") || path.includes(".."))
    throw new ApiError("مسیر درخواست معتبر نیست.");
  const epoch = generation;
  const headers = new Headers(options.headers);
  if (options.body) headers.set("Content-Type", "application/json");
  if (session && options.method && options.method !== "GET")
    headers.set("X-CSRF-Token", session.csrf_token);
  let response: Response;
  try {
    response = await fetch(`/v1/admin${path}`, {
      ...options,
      headers,
      credentials: "same-origin",
      cache: "no-store",
      signal: options.signal || AbortSignal.timeout(12000),
    });
  } catch {
    throw new ApiError(
      options.method && options.method !== "GET"
        ? "نتیجهٔ درخواست مشخص نیست. برای بررسی، همان درخواست را دوباره بفرستید."
        : "ارتباط برقرار نشد. اتصال شبکه را بررسی کنید.",
    );
  }
  const body = await response.json().catch(() => null);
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
