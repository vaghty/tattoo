import test from 'node:test';
import assert from 'node:assert/strict';
import { getPublicSite, publicProfileURL, publicBookingURL, platformURL, validSiteUsername } from '../lib/public-site.ts';

test('feature-off URLs keep existing apex paths and SSR needs no browser',()=>{
  assert.equal(getPublicSite(),null);
  assert.equal(publicProfileURL('old_barber'),'/business/@old_barber');
  assert.equal(platformURL('/wallet/'),'/wallet/');
});

test('configured apex links point to canonical tenant while existing tenant booking stays same-origin',()=>{
  let context={apex_origin:'https://vaghty.test',tenant_base_domain:'vaghty.test',request_origin:'https://vaghty.test',tenant:false};
  globalThis.document={getElementById:()=>({textContent:JSON.stringify(context)})};
  try {
    assert.equal(publicProfileURL('ali-barber'),'https://ali-barber.vaghty.test/');
    assert.equal(publicProfileURL('old_barber'),'https://vaghty.test/business/@old_barber');
    assert.equal(publicBookingURL('ali',{services:'hair',date:'2026-10-18'}),'https://ali.vaghty.test/booking/?business=ali&services=hair&date=2026-10-18');
    context={...context,tenant:true,request_origin:'https://old-alias.vaghty.test'};
    assert.equal(publicBookingURL('ali'),'/booking/?business=ali');
    assert.equal(platformURL('/wallet/'),'https://vaghty.test/wallet/');
    context={...context,apex_origin:'http://localhost:3000',tenant_base_domain:'localhost'};
    assert.equal(publicProfileURL('ali'),'http://ali.localhost:3000/');
    context={...context,apex_origin:'javascript:alert(1)'};
    assert.equal(getPublicSite(),null);
  } finally { delete globalThis.document; }
});

test('DNS labels reject underscores and platform reservations',()=>{
  for(const value of ['ali','ali-barber','a01']) assert.equal(validSiteUsername(value),true);
  for(const value of ['ali_barber','ali-','www','api','Ali','آرایشگر']) assert.equal(validSiteUsername(value),false);
});
