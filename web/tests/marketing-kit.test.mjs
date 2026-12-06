import test from 'node:test';
import assert from 'node:assert/strict';
import { marketingTargets, safeFilename, formats } from '../lib/marketing-kit.ts';

test('booking QR carries path username, not custom DNS label', () => {
  assert.deepEqual(marketingTargets('https://raha.vaghty.com/', 'raha-barbershop'), {
    profile:'https://raha.vaghty.com/', booking:'https://raha.vaghty.com/booking/?business=raha-barbershop',
  });
  assert.equal(marketingTargets('https://vaghty.com/business/@legacy_name','legacy_name').booking,
    'https://vaghty.com/booking/?business=legacy_name');
});
test('refuse accidental credentials, queries and foreign paths in canonical inputs', () => {
  for (const bad of ['mailto:user@test','https://user:pass@vaghty.com/','https://vaghty.com/?x=1',
    'https://vaghty.com/#frag','https://vaghty.com/business/@another']) assert.throws(()=>marketingTargets(bad,'owner'));
});
test('format and filenames stay portable', () => {
  assert.deepEqual(formats.story,{width:1080,height:1920});
  assert.equal(safeFilename('../راها','garden','profile','print'),'vaghty-business-garden-profile-a5.pdf');
});
