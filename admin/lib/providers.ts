import type {
  AuthProvider,
  AccessControlProvider,
  DataProvider,
  BaseRecord,
} from "@refinedev/core";
import {
  api,
  checkSession,
  ApiError,
  command,
  currentSession,
  setCurrentSession,
} from "./api";
import type { ListResult, Session } from "./types";
import { resources, permission } from "./types";
function resourcePath(resource: string) {
  if (!(resources as readonly string[]).includes(resource))
    throw new ApiError("این بخش پشتیبانی نمی‌شود.", 404);
  return `/${resource}`;
}
const readonly = () =>
  Promise.reject(
    new ApiError("این عملیات در پنل فعال نیست.", 403, "admin.read_only"),
  );
export const dataProvider: DataProvider = {
  getApiUrl: () => "/v1/admin",
  getList: async <T extends BaseRecord>({
    resource,
    pagination,
    filters,
    meta,
  }: Parameters<DataProvider["getList"]>[0]) => {
    const params = new URLSearchParams({
      limit: String(pagination?.pageSize || 20),
    });
    for (const f of filters || []) {
      if ("field" in f && typeof f.value === "string" && f.value)
        params.set(f.field, f.value);
    }
    if (meta?.cursor) params.set("cursor", String(meta.cursor));
    const result = await api<ListResult>(`${resourcePath(resource)}?${params}`);
    return {
      data: result.items as unknown as T[],
      total: result.total,
      next_cursor: result.next_cursor,
      as_of: result.as_of,
    };
  },
  getOne: async ({ resource, id }) => ({
    data: await api(`${resourcePath(resource)}/${encodeURIComponent(id)}`),
  }),
  create: async ({ resource, variables, meta }) => {
    if (resource !== "cases" || !meta?.key) return readonly();
    return { data: await command("/cases", variables, String(meta.key)) };
  },
  update: async ({ resource, id, variables, meta }) => {
    if (resource !== "cases" || !meta?.key || !meta?.version) return readonly();
    return {
      data: await command(
        `/cases/${encodeURIComponent(id)}/actions`,
        variables,
        String(meta.key),
        Number(meta.version),
      ),
    };
  },
  deleteOne: readonly,
};
export const authProvider: AuthProvider = {
  login: async ({ challenge_id, code, purpose }) => {
    const p = await api<Session>("/auth/totp/verify", {
      method: "POST",
      body: JSON.stringify({ challenge_id, code, purpose }),
    });
    setCurrentSession(p);
    return { success: true };
  },
  logout: async () => {
    await api("/auth/logout", { method: "POST" });
    setCurrentSession(null);
    window.dispatchEvent(new Event("admin:expired"));
    return { success: true };
  },
  check: async () => {
    try {
      const p = await checkSession();
      setCurrentSession(p);
      return { authenticated: true };
    } catch {
      return { authenticated: false, logout: true };
    }
  },
  onError: async (e) => ({ logout: e.statusCode === 401 }),
  getIdentity: async () => currentSession(),
  getPermissions: async () => currentSession()?.permissions || [],
};
export const accessControlProvider: AccessControlProvider = {
  can: async ({ resource, action }) => ({
    can:
      !!resource &&
      !!currentSession()?.permissions.includes(
        action === "list" || action === "show"
          ? permission(resource)
          : `${resource}.write`,
      ),
  }),
};
