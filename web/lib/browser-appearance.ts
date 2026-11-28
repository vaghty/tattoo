import { appearanceEvent, appearanceKey, appearanceValue, resolvedTheme, type Appearance } from './appearance';

let transition: ReturnType<typeof setTimeout> | undefined;
let volatilePreference: Appearance | undefined;
export const subscribeAppearance = (update: () => void) => {
  window.addEventListener(appearanceEvent, update);
  return () => window.removeEventListener(appearanceEvent, update);
};
export const appearanceSnapshot = () => `${appearanceValue(document.documentElement.dataset.appearance)}:${document.documentElement.dataset.theme === 'dark' ? 'dark' : 'light'}`;
export const appearanceServerSnapshot = () => 'system:light';

function applyAppearance(preference: Appearance, animate: boolean) {
  const root = document.documentElement;
  const theme = resolvedTheme(preference, matchMedia('(prefers-color-scheme: dark)').matches);
  if (animate && theme !== root.dataset.theme && !matchMedia('(prefers-reduced-motion: reduce)').matches) {
    clearTimeout(transition);
    root.setAttribute('data-theme-transition', '');
    transition = setTimeout(() => { root.removeAttribute('data-theme-transition'); transition = undefined; }, 180);
  }
  root.dataset.appearance = preference;
  root.dataset.theme = theme;
  const color = getComputedStyle(root).getPropertyValue('--background').trim();
  document.querySelectorAll('meta[name="theme-color"]').forEach(meta => meta.setAttribute('content', color));
  window.dispatchEvent(new Event(appearanceEvent));
}
export function setAppearance(preference: Appearance) {
  try { localStorage.setItem(appearanceKey, preference); volatilePreference = undefined; }
  catch { volatilePreference = preference; }
  applyAppearance(preference, true);
}
export function toggleAppearance() {
  setAppearance(document.documentElement.dataset.theme === 'dark' ? 'light' : 'dark');
}

export function mountAppearance() {
  const media = matchMedia('(prefers-color-scheme: dark)');
  const preference = () => appearanceValue(document.documentElement.dataset.appearance);
  const systemChanged = () => { if (preference() === 'system') applyAppearance('system', true); };
  const storageChanged = (event: StorageEvent) => {
    if (event.key === appearanceKey || event.key === null) {
      volatilePreference = undefined; applyAppearance(appearanceValue(event.newValue), true);
    }
  };
  const returned = () => {
    if (document.visibilityState !== 'visible') return;
    let value = volatilePreference ?? preference();
    if (volatilePreference === undefined) {
      try { value = appearanceValue(localStorage.getItem(appearanceKey)); } catch { /* Keep the in-memory preference when storage is blocked. */ }
    }
    applyAppearance(value, false);
  };
  applyAppearance(preference(), false);
  if (media.addEventListener) media.addEventListener('change', systemChanged);
  else media.addListener(systemChanged);
  window.addEventListener('storage', storageChanged);
  document.addEventListener('visibilitychange', returned);
  return () => {
    if (media.removeEventListener) media.removeEventListener('change', systemChanged);
    else media.removeListener(systemChanged);
    window.removeEventListener('storage', storageChanged);
    document.removeEventListener('visibilitychange', returned);
    clearTimeout(transition); document.documentElement.removeAttribute('data-theme-transition');
  };
}
