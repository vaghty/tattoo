"use client";
import { useEffect } from 'react';

export function ViewportObserver() {
  useEffect(() => {
    const viewport = window.visualViewport;
    const root = document.documentElement;
    let width = window.innerWidth;
    let baseline = viewport?.height ?? window.innerHeight;
    function update() {
      const field = document.activeElement;
      const editable = field instanceof HTMLElement && (
        field.isContentEditable ||
        field.matches('textarea:enabled:not([readonly]),select:enabled,input:enabled:not([readonly])') &&
        (!(field instanceof HTMLInputElement) || /^(text|search|tel|url|email|password|number)$/.test(field.type))
      );
      const height = viewport?.height ?? window.innerHeight;
      // Rotation invalidates the previous portrait or landscape baseline.
      if (width !== window.innerWidth || !editable) {
        width = window.innerWidth;
        baseline = height;
      }
      const inset = Math.max(0, window.innerHeight - height - (viewport?.offsetTop ?? 0));
      const open = editable && (viewport?.scale ?? 1) === 1 && Math.max(inset, baseline-height) > 100;
      root.style.setProperty('--keyboard-inset', (open ? inset : 0) + 'px');
      document.body.toggleAttribute('data-keyboard-open', open);
    }
    update();
    window.addEventListener('resize', update);
    window.addEventListener('pageshow', update);
    viewport?.addEventListener('resize', update);
    viewport?.addEventListener('scroll', update);
    document.addEventListener('focusin', update);
    document.addEventListener('focusout', update);
    return () => {
      window.removeEventListener('resize', update);
      window.removeEventListener('pageshow', update);
      viewport?.removeEventListener('resize', update);
      viewport?.removeEventListener('scroll', update);
      document.removeEventListener('focusin', update);
      document.removeEventListener('focusout', update);
      document.body.removeAttribute('data-keyboard-open');
      root.style.removeProperty('--keyboard-inset');
    };
  }, []);
  return null;
}
