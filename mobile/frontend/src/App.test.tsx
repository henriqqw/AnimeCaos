// @vitest-environment jsdom
import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

const { callNative, subscribeNativeEvents } = vi.hoisted(() => ({
  callNative: vi.fn(),
  subscribeNativeEvents: vi.fn(),
}));
vi.mock("./bridge", () => ({ callNative, subscribeNativeEvents }));

import App from "./App";
import type { NativeEvent } from "./bridge";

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

const anilistAnime = {
  id: "anilist:1",
  provider: "anilist",
  title: "Fixture Anime",
  cover: "https://fixture.invalid/cover.jpg",
  banner: "https://fixture.invalid/banner.jpg",
  description: "Uma sinopse de teste.",
  score: 8.3,
  year: 2026,
  format: "TV",
  episodeCount: 12,
};

const providerAnime = {
  id: "provider:1",
  provider: "animefire",
  title: "Fixture Anime",
  cover: "https://fixture.invalid/cover.jpg",
  description: "Uma sinopse de teste.",
  audio: "Legendado",
};

const episodeOne = { id: "ep-1", animeId: "provider:1", provider: "animefire", title: "Episódio um", number: 1, season: 1, audio: "legendado" };
const episodeTwo = { id: "ep-2", animeId: "provider:1", provider: "animefire", title: "Episódio dois", number: 2, season: 1, audio: "legendado" };
const episodeThree = { id: "ep-3", animeId: "provider:1", provider: "animefire", title: "Episódio três", number: 3, season: 1, audio: "legendado" };

const catalogAnimeTwo = {
  id: "77",
  provider: "anilist",
  title: "Segundo Catálogo",
  cover: "https://fixture.invalid/cover2.jpg",
  year: 2001,
  format: "TV",
  episodeCount: 12,
};

const mangaFixture = {
  id: "mg-1",
  title: "Manga Fixture",
  description: "Sinopse do mangá de teste.",
  cover: "https://fixture.invalid/manga.jpg",
  status: "ongoing",
  languages: ["pt-br"],
};

const chapterOne = { id: "chap-1", title: "O começo", number: "1", volume: "1", language: "pt-br", pages: 2, group: "Scan" };
const chapterTwo = { id: "chap-2", title: "O encontro", number: "2", volume: "1", language: "pt-br", pages: 3, group: "Scan" };

type Handlers = Record<string, (args: any) => unknown>;

let events: Array<(event: NativeEvent) => void> = [];
let historyFixture: any[] = [];

function installApi(overrides: Handlers = {}) {
  const base: Handlers = {
    "system.health": () => ({ ready: true, goVersion: "go-test", contractVersion: 1 }),
    "settings.get": () => defaults,
    "settings.save": (args) => args,
    "accounts.profiles": () => ["anilist", "mal", "discord"].map((provider) => ({ provider, connected: false })),
    "accounts.login": (args) => ["anilist", "mal", "discord"].map((provider) => ({ provider, connected: provider === args.provider, name: provider === args.provider ? "fixture-user" : undefined })),
    "accounts.logout": () => ["anilist", "mal", "discord"].map((provider) => ({ provider, connected: false })),
    "library.get": () => [],
    "library.favorite": (args) => (args.enabled ? [args.anime] : []),
    "history.get": () => historyFixture,
    "history.remove": () => [],
    "manga.progress.get": () => [],
    "catalog.discover": () => ({ trending: [anilistAnime], seasonal: [], warning: "" }),
    "catalog.browse": (args) => ({
      items: args.page === 1 ? [anilistAnime] : [catalogAnimeTwo],
      page: args.page,
      perPage: 30,
      total: 60,
      hasNext: args.page === 1,
      lastPage: 2,
      sort: args.sort || "az",
    }),
    "catalog.search": (args) => ({ items: [providerAnime], page: args.page, hasNext: args.page < 2, warnings: ["A disponibilidade dos episódios não foi validada no Android."] }),
    "catalog.details": () => ({ anime: providerAnime, episodes: [episodeOne, episodeTwo] }),
    "player.prepare": () => ({ session: "s-1", audio: "legendado", kind: "hls", quality: "1080p", selectedSource: "animefire", startPosition: 0, resume: false, nextEpisode: true }),
    "download.list": () => [],
    "download.enqueue": (args) => (args.episodes || []).map((episode: any) => ({
      key: `${episode.provider}:${episode.id}`,
      anime: args.anime,
      episode,
      audio: args.audio,
      status: "queued",
      progress: 0,
      bytesDownloaded: 0,
      totalBytes: 0,
      createdAt: 1,
      updatedAt: 1,
    })),
    "download.remove": () => [],
    "manga.discover": () => ({ featured: [], popular: [mangaFixture], recentlyUpdated: [], publishing: [], categories: [{ id: "cat-1", name: "Ação" }], warning: "" }),
    "manga.chapters": () => [chapterOne, chapterTwo],
    "manga.pages": () => [{ index: 0, url: "https://appassets.androidplatform.net/manga/chap-1/0" }, { index: 1, url: "https://appassets.androidplatform.net/manga/chap-1/1" }],
    "manga.progress.save": (args) => [{ manga: args.manga, chapter: args.chapter, page: args.page, updated: 123 }],
    "manga.category": () => [mangaFixture],
    "system.clearCache": () => ({ cleared: true }),
  };
  const table = { ...base, ...overrides };
  callNative.mockImplementation(async (method: string, args?: any) => {
    const handler = table[method];
    if (!handler) throw new Error(`Chamada não mockada: ${method}`);
    return handler(args);
  });
}

