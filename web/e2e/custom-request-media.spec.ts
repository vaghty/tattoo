import { expect, test, type Page } from '@playwright/test';
import { premiumFixture } from './helpers/premium-fixture';

const MIB = 1024 * 1024;
const description = 'طرح آزمایشی با اندازهٔ مشخص';
const png = Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVQIHWP4z8DwHwAFgAI/ScLttAAAAABJRU5ErkJggg==', 'base64');
const file = (name: string, buffer = png) => ({ name, buffer, mimeType: 'image/png' });

type MediaMode = 'deny' | 'pending' | 'ready' | 'silent' | 'stalled';
interface TapeMock {
 mode: MediaMode;
 stops: number;
 prompts: number;
 allow: () => void;
 loseTrack: () => void;
 glitch: () => void;
}
declare global { interface Window { vaghtyFixtureTape: TapeMock } }

async function mockRecorder(page: Page, initial: MediaMode) {
 await page.addInitScript(mode => {
  const mock: TapeMock = { mode, stops: 0, prompts: 0, allow() {}, loseTrack() {}, glitch() {} };
  window.vaghtyFixtureTape = mock;
  class Track extends EventTarget {
   readonly kind = 'audio';
   readyState = 'live';
   stop() { if (this.readyState === 'live') { this.readyState = 'ended'; mock.stops++; } }
  }
  function stream() {
   const track = new Track();
   mock.loseTrack = () => track.dispatchEvent(new Event('ended'));
   return { getTracks: () => [track], getAudioTracks: () => [track] };
  }
  class Recorder {
   state = 'inactive';
   mimeType = 'audio/webm';
   mode = mock.mode;
   ondataavailable?: (event: { data: Blob }) => void;
   onstop?: () => void;
   onerror?: () => void;
   static isTypeSupported(type: string) { return type.startsWith('audio/webm'); }
   constructor() { mock.glitch = () => this.onerror?.(); }
   start() { this.state = 'recording'; }
   stop() {
    this.state = 'inactive';
    if (this.mode === 'stalled') return;
    queueMicrotask(() => {
     if (this.mode !== 'silent') this.ondataavailable?.({ data: new Blob(['fixture audio'], { type: 'audio/webm' }) });
     this.onstop?.();
    });
   }
  }
  Object.defineProperty(window, 'MediaRecorder', { configurable: true, value: Recorder });
  Object.defineProperty(navigator, 'mediaDevices', {
   configurable: true, value: {
    async getUserMedia() {
     mock.prompts++;
     if (mock.mode === 'deny') throw new DOMException('fixture permission denied', 'NotAllowedError');
     if (mock.mode === 'pending') return new Promise(resolve => { mock.allow = () => resolve(stream()); });
     return stream();
    },
   },
  });
 }, initial);
}

async function setup(page: Page, responses: ({ status: number; code: string } | 'response-lost')[] = []) {
 await page.emulateMedia({ reducedMotion: 'reduce' });
 await page.addInitScript(() => Object.defineProperty(navigator, 'onLine', { configurable: true, get: () => true }));
 await premiumFixture(page);
 const fakeOrigin = 'http://127.0.0.1:18080';
 await page.route('**/*', route => new URL(route.request().url()).origin === fakeOrigin ? route.fallback() : route.abort());
 const writes: { body: string; key: string }[] = [];
 await page.route('**/v1/customer/booking-requests/media_request_fixture', route => route.fulfill({ json: {
  id: 'media_request_fixture', kind: 'custom', state: 'requested', version: 1, revision: 0,
  quote: { username: 'arad', address: 'نشانی آزمایشی' }, timeline: [], expires_at: '2035-09-10T12:00:00Z',
 } }));
 await page.route('**/v1/customer/booking-requests/custom', route => {
  writes.push({ body: route.request().postData() ?? '', key: route.request().headers()['idempotency-key'] ?? '' });
  const reply = responses.shift();
  if (reply === 'response-lost') return route.abort('failed');
  if (reply) return route.fulfill({ status: reply.status, headers: { 'X-Request-ID': 'media-fixture' }, json: {
   code: reply.code, message: 'خطای ساختگی فایل', request_id: 'media-fixture',
  } });
  return route.fulfill({ json: { id: 'media_request_fixture', version: 1 } });
 });
 await page.goto(fakeOrigin + '/booking/?business=arad&custom=1');
 const note = page.getByLabel('توضیحات درخواست', { exact: true });
 await note.fill(description);
 const disclosure = page.locator('.custom-attach > summary');
 await disclosure.click();
 const submit = page.getByRole('button', { name: 'ارسال درخواست', exact: true });
 await expect(submit).toBeEnabled();
 return { writes, disclosure, note, submit, picker: page.getByLabel('پیوست فایل', { exact: true }) };
}

