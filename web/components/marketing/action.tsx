import type { ComponentProps } from 'react';

/** Marketing actions use the app's tokens without loading its form/slot graph. */
export function MarketingButton({ variant = 'default', className = '', type = 'button', ...props }: ComponentProps<'button'> & { variant?: 'default' | 'outline' }) {
  return <button type={type} data-slot="button" className={'mkt-action ' + (variant === 'outline' ? 'mkt-action-outline ' : '') + className} {...props}/>;
}
