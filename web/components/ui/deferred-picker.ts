"use client";
import { useEffect, useState, type ComponentType } from 'react';

// Shared per module: repeated opens, sibling inputs and focus preloading use
// the same import. A transient failure must not permanently poison the field.
export function preparePicker<P>(load: () => Promise<{ default: ComponentType<P> }>) {
 let pending: Promise<ComponentType<P>> | null = null;
 return () => pending ??= load().then(result => result.default).catch(error => { pending = null; throw error; });
}

export function useDeferredPicker<P>(prepare: () => Promise<ComponentType<P>>, open: boolean) {
 const [Body, setBody] = useState<ComponentType<P> | null>(null);
 const [failed, setFailed] = useState(false);
 const warm = () => { void prepare().catch(() => undefined); };
 useEffect(() => {
  // Avoid resizing the initial page or competing with visible assets. The warm
  // request is optional on metered connections; focus/pointer still start it.
  if ((navigator as Navigator & { connection?: { saveData?: boolean } }).connection?.saveData) return;
  if (typeof requestIdleCallback === 'function') {
   const id = requestIdleCallback(warm, { timeout: 900 }); return () => cancelIdleCallback(id);
  }
  const id = window.setTimeout(warm, 200); return () => clearTimeout(id);
 }, [prepare]); // prepare is a stable module-level loader.
 useEffect(() => {
  if (!open || Body) return;
  let live = true;
  setFailed(false);
  void prepare().then(result => { if (live) setBody(() => result); }).catch(() => { if (live) setFailed(true); });
  return () => { live = false; };
 }, [prepare, open, Body]);
 return { Body, failed, warm };
}
