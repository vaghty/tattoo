import type { Realm } from './api/client';

type Callback = () => void;

// Same-origin socket messages are hints only. SSE and authenticated HTTPS
// reconciliation remain available when a carrier blocks upgrades.
export function openNotificationStream(onReady: Callback, onHint: Callback, onExpired: Callback, onDown: Callback, realm: Realm = 'provider') {
  const path = '/v1/' + realm + '/notifications/stream';
  let socket: WebSocket | null = null;
  let events: EventSource | null = null;
  let watchdog: ReturnType<typeof setTimeout> | undefined;
  let retry: ReturnType<typeof setTimeout> | undefined;
  let delay = 5000;
  let closed = false;

  function stopSocket() {
    clearTimeout(watchdog);
    if (!socket) return;
    socket.onopen = socket.onmessage = socket.onclose = socket.onerror = null;
    socket.close();
    socket = null;
  }

  function stopEvents() {
    if (!events) return;
    events.onopen = events.onerror = null;
    events.removeEventListener('invalidate', onHint);
    events.removeEventListener('session-expired', expired);
    events.close();
    events = null;
  }

  function close() {
    closed = true;
    clearTimeout(retry);
    stopSocket();
    stopEvents();
  }

  function expired() {
    close();
    onExpired();
  }

  function reconnectLater() {
    if (closed || retry) return;
    retry = setTimeout(() => {
      retry = undefined;
      stopEvents();
      connectSocket();
    }, delay);
    delay = Math.min(delay * 2, 60000);
  }

  function ready() {
    clearTimeout(retry);
    retry = undefined;
    delay = 5000;
    onReady();
  }

  function fallback() {
    if (closed || events) return;
    stopSocket();
    onDown();
    if (typeof EventSource !== 'function') { reconnectLater(); return; }
    try {
      events = new EventSource(path);
      events.onopen = ready;
      events.onerror = () => { onDown(); reconnectLater(); };
      events.addEventListener('invalidate', onHint);
      events.addEventListener('session-expired', expired);
    } catch { reconnectLater(); }
  }

  function watch(ms: number) {
    clearTimeout(watchdog);
    watchdog = setTimeout(fallback, ms);
  }

  function connectSocket() {
    if (closed) return;
    try {
      const url = new URL(path, location.origin);
      url.protocol = location.protocol === 'https:' ? 'wss:' : 'ws:';
      socket = new WebSocket(url.href);
      watch(6000);
      socket.onopen = () => { watch(40000); ready(); };
      socket.onmessage = ({ data }) => {
        let event: string;
        try { event = JSON.parse(data).event; } catch { fallback(); return; }
        if (event === 'session-expired') { expired(); return; }
        watch(40000);
        if (event === 'invalidate') onHint();
      };
      socket.onerror = socket.onclose = fallback;
    } catch { fallback(); }
  }

  connectSocket();
  return close;
}
