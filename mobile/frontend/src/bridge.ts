export type NativeRequest = {
  version: 1;
  id: string;
  method: string;
  args: unknown;
};

export type NativeResponse<T = unknown> = {
  version: number;
  id: string;
  result?: T;
  error?: { code: string; message: string; retryable?: boolean };
};

export type NativeEvent<T = unknown> = {
  version: 1;
  sequence: number;
  name: string;
  data: T;
};

type NativePort = {
  postMessage(message: string): void;
  onmessage: ((event: { data: string }) => void) | null;
};

declare global {
  interface Window {
  AnimeCaosBridge?: NativePort;
  }
}

const MAX_PENDING = 128;
const pending = new Map<string, (response: NativeResponse) => void>();
const installedPorts = new WeakSet<object>();
const eventListeners = new Set<(event: NativeEvent) => void>();
let lastEventSequence = 0;

function receiveEvent(data: unknown) {
  if (!data || typeof data !== "object") return;
  const event = data as Partial<NativeEvent>;
  if (event.version !== 1 || !Number.isSafeInteger(event.sequence) || (event.sequence ?? 0) <= lastEventSequence) return;
  if (typeof event.name !== "string" || !event.name) return;
  lastEventSequence = event.sequence!;
  eventListeners.forEach((listener) => listener(event as NativeEvent));
}

function installEventListener() {
  window.addEventListener("animecaos-native-event", (event) => {
    receiveEvent((event as CustomEvent<unknown>).detail);
  });
}

installEventListener();

function receiveMessage(data: unknown) {
  if (typeof data !== "string") return;
  let response: NativeResponse;
  try {
    response = JSON.parse(data) as NativeResponse;
  } catch {
    return;
  }
  if (response.version !== 1 || typeof response.id !== "string") return;
  const resolve = pending.get(response.id);
  if (!resolve) return;
  pending.delete(response.id);
  resolve(response);
}

function installPortListener() {
  const port = window.AnimeCaosBridge;
  if (port && !installedPorts.has(port)) {
    port.onmessage = (event) => receiveMessage(event.data);
    installedPorts.add(port);
  }
}

export function callNative<T = unknown>(method: string, args: unknown = {}, options: { signal?: AbortSignal } = {}): Promise<T> {
  const port = window.AnimeCaosBridge;
  if (!port) return Promise.reject(new Error("Bridge Android indisponível."));
  if (options.signal?.aborted) return Promise.reject(new DOMException("Operação cancelada.", "AbortError"));
  installPortListener();
  if (pending.size >= MAX_PENDING) return Promise.reject(new Error("Limite de operações simultâneas atingido."));
  const id = crypto.randomUUID();
  const request: NativeRequest = { version: 1, id, method, args };
  return new Promise<T>((resolve, reject) => {
    const cleanup = () => options.signal?.removeEventListener("abort", onAbort);
    const onAbort = () => {
      if (!pending.delete(id)) return;
      cleanup();
      reject(new DOMException("Operação cancelada.", "AbortError"));
      try {
        port.postMessage(JSON.stringify({ version: 1, id: crypto.randomUUID(), method: "system.cancel", args: { id } }));
      } catch {
        // A tela já recebeu o cancelamento local; a operação remota pode terminar pelo próprio timeout.
      }
    };
    pending.set(id, (response) => {
      cleanup();
      if (response.error) {
        const error = new Error(response.error.message);
        Object.assign(error, { code: response.error.code, retryable: response.error.retryable ?? false });
        reject(error);
        return;
      }
      resolve(response.result as T);
    });
    options.signal?.addEventListener("abort", onAbort, { once: true });
    try {
      port.postMessage(JSON.stringify(request));
    } catch (error) {
      pending.delete(id);
      cleanup();
      reject(error);
    }
  });
}

export function subscribeNativeEvents(listener: (event: NativeEvent) => void): () => void {
  eventListeners.add(listener);
  return () => eventListeners.delete(listener);
}
