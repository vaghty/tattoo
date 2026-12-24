"use client";
import { useRef, useState } from 'react';
import { RequestError, type Options } from '@/lib/api/client';
import { nextAttempt, type Attempt } from '@/lib/api/command-attempt';
import { copyJSON } from '@/lib/browser-request';
import type { ProviderContext } from './shell';
import { useLeaveGuard } from './use-leave-guard';

type Result = {current: unknown; accepts?: (value: unknown, attempt: Attempt) => boolean};

type Journal = {
  restore(): Attempt | null;
  save(a: Attempt): void;
  finish(a: Attempt): void;
};

export function useCommand(api: ProviderContext['api'], journal?: Journal) {
  const [initial] = useState(() => journal?.restore() ?? null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<Error | null>(null);
  const [unresolved, setUnresolved] = useState(initial);
  const unknown = !!unresolved;
  const pending = useRef<Attempt | null>(initial);
  const validator = useRef<Result['accepts']>(undefined);
  const lock = useRef(false);
  useLeaveGuard(busy || unknown);

  async function send(input?: {path: string; options: Options}, result?: Result) {
    if (lock.current) return false;
    const attempt = nextAttempt(api.commandScope(), pending.current, input);
    if (!attempt) return false;
    pending.current = attempt;
    if (input) { validator.current = result?.accepts; journal?.save(attempt); }
    lock.current = true;
    setBusy(true);
    setError(null);
    try {
      const {path, options} = attempt;
      const data = await api.call(path, {...options, body: copyJSON(options.body)});
      const accepts = validator.current ?? result?.accepts;
      if (accepts && !accepts(data, attempt)) {
        throw new RequestError(0, { code: 'request.invalid_response', message: 'نتیجهٔ ثبت روشن نیست؛ همان درخواست را دوباره بررسی کن.', request_id: '' }, null, true);
      }
      pending.current = null;
      validator.current = undefined;
      journal?.finish(attempt);
      setUnresolved(null);
      if (attempt.scope !== api.commandScope()) return false;
      if (result) result.current = data;
      return true;
    } catch (e) {
      // A rejected retry only describes that transport attempt. It cannot resolve the first write.
      const interrupted = !input && e instanceof RequestError && [0,408,429].includes(e.status);
      const aborted = e instanceof Error && e.name === 'AbortError';
      const uncertain = interrupted || aborted || (e instanceof RequestError && (e.outcomeUnknown || e.code === 'command.in_flight'));
      if (interrupted || aborted) setError(new Error('نتیجهٔ درخواست هنوز روشن نیست. همان درخواست را دوباره بررسی کن.'));
      else if (e instanceof Error) setError(e);
      setUnresolved(uncertain ? attempt : null);
      if (!uncertain) {
        journal?.finish(attempt);
        pending.current = null;
        validator.current = undefined;
      }
      return false;
    } finally {
      lock.current = false;
      setBusy(false);
    }
  }

  return {
    run: (path: string, options: Options, result?: Result) => send({path, options}, result),
    retry: (result?: Result) => send(undefined, result),
    clear() { if (!pending.current) { setError(null); setUnresolved(null); } },
    busy, error, unknown, unresolved,
  };
}
