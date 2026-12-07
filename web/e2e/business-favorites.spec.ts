import { expect, test } from '@playwright/test';
import { premiumFixture, workspace } from './helpers/premium-fixture';

test('customer saves and removes a private business without a public side effect', async ({ page }) => {
  await page.addInitScript(() => Object.defineProperty(navigator, 'onLine', { configurable: true, get: () => true }));
  await premiumFixture(page);
  await page.context().addCookies([{ name: 'customer_csrf', value: 'fixture', domain: '127.0.0.1', path: '/' }]);
  let saved = false;
  const privateReads: string[] = [];
  page.on('request', request => {
    const path = new URL(request.url()).pathname;
    if (path === '/v1/customer/profile' || path.startsWith('/v1/customer/favorites')) privateReads.push(path);
  });
  const writes: Array<{ saved: boolean; key: string | null }> = [];
  let listReads = 0;
  await page.route(/\/v1\/customer\/favorites(?:\?.*)?$/, route => {
    listReads++;
    return route.fulfill({ json: { items: saved ? [{ business_id: workspace.id, username: workspace.username, name: workspace.document.name }] : [], next_cursor: '' } });
  });
  await page.route('**/v1/customer/favorites/' + workspace.id, async route => {
    if (route.request().method() === 'PUT') {
      saved = route.request().postDataJSON().saved === true;
      writes.push({ saved, key: await route.request().headerValue('idempotency-key') });
    }
    return route.fulfill({ json: { saved } });
  });

  await page.setViewportSize({ width: 390, height: 844 });
  await page.goto('/business/@arad');
  const open = page.locator('summary').getByText('علاقه‌مندی', { exact: true });
  await expect(open).toBeVisible();
  expect(privateReads).toEqual([]);
  await open.click();
  const heart = page.getByRole('button', { name: 'ذخیرهٔ کسب‌وکار', exact: true });
  await expect(heart).toHaveAttribute('aria-pressed', 'false');
  expect(privateReads).toContain('/v1/customer/profile');
  expect(privateReads).toContain('/v1/customer/favorites/' + workspace.id);
  expect(writes).toEqual([]);
  await heart.click();
  await expect(heart).toHaveAttribute('aria-pressed', 'true');
  await expect.poll(() => writes.length).toBe(1);
  expect(writes[0]).toMatchObject({ saved: true });
  expect(writes[0].key).toBeTruthy();
  expect(listReads).toBe(0);

  await page.goto('/account/');
  const disclosure = page.locator('summary').getByText('کسب‌وکارهای ذخیره‌شده');
  await expect(disclosure).toBeVisible();
  expect(listReads).toBe(0);
  await disclosure.click();
  await expect(page.getByRole('link', { name: workspace.document.name, exact: true })).toHaveAttribute('href', '/business/@arad');
  await page.getByRole('button', { name: 'برداشتن از ذخیره‌شده‌ها: ' + workspace.document.name, exact: true }).click();
  await expect(page.getByRole('link', { name: workspace.document.name, exact: true })).toHaveCount(0);
  await expect.poll(() => writes.length).toBe(2);
  expect(writes[1].saved).toBe(false);
  expect(writes[1].key).toBeTruthy();
  expect(writes[1].key).not.toBe(writes[0].key);
});
