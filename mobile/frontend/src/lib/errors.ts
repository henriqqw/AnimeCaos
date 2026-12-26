export function isAbort(reason: unknown) {
  return reason instanceof DOMException && reason.name === "AbortError";
}

export function messageOf(reason: unknown, fallback: string) {
  const message = reason instanceof Error ? reason.message.trim() : "";
  return message ? message.charAt(0).toUpperCase() + message.slice(1) : fallback;
}

/** Go sends null for an empty list in some answers. */
export function listOf<T>(value: T[] | null | undefined): T[] {
  return Array.isArray(value) ? value : [];
}
