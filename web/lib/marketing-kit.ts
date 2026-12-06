// The server-attested profile URL, not a free-form owner input, supplies the
// origin for both destinations. A custom label never replaces the API username.
import { bookingQR } from './share-kit.ts';

export type Destination = 'profile' | 'booking';
export type ArtworkFormat = 'print' | 'story';
export const formats = {
  print: { width: 1240, height: 1754 }, // A5 portrait at about 212 ppi
  story: { width: 1080, height: 1920 },
} as const;

export const themes = {
  ribbon: { title: 'روبان', series: '01 / RIBBON', paper: '#fffaf3', ink: '#231b17', accent: '#aa300d', rule: '#d9c7b7' },
  hours: { title: 'بعد از غروب', series: '02 / AFTER HOURS', paper: '#232524', ink: '#fff9ed', accent: '#ffb39a', rule: '#61615a' },
  garden: { title: 'باغ کاغذی', series: '03 / PAPER GARDEN', paper: '#f6f5e8', ink: '#203d32', accent: '#935032', rule: '#bac6b1' },
} as const;
export type Theme = keyof typeof themes;
export const themeKeys = Object.keys(themes) as Theme[];

export function marketingTargets(profile: string, username: string): Record<Destination, string> {
  const page = new URL(profile);
  if (!['http:', 'https:'].includes(page.protocol) || page.username || page.password || page.hash || page.search ||
      !(page.pathname === '/' || page.pathname === '/business/@' + encodeURIComponent(username))) throw new Error('آدرس عمومی صفحه معتبر نیست.');
  const book = new URL('/booking/', page.origin);
  book.searchParams.set('business', username);
  return { profile: page.href, booking: book.href };
}

export const defaultMessage = (target: Destination) => target === 'profile'
  ? 'خدمات و نمونه‌کارهای ما را ببین'
  : 'وقت بعدی‌ات را آنلاین رزرو کن';
export const goalTitle = (target: Destination) => target === 'profile' ? 'مشاهدهٔ پروفایل' : 'رزرو نوبت';
export const safeFilename = (username: string, theme: Theme, type: Destination, format: ArtworkFormat) =>
  `vaghty-${username.replace(/[^a-zA-Z0-9_-]/g, '').slice(0, 40) || 'business'}-${theme}-${type}-${format === 'print' ? 'a5.pdf' : 'story.png'}`;

type GeneratedQR = Awaited<ReturnType<typeof bookingQR>>;
export interface MarketingData {
  theme: Theme; format: ArtworkFormat; destination: Destination;
  name: string; address: string; message: string; url: string; qr: GeneratedQR;
}
export interface QRBox { x: number; y: number; module: number; size: number }
export interface Artwork { canvas: HTMLCanvasElement; box: QRBox; qr: GeneratedQR }
const imageCache = new Map<string, Promise<HTMLImageElement>>();
function localImage(path: string) {
  let load = imageCache.get(path);
  if (!load) {
    load = new Promise<HTMLImageElement>((resolve, reject) => {
      const img = new Image();
      img.onload = () => resolve(img);
      img.onerror = () => { imageCache.delete(path); reject(new Error('تصویر قالب بارگیری نشد. دوباره تلاش کن.')); };
      img.src = path;
    });
    imageCache.set(path, load);
  }
  return load;
}
function cover(ctx: CanvasRenderingContext2D, image: HTMLImageElement, w: number, h: number) {
  const scale = Math.max(w / image.naturalWidth, h / image.naturalHeight);
  const dw = image.naturalWidth * scale, dh = image.naturalHeight * scale;
  ctx.drawImage(image, (w - dw) / 2, (h - dh) * .18, dw, dh);
}
function graphemes(text: string): string[] {
  return typeof Intl.Segmenter === 'function' ? Array.from(new Intl.Segmenter('fa', { granularity: 'grapheme' }).segment(text), p => p.segment) : Array.from(text);
}
// Fit Persian text by measured pixels. Never break a joined grapheme or shrink
// it into an unreadable strip. Render as Canvas text, never HTML/SVG markup.
function lines(ctx: CanvasRenderingContext2D, raw: string, maxWidth: number, maxLines: number): string[] {
  const words = raw.trim().split(/\s+/u).filter(Boolean);
  const out: string[] = []; let line = '';
  for (const word of words) {
    if (line && ctx.measureText(line + ' ' + word).width <= maxWidth) { line += ' ' + word; continue; }
    if (line) { out.push(line); line = ''; }
    for (const ch of graphemes(word)) {
      if (line && ctx.measureText(line + ch).width > maxWidth) { out.push(line); line = ''; }
      line += ch;
    }
  }
  if (line) out.push(line);
  if (out.length <= maxLines) return out;
  const visible = out.slice(0, maxLines), end = graphemes(visible[maxLines - 1]);
  while (end.length && ctx.measureText(end.join('') + '…').width > maxWidth) end.pop();
  visible[maxLines - 1] = end.join('') + '…';
  return visible;
}
function font(ctx: CanvasRenderingContext2D, size: number, weight = 500) {
  ctx.font = `${weight} ${size}px Vazirmatn, Arial, sans-serif`;
}

