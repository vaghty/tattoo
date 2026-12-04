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

type ContentProps = React.ComponentProps<typeof Primitive.Content> & {
  /** Disable incidental dismissal for a dirty draft, confirmation, or pending write. */
  allowBackdropClose?: boolean;
};

export function DialogContent({
  allowBackdropClose = true, className, children, ref,
  onPointerDownOutside, onOpenAutoFocus, onCloseAutoFocus, ...props
}: ContentProps) {
  const panel = React.useRef<HTMLDivElement>(null);
  const close = React.useRef<HTMLButtonElement>(null);
  const opener = React.useRef<HTMLElement | null>(null);
  const gesture = React.useRef<{ start: number; offset: number } | null>(null);
  const skipClick = React.useRef(false);

  const setPanel = React.useCallback<React.RefCallback<HTMLDivElement>>(node => {
    panel.current = node;
    if (typeof ref === 'function') {
      const cleanup = ref(node);
      if (typeof cleanup === 'function') return () => { panel.current = null; cleanup(); };
    } else if (ref) ref.current = node;
  }, [ref]);

  function settle() {
    gesture.current = null;
    panel.current?.classList.remove('sheet-dragging');
    panel.current?.classList.add('sheet-settling');
    panel.current?.style.removeProperty('--sheet-offset');
  }

  return <Primitive.Portal>
    <Primitive.Overlay className="app-dialog-overlay"/>
    <Primitive.Content
      dir="rtl"
      className={cn("app-dialog", className)}
      {...props}
      ref={setPanel}
      onPointerDownOutside={event => {
        onPointerDownOutside?.(event);
        if (!allowBackdropClose) event.preventDefault();
      }}
      onOpenAutoFocus={event => {
        const previous = document.activeElement as HTMLElement | null;
        opener.current = previous === document.body ? null : previous;
        onOpenAutoFocus?.(event);
        if (!event.defaultPrevented) {
          // Don't open a touch keyboard before the reader has seen the form.
          event.preventDefault();
          panel.current?.focus({ preventScroll: true });
        }
      }}
      onCloseAutoFocus={event => {
        onCloseAutoFocus?.(event);
        if (!event.defaultPrevented && opener.current?.isConnected) {
          event.preventDefault();
          opener.current.focus({ preventScroll: true });
        }
      }}
    >
      <div className="app-dialog-chrome">
        <button type="button" className="sheet-handle" aria-label="بستن پنجره"
          onClick={event => {
            if (skipClick.current && event.detail !== 0) { skipClick.current = false; return; }
            close.current?.click();
          }}
          onPointerDown={event => {
            if (!event.isPrimary || event.button !== 0) return;
            skipClick.current = false;
            gesture.current = { start: event.clientY, offset: 0 };
            event.currentTarget.setPointerCapture(event.pointerId);
          }}
          onPointerMove={event => {
            const active = gesture.current;
            if (!active || !event.isPrimary || !panel.current) return;
            active.offset = Math.max(0, event.clientY - active.start);
            panel.current.classList.remove('sheet-settling');
            panel.current.classList.add('sheet-dragging');
            panel.current.style.setProperty('--sheet-offset', `${Math.min(320, active.offset * .8)}px`);
          }}
          onPointerUp={event => {
            const active = gesture.current;
            if (!active || !event.isPrimary) return;
            skipClick.current = active.offset > 6;
            // Swipe uses the same guarded close request as the existing X and Escape.
            if (active.offset > 90) close.current?.click();
            settle();
          }}
          onPointerCancel={settle}
          onLostPointerCapture={settle}
        ><span aria-hidden="true"/></button>
        <Primitive.Close ref={close} className="app-dialog-close"><X size={20} aria-hidden="true"/><span className="sr-only">بستن</span></Primitive.Close>
      </div>
      <div className="app-dialog-body" tabIndex={0} role="region" aria-label="محتوای پنجره">{children}</div>
    </Primitive.Content>
  </Primitive.Portal>;
}
