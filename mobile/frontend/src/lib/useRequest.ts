import { useCallback, useEffect, useRef, useState } from "react";
import { isAbort, messageOf } from "./errors";

type State<T> = { data?: T; loading: boolean; error: string };

/**
 * Runs one request at a time: a new call cancels the previous one, so an older
 * answer never replaces a newer one. The data stays on screen while it reloads.
 */
export function useRequest<T>(fallback: string) {
  const [state, setState] = useState<State<T>>({ loading: false, error: "" });
  const controller = useRef<AbortController | undefined>(undefined);
  const fallbackRef = useRef(fallback);

  const run = useCallback(async (load: (signal: AbortSignal) => Promise<T>, merge?: (current: T | undefined, next: T) => T) => {
    controller.current?.abort();
    const own = new AbortController();
    controller.current = own;
    setState((current) => ({ ...current, loading: true, error: "" }));
    try {
      const data = await load(own.signal);
      if (own.signal.aborted) return;
      setState((current) => ({ data: merge ? merge(current.data, data) : data, loading: false, error: "" }));
    } catch (reason) {
      if (own.signal.aborted || isAbort(reason)) return;
      setState((current) => ({ ...current, loading: false, error: messageOf(reason, fallbackRef.current) }));
    }
  }, []);

  const reset = useCallback(() => {
    controller.current?.abort();
    setState({ loading: false, error: "" });
  }, []);

  useEffect(() => () => controller.current?.abort(), []);
  return { ...state, run, reset };
}
