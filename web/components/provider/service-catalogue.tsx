"use client";

import { useRef, useState } from 'react';
import { Clock3, Pencil, Plus, Scissors } from 'lucide-react';
import { Button } from '@/components/ui/button';
import type { ShopService } from '@/lib/api/contract';
import { money } from '@/lib/format';
import './service-catalogue.css';

type Filter = 'all' | 'active' | 'archived';
const filters = [
  ['all', 'همه'],
  ['active', 'فعال'],
  ['archived', 'بایگانی‌شده'],
] as const;
const starterNames = ['کوتاهی مو', 'اصلاح ریش', 'کوتاهی مو و ریش'];
const serviceLimit = 50;
const countLabel = new Intl.NumberFormat('fa-IR');

export function ServiceCatalogue({ standalone, services, onAdd, onEdit }: {
  standalone: boolean;
  services: ShopService[];
  onAdd: (name: string, trigger: HTMLElement) => void;
  onEdit: (item: ShopService, index: number, trigger: HTMLElement) => void;
}) {
  const CatalogueHeading = standalone ? 'h1' : 'h2';
  const ItemHeading = standalone ? 'h2' : 'h3';
  const [filter, setFilter] = useState<Filter>('all');
  const allFilter = useRef<HTMLButtonElement>(null);
  const active = services.filter(item => !item.archived).length;
  const counts = { all: services.length, active, archived: services.length - active };
  const visible = services
    .map((item, index) => ({ item, index }))
    .filter(({ item }) => filter === 'all' || item.archived === (filter === 'archived'));
  const atLimit = services.length >= serviceLimit;

  function startAdd(name: string, trigger: HTMLElement) {
    if (filter === 'archived') setFilter('all');
    onAdd(name, trigger);
  }

  return <section className="service-catalogue" aria-labelledby="service-catalogue-title">
    <div className="service-catalogue-heading">
      <div>
        <CatalogueHeading id="service-catalogue-title">{standalone ? 'خدمات و قیمت‌ها' : 'کاتالوگ خدمات'}</CatalogueHeading>
        <p>قیمت، زمان و شرایط رزرو هر خدمت را مدیریت کن.</p>
      </div>
      <Button type="button" className="service-catalogue-add" disabled={atLimit} onClick={event => startAdd('', event.currentTarget)}>
        <Plus size={19} aria-hidden="true"/>افزودن خدمت
      </Button>
    </div>

    {atLimit ? <p className="service-catalogue-note">سقف ۵۰ خدمت پر شده است. می‌توانی خدمات ثبت‌شده را ویرایش کنی.</p> : null}
    {services.length ? <>
      <div className="service-catalogue-filters" role="group" aria-label="فیلتر وضعیت خدمات">
        {filters.map(([id, label]) => <button key={id} ref={id === 'all' ? allFilter : undefined} type="button" aria-pressed={id === filter} onClick={() => setFilter(id)}>
          {label} <span>{countLabel.format(counts[id])}</span>
        </button>)}
      </div>
      <span className="sr-only" aria-live="polite">{countLabel.format(visible.length)} خدمت در این فهرست</span>
      {visible.length ? <ul className="service-catalogue-list">
        {visible.map(({ item, index }) => <li key={item.id || index}>
          <article className="service-catalogue-card" data-archived={item.archived || undefined}>
            <div className="service-catalogue-identity">
              <span className="service-catalogue-mark"><Scissors size={21} aria-hidden="true"/></span>
              <div>
                <ItemHeading>{item.name}</ItemHeading>
                <span className="service-catalogue-state">{item.archived ? 'بایگانی‌شده' : 'فعال'}</span>
              </div>
            </div>
            <strong><bdi>{item.price_rial?money(item.price_rial):'قیمت با هماهنگی'}</bdi></strong>
            <div className="service-catalogue-card-end">
              <div className="service-catalogue-meta">
                <span><Clock3 size={15} aria-hidden="true"/>{countLabel.format(item.duration_minutes)} دقیقه</span>
                {item.approval_required && <span>رزرو تأییددار</span>}
              </div>
              <Button type="button" variant="outline" size="sm" onClick={event => onEdit(item, index, event.currentTarget)}>
                <Pencil size={15} aria-hidden="true"/>ویرایش<span className="sr-only"> {item.name}</span>
              </Button>
            </div>
          </article>
        </li>)}
      </ul> : <div className="service-catalogue-empty">
        <ItemHeading>{filter === 'archived' ? 'خدمت بایگانی‌شده‌ای نیست' : 'خدمت فعالی نیست'}</ItemHeading>
        <Button type="button" variant="outline" onClick={() => { setFilter('all'); allFilter.current?.focus(); }}>نمایش همهٔ خدمات</Button>
      </div>}
      <p className="service-catalogue-note">برای هر خدمت، مدت را مشخص کن. قیمت اختیاری است.</p>
    </> : <div className="service-catalogue-empty">
      <span className="service-catalogue-mark"><Scissors size={23} aria-hidden="true"/></span>
      <ItemHeading>اولین خدمتت را اضافه کن</ItemHeading>
      <p>می‌توانی از یک نام پیشنهادی شروع کنی و قیمت و مدت را خودت تعیین کنی.</p>
      <div className="service-catalogue-presets">
        {starterNames.map(name => <Button key={name} type="button" variant="outline" onClick={event => startAdd(name, event.currentTarget)}>{name}</Button>)}
      </div>
    </div>}
  </section>;
}
