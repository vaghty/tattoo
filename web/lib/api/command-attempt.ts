import { commandKey, type Options } from './client.ts';
import { copyJSON } from '../browser-request.ts';

export type Attempt = { scope: string; path: string; options: Options };

// This hook only owns JSON commands. Keep a private copy separate from both
// the form and the transport. Only a retry can reuse a previous key.
export function nextAttempt(scope: string, pending: Attempt | null, input?: {path: string; options: Options}): Attempt | null {
  if (!scope) return null;
  if (!input) return pending?.scope === scope ? pending : null;
  if (pending) return null;
  const {path,options} = input;
  return {scope,path,options:{...options,body:copyJSON(options.body),key:commandKey()}};
}
