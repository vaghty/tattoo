import type { ReactNode } from 'react';

export function LandingHero({ copy, proof }: { copy: ReactNode; proof: ReactNode }) {
  return <section className="mkt-shell mkt-hero hero" data-landing-section="hero">
    <div className="mkt-hero-copy">{copy}</div>
    <div className="mkt-hero-preview">{proof}</div>
  </section>;
}
