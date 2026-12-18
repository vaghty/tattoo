import test from 'node:test';
import assert from 'node:assert/strict';
import { providerNavigation, activePrimaryRoute, providerDestination } from '../lib/provider/navigation.ts';

test('legacy keeps current links, verified salon keeps Services, and studio and locked modes do not expose it', () => {
  const keys = items => items.map(item => item.key);
  assert.deepEqual(keys(providerNavigation('legacy').primary), ['today', 'calendar', 'services', 'profile']);
  assert.deepEqual(keys(providerNavigation('salon').primary), ['today', 'calendar', 'services', 'account']);
  assert.deepEqual(keys(providerNavigation('tattoo').primary), ['requests', 'calendar', 'account']);
  assert.deepEqual(keys(providerNavigation('locked').primary), ['account', 'subscription']);
  for (const mode of ['tattoo', 'locked']) {
    assert.equal(providerDestination(mode, 'services'), null);
    assert.ok(providerNavigation(mode).settings.every(group => !keys(group.links).includes('services')));
  }
  assert.equal(providerDestination('locked', 'requests'), null);
  assert.equal(providerDestination('invalid', 'profile'), null);
});

test('one route model serves primary nav, settings, and approved shortcuts', () => {
  const salon = providerNavigation('salon');
  const services = salon.primary.find(link => link.key === 'services');
  assert.equal(services, salon.settings.flatMap(g => g.links).find(link => link.key === 'services'));
  assert.equal(providerDestination('salon', 'services').href, '/provider/services/');
  assert.equal(providerDestination('tattoo', 'requests').href, '/provider/calendar/?request=list');
  assert.equal(activePrimaryRoute('legacy', '/provider/calendar/history/'), 'calendar');
  assert.equal(activePrimaryRoute('legacy', '/provider/clients/'), 'profile');
  assert.equal(activePrimaryRoute('tattoo', '/provider/calendar/?request=list'), 'requests');
  assert.equal(activePrimaryRoute('tattoo', '/provider/calendar/'), 'calendar');
  assert.equal(activePrimaryRoute('locked', '/provider/services/'), null);
});

test('shadow, stale, and invalid capabilities cannot select a typed mode', async () => {
  const { selectProviderNavigationMode } = await import('../lib/provider/navigation.ts');
  const valid = { version: 'scheduling-access-v1', mode: 'enforce', business_type: 'tattoo', provider_state: 'allowed' };
  assert.equal(selectProviderNavigationMode(valid, false), 'legacy');
  assert.equal(selectProviderNavigationMode({ ...valid, mode: 'observe' }, true), null);
  assert.equal(selectProviderNavigationMode({ ...valid, version: 'old' }, true), null);
  assert.equal(selectProviderNavigationMode({ ...valid, business_type: 'barber' }, true), null);
  assert.equal(selectProviderNavigationMode({ ...valid, business_type: null }, true), null);
  assert.equal(selectProviderNavigationMode(valid, true), 'tattoo');
  assert.equal(selectProviderNavigationMode({ ...valid, business_type: 'salon' }, true), 'salon');
  assert.equal(selectProviderNavigationMode({ ...valid, provider_state: 'subscription_required' }, true), 'locked');
});
