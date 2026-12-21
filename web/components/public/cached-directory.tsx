"use client";
import type { DirectoryCard } from '@/lib/api/public-directory-cache';
function CachedDirectoryCard({card}:{card:DirectoryCard}){return <article className="discover-card">
 <div className="discover-card-copy"><h3>{card.name}</h3><bdi dir="ltr">@{card.username}</bdi></div>
 <div className="discover-card-details">{card.preview&&<p>{card.preview.name} · {card.preview.minutes.toLocaleString('fa-IR')} دقیقه</p>}<span>{card.kind==='tattoo'?'استودیوی تتو · نمونه‌کار و مشاوره':card.services.toLocaleString('fa-IR')+' خدمت در آخرین دریافت'}</span></div></article>;}

export default function CachedDirectory({preview}:{preview:{at:number;cards:DirectoryCard[]}}) {
  return <div aria-label="فهرست عمومی ذخیره‌شده">
    <p role="status">فهرست آخرین دریافت · <time dateTime={new Date(preview.at).toISOString()}>
      {new Date(preview.at).toLocaleString('fa-IR',{timeZone:'Asia/Tehran'})}
    </time>. برای قیمت و رزرو به اتصال نیاز است.</p>
    <div className="discovery-list">
      {preview.cards.map(card=><CachedDirectoryCard key={card.username} card={card}/>)}
    </div>
  </div>;
}
