"use client";
import { useEffect } from 'react';

export function ViewportObserver() {
  useEffect(() => {
    const viewport = window.visualViewport;
    if (!viewport) return;
    let fullHeight = viewport.height;
    function update() {
      const editable = document.activeElement?.matches('input,textarea,select,[contenteditable=true]');
      if (!editable) fullHeight = viewport!.height;
      const inset = editable ? Math.max(0, window.innerHeight - viewport!.height - viewport!.offsetTop) : 0;
      document.documentElement.style.setProperty('--keyboard-inset', inset + 'px');
      document.body.toggleAttribute('data-keyboard-open', Boolean(editable && fullHeight - viewport!.height > 100));
    }
    viewport.addEventListener('resize', update);
    viewport.addEventListener('scroll', update);
    document.addEventListener('focusin', update);
    document.addEventListener('focusout', update);
    return () => {
      viewport.removeEventListener('resize', update);
      viewport.removeEventListener('scroll', update);
      document.removeEventListener('focusin', update);
      document.removeEventListener('focusout', update);
      document.body.removeAttribute('data-keyboard-open');
      document.documentElement.style.removeProperty('--keyboard-inset');
    };
  }, []);
  return null;
}
