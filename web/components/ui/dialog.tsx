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

type SheetGesture = { x: number; y: number; intent?: 'down' | 'other' };

function trackDrag(gesture: SheetGesture, x: number, y: number) {
  const sideways = Math.abs(x - gesture.x);
  const down = y - gesture.y;
  if (!gesture.intent && Math.max(sideways, Math.abs(down)) > 6) {
    gesture.intent = down > sideways ? 'down' : 'other';
  }
  return gesture.intent === 'down' ? Math.max(0, down) : 0;
}

export function DialogContent({
  allowBackdropClose = true, className, children, ref,
  onPointerDownOutside, onOpenAutoFocus, onCloseAutoFocus, ...props
}: ContentProps) {
  const panel = React.useRef<HTMLDivElement>(null);
  const close = React.useRef<HTMLButtonElement>(null);
  const opener = React.useRef<HTMLElement | null>(null);
  const gesture = React.useRef<SheetGesture | null>(null);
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
        // Preserve Radix trigger handling when the browser never focused the opener.
        const previous = opener.current;
        if (event.defaultPrevented || !previous) return;
        event.preventDefault();
        if (previous.isConnected) {
          previous.focus({ preventScroll: true });
          if (document.activeElement === previous) return;
        }
        // A completed action can remove its own trigger. Respect a replacement
        // dialog or a new focus destination chosen by the parent workflow.
        if (document.activeElement && document.activeElement !== document.body) return;
        const fallback = document.querySelector<HTMLElement>('.app-dialog[data-state="open"]')
          ?? document.querySelector<HTMLElement>('main:not([hidden])');
        if (!fallback) return;
        const temporary = !fallback.hasAttribute('tabindex');
        if (temporary) fallback.tabIndex = -1;
        fallback.focus();
        if (temporary) fallback.addEventListener('blur', () => fallback.removeAttribute('tabindex'), { once: true });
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
            gesture.current = { x: event.clientX, y: event.clientY };
            event.currentTarget.setPointerCapture(event.pointerId);
          }}
          onPointerMove={event => {
            const active = gesture.current;
            if (!active || !event.isPrimary || !panel.current) return;
            const offset = trackDrag(active, event.clientX, event.clientY);
            if (active.intent !== 'down') return;
            panel.current.classList.remove('sheet-settling');
            panel.current.classList.add('sheet-dragging');
            panel.current.style.setProperty('--sheet-offset', `${Math.min(320, offset * .8)}px`);
          }}
          onPointerUp={event => {
            const active = gesture.current;
            if (!active || !event.isPrimary) return;
            const offset = trackDrag(active, event.clientX, event.clientY);
            // Capture can make the browser dispatch a click even after a sideways drag.
            skipClick.current = Boolean(active.intent);
            // Swipe uses the same guarded close request as the existing X and Escape.
            if (offset > 90) close.current?.click();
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
