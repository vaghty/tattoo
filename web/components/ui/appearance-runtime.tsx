"use client";
import { useEffect } from 'react';
export function AppearanceRuntime() {
  useEffect(() => {
    let cleanup: (() => void) | undefined, disposed = false;
    void import('@/lib/browser-appearance').then(module => {
      if (!disposed) cleanup = module.mountAppearance();
    });
    return () => { disposed = true; cleanup?.(); };
  }, []);
  return null;
}
