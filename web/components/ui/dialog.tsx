"use client";

import * as React from "react";
import * as Primitive from "radix-ui/dialog";
import { X } from "lucide-react";
import { cn } from "@/lib/utils";

export const Dialog = Primitive.Root;
export const DialogTrigger = Primitive.Trigger;
export const DialogTitle = Primitive.Title;
export const DialogDescription = Primitive.Description;
export const DialogClose = Primitive.Close;
export function DialogContent({ className, children, ref, ...props }: React.ComponentProps<typeof Primitive.Content>) {
  const content = React.useRef<HTMLDivElement>(null);
  const close = React.useRef<HTMLButtonElement>(null);
  const drag = React.useRef<{ start: number; offset: number } | null>(null);
  const setContentRef = React.useCallback<React.RefCallback<HTMLDivElement>>(node => {
    content.current = node;
    if (typeof ref === 'function') {
      const cleanup = ref(node);
      if (typeof cleanup === 'function') return () => { content.current = null; cleanup(); };
    } else if (ref) ref.current = node;
  }, [ref]);
  function settle() {
    const panel = content.current;
    if (!panel) return;
    panel.classList.remove('sheet-dragging');
    panel.classList.add('sheet-settling');
    panel.style.transform = '';
  }
  return <Primitive.Portal><Primitive.Overlay className="app-dialog-overlay" /><Primitive.Content dir="rtl" className={cn("app-dialog", className)} {...props} ref={setContentRef}><button type="button" className="sheet-handle" aria-label="بستن پنجره" onClick={event => {
    // A swipe requests the same guarded close as Escape and the close button.
    if (drag.current?.offset && drag.current.offset > 6) { event.preventDefault(); drag.current = null; return; }
    close.current?.click();
  }} onPointerDown={event => {
    if (event.button !== 0 || !window.matchMedia('(max-width: 640px)').matches) return;
    drag.current = { start: event.clientY, offset: 0 };
    event.currentTarget.setPointerCapture(event.pointerId);
    content.current?.classList.remove('sheet-settling');
    content.current?.classList.add('sheet-dragging');
  }} onPointerMove={event => {
    if (!drag.current || !content.current) return;
    drag.current.offset = Math.max(0, event.clientY - drag.current.start);
    content.current.style.transform = `translateY(${Math.min(320, drag.current.offset * .8)}px)`;
  }} onPointerUp={() => {
    if ((drag.current?.offset ?? 0) > 90) close.current?.click();
    settle();
  }} onPointerCancel={() => { drag.current = null; settle(); }}><span aria-hidden="true"/></button>{children}<Primitive.Close ref={close} className="app-dialog-close"><X size={18}/><span className="sr-only">بستن</span></Primitive.Close></Primitive.Content></Primitive.Portal>;
}
