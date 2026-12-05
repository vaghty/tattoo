/* Versioned client for the static worker; loaded after hydration, not on the critical path. */
(function () {
'use strict';
if (document.documentElement.hasAttribute('data-offline-runtime')) return;
document.documentElement.setAttribute('data-offline-runtime', '');
function startOffline(registration) {
  const sw = navigator.serviceWorker;
  const connection = navigator.connection;
  let timer;
  let running = false;
  let completed = null;
  let storageLimited = false;
  let first = true;
  let lastCheck = Date.now();
  let failures = 0;
  let banner = null;
  let installed = null;
  const eligible = () => !document.hidden && navigator.onLine !== false &&
    !connection?.saveData && !['2g', 'slow-2g'].includes(connection?.effectiveType || '');
  const schedule = (ms) => { clearTimeout(timer); timer = setTimeout(() => { void warm(); }, ms); };
  const warmTarget = () => registration.waiting || sw.controller;
  async function warm() {
    const target = warmTarget();
    if (storageLimited || running || !eligible() || !target || target === completed) return;
    running = true;
    try {
      if (first) {
        first = false;
        const storage = await navigator.storage?.estimate?.().catch(() => undefined);
        if (storage?.quota !== undefined && storage.quota - (storage.usage || 0) < 24 * 1024 * 1024) {
          storageLimited = true; return;
        }
      }
      if (!eligible() || warmTarget() !== target) return;
      const progress = await new Promise(resolve => {
        const { port1, port2 } = new MessageChannel();
        const finish = value => {
          clearTimeout(timeout); port1.close(); resolve(value);
        };
        const timeout = setTimeout(finish, 32_000);
        port1.onmessage = event => finish(event.data);
        try { target.postMessage({ type: 'vaghty-shell-warm' }, [port2]); }
        catch { port2.close(); finish(); }
      });
      if (warmTarget() !== target) return;
      const remaining = progress?.remaining;
      if (remaining === 0) { completed = target; return; }
      if (remaining === undefined) { if (++failures < 3) schedule(60_000); return; }
      if (progress?.failed) { if (++failures < 3) schedule(25_000); }
      else { failures = 0; schedule(350); }
    } finally {
      running = false;
      const next = warmTarget();
      // An update/activation timer can expire while the old worker is busy.
      // Let the new target start with its own attempt budget, never in parallel.
      if (next && next !== target) {
        failures = 0;
        if (!storageLimited && eligible()) schedule(1800);
      }
    }
  }
  function updateHint() {
    if (!registration.waiting || banner) return;
    const css = document.createElement('link');
    css.rel = 'stylesheet';
    css.href = '/offline-runtime.css';
    document.head.append(css);
    banner = document.createElement('aside');
    banner.id = 'app-update-status';
    banner.setAttribute('role', 'status');
    banner.textContent = 'نسخهٔ تازه آماده است؛ بعد از ذخیرهٔ کار، همهٔ پنجره‌های وقتی را ببند و دوباره باز کن.';
    document.body.prepend(banner);
    schedule(1800);
  }
  function foundUpdate() {
    installed?.removeEventListener('statechange', updateHint);
    installed = registration.installing;
    installed?.addEventListener('statechange', updateHint);
    updateHint();
  }
  function becameVisible() {
    if (document.hidden || navigator.onLine === false) return;
    failures = 0;
    schedule(1800);
    if (Date.now() - lastCheck >= 15 * 60 * 1000) {
      lastCheck = Date.now();
      void registration.update().catch(() => {});
    }
  }
  function controllerChanged() {
    banner?.remove();
    banner = null;
    completed = null;
    becameVisible();
  }
  registration.addEventListener('updatefound', foundUpdate);
  sw.addEventListener('controllerchange', controllerChanged);
  connection?.addEventListener?.('change', becameVisible);
  window.addEventListener('online', becameVisible);
  document.addEventListener('visibilitychange', becameVisible);
  setInterval(becameVisible, 15 * 60 * 1000);
  updateHint();
  schedule(2200);
}
navigator.serviceWorker.register('/sw.js', { updateViaCache: 'none' })
  .then(startOffline).catch(() => {});
})();
