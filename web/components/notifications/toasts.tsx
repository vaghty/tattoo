"use client";

import { useEffect, useRef, useState } from 'react';
import Link from 'next/link';
import { Bell, CalendarDays, ChevronLeft, MessageCircle, Wallet, X } from 'lucide-react';
import type { Realm } from '@/lib/api/client';
import { notificationDestination, noticeTone, type Notice } from '@/lib/notifications/in-app';
import { observeSurface } from '@/lib/notifications/surface';
import './toasts.css';

const icons = { booking: CalendarDays, discussion: MessageCircle, general: Bell, payment: Wallet };
const titles = { booking: 'نوبت', discussion: 'گفت‌وگو', general: 'اعلان', payment: 'پرداخت' };

type ToastProps = {
  realm: Realm;
  notice: Notice;
  dismiss: (id: string) => void;
  onOpen: (id: string) => void;
  onSurface: (notice: Notice) => void;
};

function Notification({ realm, notice, dismiss, onOpen, onSurface }: ToastProps) {
  const copy = useRef<HTMLSpanElement>(null);
  useEffect(() => copy.current ? observeSurface(copy.current, () => onSurface(notice)) : undefined, [notice, onSurface]);
  const [reading, setReading] = useState(false);
  const [hovering, setHovering] = useState(false);
  useEffect(() => {
    if (reading || hovering) return;
    const timeout = setTimeout(() => dismiss(notice.id), 15000);
    return () => clearTimeout(timeout);
  }, [notice.id, dismiss, reading, hovering]);
  const tone = noticeTone(notice.kind);
  const Icon = icons[tone];
  const href = notificationDestination(notice.href, realm);
  const contents = <>
    <span className="in-app-notification-icon"><Icon size={20} aria-hidden="true"/></span>
    <span ref={copy} className="in-app-notification-copy">
      <small>{titles[tone]}</small>
      <strong dir="auto">{notice.title}</strong>
      <span dir="auto">{notice.body}</span>
    </span>
    <ChevronLeft size={18} aria-hidden="true"/>
  </>;
  // Pretty business URLs are resolved by the server's static export routing.
  const linkProps = { href, className: 'in-app-notification-link', onClick: () => onOpen(notice.id) };
  return <li className="in-app-notification" data-tone={tone}
    onFocus={() => setReading(true)}
    onBlur={event => { if (!event.currentTarget.contains(event.relatedTarget)) setReading(false); }}
    onMouseEnter={() => setHovering(true)} onMouseLeave={() => setHovering(false)}>
    {href.startsWith('/business/@') ? <a {...linkProps}>{contents}</a> : <Link {...linkProps} prefetch={false}>{contents}</Link>}
    <button type="button" className="in-app-notification-close" onClick={() => dismiss(notice.id)} aria-label={'بستن اعلان: ' + notice.title}>
      <X size={18} aria-hidden="true"/>
    </button>
  </li>;
}

export function InAppToasts({ realm, notices, dismiss, onOpen, onSurface, uncertain, acknowledge }: Omit<ToastProps, 'notice'> & { notices: Notice[]; uncertain:boolean; acknowledge:()=>void }) {
  return <aside className="in-app-notifications" aria-label="اعلان‌های تازه" dir="rtl">
    <p className="sr-only" role="status">{notices.length > 1 ? `${notices.length.toLocaleString('fa-IR')} اعلان تازه` : notices[0]?.title}</p>
    <ul className="in-app-notification-stack">
      {uncertain && <li className="in-app-notification">
        <p role="status" className="in-app-notification-link">خوانده‌شدن اعلان تأیید نشد. وضعیتش را در صندوق اعلان‌ها بررسی کن.</p>
        <button type="button" className="in-app-notification-close" onClick={acknowledge} aria-label="بستن پیام پیگیری"><X size={18} aria-hidden="true"/></button>
      </li>}
      {notices.map(notice => <Notification key={notice.id} realm={realm} notice={notice} dismiss={dismiss} onOpen={onOpen} onSurface={onSurface}/>)}
    </ul>
  </aside>;
}
