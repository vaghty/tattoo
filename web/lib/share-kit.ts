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
  for(let y=0;y<code.getModuleCount();y++)for(let x=0;x<code.getModuleCount();x++)if(code.isDark(y,x))path+=`M${x+4} ${y+4}h1v1h-1z`;
  return {size,path,svg:`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${size} ${size}" width="432" height="432" shape-rendering="crispEdges"><rect width="${size}" height="${size}" fill="white"/><path d="${path}" fill="black"/></svg>`};
}

export function printableBookingCard(name:string,url:string,qr:{size:number;path:string}) {
  // Keep long business names inside the printable page, including unbroken text.
  const lines:string[]=[];let line='';
  for(const char of Array.from(name)) {if(Array.from(line).length===36){lines.push(line);line=''}line+=char}
  if(line)lines.push(line);
  const nameText=lines.map((value,i)=>`<tspan x="360" y="${112-(lines.length-1)*18+i*28}"${Array.from(value).length>28?' textLength="604" lengthAdjust="spacingAndGlyphs"':''}>${xml(value)}</tspan>`).join('');
  return `<svg xmlns="http://www.w3.org/2000/svg" width="720" height="960" viewBox="0 0 720 960"><rect width="720" height="960" rx="24" fill="white"/><rect x="32" y="32" width="656" height="896" rx="16" fill="none" stroke="#e7ded9" stroke-width="2"/><g font-family="Tahoma,Arial,sans-serif" text-anchor="middle" fill="#201b18"><text x="360" y="112" font-size="26" direction="rtl">${nameText}</text><text x="360" y="188" font-size="38" font-weight="bold" direction="rtl">نوبت بعدی‌ات را آنلاین بگیر</text><svg x="144" y="230" width="432" height="432" viewBox="0 0 ${qr.size} ${qr.size}" shape-rendering="crispEdges"><rect width="${qr.size}" height="${qr.size}" fill="white"/><path d="${qr.path}" fill="black"/></svg><text x="360" y="718" font-size="23" direction="rtl">خدمت و زمان آزاد را انتخاب کن</text><text x="360" y="766" font-size="18" direction="ltr"${url.length>52?' textLength="604" lengthAdjust="spacingAndGlyphs"':''}>${xml(url)}</text><text x="360" y="856" font-size="24" fill="#ca2a02" direction="rtl">رزرو با وقتی</text></g></svg>`;
}
