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
