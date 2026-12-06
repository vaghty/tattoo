"use client";

import { useState } from 'react';
import { ImageOff } from 'lucide-react';
import type { DemoPhoto } from '@/lib/demo';

export function SamplePhoto({ photo, avatar = false, large = false, eager = false, priority = false, sizes, attempt = 0 }: {
  photo: DemoPhoto; avatar?: boolean; large?: boolean; eager?: boolean; priority?: boolean; sizes?: string; attempt?: number;
}) {
  const [failed, setFailed] = useState(false);
  const widths = avatar ? [96, 192, 640] : [320, 640, 960];
  const suffix = attempt ? `?retry=${attempt}` : '';
  const url = (width: number, format: string) => `/images/landing/${photo.id}-${width}.${format}${suffix}`;
  const sourceSet = (format: string) => widths.map(width => `${url(width, format)} ${width}w`).join(', ');
  const imageSizes = sizes ?? (avatar ? '80px' : large ? '(max-width: 640px) 90vw, 560px' : '(max-width: 760px) 30vw, 160px');
  return failed ? <span className="sample-photo-fallback" role="img" aria-label={'تصویر در دسترس نیست: ' + photo.alt}><ImageOff size={22} aria-hidden="true"/><span>تصویر در دسترس نیست</span></span> : <picture className="sample-photo">
    <source type="image/avif" srcSet={sourceSet('avif')} sizes={imageSizes}/>
    <img src={url(large ? 960 : widths[0], 'webp')} srcSet={sourceSet('webp')} sizes={imageSizes} width={large ? 960 : widths[0]} height={large ? 960 : widths[0]} alt={photo.alt} loading={eager ? 'eager' : 'lazy'} fetchPriority={priority ? 'high' : undefined} decoding="async" onError={() => setFailed(true)} style={{ objectPosition: photo.position }}/>
  </picture>;
}
