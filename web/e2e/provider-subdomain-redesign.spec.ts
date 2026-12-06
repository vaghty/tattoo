import { test, expect } from '@playwright/test';
import { premiumFixture, workspace } from './helpers/premium-fixture';

const settings = /\/v1\/provider\/workspace\/subdomain$/;
const availability = /\/v1\/provider\/workspace\/subdomain\/availability\?name=/;

test('Basic owner sees the Pro lock without availability or write requests', async ({ page }) => {
  await premiumFixture(page);
  let reads = 0;
  let checks = 0;
  await page.route(availability, route => { checks++; return route.fulfill({ json: {} }); });
  await page.route(settings, route => {
    expect(route.request().method()).toBe('GET');
    reads++;
    return route.fulfill({ json: { enabled: false, published: true, active: false, eligible: false, version: 1, available_on_platform: true } });
  });

  await page.goto('/provider/profile/');
  await expect(page.getByText('زیردامنهٔ اختصاصی', { exact: true })).toBeVisible();
  expect(reads).toBe(0);
  await page.getByText('زیردامنهٔ اختصاصی', { exact: true }).click();
  await expect(page.getByRole('link', { name: 'مشاهدهٔ اشتراک پرو' })).toBeVisible();
  await expect(page.getByRole('textbox', { name: 'نام زیردامنه' })).toHaveCount(0);
  expect(reads).toBe(1);
  expect(checks).toBe(0);
});

test('Pro owner checks the latest name, explicitly activates, shares, then disables', async ({ page }) => {
  await page.setViewportSize({ width: 320, height: 844 });
  await premiumFixture(page);
  await page.addInitScript(() => document.addEventListener('DOMContentLoaded', () => {
    if (document.getElementById('vaghty-site')) return;
    const metadata = document.createElement('script');
    metadata.id = 'vaghty-site';
    metadata.type = 'application/json';
    metadata.textContent = JSON.stringify({
      apex_origin: 'https://vaghty.com', tenant_base_domain: 'vaghty.com', request_origin: 'https://vaghty.com', tenant: false,
    });
    document.head.append(metadata);
  }));

  const link = 'https://raha.vaghty.com/';
  let state = { subdomain: undefined as string | undefined, url: undefined as string | undefined, enabled: false, published: true, active: false, eligible: true, version: 1, available_on_platform: true };
  const writes: Array<{ method: string; key?: string; version?: string; body: Record<string, unknown> }> = [];
  await page.route('**/v1/provider/workspace', route => route.fulfill({
    json: { ...workspace, version: state.version, public_url: state.active ? link : undefined, public_subdomain: state.active ? state.subdomain : undefined },
  }));
  await page.route(availability, async route => {
    const name = new URL(route.request().url()).searchParams.get('name');
    if (name === 'other') await new Promise(resolve => setTimeout(resolve, 750));
    await route.fulfill({ json: { name, valid: true, eligible: true, available: name === 'raha' } }).catch(() => undefined);
  });
  await page.route(settings, route => {
    const request = route.request();
    if (request.method() !== 'GET') {
      const body = request.postDataJSON();
      writes.push({ method: request.method(), key: request.headers()['idempotency-key'], version: request.headers()['if-match'], body });
      if (request.method() === 'PUT') state = { ...state, subdomain: body.subdomain, url: link, enabled: true, active: true, version: 2 };
      else state = { ...state, enabled: false, active: false, version: 3 };
    }
    return route.fulfill({ json: state });
  });

  await page.goto('/provider/profile/');
  await page.getByText('زیردامنهٔ اختصاصی', { exact: true }).click();
  const field = page.getByRole('textbox', { name: 'نام زیردامنه' });
  const activation = page.getByRole('button', { name: 'فعال‌سازی زیردامنه', exact: true });
  await field.fill('aaa_');
  await expect(activation).toBeDisabled();
  const oldCheck = page.waitForRequest(request => request.url().includes('availability?name=other'));
  await field.fill('other');
  await oldCheck;
  await field.fill('raha');
  await expect(page.getByText(/این نام آزاد است/)).toBeVisible();
  await expect(activation).toBeEnabled();
  expect(writes).toHaveLength(0);
  await activation.click();
  await expect(page.getByText('زیردامنهٔ اختصاصی فعال است.')).toBeVisible();
  await expect(page.getByRole('link', { name: 'صفحهٔ عمومی' })).toHaveAttribute('href', link);
  expect(writes[0]).toMatchObject({ method: 'PUT', body: { subdomain: 'raha', enabled: true } });
  expect(writes[0].version).toMatch(/1/);
  expect(writes[0].key).toBeTruthy();

  await page.getByRole('button', { name: 'لینک رزرو و ابزار معرفی صفحه', exact: true }).click();
  await expect(page.getByRole('textbox', { name: 'آدرس صفحهٔ رزرو' })).toHaveValue(link);
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);

  await page.getByRole('button', { name: 'غیرفعال‌سازی', exact: true }).click();
  await expect(page.getByText(/نام آن برای تو محفوظ است/)).toBeVisible();
  await expect(page.getByRole('link', { name: 'صفحهٔ عمومی' })).toHaveAttribute('href', 'https://vaghty.com/business/@arad');
  await expect(page.getByRole('textbox', { name: 'آدرس صفحهٔ رزرو' })).toHaveValue('https://vaghty.com/business/@arad');
  expect(writes[1]).toMatchObject({ method: 'PATCH', body: { enabled: false } });
  expect(writes[1].version).toMatch(/2/);
  expect(writes[1].key).not.toBe(writes[0].key);
});

test('unpublished rollout keeps the reserved name private and retries the same command after an uncertain result', async ({ page }) => {
  await premiumFixture(page);
  await page.route('**/v1/provider/workspace', route => route.fulfill({ json: { ...workspace, published: false } }));
  let pending: { key?: string; version?: string; body: Record<string, unknown> } | undefined;
  const initial = { enabled: false, published: false, active: false, eligible: true, version: 1, available_on_platform: false };
  await page.route(settings, route => {
    const request = route.request();
    if (request.method() === 'GET') return route.fulfill({ json: initial });
    const attempt = { key: request.headers()['idempotency-key'], version: request.headers()['if-match'], body: request.postDataJSON() };
    if (!pending) {
      pending = attempt;
      return route.fulfill({ status: 503, json: { code: 'service.unavailable', message: 'نتیجهٔ درخواست مشخص نیست.' } });
    }
    expect(attempt).toEqual(pending);
    return route.fulfill({ json: { ...initial, version: 2, subdomain: 'raha', enabled: true } });
  });
  await page.route(availability, route => route.fulfill({ json: { name: 'raha', valid: true, eligible: true, available: true } }));

  await page.goto('/provider/profile/#custom-subdomain');
  const field = page.getByRole('textbox', { name: 'نام زیردامنه' });
  await field.fill('raha');
  await page.getByRole('button', { name: 'فعال‌سازی زیردامنه', exact: true }).click();
  await expect(field).toBeDisabled();
  await page.getByRole('button', { name: 'بررسی نتیجهٔ درخواست', exact: true }).click();
  await expect(page.getByText('تنظیم فعال‌سازی ذخیره شد.')).toBeVisible();
  await expect(page.getByText(/در انتظار فعال شدن/)).toBeVisible();
  await expect(page.getByRole('link', { name: 'صفحهٔ عمومی' })).toHaveCount(0);
  await expect(page.getByRole('button', { name: 'کپی لینک اختصاصی' })).toHaveCount(0);
});
