"use client";
import { useEffect, type RefObject } from 'react';

// Positions are ephemeral UI state. No client records or authenticated data persist.
const positions = new Map<string, number>();
export function useScrollPosition(ref: RefObject<HTMLDivElement | null>, key: string, enabled: boolean) {
  useEffect(() => {
    const element = ref.current;
    if (!element || !enabled) return;
    const path = window.location.pathname;
    const entry = window.history.state?.vaghtyScroll;
    const target = positions.get(key) ?? (entry?.path === path && Number.isFinite(entry.top) ? Math.max(0, entry.top) : 0);
    let restoring = target > 0;
    let timer: ReturnType<typeof setTimeout> | undefined;
    const observer = new MutationObserver(restore);
    function restore() {
      if (!restoring || element!.scrollHeight - element!.clientHeight < target) return;
      element!.scrollTop = target;
      restoring = false;
      observer.disconnect();
    }
    function persist() {
      if (restoring || !element!.isConnected || !element!.clientHeight || window.location.pathname !== path) return;
      // A numeric position in this history entry survives browser back/reload.
      // It contains no account identifier, client data, draft or API response.
      try { window.history.replaceState({ ...window.history.state, vaghtyScroll: { path, top: element!.scrollTop } }, ''); }
      catch { /* In-memory restoration remains available if history writes are restricted. */ }
    }
    function save() {
      if (restoring || !element!.isConnected || !element!.clientHeight) return;
      positions.set(key, element!.scrollTop);
      if (!timer) timer = setTimeout(() => { timer = undefined; persist(); }, 500);
    }
    function interact() { restoring = false; observer.disconnect(); save(); }
    if (restoring) { observer.observe(element, { childList: true, subtree: true }); restore(); }
    element.addEventListener('scroll', save, { passive: true });
    document.addEventListener('click', persist, true);
    window.addEventListener('pagehide', persist);
    for (const name of ['pointerdown', 'wheel', 'keydown']) element.addEventListener(name, interact, { passive: true });
    return () => {
      save(); persist(); clearTimeout(timer); observer.disconnect(); element.removeEventListener('scroll', save);
      document.removeEventListener('click', persist, true); window.removeEventListener('pagehide', persist);
      for (const name of ['pointerdown', 'wheel', 'keydown']) element.removeEventListener(name, interact);
      if (positions.size > 24) positions.delete(positions.keys().next().value!);
    };
  }, [ref, key, enabled]);
}
