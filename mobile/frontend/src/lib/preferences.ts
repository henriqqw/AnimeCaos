// Small choices of the interface that do not belong in the settings shared with
// the desktop, such as the reading mode.
const PREFIX = "animecaos.";

export function readPreference<T extends string>(name: string, allowed: readonly T[], fallback: T): T {
  try {
    const value = window.localStorage.getItem(PREFIX + name);
    return allowed.find((item) => item === value) ?? fallback;
  } catch {
    return fallback;
  }
}

export function readList(name: string): string[] {
  try {
    const value: unknown = JSON.parse(window.localStorage.getItem(PREFIX + name) ?? "[]");
    return Array.isArray(value) ? value.filter((item) => typeof item === "string") : [];
  } catch {
    return [];
  }
}

export function writePreference(name: string, value: string | string[]) {
  try {
    window.localStorage.setItem(PREFIX + name, typeof value === "string" ? value : JSON.stringify(value));
  } catch {
    // Without storage the choice lasts until the app closes.
  }
}