test.use({ viewport: { width: 320, height: 640 }, hasTouch: true, serviceWorkers: 'block' });

test('attachment validation explains empty, single-file size, combined size and count without deleting existing files', async ({ page }) => {
 const { writes, disclosure, note, picker } = await setup(page);
 const alert = page.locator('.custom-media-feedback[role="alert"]');
 const chosen = page.getByRole('list', { name: 'پیوست‌های انتخاب‌شده' });
 await picker.setInputFiles(file('first.png'));
 await expect(chosen.getByText('first.png')).toBeVisible();

 await picker.setInputFiles(file('empty.png', Buffer.alloc(0)));
 await expect(alert).toContainText('یکی از فایل‌ها خالی است');
 await picker.setInputFiles(file('large.png', Buffer.alloc(5 * MIB + 1)));
 await expect(alert).toContainText('حجم یکی از فایل‌ها بیشتر از ۵ مگابایت است');
 await picker.setInputFiles(file('exact.png', Buffer.alloc(5 * MIB)));
 await expect(alert).toContainText('مجموع حجم فایل‌ها بیشتر از ۵ مگابایت می‌شود');
 await picker.setInputFiles([1, 2, 3, 4, 5].map(i => file('toomany-' + i + '.png')));
 await expect(alert).toContainText('حداکثر ۵ فایل');
 await expect(chosen.getByRole('listitem')).toHaveCount(1);

 await picker.setInputFiles([1, 2, 3, 4].map(i => file('kept-' + i + '.png')));
 await expect(alert).toHaveCount(0);
 await expect(picker).toBeDisabled();
 await expect(page.getByRole('button', { name: 'ضبط ویس' })).toBeDisabled();
 await expect(page.getByText(/برای افزودن، یکی از پیوست‌ها را حذف کن/)).toBeVisible();
 const firstRemove = page.getByRole('button', { name: 'حذف first.png' });
 const nextRemove = page.getByRole('button', { name: 'حذف kept-1.png' });
 await firstRemove.focus();
 await firstRemove.press('Enter');
 await expect(nextRemove).toBeFocused();
 await expect(picker).toBeEnabled();
 for (const control of [disclosure, picker, nextRemove]) expect((await control.boundingBox())?.height).toBeGreaterThanOrEqual(44);
 await expect(note).toHaveValue(description);
 expect(writes).toEqual([]);
 expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(320);
});

test('native camera cancellation and a declined mic leave the ordinary upload and text-only paths available', async ({ page }) => {
 await mockRecorder(page, 'deny');
 const { note, submit, writes, picker } = await setup(page);
 const photo = page.getByLabel('گرفتن عکس', { exact: true });
 await expect(photo).toHaveAttribute('capture', 'environment');
 await expect(page.getByLabel('گرفتن ویدیو', { exact: true })).toHaveAttribute('capture', 'environment');
 await expect(page.getByText(/اگر دوربین باز نشد/)).toBeVisible();
 await photo.dispatchEvent('cancel', { bubbles: false });
 await expect(page.getByText(/دوربین فایلی برنگرداند/)).toBeVisible();
 await page.getByRole('button', { name: 'ضبط ویس' }).click();
 await expect(page.locator('.custom-media-feedback[role="alert"]')).toContainText('اجازهٔ میکروفون داده نشد');
 await expect(picker).toBeEnabled();
 await expect(note).toHaveValue(description);
 await submit.click();
 await expect(page).toHaveURL(/request=media_request_fixture$/);
 await expect(page.getByText('در انتظار پاسخ کسب‌وکار', { exact: true })).toBeVisible();
 expect(writes).toHaveLength(1);
 expect(writes[0].body).toContain('name="note"');
 expect(writes[0].body).not.toContain('name="attachment"');
});

test('cancelling an unanswered mic request releases a late stream and losing a device discards partial audio', async ({ page }) => {
 await mockRecorder(page, 'pending');
 const { note, picker, writes, submit } = await setup(page);
 await picker.setInputFiles(file('kept.png'));
 await page.getByRole('button', { name: 'ضبط ویس' }).click();
 const cancel = page.getByRole('button', { name: 'لغو درخواست میکروفون' });
 await expect(cancel).toBeVisible();
 await expect(submit).toBeDisabled();
 await cancel.click();
 await page.evaluate(() => window.vaghtyFixtureTape.allow());
 await expect.poll(() => page.evaluate(() => window.vaghtyFixtureTape.stops)).toBe(1);

 await page.evaluate(() => { window.vaghtyFixtureTape.mode = 'ready'; });
 await page.getByRole('button', { name: 'ضبط ویس' }).click();
 await expect(page.getByText('در حال ضبط. حداکثر ۶۰ ثانیه.')).toBeVisible();
 await page.evaluate(() => window.vaghtyFixtureTape.loseTrack());
 await expect(page.locator('.custom-media-feedback[role="alert"]')).toContainText('ضبط قطع شد');
 await expect.poll(() => page.evaluate(() => window.vaghtyFixtureTape.stops)).toBe(2);
 await expect(page.getByText('voice.webm', { exact: true })).toHaveCount(0);
 await expect(page.getByText('kept.png', { exact: true })).toBeVisible();
 await expect(note).toHaveValue(description);
 await expect(submit).toBeEnabled();
 expect(writes).toEqual([]);
});

