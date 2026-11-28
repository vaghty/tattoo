import { test } from 'node:test';
import assert from 'node:assert/strict';
import { openNotificationStream } from '../lib/provider-notification-stream.ts';

test('a blocked WebSocket falls back to SSE and an expired session closes both', t => {
  let socket, events;
  const seen = [];
  t.mock.timers.enable({ apis: ['setTimeout'] });
  const originals = Object.getOwnPropertyDescriptors(globalThis);
  for (const [name, value] of Object.entries({
    location: new URL('https://vaghty.com/'),
    WebSocket: class {
      constructor(url) { assert.equal(url, 'wss://vaghty.com/v1/provider/notifications/stream'); socket = this; }
      close() { this.closed = true; }
    },
    EventSource: class extends EventTarget {
      constructor(url) { super(); assert.equal(url, '/v1/provider/notifications/stream'); events = this; }
      close() { this.closed = true; }
    },
  })) {
    Object.defineProperty(globalThis, name, { value, configurable: true });
    t.after(() => {
      if (originals[name]) Object.defineProperty(globalThis, name, originals[name]);
      else delete globalThis[name];
    });
  }
  const close = openNotificationStream(...['ready', 'hint', 'expired', 'down'].map(event => () => seen.push(event)));
  t.mock.timers.tick(6001);
  assert.equal(socket.closed, true);
  events.onopen();
  events.dispatchEvent(new Event('invalidate'));
  events.dispatchEvent(new Event('session-expired'));
  assert.equal(events.closed, true);
  assert.deepEqual(seen, ['down', 'ready', 'hint', 'expired']);
  close();
});
