// @vitest-environment jsdom
import { afterEach, describe, expect, it } from "vitest";
import { callNative, subscribeNativeEvents } from "./bridge";

afterEach(() => {
  delete window.AnimeCaosBridge;
});

describe("bridge mobile", () => {
  it("envia um envelope versionado e resolve somente a resposta correlacionada", async () => {
    let request: { version: number; id: string; method: string; args: unknown } | undefined;
    window.AnimeCaosBridge = {
      onmessage: null,
      postMessage: (message) => { request = JSON.parse(message); },
    };

    const result = callNative<{ ready: boolean }>("system.health");
    await Promise.resolve();
    expect(request).toMatchObject({ version: 1, method: "system.health", args: {} });
    window.AnimeCaosBridge.onmessage?.({ data: JSON.stringify({ version: 1, id: "another-op", result: { ready: false } }) });
    window.AnimeCaosBridge.onmessage?.({ data: JSON.stringify({ version: 1, id: request!.id, result: { ready: true } }) });
    await expect(result).resolves.toEqual({ ready: true });
  });

  it("converte erros nativos em rejeição sem aceitar eventos sem ID", async () => {
    window.AnimeCaosBridge = {
      onmessage: null,
      postMessage: (message) => {
        const request = JSON.parse(message) as { id: string };
        queueMicrotask(() => {
          window.AnimeCaosBridge?.onmessage?.({ data: JSON.stringify({ version: 1, id: "", error: { code: "ignored", message: "ignored" } }) });
          window.AnimeCaosBridge?.onmessage?.({ data: JSON.stringify({ version: 1, id: request.id, error: { code: "method_not_allowed", message: "método não permitido" } }) });
        });
      },
    };
    await expect(callNative("system.unknown")).rejects.toMatchObject({ code: "method_not_allowed" });
  });

  it("falha explicitamente quando o host não instalou o bridge", async () => {
    await expect(callNative("system.health")).rejects.toThrow("Bridge Android indisponível.");
  });

  it("entrega eventos nativos tipados uma vez e ignora sequências antigas", () => {
    const received: unknown[] = [];
    const unsubscribe = subscribeNativeEvents((event) => received.push(event));
    const emit = (sequence: number, name = "system.health.checked") => window.dispatchEvent(new CustomEvent("animecaos-native-event", {
      detail: { version: 1, sequence, name, data: { ready: true } },
    }));

    emit(100);
    emit(100);
    emit(99);
    emit(101, "download.progress");
    unsubscribe();
    emit(102);

    expect(received).toEqual([
      { version: 1, sequence: 100, name: "system.health.checked", data: { ready: true } },
      { version: 1, sequence: 101, name: "download.progress", data: { ready: true } },
    ]);
  });

  it("propaga abort da UI ao método nativo de cancelamento", async () => {
    const posted: Array<{ id: string; method: string; args: Record<string, unknown> }> = [];
    window.AnimeCaosBridge = {
      onmessage: null,
      postMessage: (message) => posted.push(JSON.parse(message)),
    };
    const controller = new AbortController();
    const operation = callNative("catalog.search", { query: "naruto" }, { signal: controller.signal });
    await Promise.resolve();
    controller.abort();

    await expect(operation).rejects.toMatchObject({ name: "AbortError" });
    expect(posted).toHaveLength(2);
    expect(posted[1]).toMatchObject({ version: 1, method: "system.cancel", args: { id: posted[0].id } });
  });
});
