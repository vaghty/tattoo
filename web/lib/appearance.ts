export type Theme = 'light' | 'dark';
export type Appearance = Theme | 'system';
export const appearanceKey = 'vaghty-appearance';
export const appearanceEvent = 'vaghty-theme';

export function appearanceValue(value: unknown): Appearance {
  return value === 'light' || value === 'dark' ? value : 'system';
}
export function resolvedTheme(appearance: Appearance, dark: boolean): Theme {
  return appearance === 'system' ? dark ? 'dark' : 'light' : appearance;
}

// Only appearance preferences enter browser storage. Run before the first paint.
export const appearanceBootstrap = `(()=>{
  let preference='system';
  try{const saved=localStorage.getItem('vaghty-appearance');if(saved==='light'||saved==='dark')preference=saved}catch{}
  const root=document.documentElement;
  root.dataset.appearance=preference;
  root.dataset.theme=preference==='system'?(matchMedia('(prefers-color-scheme: dark)').matches?'dark':'light'):preference;
})()`;
