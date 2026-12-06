// Download content contains only the owner's already-public page information.
export function shareCaptions(name:string,url:string) {
  return {
    bio: `${name}\nنمونه‌کار، خدمات و رزرو نوبت از لینک زیر\n${url}`,
    stories: [
      {title:'شروع حرفه‌ای',text:`صفحهٔ رزرو ${name} آماده است. خدمات و وقت‌های آزاد را ببین و زمان مناسب خودت را انتخاب کن.\n${url}`},
      {title:'وقت‌های خالی',text:`برای دیدن وقت‌های آزاد ${name}، صفحهٔ رزرو را باز کن. زمان‌های قابل انتخاب همان‌جا به‌روز می‌شوند.\n${url}`},
      {title:'مراجعهٔ بعدی',text:`برای نوبت بعدی در ${name}، خدمت و زمان دلخواهت را از صفحهٔ رزرو انتخاب کن.\n${url}`},
    ],
  };
}

const xml=(value:string)=>value.replace(/[&<>"']/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&apos;'}[c]!));

export async function bookingQR(url:string) {
  const parsed=new URL(url);
  if(!['https:','http:'].includes(parsed.protocol)||parsed.username||parsed.password)throw new Error('نشانی صفحه معتبر نیست.');
  const {default:qrcode}=await import('qrcode-generator');
  const code=qrcode(0,'M');
  code.addData(parsed.href,'Byte');code.make();
  // Four modules of unpainted quiet zone on every side, no overlay/logo.
  const size=code.getModuleCount()+8;
  let path='';
  const runs: [number, number][][] = [];
  for (let y=0; y<code.getModuleCount(); y++) {
    const row: [number, number][] = [];
    for (let x=0; x<code.getModuleCount();) {
      if (!code.isDark(y,x)) { x++; continue; }
      const start=x;
      while (x<code.getModuleCount() && code.isDark(y,x)) x++;
      const width=x-start;
      row.push([start,width]);
      path+=`M${start+4} ${y+4}h${width}v1h-${width}z`;
    }
    runs.push(row);
  }
  return {size,path,runs,svg:`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${size} ${size}" width="432" height="432" shape-rendering="crispEdges"><rect width="${size}" height="${size}" fill="white"/><path d="${path}" fill="black"/></svg>`};
}

export function printableBookingCard(name:string,url:string,qr:{size:number;path:string}) {
  // At up to 24px, 22 graphemes fit comfortably inside a 656px card even in
  // wide fallback glyphs. Independent rows avoid SVG tspan textLength
  // inconsistencies and keep the full business name available to readers.
  const limit = 100;
  const graphemes = typeof Intl.Segmenter === 'function'
    ? Array.from(new Intl.Segmenter('fa', {granularity:'grapheme'}).segment(name), item => item.segment)
    : Array.from(name);
  const title = graphemes.length > limit ? graphemes.slice(0, limit - 1).concat('…') : graphemes;
  const columns = 22;
  const rows = Array.from({length:Math.ceil(title.length/columns)}, (_, i) => title.slice(i*columns, (i+1)*columns).join(''));
  const dense = rows.length > 3;
  const rowSpacing = dense ? 22 : 28;
  const rowCenter = dense ? 101 : 112;
  const nameText = rows.map((value, i) =>
    `<text x="360" y="${rowCenter+(i-(rows.length-1)/2)*rowSpacing}" font-size="${dense ? 18 : 24}" direction="rtl">${xml(value)}</text>`).join('');
  return `<svg xmlns="http://www.w3.org/2000/svg" width="720" height="960" viewBox="0 0 720 960"><rect width="720" height="960" rx="24" fill="white"/><rect x="32" y="32" width="656" height="896" rx="16" fill="none" stroke="#e7ded9" stroke-width="2"/><g font-family="Tahoma,Arial,sans-serif" text-anchor="middle" fill="#201b18">${nameText}<text x="360" y="188" font-size="38" font-weight="bold" direction="rtl">نوبت بعدی‌ات را آنلاین بگیر</text><svg x="144" y="230" width="432" height="432" viewBox="0 0 ${qr.size} ${qr.size}" shape-rendering="crispEdges"><rect width="${qr.size}" height="${qr.size}" fill="white"/><path d="${qr.path}" fill="black"/></svg><text x="360" y="718" font-size="23" direction="rtl">خدمت و زمان آزاد را انتخاب کن</text><text x="360" y="766" font-size="18" direction="ltr"${url.length>52?' textLength="604" lengthAdjust="spacingAndGlyphs"':''}>${xml(url)}</text><text x="360" y="856" font-size="24" fill="#ca2a02" direction="rtl">رزرو با وقتی</text></g></svg>`;
}
