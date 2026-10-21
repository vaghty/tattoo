import type { ClientContactInput, ClientProfile } from './api/contract';

export const MAX_CONTACTS = 10_000;
export const MAX_CONTACT_FILE_BYTES = 5 * 1024 * 1024;
export const emptyClientProfile = (): ClientProfile => ({ email: '', alternate_phone: '', company: '', address: '', birthday: '', description: '' });
export type RawContact = { name?: string[]; tel?: string[]; email?: string[]; address?: Array<{ addressLine?: string[]; city?: string; region?: string; postalCode?: string; country?: string }>; profile?: Partial<ClientProfile> };
export type ImportIssue = { row: number; name: string; reason: string };
export type ContactPreview = { contacts: ClientContactInput[]; issues: ImportIssue[]; duplicates: number; total: number };

export function contactPhone(input: string): string | null {
  let value = input.replace(/[۰-۹٠-٩]/g, d => String(d.charCodeAt(0) - (d <= '۹' && d >= '۰' ? 1776 : 1632))).trim().replace(/^tel:/i, '').replace(/[\s().-]/g, '');
  if (value.startsWith('0098')) value = '+' + value.slice(2);
  if (/^09\d{9}$/.test(value)) value = '+98' + value.slice(1);
  if (/^9\d{9}$/.test(value)) value = '+98' + value;
  return /^\+989\d{9}$/.test(value) ? value : null;
}

function profileProblem(profile: ClientProfile): boolean {
  const limits: Record<keyof ClientProfile, number> = { email: 254, alternate_phone: 40, company: 100, address: 500, birthday: 10, description: 1000 };
  for (const key of Object.keys(limits) as Array<keyof ClientProfile>) {
    if (Array.from(profile[key]).length > limits[key] || (key === 'address' || key === 'description' ? /[\x00-\x08\x0b-\x1f\x7f]/ : /[\x00-\x1f\x7f]/).test(profile[key])) return true;
  }
  if (profile.email && !/^[^\s@<>]+@[^\s@<>]+\.[^\s@<>]+$/.test(profile.email)) return true;
  if (profile.alternate_phone && !/^[\d۰-۹٠-٩+() .-]+$/.test(profile.alternate_phone)) return true;
  if (profile.birthday) {
    const date = new Date(profile.birthday + 'T00:00:00Z');
    if (!/^\d{4}-\d{2}-\d{2}$/.test(profile.birthday) || !Number.isFinite(date.getTime()) || date.toISOString().slice(0, 10) !== profile.birthday || date.getUTCFullYear() < 1900 || date.getTime() > Date.now()) return true;
  }
  return false;
}

// All parsing and preview stay in memory. Only reviewed valid rows are sent.
export function prepareContacts(records: RawContact[]): ContactPreview {
  if (records.length > MAX_CONTACTS) throw new Error('هر بار حداکثر ۱۰٬۰۰۰ مخاطب را وارد کن. فایل بزرگ‌تر را تقسیم کن.');
  const out: ContactPreview = { contacts: [], issues: [], duplicates: 0, total: records.length }, seen = new Set<string>();
  records.forEach((record, index) => {
    const name = (record.name?.find(value => value.trim()) ?? '').trim();
    const phones = [...new Set((record.tel ?? []).map(contactPhone).filter((phone): phone is string => phone !== null))];
    const profile = { ...emptyClientProfile(), email: record.email?.[0]?.trim() ?? '', address: record.address?.map(item => [...(item.addressLine ?? []), item.city, item.region, item.postalCode, item.country].filter(Boolean).join('، ')).join('\n') ?? '', ...record.profile };
    if (!phones.length) { out.issues.push({ row: index + 1, name, reason: 'شمارهٔ موبایل معتبر ایران ندارد' }); return; }
    if (Array.from(name).length > 100 || /[\x00-\x1f\x7f]/.test(name) || profileProblem(profile)) { out.issues.push({ row: index + 1, name, reason: 'نام یا جزئیات نامعتبر یا بیش از حد طولانی است؛ در فایل اصلاح کن' }); return; }
    for (const phone of phones) {
      if (seen.has(phone)) { out.duplicates++; continue; }
      if (out.contacts.length >= MAX_CONTACTS) throw new Error('تعداد شماره‌ها بیش از ۱۰٬۰۰۰ است. فایل را تقسیم کن.');
      seen.add(phone); out.contacts.push({ name: name || phone, phone, profile: { ...profile } });
    }
  });
  return out;
}

