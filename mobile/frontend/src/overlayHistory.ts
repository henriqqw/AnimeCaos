// Full-screen overlays (anime details, manga details and the manga reader)
// push an entry into the WebView history. Android's Back button goes back in
// that history instead of leaving the app, and popstate closes the matching
// overlay. The state key is private to the app origin.
const OVERLAY_KEY = "__animecaosOverlay";

type OverlayHistoryState = Record<string, unknown> & { [OVERLAY_KEY]?: string };

function readHistoryState(): OverlayHistoryState {
  const state = window.history.state;
  return state && typeof state === "object" ? { ...(state as Record<string, unknown>) } : {};
}

export function currentOverlay(): string | undefined {
  const value = readHistoryState()[OVERLAY_KEY];
  return typeof value === "string" ? value : undefined;
}

export function pushOverlay(name: string): void {
  try {
    window.history.pushState({ ...readHistoryState(), [OVERLAY_KEY]: name }, "");
  } catch {
    // WebViews with history disabled still close overlays through their buttons.
  }
}

export function popOverlay(name: string): boolean {
  if (currentOverlay() !== name) return false;
  try {
    window.history.back();
    return true;
  } catch {
    return false;
  }
}