beforeEach(() => {
  events = [];
  historyFixture = [];
  callNative.mockReset();
  subscribeNativeEvents.mockReset();
  subscribeNativeEvents.mockImplementation((listener: (event: NativeEvent) => void) => {
    events.push(listener);
    return () => { events = events.filter((item) => item !== listener); };
  });
  installApi();
});

afterEach(() => {
  cleanup();
  document.documentElement.dataset.theme = "";
});

function emitNativeEvent(name: string, data: unknown = {}) {
  events.forEach((listener) => listener({ version: 1, sequence: Date.now(), name, data }));
}

describe("AnimeCaos shell", () => {
  it("carrega o catálogo na tela inicial com navegação inferior", async () => {
    render(<App />);
    expect(await screen.findByRole("heading", { name: "Fixture Anime" })).toBeTruthy();
    expect(screen.getByRole("region", { name: "Destaque: Fixture Anime" })).toBeTruthy();
    expect(screen.getByRole("heading", { name: "Em alta" })).toBeTruthy();
    const nav = screen.getByRole("navigation", { name: "Navegação principal" });
    for (const label of ["Início", "Catálogo", "Busca", "Mangás", "Biblioteca", "Ajustes"]) {
      expect(within(nav).getByRole("button", { name: label })).toBeTruthy();
    }
    const brand = screen.getByLabelText("AnimeCaos");
    expect(brand.textContent).toBe("AAnimeCaos");
    expect(brand.textContent).not.toContain("Edition Mobile");
  });

  it("navega o catálogo completo, filtra, carrega mais páginas e abre detalhes", async () => {
    const calls: Array<Record<string, unknown>> = [];
    installApi({
      "catalog.browse": (args) => {
        calls.push(args);
        return {
          items: args.page === 1 ? [anilistAnime] : [catalogAnimeTwo],
          page: args.page,
          perPage: 30,
          total: 60,
          hasNext: args.page === 1,
          lastPage: 2,
          sort: args.sort || "az",
        };
      },
    });
    render(<App />);
    await screen.findByRole("heading", { name: "Fixture Anime" });
    fireEvent.click(screen.getByRole("button", { name: "Catálogo" }));
    const region = await screen.findByRole("region", { name: "Catálogo de animes" });
    expect(await within(region).findByRole("heading", { name: "Todos os animes" })).toBeTruthy();
    expect(within(region).getByRole("button", { name: "Ver detalhes de Fixture Anime" })).toBeTruthy();
    expect(calls[0]).toEqual({ page: 1, sort: "az" });
    expect(within(region).getByText(/5\.000 títulos/)).toBeTruthy();

    fireEvent.click(within(region).getByRole("button", { name: "Carregar mais títulos" }));
    expect(await within(region).findByRole("button", { name: "Ver detalhes de Segundo Catálogo" })).toBeTruthy();
    expect(calls[1]).toEqual({ page: 2, sort: "az" });
    expect(within(region).queryByRole("button", { name: "Carregar mais títulos" })).toBeNull();

    fireEvent.click(within(region).getByRole("button", { name: "Filme" }));
    await waitFor(() => expect(calls.some((args) => args.format === "MOVIE" && args.page === 1)).toBe(true));
    expect(within(region).getByRole("button", { name: "Limpar filtros" })).toBeTruthy();
    fireEvent.change(within(region).getByRole("combobox", { name: "Status" }), { target: { value: "FINISHED" } });
    await waitFor(() => expect(calls.some((args) => args.format === "MOVIE" && args.status === "FINISHED")).toBe(true));
    fireEvent.change(within(region).getByRole("combobox", { name: "Ano" }), { target: { value: "2024" } });
    await waitFor(() => expect(calls.some((args) => args.year === 2024 && args.status === "FINISHED")).toBe(true));
    fireEvent.change(within(region).getByRole("combobox", { name: "Gênero" }), { target: { value: "Action" } });
    await waitFor(() => expect(calls.some((args) => args.genre === "Action" && args.year === 2024)).toBe(true));

    fireEvent.change(within(region).getByRole("searchbox", { name: "Buscar no catálogo" }), { target: { value: "naruto" } });
    fireEvent.click(within(region).getByRole("button", { name: "Buscar" }));
    await waitFor(() => expect(calls.some((args) => args.query === "naruto" && args.sort === "relevance" && args.page === 1)).toBe(true));
    expect(within(region).queryByRole("button", { name: "A–Z" })).toBeNull();
    expect(await within(region).findByRole("heading", { name: /Resultados para/ })).toBeTruthy();

    fireEvent.click(within(region).getByRole("button", { name: "Limpar filtros" }));
    await waitFor(() => expect(calls.some((args) => args.query === undefined && args.sort === "az" && args.page === 1 && args.year === undefined)).toBe(true));
    fireEvent.click(await within(region).findByRole("button", { name: "Ver detalhes de Fixture Anime" }));
    const dialog = await screen.findByRole("dialog", { name: "Detalhes de Fixture Anime" });
    expect(dialog).toBeTruthy();
    await waitFor(() => expect(callNative).toHaveBeenCalledWith("catalog.details", { anime: anilistAnime }, expect.anything()));
  });

  it("mostra erro do catálogo e permite tentar novamente", async () => {
    let attempts = 0;
    installApi({
      "catalog.browse": (args) => {
        attempts += 1;
        if (attempts === 1) throw new Error("AniList indisponível");
        return { items: [anilistAnime], page: 1, perPage: 30, total: 1, hasNext: false, lastPage: 1, sort: args.sort || "az" };
      },
    });
    render(<App />);
    await screen.findByRole("heading", { name: "Fixture Anime" });
    fireEvent.click(screen.getByRole("button", { name: "Catálogo" }));
    const region = await screen.findByRole("region", { name: "Catálogo de animes" });
    expect(await within(region).findByText("AniList indisponível")).toBeTruthy();
    fireEvent.click(within(region).getByRole("button", { name: "Tentar novamente" }));
    expect(await within(region).findByRole("button", { name: "Ver detalhes de Fixture Anime" })).toBeTruthy();
    expect(attempts).toBe(2);
  });

  it("não repete sozinho a página que falhou no catálogo e só tenta de novo pelo usuário", async () => {
    const calls: Array<Record<string, unknown>> = [];
    let failPageTwo = true;
    installApi({
      "catalog.browse": (args) => {
        calls.push(args);
        if (args.page === 1) {
          return { items: [anilistAnime], page: 1, perPage: 30, total: 60, hasNext: true, lastPage: 2, sort: args.sort || "az" };
        }
        if (failPageTwo) throw new Error("Página 2 indisponível");
        return { items: [catalogAnimeTwo], page: 2, perPage: 30, total: 60, hasNext: false, lastPage: 2, sort: args.sort || "az" };
      },
    });
    const timers = new Set<number>();
    class VisibleIntersectionObserver {
      private elements = new Set<Element>();
      private callback: IntersectionObserverCallback;
      constructor(callback: IntersectionObserverCallback) {
        this.callback = callback;
      }
      observe(element: Element) {
        this.elements.add(element);
        const timer = window.setTimeout(() => {
          timers.delete(timer);
          if (!this.elements.has(element)) return;
          this.callback(
            [{ isIntersecting: true, target: element } as IntersectionObserverEntry],
            this as unknown as IntersectionObserver,
          );
        }, 0);
        timers.add(timer);
      }
      unobserve(element: Element) { this.elements.delete(element); }
      disconnect() { this.elements.clear(); }
      takeRecords() { return []; }
    }
    vi.stubGlobal("IntersectionObserver", VisibleIntersectionObserver);
    try {
      render(<App />);
      await screen.findByRole("heading", { name: "Fixture Anime" });
      fireEvent.click(screen.getByRole("button", { name: "Catálogo" }));
      const region = await screen.findByRole("region", { name: "Catálogo de animes" });
      expect(await within(region).findByText("Página 2 indisponível")).toBeTruthy();
      const pageTwoCalls = () => calls.filter((args) => args.page === 2).length;
      expect(pageTwoCalls()).toBe(1);
      await new Promise((resolve) => window.setTimeout(resolve, 80));
      expect(pageTwoCalls()).toBe(1);

      failPageTwo = false;
      fireEvent.click(within(region).getByRole("button", { name: "Tentar novamente" }));
      expect(await within(region).findByRole("button", { name: "Ver detalhes de Segundo Catálogo" })).toBeTruthy();
      expect(pageTwoCalls()).toBe(2);
    } finally {
      timers.forEach((timer) => window.clearTimeout(timer));
      vi.unstubAllGlobals();
    }
  });

  it("fecha os detalhes do anime pelo Voltar do Android usando o histórico da WebView", async () => {
    window.history.replaceState(null, "");
    render(<App />);
    await screen.findByRole("heading", { name: "Fixture Anime" });
    fireEvent.click(screen.getByRole("button", { name: "Ver episódios" }));
    expect(await screen.findByRole("dialog", { name: "Detalhes de Fixture Anime" })).toBeTruthy();
    window.history.back();
    await waitFor(() => expect(screen.queryByRole("dialog", { name: "Detalhes de Fixture Anime" })).toBeNull());
  });

  it("mantém o histórico sincronizado ao fechar os detalhes pelo botão Voltar", async () => {
    window.history.replaceState(null, "");
    render(<App />);
    await screen.findByRole("heading", { name: "Fixture Anime" });
    fireEvent.click(screen.getByRole("button", { name: "Ver episódios" }));
    const dialog = await screen.findByRole("dialog", { name: "Detalhes de Fixture Anime" });
    fireEvent.click(within(dialog).getByRole("button", { name: "Voltar" }));
    await waitFor(() => expect(screen.queryByRole("dialog", { name: "Detalhes de Fixture Anime" })).toBeNull());
    expect(window.history.state).toBeNull();
  });

  it("busca animes, abre detalhes e prepara o episódio para o player nativo", async () => {
    render(<App />);
    await screen.findByRole("heading", { name: "Fixture Anime" });
    fireEvent.click(screen.getByRole("button", { name: "Busca" }));
    fireEvent.change(screen.getByRole("searchbox", { name: "Buscar anime" }), { target: { value: "fixture" } });
    fireEvent.click(screen.getByRole("button", { name: "Buscar" }));
    expect(await screen.findByRole("heading", { name: /Resultados para/ })).toBeTruthy();
    expect(screen.queryByText(/disponibilidade dos episódios não foi validada/)).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Ver detalhes de Fixture Anime" }));

    const dialog = await screen.findByRole("dialog", { name: "Detalhes de Fixture Anime" });
    expect(await within(dialog).findByRole("button", { name: "Reproduzir episódio 1: Episódio um" })).toBeTruthy();
    expect(within(dialog).getByRole("button", { name: "Reproduzir episódio 2: Episódio dois" })).toBeTruthy();
    expect(within(dialog).getByRole("button", { name: "Minha Lista" })).toBeTruthy();

    fireEvent.click(within(dialog).getByRole("button", { name: "Reproduzir episódio 1: Episódio um" }));
    await waitFor(() => expect(callNative).toHaveBeenCalledWith("player.prepare", expect.objectContaining({
      anime: providerAnime,
      episode: episodeOne,
      audio: "legendado",
    }), expect.anything()));
    expect(await screen.findByText(/Abrindo episódio 1 · Legendado · 1080p · AnimeFire/)).toBeTruthy();
  });

  it("mostra erros de preparação sem sair dos detalhes", async () => {
    installApi({ "player.prepare": () => { throw new Error("nenhuma fonte de vídeo disponível para este episódio"); } });
    render(<App />);
    await screen.findByRole("heading", { name: "Fixture Anime" });
    fireEvent.click(screen.getByRole("button", { name: "Ver episódios" }));
    const dialog = await screen.findByRole("dialog", { name: "Detalhes de Fixture Anime" });
    const episode = await within(dialog).findByRole("button", { name: "Reproduzir episódio 1: Episódio um" });
    fireEvent.click(episode);
    expect(await within(dialog).findByRole("alert")).toBeTruthy();
    expect(within(dialog).getByRole("alert").textContent).toContain("nenhuma fonte de vídeo disponível");
  });

  it("adiciona e remove o anime da Minha Lista", async () => {
    render(<App />);
    await screen.findByRole("heading", { name: "Fixture Anime" });
    fireEvent.click(screen.getByRole("button", { name: "Ver episódios" }));
    const dialog = await screen.findByRole("dialog", { name: "Detalhes de Fixture Anime" });
    fireEvent.click(within(dialog).getByRole("button", { name: "Minha Lista" }));
    await waitFor(() => expect(callNative).toHaveBeenCalledWith("library.favorite", { anime: providerAnime, enabled: true }));
    expect(await within(dialog).findByRole("button", { name: "Na Minha Lista" })).toBeTruthy();
  });

  it("continua do histórico e atualiza a lista quando o player salva progresso", async () => {
    historyFixture = [{
      key: "animefire:provider:1",
      anime: providerAnime,
      episode: episodeThree,
      position: 600,
      duration: 1440,
      progress: 42,
      completed: false,
      updated: 100,
    }];
    render(<App />);
    expect(await screen.findByRole("button", { name: "Continuar Fixture Anime episódio 3" })).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Biblioteca" }));
    fireEvent.click(screen.getByRole("tab", { name: "Histórico" }));
    const historyPanel = screen.getByRole("tabpanel", { name: "Histórico de animes" });
    expect(within(historyPanel).getByText("Ep. 3 · 10:00 de 24:00")).toBeTruthy();
    fireEvent.click(within(historyPanel).getByRole("button", { name: "Continuar" }));
    await waitFor(() => expect(callNative).toHaveBeenCalledWith("player.prepare", expect.objectContaining({
      anime: providerAnime,
      episode: episodeThree,
    }), expect.anything()));

    historyFixture = [{ ...historyFixture[0], position: 1440, progress: 100, completed: true, updated: 101 }];
    emitNativeEvent("history.changed", { episodeId: "ep-3", completed: true });
    expect(await within(historyPanel).findByText("Ep. 3 concluído")).toBeTruthy();
    expect(within(historyPanel).getByRole("button", { name: "Assistir novamente" })).toBeTruthy();
  });

  it("remove um item do histórico", async () => {
    historyFixture = [{ key: "animefire:provider:1", anime: providerAnime, episode: episodeThree, position: 600, duration: 1440, progress: 42, completed: false, updated: 100 }];
    installApi({ "history.remove": () => [] });
    render(<App />);
    await screen.findByRole("heading", { name: "Fixture Anime" });
    fireEvent.click(screen.getByRole("button", { name: "Biblioteca" }));
    fireEvent.click(screen.getByRole("tab", { name: "Histórico" }));
    fireEvent.click(await screen.findByRole("button", { name: "Remover Fixture Anime do histórico" }));
    await waitFor(() => expect(callNative).toHaveBeenCalledWith("history.remove", { key: "animefire:provider:1" }));
  });

  it("salva tema, áudio e autoplay em Ajustes e aplica o tema", async () => {
    render(<App />);
    await screen.findByRole("heading", { name: "Fixture Anime" });
    fireEvent.click(screen.getByRole("button", { name: "Ajustes" }));
    fireEvent.click(await screen.findByRole("button", { name: "Dublado" }));
    await waitFor(() => expect(callNative).toHaveBeenCalledWith("settings.save", { ...defaults, audio: "dublado" }));
    fireEvent.click(screen.getByRole("button", { name: "Claro" }));
    await waitFor(() => expect(callNative).toHaveBeenCalledWith("settings.save", { ...defaults, audio: "dublado", theme: "light" }));
    expect(document.documentElement.dataset.theme).toBe("light");
    fireEvent.click(screen.getByRole("checkbox", { name: "Reproduzir próximo episódio automaticamente" }));
    await waitFor(() => expect(callNative).toHaveBeenCalledWith("settings.save", { ...defaults, audio: "dublado", theme: "light", autoplay: false }));
  });

  it("mostra erro ao salvar configurações e permite tentar novamente", async () => {
    installApi({ "settings.save": (args) => { if (args.theme === "dark") throw new Error("Banco indisponível"); return args; } });
    render(<App />);
    await screen.findByRole("heading", { name: "Fixture Anime" });
    fireEvent.click(screen.getByRole("button", { name: "Ajustes" }));
    fireEvent.click(await screen.findByRole("button", { name: "Escuro" }));
    expect((await screen.findByRole("alert")).textContent).toContain("Banco indisponível");
    fireEvent.click(screen.getByRole("button", { name: "Tentar salvar novamente" }));
    await waitFor(() => expect(callNative.mock.calls.filter(([method]) => method === "settings.save")).toHaveLength(2));
  });

  it("conecta contas suportadas e mantém MAL desabilitado", async () => {
    render(<App />);
    await screen.findByRole("heading", { name: "Fixture Anime" });
    fireEvent.click(screen.getByRole("button", { name: "Ajustes" }));
    const accounts = await screen.findByRole("region", { name: "Contas" });
    fireEvent.click(within(accounts).getAllByRole("button", { name: "Conectar" })[0]);
    expect(await within(accounts).findByText("Conectado como fixture-user")).toBeTruthy();
    expect(callNative).toHaveBeenCalledWith("accounts.login", { provider: "anilist" });
    expect(within(accounts).getByRole("button", { name: "Configurar MyAnimeList" })).toHaveProperty("disabled", true);
  });

  it("explora mangás, abre capítulos no leitor e registra o progresso inicial", async () => {
    render(<App />);
    await screen.findByRole("heading", { name: "Fixture Anime" });
    fireEvent.click(screen.getByRole("button", { name: "Mangás" }));
    expect(await screen.findByRole("heading", { name: "Populares" })).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Ver capítulos de Manga Fixture" }));

    const mangaDialog = await screen.findByRole("dialog", { name: "Detalhes de Manga Fixture" });
    const chapter = await within(mangaDialog).findByRole("button", { name: /O começo/ });
    fireEvent.click(chapter);
    expect(await screen.findByRole("dialog", { name: "Leitor de Manga Fixture" })).toBeTruthy();
    await waitFor(() => expect(callNative).toHaveBeenCalledWith("manga.pages", { chapterId: "chap-1" }, expect.anything()));
    await waitFor(() => expect(callNative).toHaveBeenCalledWith("manga.progress.save", { manga: mangaFixture, chapter: chapterOne, page: 0 }));
    expect(await screen.findByRole("img", { name: "Página 1" })).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Fechar leitor" }));
    await waitFor(() => expect(screen.queryByRole("dialog", { name: "Leitor de Manga Fixture" })).toBeNull());
  });

  it("Voltar fecha primeiro o leitor e depois os detalhes do mangá pelo histórico", async () => {
    window.history.replaceState(null, "");
    render(<App />);
    await screen.findByRole("heading", { name: "Fixture Anime" });
    fireEvent.click(screen.getByRole("button", { name: "Mangás" }));
    expect(await screen.findByRole("heading", { name: "Populares" })).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Ver capítulos de Manga Fixture" }));
    const mangaDialog = await screen.findByRole("dialog", { name: "Detalhes de Manga Fixture" });
    fireEvent.click(await within(mangaDialog).findByRole("button", { name: /O começo/ }));
    expect(await screen.findByRole("dialog", { name: "Leitor de Manga Fixture" })).toBeTruthy();

    window.history.back();
    await waitFor(() => expect(screen.queryByRole("dialog", { name: "Leitor de Manga Fixture" })).toBeNull());
    expect(screen.getByRole("dialog", { name: "Detalhes de Manga Fixture" })).toBeTruthy();

    window.history.back();
    await waitFor(() => expect(screen.queryByRole("dialog", { name: "Detalhes de Manga Fixture" })).toBeNull());
    expect(window.history.state).toBeNull();
  });

  it("enfileira download de um episódio, de uma temporada e de todos os episódios", async () => {
    const seasonTwoEpisode = { id: "ep-4", animeId: "provider:1", provider: "animefire", title: "Episódio extra", number: 1, season: 2, audio: "legendado" };
    const enqueued: any[] = [];
    installApi({
      "catalog.details": () => ({ anime: providerAnime, episodes: [episodeOne, episodeTwo, seasonTwoEpisode] }),
      "download.enqueue": (args) => {
        enqueued.push(args);
        return args.episodes.map((episode: any) => ({
          key: `${episode.provider}:${episode.id}`,
          anime: args.anime,
          episode,
          audio: args.audio,
          status: "queued",
          progress: 0,
          bytesDownloaded: 0,
          totalBytes: 0,
          createdAt: 1,
          updatedAt: 1,
        }));
      },
    });
    render(<App />);
    await screen.findByRole("heading", { name: "Fixture Anime" });
    fireEvent.click(screen.getByRole("button", { name: "Ver episódios" }));
    const dialog = await screen.findByRole("dialog", { name: "Detalhes de Fixture Anime" });

    fireEvent.click(await within(dialog).findByRole("button", { name: "Baixar episódio 1 para assistir offline" }));
    await waitFor(() => expect(enqueued).toHaveLength(1));
    expect(enqueued[0]).toEqual({ anime: providerAnime, episodes: [episodeOne], audio: "legendado" });
    expect(await screen.findByText(/1 episódio adicionado à fila de downloads offline/)).toBeTruthy();
    expect(within(dialog).getByRole("button", { name: "Cancelar download do episódio 1" })).toBeTruthy();

    fireEvent.click(within(dialog).getByRole("tab", { name: "Temporada 2" }));
    fireEvent.click(within(dialog).getByRole("button", { name: "Baixar temporada 2 (1)" }));
    await waitFor(() => expect(enqueued).toHaveLength(2));
    expect(enqueued[1].episodes).toEqual([seasonTwoEpisode]);

    fireEvent.click(within(dialog).getByRole("button", { name: "Baixar todos (3)" }));
    await waitFor(() => expect(enqueued).toHaveLength(3));
    expect(enqueued[2].episodes).toEqual([episodeOne, episodeTwo, seasonTwoEpisode]);
  });

  it("mostra downloads na biblioteca e assiste ao episódio baixado offline", async () => {
    const completed = {
      key: "animefire:ep-1",
      anime: providerAnime,
      episode: episodeOne,
      audio: "legendado",
      status: "completed",
      progress: 100,
      bytesDownloaded: 1000,
      totalBytes: 1000,
      createdAt: 1,
      updatedAt: 2,
    };
    installApi({
      "download.list": () => [completed],
      "settings.get": () => ({ ...defaults, audio: "dublado" }),
      "player.prepare": () => ({ session: "s-offline", audio: "legendado", kind: "offline", startPosition: 0, resume: false, nextEpisode: false, offline: true, downloadKey: "animefire:ep-1" }),
    });
    render(<App />);
    await screen.findByRole("heading", { name: "Fixture Anime" });
    fireEvent.click(screen.getByRole("button", { name: "Biblioteca" }));
    fireEvent.click(screen.getByRole("tab", { name: "Downloads" }));
    const panel = await screen.findByRole("tabpanel", { name: "Downloads offline" });
    expect(await within(panel).findByText(/Ep\. 1 · Legendado · Disponível offline/)).toBeTruthy();

    fireEvent.click(within(panel).getByRole("button", { name: "Assistir offline" }));
    await waitFor(() => expect(callNative).toHaveBeenCalledWith("player.prepare", expect.objectContaining({
      anime: providerAnime,
      episode: episodeOne,
      audio: "legendado",
    }), expect.anything()));
    expect(await screen.findByText(/Abrindo episódio 1 · Offline · Legendado/)).toBeTruthy();
  });

  it("repete o download falho no áudio original do item", async () => {
    const failed = {
      key: "animefire:ep-1",
      anime: providerAnime,
      episode: episodeOne,
      audio: "dublado",
      status: "failed",
      progress: 0,
      bytesDownloaded: 0,
      totalBytes: 0,
      error: "fonte recusou a conexão",
      createdAt: 1,
      updatedAt: 2,
    };
    const enqueued: any[] = [];
    installApi({
      "download.list": () => [failed],
      "download.enqueue": (args) => {
        enqueued.push(args);
        return [{ ...failed, audio: args.audio, status: "queued", error: undefined }];
      },
    });
    render(<App />);
    await screen.findByRole("heading", { name: "Fixture Anime" });
    fireEvent.click(screen.getByRole("button", { name: "Biblioteca" }));
    fireEvent.click(screen.getByRole("tab", { name: "Downloads" }));
    const panel = await screen.findByRole("tabpanel", { name: "Downloads offline" });
    expect(await within(panel).findByText("fonte recusou a conexão")).toBeTruthy();
    expect(within(panel).getByText(/Ep\. 1 · Dublado · Download falhou/)).toBeTruthy();

    fireEvent.click(within(panel).getByRole("button", { name: "Tentar novamente" }));
    await waitFor(() => expect(enqueued).toHaveLength(1));
    expect(enqueued[0]).toEqual({ anime: providerAnime, episodes: [episodeOne], audio: "dublado" });
    expect(await screen.findByText(/1 episódio adicionado à fila de downloads offline/)).toBeTruthy();
  });

  it("atualiza progresso por evento nativo e remove um download", async () => {
    const downloading = {
      key: "animefire:ep-2",
      anime: providerAnime,
      episode: episodeTwo,
      audio: "legendado",
      status: "downloading",
      progress: 45,
      bytesDownloaded: 450,
      totalBytes: 1000,
      createdAt: 1,
      updatedAt: 2,
    };
    let current = [downloading];
    installApi({
      "download.list": () => current,
      "download.remove": (args) => {
        current = current.filter((item) => item.key !== args.key);
        return current;
      },
    });
    render(<App />);
    await screen.findByRole("heading", { name: "Fixture Anime" });
    fireEvent.click(screen.getByRole("button", { name: "Biblioteca" }));
    fireEvent.click(screen.getByRole("tab", { name: "Downloads" }));
    const panel = await screen.findByRole("tabpanel", { name: "Downloads offline" });
    expect(await within(panel).findByText(/Ep\. 2 · Legendado · Baixando 45%/)).toBeTruthy();

    current = [{ ...downloading, status: "completed", progress: 100, bytesDownloaded: 1000 }];
    emitNativeEvent("download.changed", { key: "animefire:ep-2", status: "completed" });
    expect(await within(panel).findByRole("button", { name: "Assistir offline" })).toBeTruthy();

    fireEvent.click(within(panel).getByRole("button", { name: "Remover download de Fixture Anime episódio 2" }));
    await waitFor(() => expect(callNative).toHaveBeenCalledWith("download.remove", { key: "animefire:ep-2" }));
    expect(await within(panel).findByText("Nenhum download ainda")).toBeTruthy();
  });

  it("resume a fila de downloads, mostra bytes e repete todos os falhos", async () => {
    const downloading = {
      key: "animefire:ep-2",
      anime: providerAnime,
      episode: episodeTwo,
      audio: "legendado",
      status: "downloading",
      progress: 40,
      bytesDownloaded: 40 * 1024,
      totalBytes: 100 * 1024,
      createdAt: 1,
      updatedAt: 2,
    };
    const completed = {
      key: "animefire:ep-1",
      anime: providerAnime,
      episode: episodeOne,
      audio: "legendado",
      status: "completed",
      progress: 100,
      bytesDownloaded: 1024 * 1024,
      totalBytes: 1024 * 1024,
      createdAt: 1,
      updatedAt: 2,
    };
    const queued = {
      key: "animefire:ep-3",
      anime: providerAnime,
      episode: episodeThree,
      audio: "legendado",
      status: "queued",
      progress: 0,
      bytesDownloaded: 0,
      totalBytes: 0,
      createdAt: 1,
      updatedAt: 2,
    };
    const failedOne = {
      key: "animefire:ep-4",
      anime: providerAnime,
      episode: { ...episodeOne, id: "ep-4", number: 4 },
      audio: "dublado",
      status: "failed",
      progress: 0,
      bytesDownloaded: 0,
      totalBytes: 0,
      error: "fonte recusou a conexão",
      createdAt: 1,
      updatedAt: 2,
    };
    const failedTwo = {
      key: "animefire:ep-5",
      anime: providerAnime,
      episode: { ...episodeOne, id: "ep-5", number: 5 },
      audio: "legendado",
      status: "failed",
      progress: 0,
      bytesDownloaded: 0,
      totalBytes: 0,
      error: "tempo esgotado",
      createdAt: 1,
      updatedAt: 2,
    };
    const enqueued: any[] = [];
    installApi({
      "download.list": () => [completed, downloading, queued, failedOne, failedTwo],
      "download.enqueue": (args) => {
        enqueued.push(args);
        return [{ ...failedOne, audio: args.audio, episode: args.episodes[0], status: "queued", error: undefined }];
      },
    });
    render(<App />);
    await screen.findByRole("heading", { name: "Fixture Anime" });
    fireEvent.click(screen.getByRole("button", { name: "Biblioteca" }));
    fireEvent.click(screen.getByRole("tab", { name: "Downloads" }));
    const panel = await screen.findByRole("tabpanel", { name: "Downloads offline" });
    const overview = await within(panel).findByRole("region", { name: "Resumo dos downloads" });
    expect(within(overview).getByText("5 episódios")).toBeTruthy();
    expect(within(overview).getByText(/1 baixando · 1 na fila · 1 offline · 2 com falha · .* usados/)).toBeTruthy();
    expect(within(overview).getByRole("progressbar", { name: "Progresso dos downloads ativos" }).getAttribute("aria-valuenow")).toBe("20");
    expect(within(panel).getByText("40 KB de 100 KB")).toBeTruthy();
    expect(within(panel).getByText("1 MB de 1 MB")).toBeTruthy();

    fireEvent.click(within(overview).getByRole("button", { name: "Repetir falhos (2)" }));
    await waitFor(() => expect(enqueued).toHaveLength(2));
    expect(enqueued[0]).toEqual({ anime: providerAnime, episodes: [failedOne.episode], audio: "dublado" });
    expect(enqueued[1]).toEqual({ anime: providerAnime, episodes: [failedTwo.episode], audio: "legendado" });
    expect(await screen.findByText(/2 downloads falhos adicionados de volta à fila/)).toBeTruthy();
  });

  it("busca mangás e limpa o cache de catálogo", async () => {
    installApi({ "manga.search": (args) => (args.query === "vazio" ? [] : [mangaFixture]) });
    render(<App />);
    await screen.findByRole("heading", { name: "Fixture Anime" });
    fireEvent.click(screen.getByRole("button", { name: "Mangás" }));
    await screen.findByRole("heading", { name: "Populares" });
    fireEvent.change(screen.getByRole("searchbox", { name: "Buscar mangá" }), { target: { value: "fixture" } });
    fireEvent.click(screen.getByRole("button", { name: "Buscar" }));
    expect(await screen.findByRole("heading", { name: "Resultados" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "Ver capítulos de Manga Fixture" })).toBeTruthy();

    fireEvent.click(screen.getByRole("button", { name: "Ajustes" }));
    fireEvent.click(await screen.findByRole("button", { name: "Limpar cache de catálogo" }));
    await waitFor(() => expect(callNative).toHaveBeenCalledWith("system.clearCache", {}));
    expect(await screen.findByText("Cache de catálogo limpo.")).toBeTruthy();
  });
});
