"use client";
import { useCallback, useEffect, useState } from "react";
import { api } from "@/lib/api";
export function useRemote<T>(path: string) {
  const [state, setState] = useState<{
      data?: T;
      error?: unknown;
      loading: boolean;
      path: string;
      revision: number;
    }>({ loading: true, path, revision: 0 }),
    [revision, setRevision] = useState(0);
  useEffect(() => {
    const abort = new AbortController();
    let active = true;
    api<T>(path, { signal: abort.signal }).then(
      (data) => {
        if (active) setState({ data, loading: false, path, revision });
      },
      (error) => {
        if (active) setState({ error, loading: false, path, revision });
      },
    );
    return () => {
      active = false;
      abort.abort();
    };
  }, [path, revision]);
  const refresh = useCallback(() => setRevision((n) => n + 1), []);
  return {
    ...(state.path === path && state.revision === revision
      ? state
      : { loading: true, data: undefined, error: undefined }),
    refresh,
  };
}
