import { useEffect, useState } from "react";

interface Loaded<T> {
  data: T | undefined; // the previous data stays here while new data loads
  error: string | undefined;
  loading: boolean;
}

/** Runs load again whenever it changes, so wrap it in useCallback. */
export function useLoad<T>(load: (signal: AbortSignal) => Promise<T>): Loaded<T> {
  const [state, setState] = useState<Loaded<T>>({ data: undefined, error: undefined, loading: true });

  useEffect(() => {
    const controller = new AbortController();
    setState(previous => ({ ...previous, loading: true }));
    load(controller.signal).then(
      data => {
        if (!controller.signal.aborted) setState({ data, error: undefined, loading: false });
      },
      (reason: unknown) => {
        if (controller.signal.aborted) return;
        setState({ data: undefined, error: reason instanceof Error ? reason.message : String(reason), loading: false });
      },
    );
    return () => controller.abort();
  }, [load]);

  return state;
}