test('an empty recording or missing stop event can recover; only a deliberately finished recording is attached', async ({ page }) => {
 await mockRecorder(page, 'silent');
 const { note, submit, picker, writes } = await setup(page);
 await page.getByRole('button', { name: 'ضبط ویس' }).click();
 await page.getByRole('button', { name: 'پایان ضبط' }).click();
 await expect(page.locator('.custom-media-feedback[role="alert"]')).toContainText('صدایی ثبت نشد');
 await page.evaluate(() => { window.vaghtyFixtureTape.mode = 'stalled'; });
 await page.getByRole('button', { name: 'ضبط ویس' }).click();
 await page.getByRole('button', { name: 'پایان ضبط' }).click();
 await expect(submit).toBeDisabled();
 await expect(page.locator('.custom-media-feedback[role="alert"]')).toContainText('ضبط قطع شد');
 await expect(picker).toBeEnabled();
 await page.evaluate(() => { window.vaghtyFixtureTape.mode = 'ready'; });
 await page.getByRole('button', { name: 'ضبط ویس' }).click();
 await page.getByRole('button', { name: 'پایان ضبط' }).click();
 await expect(page.getByText('voice.webm', { exact: true })).toBeVisible();
 await expect(note).toHaveValue(description);
 await expect(submit).toBeEnabled();
 await expect.poll(() => page.evaluate(() => window.vaghtyFixtureTape.stops)).toBe(3);
 expect(writes).toEqual([]);
});

test('confirmed server attachment errors preserve the draft and restore focus without an automatic retry', async ({ page }) => {
 const { note, picker, submit, disclosure, writes } = await setup(page, [
  { status: 413, code: 'request.too_large' },
  { status: 400, code: 'booking_request.attachment_invalid' },
 ]);
 await picker.setInputFiles(file('kept.png'));
 await disclosure.click();
 await submit.click();
 const alert = page.locator('.custom-media-feedback[role="alert"]');
 await expect(alert).toContainText('حجم پیوست‌ها پذیرفته نشد');
 await expect(alert).toContainText('media-fixture');
 await expect(disclosure).toBeFocused();
 await expect(note).toHaveValue(description);
 await expect(page.getByText('kept.png', { exact: true })).toBeVisible();
 expect(writes).toHaveLength(1);
 await submit.click();
 await expect(alert).toContainText('یکی از پیوست‌ها پذیرفته نشد');
 expect(writes).toHaveLength(2);
 await page.getByRole('button', { name: 'حذف kept.png' }).click();
 await expect(alert).toHaveCount(0);
 await expect(note).toHaveValue(description);
 await submit.click();
 await expect(page).toHaveURL(/request=media_request_fixture$/);
 await expect(page.getByText('در انتظار پاسخ کسب‌وکار', { exact: true })).toBeVisible();
 expect(writes).toHaveLength(3);
 expect(writes[0].body).toContain('name="attachment"');
 expect(writes[2].body).not.toContain('name="attachment"');
 expect(new Set(writes.map(item => item.key)).size).toBe(3);
});

test('a lost attachment response freezes the original selection until the same command is explicitly checked', async ({ page }) => {
 const { note, picker, submit, writes } = await setup(page, ['response-lost']);
 await picker.setInputFiles(file('kept.png'));
 await submit.click();
 const check = page.getByRole('button', { name: 'بررسی وضعیت', exact: true });
 await expect(check).toBeVisible();
 await expect(picker).toBeDisabled();
 await expect(note).toBeDisabled();
 expect(writes).toHaveLength(1);
 await check.click();
 await expect(page.getByText('در انتظار پاسخ کسب‌وکار', { exact: true })).toBeVisible();
 expect(writes).toHaveLength(2);
 expect(writes[1].key).toBe(writes[0].key);
 expect(writes[1].body).toContain('name="attachment"');
 expect(writes[1].body).toContain(description);
});
