"use client";
import { useEffect, useState } from "react";
import { Download, WifiOff, X } from "lucide-react";
import { Button } from "./ui/button";
type InstallEvent = Event & {
  prompt: () => Promise<void>;
  userChoice: Promise<{ outcome: string }>;
};
export function AdminPWA() {
  const [install, setInstall] = useState<InstallEvent | null>(null),
    [standalone, setStandalone] = useState(false),
    [help, setHelp] = useState(false),
    [offline, setOffline] = useState(false),
    [busy, setBusy] = useState(false);
  useEffect(() => {
    const mode = window.matchMedia("(display-mode: standalone)");
    const updateMode = () =>
      setStandalone(
        mode.matches ||
          Boolean(
            (navigator as Navigator & { standalone?: boolean }).standalone,
          ),
      );
    const updateNetwork = () => setOffline(!navigator.onLine);
    const prompt = (event: Event) => {
      event.preventDefault();
      setInstall(event as InstallEvent);
    };
    const installed = () => {
      setStandalone(true);
      setInstall(null);
      setHelp(false);
    };
    updateMode();
    updateNetwork();
    window.addEventListener("beforeinstallprompt", prompt);
    window.addEventListener("appinstalled", installed);
    window.addEventListener("online", updateNetwork);
    window.addEventListener("offline", updateNetwork);
    mode.addEventListener("change", updateMode);
    if ("serviceWorker" in navigator)
      void navigator.serviceWorker
        .register("/sw.js", { scope: "/", updateViaCache: "none" })
        .catch(() => {});
    return () => {
      window.removeEventListener("beforeinstallprompt", prompt);
      window.removeEventListener("appinstalled", installed);
      window.removeEventListener("online", updateNetwork);
      window.removeEventListener("offline", updateNetwork);
      mode.removeEventListener("change", updateMode);
    };
  }, []);
  return (
    <>
      {offline ? (
        <div className="admin-offline" role="status">
          <WifiOff size={18} />
          ارتباط قطع است؛ برای ادامه به اینترنت وصل شوید.
        </div>
      ) : null}
      {!standalone ? (
        <aside className="admin-install" aria-label="نصب برنامهٔ مدیریت وقتی">
          {help ? (
            <div className="admin-install-help">
              <Button
                variant="ghost"
                onClick={() => setHelp(false)}
                aria-label="بستن راهنمای نصب"
              >
                <X size={18} />
              </Button>
              <strong>مدیریت وقتی روی دستگاه شما</strong>
              <p>
                در منوی مرورگر «نصب برنامه» را انتخاب کنید. در آیفون از دکمهٔ
                اشتراک‌گذاری، «افزودن به صفحهٔ اصلی» را بزنید.
              </p>
            </div>
          ) : null}
          <Button
            variant="outline"
            disabled={busy}
            onClick={async () => {
              if (!install) {
                setHelp((v) => !v);
                return;
              }
              setBusy(true);
              try {
                await install.prompt();
                await install.userChoice;
                setInstall(null);
              } catch {
                setHelp(true);
              } finally {
                setBusy(false);
              }
            }}
          >
            <Download size={17} />
            نصب مدیریت وقتی
          </Button>
        </aside>
      ) : null}
    </>
  );
}
