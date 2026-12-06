"use client";
import { useEffect, useRef, useState } from 'react';
import { Check, Copy, Download, ExternalLink, QrCode, Share2 } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { RequestState } from '@/components/ui/request-state';
import { absolutePublicURL, publicProfileURL } from '@/lib/public-site';
import { bookingQR, printableBookingCard, shareCaptions } from '@/lib/share-kit';
import dynamic from 'next/dynamic';
import './share-kit.css';
const MarketingStudio = dynamic(() => import('./marketing-studio').then(m => m.MarketingStudio), { ssr: false });

export function ShareKit({username,name,address='',publicURL,publicSubdomain}:{username:string;name:string;address?:string;publicURL?:string;publicSubdomain?:string}) {
  const [url,setURL]=useState(''),[notice,setNotice]=useState(''),[error,setError]=useState<Error|null>(null);
  const [qr,setQR]=useState<Awaited<ReturnType<typeof bookingQR>>|null>(null),[busy,setBusy]=useState(false);
  const generation=useRef(0);
  const [studio, setStudio] = useState(false);
  useEffect(()=>{generation.current++;setURL(absolutePublicURL(publicProfileURL(username, publicURL, publicSubdomain)));setQR(null);setBusy(false);setError(null);setNotice('');return()=>{generation.current++}},[username,publicURL,publicSubdomain]);
  const hasBrandedSite = Boolean(url && new URL(url).pathname === '/');
  const captions=shareCaptions(name,url);
  async function copy(value:string){setError(null);try{await navigator.clipboard.writeText(value);setNotice('کپی شد؛ حالا هر جا خواستی به اشتراک بگذار.')}catch{setError(new Error('کپی خودکار انجام نشد. متن را از کادر انتخاب و کپی کن.'))}}
  async function share(){if(!navigator.share){await copy(url);return}setError(null);try{await navigator.share({title:name,text:'خدمات و رزرو نوبت',url})}catch(e){if(e instanceof Error&&e.name!=='AbortError')setError(new Error('اشتراک‌گذاری انجام نشد. می‌توانی لینک را کپی کنی.'))}}
  async function prepare(){if(busy||!url)return;const own=generation.current;setBusy(true);setError(null);try{const next=await bookingQR(url);if(own===generation.current)setQR(next)}catch(e){if(own===generation.current&&e instanceof Error)setError(e)}finally{if(own===generation.current)setBusy(false)}}
  function download(){if(!qr)return;const blob=new Blob([printableBookingCard(name,url,qr)],{type:'image/svg+xml;charset=utf-8'});const address=URL.createObjectURL(blob);const link=document.createElement('a');link.href=address;link.download=`${username}-booking-card.svg`;link.click();setTimeout(()=>URL.revokeObjectURL(address),1000)}
  return <section className="share-kit" aria-labelledby="share-kit-title">
    <div className="share-kit-heading"><span><Check size={22}/></span><div><h2 id="share-kit-title">{hasBrandedSite ? 'سایت اختصاصی پرو آماده است' : 'صفحه‌ات آمادهٔ نوبت گرفتن است'}</h2><p>لینک را در بیوی اینستاگرام بگذار یا برای مشتری‌هایت بفرست.</p></div></div>
    <label className="share-kit-url">آدرس صفحهٔ رزرو<input dir="ltr" readOnly value={url} onFocus={e=>e.target.select()} aria-label="آدرس صفحهٔ رزرو"/></label>
    <div className="action-row"><Button disabled={!url} onClick={()=>void copy(url)}><Copy size={17}/>کپی لینک رزرو</Button><Button variant="outline" disabled={!url} onClick={()=>void share()}><Share2 size={17}/>اشتراک‌گذاری</Button>{url?<Button asChild variant="outline"><a href={url} target="_blank" rel="noopener noreferrer"><ExternalLink size={17}/>دیدن صفحه مثل مشتری</a></Button>:null}</div>
    <RequestState error={error}/>{notice?<p role="status" className="share-kit-notice">{notice}</p>:null}
    <Button type="button" variant="outline" aria-expanded={studio} disabled={!url} onClick={() => setStudio(s => !s)}>پوستر، استوری و کدهای اسکن</Button>
    {studio && url ? <MarketingStudio key={url} username={username} name={name} address={address} profile={url}/> : null}
    <details className="share-kit-tools"><summary>ابزار رایگان معرفی صفحه</summary><p>این متن‌ها پیشنهادند؛ پیش از انتشار با سبک خودت هماهنگشان کن. هیچ پیامی خودکار فرستاده نمی‌شود.</p>
      <div className="share-kit-block"><h3>متن بیوی اینستاگرام</h3><textarea readOnly rows={3} value={captions.bio} aria-label="متن بیوی اینستاگرام" onFocus={e=>e.target.select()}/><Button variant="outline" disabled={!url} onClick={()=>void copy(captions.bio)}>کپی متن بیو</Button></div>
      {captions.stories.map(item=><div key={item.title} className="share-kit-block"><h3>{item.title}</h3><textarea readOnly rows={3} value={item.text} aria-label={`متن ${item.title}`} onFocus={e=>e.target.select()}/><Button variant="outline" disabled={!url} onClick={()=>void copy(item.text)}>کپی متن {item.title}</Button></div>)}
      <div className="share-kit-block"><h3>کارت رزرو برای میز آرایشگاه</h3><p>مشتری با دوربین گوشی این کد را باز می‌کند. پیش از چاپ، یک بار آن را روی گوشی خودت امتحان کن.</p>{qr?<><img className="share-kit-qr" src={'data:image/svg+xml;charset=utf-8,'+encodeURIComponent(qr.svg)} width={216} height={216} alt="کد QR صفحهٔ رزرو"/><Button variant="outline" onClick={download}><Download size={17}/>دریافت کارت قابل چاپ</Button></>:<Button variant="outline" loading={busy} disabled={busy||!url} onClick={()=>void prepare()}><QrCode size={17}/>ساخت کد QR</Button>}</div>
      <p className="share-kit-tip">یک عکس روشن، قیمت و مدت دقیق خدمات، و ساعت کاری به‌روز، انتخاب را برای مشتری راحت‌تر می‌کند.</p>
    </details>
  </section>;
}
