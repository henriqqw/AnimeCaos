import { useCallback, useEffect, useRef, useState } from "react";
import type { Screen, Tab } from "../types";

type Entry = { kind: "tab"; tab: Tab } | Screen;

/**
 * The tab and the screens open over it. Each entry has one in the history of
 * the WebView, so the Back button of Android closes the last screen, then goes
 * to Início, then leaves the app.
 */
export function useNavigation() {
  const [entries, setEntries] = useState<Entry[]>([]);
  const current = useRef<Entry[]>([]);

  const update = useCallback((next: Entry[]) => {
    current.current = next;
    setEntries(next);
  }, []);

  useEffect(() => {
    window.history.replaceState({ depth: 0 }, "");
    const onPopState = (event: PopStateEvent) => {
      const depth = typeof event.state?.depth === "number" ? event.state.depth : 0;
      update(current.current.slice(0, depth));
    };
    window.addEventListener("popstate", onPopState);
    return () => window.removeEventListener("popstate", onPopState);
  }, [update]);

  const replace = useCallback((entry: Entry) => update([...current.current.slice(0, -1), entry]), [update]);

  const push = useCallback((entry: Entry) => {
    // A double tap asks twice for the same screen.
    if (current.current.at(-1)?.kind === entry.kind) {
      replace(entry);
      return;
    }
    const next = [...current.current, entry];
    update(next);
    window.history.pushState({ depth: next.length }, "");
  }, [replace, update]);

  const back = useCallback(() => window.history.back(), []);

  // Only the shell shows the tabs, so there is no screen open here.
  const selectTab = useCallback((tab: Tab) => {
    const onTab = current.current[0]?.kind === "tab";
    if (tab === "home") {
      if (onTab) window.history.go(-current.current.length);
    } else if (onTab) {
      replace({ kind: "tab", tab });
    } else {
      push({ kind: "tab", tab });
    }
  }, [push, replace]);

  const first = entries[0];
  return {
    tab: first?.kind === "tab" ? first.tab : ("home" as Tab),
    screens: entries.filter((entry): entry is Screen => entry.kind !== "tab"),
    open: push as (screen: Screen) => void,
    replace: replace as (screen: Screen) => void,
    back,
    selectTab,
  };
}
