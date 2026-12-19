"use client";
import type { DirectoryCard } from '@/lib/api/public-directory-cache';
export function CachedDirectoryCard({card}:{card:DirectoryCard}){return <article className="discover-card">
 <div className="discover-card-copy"><h3>{card.name}</h3><bdi dir="ltr">@{card.username}</bdi></div>
 <div className="discover-card-details">{card.preview&&<p>{card.preview.name} · {card.preview.minutes.toLocaleString('fa-IR')} دقیقه</p>}<span>{card.kind==='tattoo'?'استودیوی تتو · نمونه‌کار و مشاوره':card.services.toLocaleString('fa-IR')+' خدمت در آخرین دریافت'}</span></div></article>;}
