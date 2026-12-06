// @vitest-environment jsdom
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { cleanup } from "@testing-library/react";
import { readFileSync } from "node:fs";
import { resolve } from "node:path";

const { callNative, subscribeNativeEvents } = vi.hoisted(() => ({
  callNative: vi.fn(),
  subscribeNativeEvents: vi.fn(() => () => {}),
}));
vi.mock("./bridge", () => ({ callNative, subscribeNativeEvents }));

import App from "./App";

const defaults = {
  uiScale: 1,
  theme: "system",
  playerMode: "mpv",
  playerPath: "",
  downloadsDir: "/private/mobile/downloads",
  concurrent: 2,
  autoClose: true,
  autoCloseMs: 3000,
  autoplay: true,
  audio: "legendado",
  discord: false,
  width: 0,
  height: 0,
  x: 0,
  y: 0,
};

describe("mobile diagnostics and persisted settings", () => {
  afterEach(cleanup);
  beforeEach(() => {
    callNative.mockReset();
    subscribeNativeEvents.mockClear();
    callNative.mockImplementation(async (method: string, args?: typeof defaults) => method === "system.health"
      ? { ready: true, goVersion: "go-test", contractVersion: 1 }
      : method === "accounts.profiles" || method === "accounts.login" || method === "accounts.logout" ? []
        : method === "catalog.discover" ? { trending: [], seasonal: [], warning: "" }
        : method === "settings.save" ? args : defaults);
  });

  it("loads health and settings and saves the selected theme through Go", async () => {
    render(<App />);
    expect(await screen.findByText("Aplicativo conectado")).toBeTruthy();
    expect(await screen.findByRole("combobox", { name: "Tema" })).toBeTruthy();
    fireEvent.change(screen.getByRole("combobox", { name: "Tema" }), { target: { value: "dark" } });
    await waitFor(() => expect(callNative).toHaveBeenCalledWith("settings.save", { ...defaults, theme: "dark" }));
    expect((screen.getByRole("combobox", { name: "Tema" }) as HTMLSelectElement).value).toBe("dark");
    expect(document.documentElement.dataset.theme).toBe("dark");
    fireEvent.change(screen.getByRole("combobox", { name: "Tema" }), { target: { value: "light" } });
    expect((screen.getByRole("combobox", { name: "Tema" }) as HTMLSelectElement).value).toBe("light");
    expect(document.documentElement.dataset.theme).toBe("light");
  });

  it("autosaves Android-supported playback, audio, scale, and download preferences", async () => {
    render(<App />);
    await screen.findByText("Aplicativo conectado");
    expect(screen.getByText(/Reprodução e fila de downloads ainda não estão conectadas/)).toBeTruthy();

    fireEvent.click(screen.getByRole("checkbox", { name: "Reproduzir próximo episódio automaticamente" }));
    await waitFor(() => expect(callNative).toHaveBeenCalledWith("settings.save", { ...defaults, autoplay: false }));

    fireEvent.change(screen.getByRole("combobox", { name: "Áudio preferido" }), { target: { value: "dublado" } });
    await waitFor(() => expect(callNative).toHaveBeenCalledWith("settings.save", { ...defaults, autoplay: false, audio: "dublado" }));

    fireEvent.change(screen.getByRole("slider", { name: "Escala da interface" }), { target: { value: "1.25" } });
    await waitFor(() => expect(callNative).toHaveBeenCalledWith("settings.save", { ...defaults, autoplay: false, audio: "dublado", uiScale: 1.25 }));

    fireEvent.change(screen.getByRole("slider", { name: "Downloads simultâneos" }), { target: { value: "4" } });
    await waitFor(() => expect(callNative).toHaveBeenCalledWith("settings.save", { ...defaults, autoplay: false, audio: "dublado", uiScale: 1.25, concurrent: 4 }));
  });

  it("keeps the last edited preference when saves resolve out of order", async () => {
    const pending: Array<(value: typeof defaults) => void> = [];
    callNative.mockImplementation((method: string, args?: typeof defaults) => method === "system.health"
      ? Promise.resolve({ ready: true, goVersion: "go-test", contractVersion: 1 })
      : method === "accounts.profiles" ? Promise.resolve([])
        : method === "catalog.discover" ? Promise.resolve({ trending: [], seasonal: [], warning: "" })
        : method === "settings.save" ? new Promise((resolve) => pending.push(resolve)) : Promise.resolve(defaults));

    render(<App />);
    await screen.findByText("Aplicativo conectado");
    fireEvent.click(screen.getByRole("checkbox", { name: "Reproduzir próximo episódio automaticamente" }));
    await waitFor(() => expect(pending).toHaveLength(1));
    fireEvent.change(screen.getByRole("combobox", { name: "Áudio preferido" }), { target: { value: "dublado" } });
    pending[0]({ ...defaults, autoplay: false });
    await waitFor(() => expect(pending).toHaveLength(2));
    pending[1]({ ...defaults, autoplay: false, audio: "dublado" });
    expect(await screen.findByText("Preferências salvas")).toBeTruthy();
    expect((screen.getByRole("combobox", { name: "Áudio preferido" }) as HTMLSelectElement).value).toBe("dublado");
  });

  it("shows a retry action when autosave fails", async () => {
    callNative.mockImplementation(async (method: string, args?: typeof defaults) => {
      if (method === "system.health") return { ready: true, goVersion: "go-test", contractVersion: 1 };
      if (method === "accounts.profiles") return [];
      if (method === "catalog.discover") return { trending: [], seasonal: [], warning: "" };
      if (method === "settings.save") throw new Error("Banco indisponível");
      return defaults;
    });
    render(<App />);
    await screen.findByRole("combobox", { name: "Tema" });
    fireEvent.change(screen.getByRole("combobox", { name: "Tema" }), { target: { value: "dark" } });
    expect((await screen.findByRole("alert")).textContent).toContain("Banco indisponível");
    fireEvent.click(screen.getByRole("button", { name: "Tentar salvar novamente" }));
    await waitFor(() => expect(callNative).toHaveBeenCalledWith("settings.save", { ...defaults, theme: "dark" }));
  });

  it("connects supported accounts through the Android Go contract and leaves MAL gated", async () => {
    callNative.mockImplementation(async (method: string, args?: { provider: string }) => {
      if (method === "system.health") return { ready: true, goVersion: "go-test", contractVersion: 1 };
      if (method === "settings.get") return defaults;
      if (method === "accounts.profiles") return ["anilist", "mal", "discord"].map((provider) => ({ provider, connected: false }));
      if (method === "catalog.discover") return { trending: [], seasonal: [], warning: "" };
      if (method === "accounts.login") return [{ provider: args?.provider, connected: true, name: "fixture-user" }];
      return [];
    });
    render(<App />);
    expect(await screen.findByRole("heading", { name: "Contas" })).toBeTruthy();
    fireEvent.click(screen.getAllByRole("button", { name: "Conectar" })[0]);
    expect(await screen.findByText("Conectado como fixture-user")).toBeTruthy();
    expect(callNative).toHaveBeenCalledWith("accounts.login", { provider: "anilist" });
    expect(screen.getByRole("button", { name: "Configurar MyAnimeList" })).toHaveProperty("disabled", true);
  });

  it("renders discovery shelves returned by the shared catalog contract", async () => {
    callNative.mockImplementation(async (method: string) => {
      if (method === "system.health") return { ready: true, goVersion: "go-test", contractVersion: 1 };
      if (method === "settings.get") return defaults;
      if (method === "accounts.profiles") return [];
      if (method === "catalog.discover") return {
        trending: [{ id: "anilist:701", title: "Fixture Anime", cover: "https://fixture.invalid/cover.jpg", score: 8.3, year: 2026, format: "TV" }],
        seasonal: [], warning: "",
      };
      return [];
    });
    render(<App />);
    expect(await screen.findByRole("heading", { name: "Em alta" })).toBeTruthy();
    expect(screen.getByText("Fixture Anime")).toBeTruthy();
    expect(screen.getByText("2026 · TV · 8.3/10")).toBeTruthy();
    expect(callNative).toHaveBeenCalledWith("catalog.discover", {});
  });

  it("searches the shared catalog and labels results as not playback-verified", async () => {
    callNative.mockImplementation(async (method: string, args?: { query?: string; page?: number }) => {
      if (method === "catalog.search") return {
        items: [{ id: "animefire:1", provider: "animefire", title: "Fixture Search", cover: "", score: 8.2, year: 2024, format: "TV" }],
        page: args?.page, hasNext: true, warnings: ["Some providers failed", "A disponibilidade dos episódios não foi validada no Android."],
      };
      if (method === "system.health") return { ready: true, goVersion: "go-test", contractVersion: 1 };
      if (method === "settings.get") return defaults;
      if (method === "accounts.profiles") return [];
      if (method === "catalog.discover") return { trending: [], seasonal: [], warning: "" };
      return defaults;
    });
    render(<App />);
    fireEvent.change(screen.getByRole("searchbox", { name: "Buscar anime" }), { target: { value: "Fixture Search" } });
    fireEvent.click(screen.getByRole("button", { name: "Buscar" }));

    expect(await screen.findByText("Fixture Search")).toBeTruthy();
    expect(screen.getByText("Disponibilidade de reprodução não verificada no Android.")).toBeTruthy();
    expect(screen.queryByText("A disponibilidade dos episódios não foi validada no Android.")).toBeNull();
    expect(screen.getByText("Some providers failed")).toBeTruthy();
    expect(callNative).toHaveBeenCalledWith("catalog.search", { query: "Fixture Search", page: 1 }, expect.objectContaining({ signal: expect.any(AbortSignal) }));
    expect(screen.getByRole("button", { name: "Próxima página" })).toBeTruthy();
  });

  it("opens anime details, preserves unknown seasons, and does not fake playback", async () => {
    callNative.mockImplementation(async (method: string, args?: { query?: string; page?: number; anime?: { id?: string; provider?: string } }) => {
      if (method === "catalog.search") return {
        items: [{ id: "anime-1", provider: "fixture", title: "Detail Fixture", cover: "", score: 8.2, year: 2024, format: "TV" }],
        page: args?.page, hasNext: false, warnings: [],
      };
      if (method === "catalog.details") return {
        anime: { id: args?.anime?.id, provider: args?.anime?.provider, title: "Detail Fixture", description: "Fixture synopsis" },
        episodes: [
          { id: "e1", animeId: "anime-1", provider: "fixture", title: "First", number: 1, season: 1 },
          { id: "e2", animeId: "anime-1", provider: "fixture", title: "Unclassified", number: 2, season: 0 },
        ],
      };
      if (method === "system.health") return { ready: true, goVersion: "go-test", contractVersion: 1 };
      if (method === "accounts.profiles") return [];
      if (method === "catalog.discover") return { trending: [], seasonal: [], warning: "" };
      return defaults;
    });
    render(<App />);
    fireEvent.change(screen.getByRole("searchbox", { name: "Buscar anime" }), { target: { value: "Detail Fixture" } });
    fireEvent.click(screen.getByRole("button", { name: "Buscar" }));
    fireEvent.click(await screen.findByRole("button", { name: "Ver detalhes: Detail Fixture" }));
    expect(await screen.findByRole("heading", { name: "Detalhes de Detail Fixture" })).toBeTruthy();
    expect(screen.getByText("Fixture synopsis")).toBeTruthy();
    expect(screen.getByRole("heading", { name: "Temporada 1" })).toBeTruthy();
    expect(screen.getByRole("heading", { name: "Temporada sem número" })).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Episódio 1: First" }));
    expect(screen.getByText("A reprodução ainda não está integrada no Android." )).toBeTruthy();
    expect(callNative).toHaveBeenCalledWith("catalog.details", { anime: expect.objectContaining({ id: "anime-1", provider: "fixture" }) }, expect.objectContaining({ signal: expect.any(AbortSignal) }));
    fireEvent.click(screen.getByRole("button", { name: "Voltar aos resultados" }));
    expect(screen.queryByRole("heading", { name: "Detalhes de Detail Fixture" })).toBeNull();
  });

  it("cancels replaced details and ignores a late response from the previous card", async () => {
    const requests: Array<{ animeID: string; resolve: (value: unknown) => void; signal?: AbortSignal }> = [];
    callNative.mockImplementation((method: string, args?: { query?: string; page?: number; anime?: { id?: string } }, options?: { signal?: AbortSignal }) => {
      if (method === "catalog.search") return Promise.resolve({ items: [
        { id: "anime-1", provider: "fixture", title: "First Anime", cover: "", score: 0, year: 0, format: "" },
        { id: "anime-2", provider: "fixture", title: "Second Anime", cover: "", score: 0, year: 0, format: "" },
      ], page: args?.page, hasNext: false, warnings: [] });
      if (method === "catalog.details") return new Promise((resolve) => requests.push({ animeID: args?.anime?.id ?? "", resolve, signal: options?.signal }));
      if (method === "system.health") return Promise.resolve({ ready: true, goVersion: "go-test", contractVersion: 1 });
      if (method === "accounts.profiles") return Promise.resolve([]);
      if (method === "catalog.discover") return Promise.resolve({ trending: [], seasonal: [], warning: "" });
      return Promise.resolve(defaults);
    });
    render(<App />);
    fireEvent.change(screen.getByRole("searchbox", { name: "Buscar anime" }), { target: { value: "fixture" } });
    fireEvent.click(screen.getByRole("button", { name: "Buscar" }));
    fireEvent.click(await screen.findByRole("button", { name: "Ver detalhes: First Anime" }));
    await waitFor(() => expect(requests).toHaveLength(1));
    fireEvent.click(screen.getByRole("button", { name: "Ver detalhes: Second Anime" }));
    await waitFor(() => expect(requests).toHaveLength(2));
    expect(requests[0].signal?.aborted).toBe(true);
    requests[1].resolve({ anime: { id: "anime-2", provider: "fixture", title: "Second Anime" }, episodes: [] });
    expect(await screen.findByRole("heading", { name: "Detalhes de Second Anime" })).toBeTruthy();
    requests[0].resolve({ anime: { id: "anime-1", provider: "fixture", title: "First Anime" }, episodes: [] });
    await waitFor(() => expect(screen.queryByRole("heading", { name: "Detalhes de First Anime" })).toBeNull());
  });

  it("retries a failed details request and shows the empty episode state", async () => {
    let detailCalls = 0;
    callNative.mockImplementation(async (method: string, args?: { query?: string; page?: number }) => {
      if (method === "catalog.search") return { items: [
        { id: "empty-1", provider: "fixture", title: "Empty Fixture", cover: "", score: 0, year: 0, format: "" },
      ], page: args?.page, hasNext: false, warnings: [] };
      if (method === "catalog.details") {
        detailCalls++;
        if (detailCalls === 1) throw new Error("Provider temporarily unavailable");
        return { anime: { id: "empty-1", provider: "fixture", title: "Empty Fixture" }, episodes: [] };
      }
      if (method === "system.health") return { ready: true, goVersion: "go-test", contractVersion: 1 };
      if (method === "accounts.profiles") return [];
      if (method === "catalog.discover") return { trending: [], seasonal: [], warning: "" };
      return defaults;
    });
    render(<App />);
    fireEvent.change(screen.getByRole("searchbox", { name: "Buscar anime" }), { target: { value: "empty fixture" } });
    fireEvent.click(screen.getByRole("button", { name: "Buscar" }));
    fireEvent.click(await screen.findByRole("button", { name: "Ver detalhes: Empty Fixture" }));
    expect((await screen.findByRole("alert")).textContent).toContain("Provider temporarily unavailable");
    fireEvent.click(screen.getByRole("button", { name: "Tentar novamente" }));
    expect(await screen.findByText("Nenhum episódio disponível nesta fonte.")).toBeTruthy();
    expect(detailCalls).toBe(2);
  });

  it("loads the next catalog search page only when the response has more results", async () => {
    const pages: Array<{ query: string; page: number }> = [];
    callNative.mockImplementation(async (method: string, args?: { query?: string; page?: number }) => {
      if (method === "catalog.search") {
        pages.push({ query: args?.query ?? "", page: args?.page ?? 0 });
        return { items: [{ id: `page-${args?.page}`, provider: "fixture", title: `Page ${args?.page}`, cover: "", score: 0, year: 0, format: "" }], page: args?.page, hasNext: args?.page === 1, warnings: [] };
      }
      if (method === "system.health") return { ready: true, goVersion: "go-test", contractVersion: 1 };
      if (method === "settings.get") return defaults;
      if (method === "accounts.profiles") return [];
      if (method === "catalog.discover") return { trending: [], seasonal: [], warning: "" };
      return defaults;
    });
    render(<App />);
    fireEvent.change(screen.getByRole("searchbox", { name: "Buscar anime" }), { target: { value: "page test" } });
    fireEvent.click(screen.getByRole("button", { name: "Buscar" }));
    expect(await screen.findByText("Page 1")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Próxima página" }));
    expect(await screen.findByText("Page 2")).toBeTruthy();
    expect(pages).toEqual([{ query: "page test", page: 1 }, { query: "page test", page: 2 }]);
  });

  it("cancels replaced search and ignores its late response", async () => {
    const pending: Array<{ query: string; resolve: (value: unknown) => void; signal?: AbortSignal }> = [];
    callNative.mockImplementation((method: string, args?: { query?: string }, options?: { signal?: AbortSignal }) => {
      if (method === "catalog.search") return new Promise((resolve) => pending.push({ query: args?.query ?? "", resolve, signal: options?.signal }));
      if (method === "system.health") return Promise.resolve({ ready: true, goVersion: "go-test", contractVersion: 1 });
      if (method === "accounts.profiles") return Promise.resolve([]);
      if (method === "catalog.discover") return Promise.resolve({ trending: [], seasonal: [], warning: "" });
      return Promise.resolve(defaults);
    });
    render(<App />);
    const input = screen.getByRole("searchbox", { name: "Buscar anime" });
    fireEvent.change(input, { target: { value: "old query" } });
    fireEvent.click(screen.getByRole("button", { name: "Buscar" }));
    await waitFor(() => expect(pending).toHaveLength(1));
    fireEvent.change(input, { target: { value: "new query" } });
    fireEvent.click(screen.getByRole("button", { name: "Buscar" }));
    await waitFor(() => expect(pending).toHaveLength(2));
    expect(pending[0].signal?.aborted).toBe(true);
    pending[1].resolve({ items: [{ id: "new", title: "New result", cover: "", score: 0, year: 0, format: "" }], page: 1, hasNext: false, warnings: [] });
    expect(await screen.findByText("New result")).toBeTruthy();
    pending[0].resolve({ items: [{ id: "old", title: "Old result", cover: "", score: 0, year: 0, format: "" }], page: 1, hasNext: false, warnings: [] });
    await waitFor(() => expect(screen.queryByText("Old result")).toBeNull());
  });
});

describe("responsive catalog layout", () => {
  it("keeps the horizontal shelves inside a shrinkable viewport column", () => {
    const css = readFileSync(resolve(process.cwd(), "src/style.css"), "utf8");
    const shell = css.match(/\.mobile-shell\s*\{([^}]*)\}/)?.[1] ?? "";
    const shelves = css.match(/\.discovery-items\s*\{([^}]*)\}/)?.[1] ?? "";
    const root = css.match(/html,\s*body,\s*#root\s*\{([^}]*)\}/)?.[1] ?? "";
    const accounts = css.match(/\.account-row\s*\{([^}]*)\}/)?.[1] ?? "";
    const viewSections = css.match(/\.library-view,\s*\.history-view\s*\{([^}]*)\}/)?.[1] ?? "";
    expect(shell).toMatch(/width\s*:\s*auto/);
    expect(root).toMatch(/min-width\s*:\s*0/);
    expect(shell).toMatch(/grid-template-columns\s*:\s*minmax\(0,\s*1fr\)/);
    expect(shell).toMatch(/min-width\s*:\s*0/);
    expect(shelves).toMatch(/min-width\s*:\s*0/);
    expect(shelves).toMatch(/overflow-x\s*:\s*auto/);
    expect(accounts).toMatch(/grid-template-columns\s*:\s*minmax\(0,\s*1fr\)/);
    expect(accounts).toMatch(/min-width\s*:\s*0/);
    expect(viewSections).toMatch(/scroll-margin-top\s*:\s*78px/);
  });
});

