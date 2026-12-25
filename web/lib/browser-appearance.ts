import { appearanceEvent, appearanceKey, appearanceValue, resolvedTheme, type Appearance } from './appearance';

let transition: ReturnType<typeof setTimeout> | undefined;
let volatilePreference: Appearance | undefined;
export const subscribeAppearance = (update: () => void) => {
  window.addEventListener(appearanceEvent, update);
  return () => window.removeEventListener(appearanceEvent, update);
};
export const appearanceSnapshot = () => `${appearanceValue(document.documentElement.dataset.appearance)}:${document.documentElement.dataset.theme === 'dark' ? 'dark' : 'light'}`;
export const appearanceServerSnapshot = () => 'system:light';

export function applyAppearance(preference: Appearance, animate: boolean) {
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

export function currentPreference() {
  if (volatilePreference !== undefined) return volatilePreference;
  try { return appearanceValue(localStorage.getItem(appearanceKey)); }
  catch { return appearanceValue(document.documentElement.dataset.appearance); }
}

export function syncAppearance(value: string | null) {
  volatilePreference = undefined;
  applyAppearance(appearanceValue(value), true);
}

export function clearAppearanceTransition() {
  clearTimeout(transition);
  document.documentElement.removeAttribute('data-theme-transition');
}
