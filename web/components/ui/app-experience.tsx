"use client";
import { useEffect, useState, type ComponentType } from 'react';

// Auth, navigation and prepaint appearance remain independent of this
// post-hydration layer. A failed enhancement chunk must not disable the page.
export function AppExperienceMount() {
  const [Enhancements, setEnhancements] = useState<ComponentType | null>(null);
  useEffect(() => {
    let active = true;
    const load = () => {
      void import('./app-experience-runtime').then(({ AppExperienceRuntime }) => {
        if (active) setEnhancements(() => AppExperienceRuntime);
        window.removeEventListener('online', load);
      }).catch(() => {});
    };
    window.addEventListener('online', load);
    load();
    return () => { active = false; window.removeEventListener('online', load); };
  }, []);
  return Enhancements ? <Enhancements/> : null;
}