describe("mobile library and history navigation", () => {
  afterEach(cleanup);
  it("loads the saved library and explicit empty history without fabricating progress", async () => {
    callNative.mockImplementation(async (method: string) => {
      if (method === "system.health") return { ready: true, goVersion: "go-test", contractVersion: 1 };
      if (method === "settings.get") return defaults;
      if (method === "accounts.profiles") return [];
      if (method === "catalog.discover") return { trending: [], seasonal: [], warning: "" };
      if (method === "library.get") return [{ id: "saved-1", provider: "animefire", title: "Saved fixture", cover: "", score: 0, year: 0, format: "" }];
      if (method === "history.get") return [];
      return defaults;
    });
    render(<App />);
    fireEvent.click(await screen.findByRole("button", { name: "Minha Lista" }));
    expect(await screen.findByRole("heading", { name: "Minha Lista" })).toBeTruthy();
    expect(screen.getByText("Saved fixture")).toBeTruthy();
    expect(callNative).toHaveBeenCalledWith("library.get", {});
    fireEvent.click(screen.getByRole("button", { name: "Histórico" }));
    expect(await screen.findByText("Seu histórico está vazio neste aparelho." )).toBeTruthy();
    expect(screen.getByText("O histórico será criado quando a reprodução Android estiver integrada." )).toBeTruthy();
    expect(callNative).toHaveBeenCalledWith("history.get", {});
  });

  it("adds and removes a favorite from details and refreshes Minha Lista", async () => {
    const favorite = { id: "saved-1", provider: "animefire", title: "Saved fixture", cover: "", score: 0, year: 0, format: "" };
    let saved: typeof favorite[] = [];
    callNative.mockImplementation(async (method: string, args?: { anime?: typeof favorite; enabled?: boolean; query?: string; page?: number }) => {
      if (method === "system.health") return { ready: true, goVersion: "go-test", contractVersion: 1 };
      if (method === "settings.get") return defaults;
      if (method === "accounts.profiles") return [];
      if (method === "catalog.discover") return { trending: [favorite], seasonal: [], warning: "" };
      if (method === "library.get") return saved;
      if (method === "history.get") return [];
      if (method === "library.favorite") {
        saved = args?.enabled ? [args.anime ?? favorite] : [];
        return saved;
      }
      if (method === "catalog.details") return { anime: favorite, episodes: [] };
      return defaults;
    });
    render(<App />);
    fireEvent.click(await screen.findByRole("button", { name: "Ver detalhes: Saved fixture" }));
    const add = await screen.findByRole("button", { name: "Adicionar à Minha Lista" });
    fireEvent.click(add);
    expect(await screen.findByRole("button", { name: "Remover da Minha Lista" })).toBeTruthy();
    expect(callNative).toHaveBeenCalledWith("library.favorite", { anime: expect.objectContaining({ id: "saved-1", provider: "animefire" }), enabled: true });
    fireEvent.click(screen.getByRole("button", { name: "Minha Lista" }));
    expect(await screen.findByText("Saved fixture")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Histórico" }));
    fireEvent.click(screen.getByRole("button", { name: "Minha Lista" }));
    fireEvent.click(screen.getByRole("button", { name: "Ver detalhes: Saved fixture" }));
    fireEvent.click(await screen.findByRole("button", { name: "Remover da Minha Lista" }));
    expect(callNative).toHaveBeenCalledWith("library.favorite", { anime: expect.objectContaining({ id: "saved-1" }), enabled: false });
  });

  it("scrolls the selected main view into the viewport after navigating from details", async () => {
    const scrollIntoView = vi.fn();
    Object.defineProperty(HTMLElement.prototype, "scrollIntoView", { configurable: true, value: scrollIntoView });
    const favorite = { id: "saved-1", provider: "animefire", title: "Saved fixture", cover: "", score: 0, year: 0, format: "" };
    callNative.mockImplementation(async (method: string) => {
      if (method === "system.health") return { ready: true, goVersion: "go-test", contractVersion: 1 };
      if (method === "settings.get") return defaults;
      if (method === "accounts.profiles") return [];
      if (method === "catalog.discover") return { trending: [favorite], seasonal: [], warning: "" };
      if (method === "library.get" || method === "history.get") return [];
      if (method === "catalog.details") return { anime: favorite, episodes: [] };
      return defaults;
    });
    render(<App />);
    fireEvent.click(await screen.findByRole("button", { name: "Ver detalhes: Saved fixture" }));
    await screen.findByRole("heading", { name: "Detalhes de Saved fixture" });
    scrollIntoView.mockClear();
    fireEvent.click(screen.getByRole("button", { name: "Minha Lista" }));
    await waitFor(() => expect(scrollIntoView).toHaveBeenCalledWith({ behavior: "instant", block: "start" }));
    expect(screen.getByRole("heading", { name: "Minha Lista" })).toBeTruthy();
  });

  it("removes only the selected history entry without offering playback resume", async () => {
    let history = [{ key: "animefire:a1", anime: { id: "a1", provider: "animefire", title: "History fixture" }, episode: { id: "e1", provider: "animefire", number: 1, title: "Episode 1" }, position: 125, updated: 10 }];
    callNative.mockImplementation(async (method: string, args?: { key?: string }) => {
      if (method === "system.health") return { ready: true, goVersion: "go-test", contractVersion: 1 };
      if (method === "settings.get") return defaults;
      if (method === "accounts.profiles") return [];
      if (method === "catalog.discover") return { trending: [], seasonal: [], warning: "" };
      if (method === "library.get") return [];
      if (method === "history.get") return history;
      if (method === "history.remove") { history = history.filter((item) => item.key !== args?.key); return history; }
      return defaults;
    });
    render(<App />);
    fireEvent.click(await screen.findByRole("button", { name: "Histórico" }));
    expect(await screen.findByText("History fixture" )).toBeTruthy();
    expect(screen.getByText("Episódio 1 · posição salva em 2:05" )).toBeTruthy();
    expect(screen.queryByRole("button", { name: /Retomar|Reproduzir/ })).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Remover History fixture do histórico" }));
    expect(await screen.findByText("Seu histórico está vazio neste aparelho.")).toBeTruthy();
    expect(callNative).toHaveBeenCalledWith("history.remove", { key: "animefire:a1" });
  });
});