function csvRows(text: string): string[][] {
  const first = text.split(/\r?\n/, 1)[0];
  const delimiter = [',', ';', '\t'].map(value => ({ value, count: first.split(value).length })).sort((a, b) => b.count - a.count)[0].value;
  const rows: string[][] = []; let row: string[] = [], value = '', quoted = false, closed = false;
  for (let i = 0; i < text.length; i++) {
    const char = text[i];
    if (quoted) {
      if (char === '"' && text[i + 1] === '"') { value += '"'; i++; }
      else if (char === '"') { quoted = false; closed = true; }
      else value += char;
    } else if (char === '"' && !value && !closed) quoted = true;
    else if (char === delimiter || char === '\n' || char === '\r') {
      row.push(value); value = ''; closed = false;
      if (char !== delimiter) { if (row.some(cell => cell.trim())) rows.push(row); row = []; if (char === '\r' && text[i + 1] === '\n') i++; }
    } else {
      if (closed && char.trim()) throw new Error('ساختار نقل‌قول‌های فایل CSV معتبر نیست.');
      if (!closed) value += char;
    }
    if (rows.length > MAX_CONTACTS) throw new Error('فایل بیش از ۱۰٬۰۰۰ مخاطب دارد؛ آن را تقسیم کن.');
  }
  if (quoted) throw new Error('نقل‌قولی در فایل CSV بسته نشده است.');
  row.push(value); if (row.some(cell => cell.trim())) rows.push(row);
  return rows;
}
const header = (text: string) => text.trim().toLowerCase().replace(/[يى]/g, 'ی').replace(/ك/g, 'ک').replace(/[_\s]+/g, ' ');
function parseCSV(text: string): RawContact[] {
  const rows = csvRows(text); if (!rows.length) throw new Error('فایل خالی است.');
  const columns = rows.shift()!.map(header);
  const phoneColumns = columns.flatMap((key, i) => /^(phone(?: \d+)?(?: - value)?|mobile(?: phone)?|tel|telephone|شماره(?:ٔ)?(?: موبایل| تلفن)?|موبایل|تلفن|تلفن همراه)$/.test(key) ? [i] : []);
  if (!phoneColumns.length) throw new Error('ستون شماره پیدا نشد. از قالب نمونه یا خروجی Google Contacts استفاده کن.');
  return rows.map(cells => {
    const field = (...keys: string[]) => { for (const key of keys) { const index = columns.indexOf(key); if (index !== -1 && cells[index]?.trim()) return cells[index].trim(); } return ''; };
    return { name: [field('name', 'full name', 'نام کامل') || [field('given name', 'first name', 'نام'), field('family name', 'last name', 'نام خانوادگی')].filter(Boolean).join(' ')], tel: phoneColumns.flatMap(i => (cells[i] ?? '').split(':::')), profile: { ...emptyClientProfile(), email: field('email', 'e-mail', 'email 1 - value', 'e-mail 1 - value', 'ایمیل'), alternate_phone: field('alternate phone', 'شماره دوم'), company: field('company', 'organization 1 - name', 'organization name', 'شرکت'), address: field('address', 'address 1 - formatted', 'آدرس', 'نشانی'), birthday: field('birthday', 'birth date', 'تاریخ تولد'), description: field('description', 'notes', 'note', 'توضیحات', 'یادداشت') } };
  });
}
function unescapeVCard(value: string) { return value.replace(/\\([nN,;\\])/g, (_, char: string) => char.toLowerCase() === 'n' ? '\n' : char); }
function parseVCard(text: string): RawContact[] {
  const lines: string[] = [];
  for (const line of text.split(/\r?\n/)) {
    const last = lines.at(-1);
    if (last?.endsWith('=') && /;ENCODING=QUOTED-PRINTABLE/i.test(last.slice(0, last.indexOf(':')))) lines[lines.length - 1] = last.slice(0, -1) + line.replace(/^[ \t]/, '');
    else if (/^[ \t]/.test(line) && last !== undefined) lines[lines.length - 1] = last + line.slice(1);
    else lines.push(line);
  }
  const records: RawContact[] = []; let current: RawContact | null = null;
  for (const line of lines) {
    const colon = line.indexOf(':'); if (colon < 0) continue;
    const prefix = line.slice(0, colon), key = prefix.split(';')[0].split('.').at(-1)!.toUpperCase(); let value = line.slice(colon + 1);
    if (key === 'BEGIN' && value.toUpperCase() === 'VCARD') { if (current) throw new Error('ساختار فایل مخاطب معتبر نیست.'); current = { name: [], tel: [], email: [], profile: emptyClientProfile() }; continue; }
    if (key === 'END' && value.toUpperCase() === 'VCARD') { if (current) records.push(current); current = null; if (records.length > MAX_CONTACTS) throw new Error('فایل بیش از ۱۰٬۰۰۰ مخاطب دارد.'); continue; }
    if (!current || !['FN', 'N', 'TEL', 'EMAIL', 'ADR', 'ORG', 'NOTE', 'BDAY'].includes(key)) continue;
    if (/ENCODING=QUOTED-PRINTABLE/i.test(prefix)) {
      try { value = decodeURIComponent(value.replace(/%/g, '%25').replace(/=([0-9a-f]{2})/gi, '%$1')); } catch { throw new Error('رمزگذاری فایل مخاطب باید UTF-8 باشد.'); }
    }
    const plain = unescapeVCard(value);
    if (key === 'FN') current.name = [plain];
    if (key === 'N' && !current.name?.length) { const parts = value.split(/(?<!\\);/).map(unescapeVCard); current.name = [[parts[3], parts[1], parts[2], parts[0], parts[4]].filter(Boolean).join(' ')]; }
    if (key === 'TEL') current.tel!.push(plain);
    if (key === 'EMAIL') current.profile!.email ||= plain;
    if (key === 'ADR') current.profile!.address ||= value.split(/(?<!\\);/).map(unescapeVCard).filter(Boolean).join('، ');
    if (key === 'ORG') current.profile!.company ||= value.split(/(?<!\\);/).map(unescapeVCard).join('، ');
    if (key === 'NOTE') current.profile!.description ||= plain;
    if (key === 'BDAY') current.profile!.birthday = /^\d{8}$/.test(plain) ? plain.slice(0, 4) + '-' + plain.slice(4, 6) + '-' + plain.slice(6) : plain;
  }
  if (current || !records.length) throw new Error('فایل vCard کامل و معتبر پیدا نشد.');
  return records;
}
export function parseContactFile(text: string, filename: string): ContactPreview {
  if (new TextEncoder().encode(text).length > MAX_CONTACT_FILE_BYTES) throw new Error('حجم فایل باید حداکثر ۵ مگابایت باشد.');
  text = text.replace(/^\uFEFF/, '');
  if (/\ufffd/.test(text)) throw new Error('رمزگذاری فایل باید UTF-8 باشد.');
  if (/\.vcf$/i.test(filename) || /^BEGIN:VCARD/im.test(text)) return prepareContacts(parseVCard(text));
  if (!/\.csv$/i.test(filename)) throw new Error('فایل CSV یا vCard با پسوند vcf انتخاب کن.');
  return prepareContacts(parseCSV(text));
}

// Keep every request below the API's 64 KiB limit, including multibyte text.
export function contactBatches(contacts: ClientContactInput[]): ClientContactInput[][] {
  const batches: ClientContactInput[][] = []; let batch: ClientContactInput[] = [], bytes = 16;
  for (const contact of contacts) {
    const size = new TextEncoder().encode(JSON.stringify(contact)).length + 1;
    if (size > 60_000) throw new Error('حجم یک مخاطب بیش از حد مجاز است.');
    if (batch.length && (batch.length >= 100 || bytes + size > 60_000)) { batches.push(batch); batch = []; bytes = 16; }
    batch.push(contact); bytes += size;
  }
  if (batch.length) batches.push(batch);
  return batches;
}
