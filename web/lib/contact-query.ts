import { digits } from './setup/fields.ts';

// Keep names (including half-spaces and digits in a name) verbatim.
// Only a phone-shaped search should change the digits sent to the API.
export function contactQuery(input: string) {
  const value = input.trim();
  return /^[+۰-۹٠-٩0-9().\s-]+$/.test(value) ? digits(value) : value;
}
