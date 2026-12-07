import type { ReactNode } from 'react';

export function GettingStarted({ children }: { children: ReactNode }) {
  return <section className="mkt-shell mkt-start" id="how-it-works" data-landing-section="setup">{children}</section>;
}
