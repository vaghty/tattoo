import test from 'node:test';
import assert from 'node:assert/strict';
import { contactPhone, prepareContacts, parseContactFile, contactBatches, emptyClientProfile } from '../lib/contact-import.ts';

test('Iranian mobile normalization matches contact import variants and rejects unsupported phones', () => {
  for (const value of ['۰۹۱۲ ۱۲۳ ۴۵۶۷', '+98 (912) 123-4567', '00989121234567', 'tel:+989121234567', '9121234567']) assert.equal(contactPhone(value), '+989121234567');
  for (const value of ['02112345678', '+14155550123', '0912', '=SUM(A1)', 'javascript:alert(1)']) assert.equal(contactPhone(value), null);
});
test('picker contacts preserve names, deduplicate normalized mobiles and report skipped rows', () => {
  const result = prepareContacts([{ name: ['علی رضایی'], tel: ['09121234567', '+989121234567', '09127654321'], email: ['ali@example.test'] }, { name: ['دوباره'], tel: ['00989121234567'] }, { name: ['تلفن ثابت'], tel: ['02112345678'] }, { tel: ['09121111222'] }]);
  assert.equal(result.contacts.length, 3); assert.equal(result.duplicates, 1); assert.equal(result.issues.length, 1);
  assert.equal(result.contacts[0].name, 'علی رضایی'); assert.equal(result.contacts[0].profile.email, 'ali@example.test'); assert.equal(result.contacts[2].name, '+989121111222');
});
test('CSV supports Google exports, Persian headers, quoted commas/newlines, and non-ASCII names', () => {
  const result = parseContactFile('\uFEFFGiven Name,Family Name,Phone 1 - Value,Phone 2 - Value,E-mail 1 - Value,Organization 1 - Name,Notes\r\nعلی,رضایی,۰۹۱۲۱۲۳۴۵۶۷,,ali@example.test,آرایشگاه,"ترجیح مدل، کوتاه\nخط دوم"\r\n', 'contacts.csv');
  assert.equal(result.contacts.length, 1); assert.equal(result.contacts[0].name, 'علی رضایی'); assert.equal(result.contacts[0].profile.description, 'ترجیح مدل، کوتاه\nخط دوم');
  const fa = parseContactFile('نام;شماره موبایل;توضیحات\nمینا;09127654321;مشتری قدیمی', 'list.csv'); assert.equal(fa.contacts[0].name, 'مینا');
  assert.throws(() => parseContactFile('name,phone\n"علی,09121234567', 'contacts.csv'), /نقل‌قول/);
  assert.throws(() => parseContactFile('name,value\nعلی,09121234567', 'contacts.csv'), /ستون شماره/);
  assert.throws(() => parseContactFile('abc', 'book.xlsx'), /CSV/);
});
test('vCard imports structured names, escaped text, multiple phones and folded fields without images', () => {
  const vcf = 'BEGIN:VCARD\r\nVERSION:3.0\r\nN:رضایی;علی;;;\r\nFN:علی رضایی\r\nitem1.TEL;TYPE=CELL:09121234567\r\nTEL:+989127654321\r\nEMAIL:ali@example.test\r\nORG:شرکت\\; نمونه\r\nADR:;;خیابان یک;تهران;;;ایران\r\nNOTE:خط اول\\nخط\r\n  دوم\r\nBDAY:20000229\r\nPHOTO;ENCODING=b:secret-binary-not-profile-data\r\nEND:VCARD';
  const result = parseContactFile(vcf, 'contacts.vcf'); assert.equal(result.contacts.length, 2); const p = result.contacts[0].profile;
  assert.equal(result.contacts[0].name, 'علی رضایی'); assert.equal(p.company, 'شرکت; نمونه'); assert.equal(p.description, 'خط اول\nخط دوم'); assert.equal(p.birthday, '2000-02-29'); assert.match(p.address, /تهران/); assert.doesNotMatch(JSON.stringify(result), /secret-binary/);
  assert.throws(() => parseContactFile('BEGIN:VCARD\nFN:علی', 'contacts.vcf'), /کامل/);
});
test('invalid private details are reported before any upload and HTML remains plain text', () => {
  const result = parseContactFile('name,phone,email\nعلی,09121234567,not-an-email\n<script>alert(1)</script>,09127654321,', 'contacts.csv');
  assert.equal(result.issues.length, 1); assert.equal(result.contacts.length, 1); assert.equal(result.contacts[0].name, '<script>alert(1)</script>');
  assert.throws(() => prepareContacts(Array.from({ length: 10001 }, () => ({}))), /۱۰٬۰۰۰/);
});
test('vCard preserves literal equals/percent and unfolds only quoted-printable soft breaks', () => {
  const literal = parseContactFile('BEGIN:VCARD\nVERSION:3.0\nFN:Test\nTEL:09121234567\nNOTE:offer=\nEND:VCARD', 'list.vcf');
  assert.equal(literal.contacts[0].profile.description, 'offer=');
  const qp = parseContactFile('BEGIN:VCARD\r\nVERSION:2.1\r\nFN;CHARSET=UTF-8;ENCODING=QUOTED-PRINTABLE:=D8=B9=D9=84=\r\n=DB=8C\r\nTEL:09121234567\r\nNOTE;ENCODING=QUOTED-PRINTABLE:100% =3D good\r\nEND:VCARD', 'list.vcf');
  assert.equal(qp.contacts[0].name, 'علی'); assert.equal(qp.contacts[0].profile.description, '100% = good');
});
test('large import partitions by both row count and actual UTF-8 request bytes without loss', () => {
  const contacts = Array.from({ length: 325 }, (_, i) => ({ name: 'مشتری ' + i, phone: '+98915' + String(i).padStart(7, '0'), profile: { ...emptyClientProfile(), description: 'م'.repeat(1000), address: 'ن'.repeat(500) } }));
  const batches = contactBatches(contacts); assert.equal(batches.flat().length, contacts.length); assert.deepEqual(batches.flat(), contacts);
  for (const batch of batches) { assert.ok(batch.length <= 100); assert.ok(new TextEncoder().encode(JSON.stringify({ contacts: batch })).length < 64 * 1024); }
});

test('CSV byte limit is inclusive at 5 MiB even for mixed-script records',()=>{
 const csv='name,phone\nآراد,٠٩١٢١٢٣٤٥٦٧\n';
 const exact=csv+'\n'.repeat(5*1024*1024-Buffer.byteLength(csv));
 assert.equal(parseContactFile(exact,'contacts.csv').contacts[0].phone,'+989121234567');
 assert.throws(()=>parseContactFile(exact+'\n','contacts.csv'),/۵ مگابایت/);
});
