"use client";

import { useEffect, useRef, useState } from 'react';
import dynamic from 'next/dynamic';
import { Skeleton } from '@/components/ui/skeleton';
import { ProductPoster } from './marketing/product-poster';

const ProductDemo = dynamic(() => import('./product-demo').then(module => module.ProductDemo), {
 ssr: false,
 loading: () => <Skeleton variant="profile" label="در حال آماده‌سازی پیش‌نمایش…"/>,
});

export function DeferredProductDemo() {
 const container = useRef<HTMLDivElement>(null);
 const [visible, setVisible] = useState(false);
 useEffect(() => {
  if (!container.current) return;
  if (!('IntersectionObserver' in window)) { setVisible(true); return; }
  const observer = new IntersectionObserver(entries => {
   if (entries.some(entry => entry.isIntersecting)) { setVisible(true); observer.disconnect(); }
  }, { rootMargin: '200px' });
  observer.observe(container.current);
  return () => observer.disconnect();
 }, []);
 return <div ref={container} className="deferred-demo">{visible ? <ProductDemo/> : <div id="demo"><ProductPoster/><p className="mkt-caption">پیش‌نمایش رزرو نمونه</p></div>}</div>;
}
