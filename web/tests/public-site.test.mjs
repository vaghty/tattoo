import test from 'node:test';
import assert from 'node:assert/strict';
import { getPublicSite, publicProfileURL, publicBookingURL, platformURL, validSiteUsername } from '../lib/public-site.ts';

test('feature-off URLs keep existing apex paths and SSR needs no browser',()=>{
  assert.equal(getPublicSite(),null);
  assert.equal(publicProfileURL('old_barber'),'/business/@old_barber');
  assert.equal(platformURL('/wallet/'),'/wallet/');
});

test('only server-attested branding uses a subdomain; stale links and foreign values fail closed',()=>{
  let context={apex_origin:'https://vaghty.test',tenant_base_domain:'vaghty.test',request_origin:'https://vaghty.test',tenant:false};
  globalThis.document={getElementById:()=>({textContent:JSON.stringify(context)})};
  try {
    assert.equal(publicProfileURL('ali-barber'),'https://vaghty.test/business/@ali-barber');
    assert.equal(publicProfileURL('ali-barber','https://ali-barber.vaghty.test/'),'https://ali-barber.vaghty.test/');
    for (const bad of ['https://other.vaghty.test/','http://ali-barber.vaghty.test/','https://ali-barber.vaghty.test/?bad=1','https://ali-barber.vaghty.test.evil.test/','javascript:alert(1)']) {
      assert.equal(publicProfileURL('ali-barber',bad),'https://vaghty.test/business/@ali-barber');
    }
    assert.equal(publicProfileURL('old_barber'),'https://vaghty.test/business/@old_barber');
    assert.equal(publicBookingURL('ali',{services:'hair',date:'2026-10-18'}),'/booking/?business=ali&services=hair&date=2026-10-18');
    context={...context,tenant:true,username:'ali',request_origin:'https://old-alias.vaghty.test',profile_url:'https://ali.vaghty.test/'};
    assert.equal(publicProfileURL('ali'),'https://ali.vaghty.test/');
    assert.equal(publicBookingURL('ali',{ business:'another' }),'/booking/?business=ali');
    assert.equal(publicBookingURL('another'),'https://vaghty.test/booking/?business=another');
    assert.equal(platformURL('/wallet/'),'https://vaghty.test/wallet/');
    context={...context,profile_url:'https://vaghty.test/business/@ali'};
    assert.equal(publicProfileURL('ali'),'https://vaghty.test/business/@ali');
    context={...context,apex_origin:'http://localhost:3000',tenant_base_domain:'localhost'};
    assert.equal(publicProfileURL('ali','http://ali.localhost:3000/'),'http://ali.localhost:3000/');
    context={...context,apex_origin:'javascript:alert(1)'};
    assert.equal(getPublicSite(),null);
  } finally { delete globalThis.document; }
});

test('DNS labels reject underscores and platform reservations',()=>{
  for(const value of ['ali','ali-barber','a01']) assert.equal(validSiteUsername(value),true);
  for(const value of ['ali_barber','ali-','www','api','Ali','آرایشگر']) assert.equal(validSiteUsername(value),false);
});

test('independent Pro labels require an attested match and exact tenant origin', () => {
  let context = {
    apex_origin: 'https://vaghty.test',
    tenant_base_domain: 'vaghty.test',
    request_origin: 'https://vaghty.test',
    tenant: false,
  };
  globalThis.document = { getElementById: () => ({ textContent: JSON.stringify(context) }) };
  try {
    const branded = 'https://raha.vaghty.test/';
    const fallback = 'https://vaghty.test/business/@raha_barbershop';
    assert.equal(publicProfileURL('raha_barbershop', branded, 'raha'), branded);
    assert.equal(publicProfileURL('raha_barbershop', branded), fallback);
    assert.equal(publicProfileURL('raha_barbershop', branded, 'unrelated'), fallback);
    assert.equal(publicProfileURL('raha_barbershop', undefined, 'raha'), fallback);
    for (const bad of [branded + 'business/@raha_barbershop', branded + '#foo', branded + '?x=y',
      'https://raha.vaghty.test:444/', 'https://raha.vaghty.test.evil.test/', 'https://raha.vaghty.test@evil.test/',
      'https://attacker@raha.vaghty.test/', 'http://raha.vaghty.test/', 'https://RAHA.vaghty.test/']) {
      assert.equal(publicProfileURL('raha_barbershop', bad, 'raha'), fallback);
    }
    context = { ...context, tenant: true, username: 'raha_barbershop', subdomain: 'raha', request_origin: branded.slice(0, -1), profile_url: branded };
    assert.equal(publicProfileURL('raha_barbershop'), branded);
    assert.equal(publicProfileURL('unrelated', branded), 'https://vaghty.test/business/@unrelated');
    assert.equal(publicBookingURL('raha_barbershop'), '/booking/?business=raha_barbershop');
    assert.equal(publicBookingURL('unrelated'), 'https://vaghty.test/booking/?business=unrelated');
    assert.equal(publicProfileURL('raha_barbershop', 'https://typo.vaghty.test/', 'raha'), fallback);
  } finally { delete globalThis.document; }
});
