// A quiet or blocked socket must never stop the workspace from receiving
// invalidations. The caller also reconciles periodically over ordinary HTTPS.
export function openNotificationStream(onReady: () => void, onHint: () => void, onExpired: () => void, onDown: () => void) {
  const path = '/v1/provider/notifications/stream';
  let socket: WebSocket | null = null;
  let events: EventSource | null = null;
  let timer: ReturnType<typeof setTimeout>;
  let closed = false;
  function stopSocket() {
    clearTimeout(timer);
    if (!socket) return;
    socket.onopen = socket.onmessage = socket.onclose = socket.onerror = null;
    socket.close();
    socket = null;
  }
  function close() {
    closed = true;
    stopSocket();
    events?.close();
  }
  function expired() {
    close();
    onExpired();
  }
  function fallback() {
    if (closed || events) return;
    stopSocket();
    onDown();
    if (typeof EventSource !== 'function') return;
    events = new EventSource(path);
    events.onopen = onReady;
    events.onerror = onDown;
    events.addEventListener('invalidate', onHint);
    events.addEventListener('session-expired', expired);
  }
  function watch(ms: number) {
    clearTimeout(timer);
    timer = setTimeout(fallback, ms);
  }
  try {
    const url = new URL(path, location.origin);
    url.protocol = location.protocol === 'https:' ? 'wss:' : 'ws:';
    socket = new WebSocket(url.href);
    watch(6000);
    socket.onopen = () => { watch(40000); onReady(); };
    socket.onmessage = ({ data }) => {
      let event;
      try { event = JSON.parse(data).event; } catch { fallback(); return; }
      if (event === 'session-expired') { expired(); return; }
      watch(40000);
      if (event === 'invalidate') onHint();
    };
    socket.onerror = socket.onclose = fallback;
  } catch { fallback(); }
  return close;
}
