"use client";
import { useEffect, useState } from "react";
import { Download, WifiOff, X } from "lucide-react";
import { Button } from "./ui/button";
type InstallEvent = Event & {
  prompt: () => Promise<void>;
  userChoice: Promise<{ outcome: string }>;
};
function installHelp() {
  const ua = navigator.userAgent;
  if (/iPad|iPhone|iPod/.test(ua) || (navigator.platform === "MacIntel" && navigator.maxTouchPoints > 1))
    return "در Safari منوی اشتراک‌گذاری را باز کنید و Add to Home Screen را بزنید. اگر Open as Web App نمایش داده شد، آن را فعال کنید.";
  if (/Android/.test(ua))
    return "در منوی مرورگر گزینهٔ نصب برنامه یا افزودن به صفحهٔ اصلی را بزنید. اگر در مرورگر داخلی یک برنامه هستید، این صفحه را در مرورگر دستگاه باز کنید.";
  if (/Macintosh/.test(ua) && /Safari/.test(ua) && !/Chrome|Chromium|Edg/.test(ua))
    return "در Safari از منوی File گزینهٔ Add to Dock را انتخاب کنید. اگر این گزینه در دسترس نیست، صفحه را نشانک‌گذاری کنید.";
  return "در نوار نشانی یا منوی مرورگر گزینهٔ نصب برنامه را انتخاب کنید. اگر مرورگر نصب را ارائه نمی‌کند، صفحه را برای دسترسی سریع نشانک‌گذاری کنید.";
}

function installWindow() {
  return window as Window & { __vaghtyInstall?: InstallEvent };
}
export function AdminPWA() {
  const [install, setInstall] = useState<InstallEvent | null>(null),
    [standalone, setStandalone] = useState(false),
    [help, setHelp] = useState(false),
    [offline, setOffline] = useState(false),
    [busy, setBusy] = useState(false);
  useEffect(() => {
    const mode = window.matchMedia("(display-mode: standalone), (display-mode: minimal-ui), (display-mode: fullscreen), (display-mode: window-controls-overlay)");
    const updateMode = () =>
      setStandalone(
        mode.matches ||
          Boolean(
            (navigator as Navigator & { standalone?: boolean }).standalone,
          ),
      );
    const updateNetwork = () => setOffline(!navigator.onLine);
    const early = installWindow();
    const prompt = (event: Event) => {
      delete early.__vaghtyInstall;
      event.preventDefault();
      setInstall(event as InstallEvent);
    };
    const installed = () => {
      delete early.__vaghtyInstall;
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
    if (mode.addEventListener) mode.addEventListener("change", updateMode);
    else mode.addListener(updateMode);
    if ("serviceWorker" in navigator)
      void navigator.serviceWorker
        .register("/sw.js", { scope: "/", updateViaCache: "none" })
        .catch(() => {});
    return () => {
      window.removeEventListener("beforeinstallprompt", prompt);
      window.removeEventListener("appinstalled", installed);
      window.removeEventListener("online", updateNetwork);
      window.removeEventListener("offline", updateNetwork);
      if (mode.removeEventListener) mode.removeEventListener("change", updateMode);
      else mode.removeListener(updateMode);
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
              <p>{installHelp()}</p>
            </div>
          ) : null}
          <Button
            variant="outline"
            disabled={busy}
            onClick={async () => {
              const prompt = install ?? installWindow().__vaghtyInstall;
              if (!prompt) {
                setHelp((v) => !v);
                return;
              }
              delete installWindow().__vaghtyInstall;
              setBusy(true);
              setInstall(null);
              try {
                await prompt.prompt();
                await prompt.userChoice;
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