export async function renderMarketingArtwork(data: MarketingData): Promise<Artwork> {
  // All resources are packaged with the app: no third-party QR service, API,
  // font CDN, customer data submission, or business-specific image generation.
  const [art, logo] = await Promise.all([
    localImage('/images/marketing/' + data.theme + '.webp'), localImage('/logo.svg'),
    document.fonts.load('700 48px Vazirmatn', 'وقتی نوبت'), document.fonts.load('400 28px Vazirmatn', 'تهران'),
  ]);
  const { width: w, height: h } = formats[data.format];
  const canvas = document.createElement('canvas'); canvas.width = w; canvas.height = h;
  const c = canvas.getContext('2d', { alpha: false });
  if (!c) throw new Error('این مرورگر از ساخت تصویر پشتیبانی نمی‌کند.');
  const t = themes[data.theme], story = data.format === 'story';
  const unit = w / 1000, inset = Math.round(w * .065), panel = story ? 630 : 454;
  c.fillStyle = t.paper; c.fillRect(0, 0, w, h);
  c.save(); c.beginPath(); c.rect(0, 0, w, panel + 20); c.clip();
  // Preserve the motif on the upper part of each generated portrait plate.
  cover(c, art, w, panel + 20); c.restore();
  c.fillStyle = t.paper; c.fillRect(0, panel, w, h - panel);
  c.fillStyle = t.accent; c.fillRect(inset, panel + 46 * unit, 52 * unit, 6 * unit);
  c.direction = 'ltr'; c.textAlign = 'left'; c.fillStyle = t.accent; c.font = `600 ${18 * unit}px Arial,sans-serif`;
  c.fillText(t.series, inset, panel + 86 * unit);

  c.textAlign = 'right'; c.direction = 'rtl'; c.fillStyle = t.accent;
  font(c, 24 * unit, 700); c.fillText(goalTitle(data.destination), w - inset, panel + 84 * unit);
  c.fillStyle = t.ink; font(c, 64 * unit, 800);
  const nameLines = lines(c, data.name || 'کسب‌وکار من', w - 2 * inset, 2);
  let y = panel + 177 * unit;
  nameLines.forEach((s) => { c.fillText(s, w - inset, y); y += 86 * unit; });
  y += 1 * unit;
  font(c, 34 * unit, 500);
  lines(c, data.message || defaultMessage(data.destination), w - 2 * inset, 2).forEach(s => { c.fillText(s, w - inset, y); y += 55 * unit; });

  // This band sits above Instagram's controls, even on smaller phones.
  const footer = h - (story ? 260 : 127), qrCenter = story ? 1320 : 1210;
  const module = Math.max(1, Math.floor((story ? 347 : 422) / data.qr.size));
  const qrWidth = module * data.qr.size;
  const box = { x: Math.round((w - qrWidth) / 2), y: Math.round(qrCenter - qrWidth / 2), size: data.qr.size, module };
  c.fillStyle = '#fff'; c.fillRect(box.x, box.y, qrWidth, qrWidth);
  c.save(); c.translate(box.x, box.y); c.scale(module, module);
  c.fillStyle = '#000'; c.fill(new Path2D(data.qr.path)); c.restore();

  const below = box.y + qrWidth;
  c.textAlign = 'center'; c.direction = 'ltr'; c.fillStyle = t.ink;
  const display = data.url.replace(/^https?:\/\//, '');
  // Keep the entire canonical URL visible for offline hand transcription.
  let urlFont = 26 * unit; c.font = `600 ${urlFont}px Arial,sans-serif`;
  while (c.measureText(display).width > w - 2 * inset && urlFont > 14) c.font = `600 ${--urlFont}px Arial,sans-serif`;
  c.fillText(display, w / 2, below + 43 * unit, w - 2 * inset);
  c.direction = 'rtl'; font(c, 24 * unit);
  if (data.address.trim()) {
    const addr = lines(c, data.address, w - 2 * inset, 2);
    addr.forEach((v, i) => c.fillText(v, w / 2, below + (94 + i * 36) * unit));
  }
  c.fillStyle = t.rule; c.fillRect(inset, footer, w - 2 * inset, 2);
  c.fillStyle = t.ink; c.textAlign = 'left'; c.direction = 'ltr'; c.font = `700 ${27 * unit}px Arial,sans-serif`;
  c.fillText('vaghty.com', inset, footer + 57 * unit);
  const mark = 61 * unit;
  c.fillStyle = '#c83712'; c.beginPath(); c.roundRect(w - inset - mark, footer + 18 * unit, mark, mark, 13 * unit); c.fill();
  c.drawImage(logo, w - inset - mark, footer + 18 * unit, mark, mark);
  c.direction = 'rtl'; c.textAlign = 'right'; c.fillStyle = t.ink; font(c, 28 * unit, 750);
  c.fillText('رزرو با وقتی', w - inset - mark - 13 * unit, footer + 58 * unit);
  return { canvas, box, qr: data.qr };
}

export function asImage(canvas: HTMLCanvasElement, type = 'image/png'): Promise<Blob> {
  return new Promise((resolve, reject) => canvas.toBlob(b => b ? resolve(b) : reject(new Error('دریافت تصویر ممکن نشد.')), type, .95));
}

// Minimal fixed-layout, one-page PDF. The JPEG contains the shaped Persian
// typography; a second vector QR overlay keeps modules sharp at print DPI.
export async function printPDF(artwork: Artwork): Promise<Blob> {
  const { canvas, box, qr } = artwork;
  const jpeg = new Uint8Array(await (await asImage(canvas, 'image/jpeg')).arrayBuffer());
  const pw = 148 * 72 / 25.4, ph = 210 * 72 / 25.4;
  const sx = pw / canvas.width, sy = ph / canvas.height;
  const dec = (n: number) => n.toFixed(5);
  const side = box.size * box.module;
  // Work in top-left canvas pixels after the image is placed in PDF coordinates.
  const draw: string[] = [`q ${dec(pw)} 0 0 ${dec(ph)} 0 0 cm /Plate Do Q`,
    `q ${dec(sx)} 0 0 -${dec(sy)} 0 ${dec(ph)} cm`, `1 g ${box.x} ${box.y} ${side} ${side} re f`, '0 g'];
  for (const [row, runs] of qr.runs.entries()) for (const [x, width] of runs)
    draw.push(`${box.x + (x + 4) * box.module} ${box.y + (row + 4) * box.module} ${width * box.module} ${box.module} re`);
  draw.push('f Q');
  const enc = new TextEncoder(), chunks: Uint8Array<ArrayBuffer>[] = [], offsets = [0];
  let length = 0;
  const write = (value: string | Uint8Array<ArrayBuffer>) => { const part = typeof value === 'string' ? enc.encode(value) : value; chunks.push(part); length += part.byteLength; };
  const obj = (n: number, body: string) => { offsets[n] = length; write(`${n} 0 obj\n${body}\nendobj\n`); };
  write('%PDF-1.4\n%Vaghty\n');
  obj(1, '<< /Type /Catalog /Pages 2 0 R >>');
  obj(2, '<< /Type /Pages /Count 1 /Kids [3 0 R] >>');
  obj(3, `<< /Type /Page /Parent 2 0 R /MediaBox [0 0 ${dec(pw)} ${dec(ph)}] /Resources << /XObject << /Plate 4 0 R >> >> /Contents 5 0 R >>`);
  offsets[4] = length; write(`4 0 obj\n<< /Type /XObject /Subtype /Image /Width ${canvas.width} /Height ${canvas.height} /ColorSpace /DeviceRGB /BitsPerComponent 8 /Filter /DCTDecode /Length ${jpeg.byteLength} >>\nstream\n`); write(jpeg); write('\nendstream\nendobj\n');
  const ops = draw.join('\n'); obj(5, `<< /Length ${enc.encode(ops).byteLength} >>\nstream\n${ops}\nendstream`);
  const xref = length; write('xref\n0 6\n0000000000 65535 f \n');
  for (let i = 1; i <= 5; i++) write(`${String(offsets[i]).padStart(10, '0')} 00000 n \n`);
  write(`trailer\n<< /Size 6 /Root 1 0 R >>\nstartxref\n${xref}\n%%EOF\n`);
  return new Blob(chunks, { type: 'application/pdf' });
}
