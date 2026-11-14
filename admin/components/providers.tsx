"use client";
import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useRef,
  useState,
} from "react";
import dynamic from "next/dynamic";
import { Direction } from "radix-ui";
import {
  api,
  ApiError,
  setCurrentSession,
  currentSession,
  checkSession,
} from "@/lib/api";
import type { Session } from "@/lib/types";
import { Login } from "./login";
import { ErrorState, Loading } from "./states";

const Shell = dynamic(() => import("./shell").then((m) => m.Shell));

const StaffWorkspace = dynamic(() => import("./staff-workspace"), {
  loading: () => <Loading label="در حال باز کردن پنل…" />,
});

const SessionContext = createContext<Session | null>(null);
export function useSession() {
  const p = useContext(SessionContext);
  if (!p) throw new Error("staff session required");
  return p;
}
export function Providers({ children }: { children: React.ReactNode }) {
  const [session, setSession] = useState<Session | null>(null),
    [checking, setChecking] = useState(true),
    [visible, setVisible] = useState(true),
    [error, setError] = useState<unknown>(null);
  const latestCheck = useRef(0);
  const lastInteraction = useRef(0);
  const load = useCallback(() => {
    const check = ++latestCheck.current;
    return checkSession().then(
      (p) => {
        if (check !== latestCheck.current) return;
        setCurrentSession(p);
        setSession(p);
        setError(null);
        setChecking(false);
      },
      (e) => {
        if (check !== latestCheck.current) return;
        setCurrentSession(null);
        setSession(null);
        setError(e instanceof ApiError && e.statusCode === 401 ? null : e);
        setChecking(false);
      },
    );
  }, []);
  useEffect(() => {
    void load();
    const expire = () => {
      latestCheck.current++;
      setCurrentSession(null);
      setSession(null);
      setError(null);
      setChecking(false);
    };
    const visibility = () => {
      const show = document.visibilityState !== "hidden";
      setVisible(show);
      if (show) {
        setChecking(true);
        void load();
      }
    };
    const focus = () => {
      if (document.visibilityState !== "hidden") void load();
    };
    const interaction = (event: Event) => {
      if (
        !event.isTrusted ||
        document.visibilityState === "hidden" ||
        !currentSession() ||
        Date.now() - lastInteraction.current < 60000
      )
        return;
      lastInteraction.current = Date.now();
      void api("/auth/activity", { method: "POST" }).catch(() => {
        /* The next session check fails closed; never retry a write automatically. */
      });
    };
    const timer = window.setInterval(() => {
      if (document.visibilityState !== "hidden") void load();
    }, 30000);
    window.addEventListener("admin:expired", expire);
    window.addEventListener("focus", focus);
    window.addEventListener("online", visibility);
    window.addEventListener("pointerdown", interaction, { passive: true });
    window.addEventListener("keydown", interaction);
    document.addEventListener("visibilitychange", visibility);
    return () => {
      clearInterval(timer);
      window.removeEventListener("admin:expired", expire);
      window.removeEventListener("focus", focus);
      window.removeEventListener("online", visibility);
      window.removeEventListener("pointerdown", interaction);
      window.removeEventListener("keydown", interaction);
      document.removeEventListener("visibilitychange", visibility);
    };
  }, [load]);
  const loginUnavailable =
    error instanceof ApiError && error.statusCode === 404;
  let content: React.ReactNode;
  if (!session)
    content = (
      <>
        <div hidden={!visible || checking} inert={!visible || checking}>
          {loginUnavailable ? (
            <main className="state-panel" role="status">
              <h1>ورود به پنل مدیریت هنوز فعال نشده است</h1>
              <p>
                دسترسی مدیریت در حال آماده‌سازی است. پس از فعال‌سازی، می‌توانید
                وارد شوید.
              </p>
              <button type="button" onClick={() => void load()}>
                بررسی دوباره
              </button>
            </main>
          ) : error ? (
            <ErrorState error={error} retry={() => void load()} />
          ) : null}
          {!loginUnavailable ? (
            <Login
              onAuthenticated={(p) => {
                latestCheck.current++;
                setCurrentSession(p);
                setSession(p);
                setError(null);
                setChecking(false);
              }}
            />
          ) : null}
        </div>
        {!visible || checking ? (
          <Loading
            label={
              !visible
                ? "برای ادامه به این پنجره برگردید."
                : "در حال بررسی دسترسی…"
            }
          />
        ) : null}
      </>
    );
  else
    content = (
      <SessionContext.Provider value={session}>
        <StaffWorkspace session={session}>
          <div hidden={!visible || checking} inert={!visible || checking}>
            <Shell>{children}</Shell>
          </div>
          {!visible || checking ? (
            <Loading
              label={
                !visible
                  ? "برای ادامه به این پنجره برگردید."
                  : "در حال بررسی دسترسی…"
              }
            />
          ) : null}
        </StaffWorkspace>
      </SessionContext.Provider>
    );
  return <Direction.Provider dir="rtl">{content}</Direction.Provider>;
}
