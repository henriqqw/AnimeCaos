// @vitest-environment jsdom
import { act, cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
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
  skipMode: "ask",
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
    "system.health": () => ({ ready: true, goVersion: "go-test", contractVersion: 1, appVersion: "3.4.0" }),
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
    "catalog.search": (args) => ({ items: [providerAnime], page: args.page, hasNext: args.page < 2, warnings: [] }),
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
    "manga.progress.remove": () => [],
    "manga.download.list": () => [],
    "manga.download.enqueue": (args) => args.chapters.map((chapter: any) => ({ key: chapter.id, manga: args.manga, chapter, status: "queued", page: 0, pages: 0, createdAt: 1, updatedAt: 1 })),
    "manga.download.remove": () => [],
    "library.import": (args) => ({ provider: args.provider, added: 2, existing: 1, adult: 0, unmatched: ["Sem par"] }),
    "backup.last": () => ({ undoable: false, restoredAt: "" }),
    "backup.export": () => ({}),
    "backup.undo": () => ({ restored: 1, kept: 0 }),
    "system.storage": () => ({ cache: 1024 * 1024, anime: 0, manga: 0, animes: 0, mangas: 0 }),
    "system.checkUpdate": () => ({ current: "3.4.0", version: "v3.5.0", available: true, notes: "", url: "https://github.com/henriqqw/AnimeCaos/releases/download/v3.5.0/a.apk" }),
    "system.openLink": () => ({}),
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
  window.localStorage.clear();
  window.history.replaceState(null, "");
  callNative.mockReset();
  subscribeNativeEvents.mockReset();
  subscribeNativeEvents.mockImplementation((listener: (event: NativeEvent) => void) => {
    events.push(listener);
    return () => { events = events.filter((item) => item !== listener); };
  });
  installApi();
});

afterEach(cleanup);

function emit(name: string, data: unknown = {}) {
  act(() => events.forEach((listener) => listener({ version: 1, sequence: Date.now(), name, data })));
}

const click = (scope: ReturnType<typeof within>, name: string | RegExp) => fireEvent.click(scope.getByRole("button", { name }));
const called = (method: string, args?: unknown) => callNative.mock.calls.filter(([name, given]) => name === method && (args === undefined || JSON.stringify(given) === JSON.stringify(args)));

async function start() {
  render(<App />);
  await screen.findByRole("region", { name: "Destaque: Fixture Anime" });
}

async function openTab(name: string) {
  click(within(screen.getByRole("navigation", { name: "Navegação principal" })), name);
  return within(await screen.findByRole("main", { name }));
}

async function openAnime() {
  const home = within(screen.getByRole("main", { name: "Início" }));
  click(home, "Ver detalhes de Fixture Anime");
  const dialog = within(await screen.findByRole("dialog", { name: "Detalhes de Fixture Anime" }));
  await dialog.findByRole("button", { name: "Reproduzir episódio 1" });
  return dialog;
}

async function openManga() {
  const tab = await openTab("Mangás");
  fireEvent.click(await tab.findByRole("button", { name: "Ver capítulos de Manga Fixture" }));
  const dialog = within(await screen.findByRole("dialog", { name: "Detalhes de Manga Fixture" }));
  await dialog.findByRole("button", { name: "Ler Cap. 1 · O começo" });
  return dialog;
}

const download = (episode: any, extra: object = {}) => ({
  key: `animefire:${episode.id}`, anime: providerAnime, episode, audio: "legendado", status: "completed", progress: 100,
  bytesDownloaded: 1024 * 1024 * 300, totalBytes: 1024 * 1024 * 300, createdAt: 1, updatedAt: 2, ...extra,
});

describe("início e navegação", () => {
  it("abre com a marca, o destaque e as cinco abas", async () => {
    await start();
    expect(document.querySelector("img.brand-mark")?.getAttribute("alt")).toBe("AnimeCaos");
    const nav = within(screen.getByRole("navigation", { name: "Navegação principal" }));
    for (const label of ["Início", "Catálogo", "Mangás", "Biblioteca", "Ajustes"]) expect(nav.getByRole("button", { name: label })).toBeTruthy();
    expect(screen.getByRole("region", { name: "Em alta" })).toBeTruthy();
  });

  it("mostra a falha do núcleo e tenta de novo", async () => {
    let fail = true;
    installApi({ "system.health": () => { if (fail) throw new Error("motor parado"); return { ready: true, goVersion: "", contractVersion: 1, appVersion: "3.4.0" }; } });
    render(<App />);
    const alert = within(await screen.findByRole("alert"));
    expect(alert.getByText("Motor parado")).toBeTruthy();
    fail = false;
    click(alert, "Tentar novamente");
    expect(await screen.findByRole("region", { name: "Destaque: Fixture Anime" })).toBeTruthy();
  });

  it("o Voltar do Android fecha a tela, volta ao início e não abre nada repetido", async () => {
    await start();
    await openTab("Catálogo");
    const button = await within(screen.getByRole("main", { name: "Catálogo" })).findByRole("button", { name: "Ver detalhes de Fixture Anime" });
    fireEvent.click(button);
    fireEvent.click(button);
    expect(screen.getAllByRole("dialog")).toHaveLength(1);
    window.history.back();
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
    expect(screen.getByRole("main", { name: "Catálogo" })).toBeTruthy();
    window.history.back();
    expect(await screen.findByRole("main", { name: "Início" })).toBeTruthy();
    expect(window.history.state).toEqual({ depth: 0 });
  });

  it("continua um episódio e reflete o progresso salvo pelo player", async () => {
    historyFixture = [{ key: "animefire:provider:1", anime: providerAnime, episode: episodeThree, position: 600, duration: 1440, progress: 42, completed: false, updated: 100 }];
    await start();
    fireEvent.click(await screen.findByRole("button", { name: "Continuar Fixture Anime episódio 3" }));
    await waitFor(() => expect(called("player.prepare", { anime: providerAnime, episode: episodeThree, audio: "legendado" })).toHaveLength(1));
    historyFixture = [{ ...historyFixture[0], position: 0, progress: 100, completed: true }];
    emit("history.changed", { episodeId: "ep-3" });
    expect(await screen.findByText("Ep. 3 concluído")).toBeTruthy();
  });
});

describe("catálogo e busca", () => {
  it("filtra, pagina e pesquisa por relevância", async () => {
    await start();
    const tab = await openTab("Catálogo");
    await tab.findByRole("button", { name: "Ver detalhes de Fixture Anime" });
    expect(callNative).toHaveBeenCalledWith("catalog.browse", { sort: "popular", page: 1 }, expect.anything());
    fireEvent.change(tab.getByRole("combobox", { name: "Ano" }), { target: { value: "2024" } });
    await waitFor(() => expect(callNative).toHaveBeenCalledWith("catalog.browse", { sort: "popular", year: 2024, page: 1 }, expect.anything()));
    fireEvent.change(tab.getByRole("searchbox"), { target: { value: " naruto " } });
    click(tab, "Buscar");
    await waitFor(() => expect(callNative).toHaveBeenCalledWith("catalog.browse", { query: "naruto", sort: "relevance", year: 2024, page: 1 }, expect.anything()));
    click(tab, "Limpar filtros");
    await waitFor(() => expect(called("catalog.browse", { sort: "popular", page: 1 })).toHaveLength(2));
  });

  it("não repete sozinho a página que falhou", async () => {
    class Visible {
      constructor(private callback: (entries: Array<{ isIntersecting: boolean }>) => void) {}
      observe() { window.setTimeout(() => this.callback([{ isIntersecting: true }]), 0); }
      disconnect() { this.callback = () => undefined; }
    }
    vi.stubGlobal("IntersectionObserver", Visible);
    let fail = true;
    installApi({ "catalog.browse": (args) => {
      if (args.page === 1) return { items: [anilistAnime], page: 1, hasNext: true };
      if (fail) throw new Error("página indisponível");
      return { items: [catalogAnimeTwo], page: 2, hasNext: false };
    } });
    try {
      await start();
      const tab = await openTab("Catálogo");
      const alert = within(await tab.findByRole("alert"));
      await new Promise((resolve) => window.setTimeout(resolve, 60));
      expect(called("catalog.browse", { sort: "popular", page: 2 })).toHaveLength(1);
      fail = false;
      click(alert, "Tentar novamente");
      expect(await tab.findByRole("button", { name: "Ver detalhes de Segundo Catálogo" })).toBeTruthy();
    } finally {
      vi.unstubAllGlobals();
    }
  });

  it("busca nas fontes, junta as páginas e guarda a busca", async () => {
    installApi({ "catalog.search": (args) => ({ items: [args.page === 1 ? providerAnime : { ...providerAnime, id: "p2", title: "Outro" }], page: args.page, hasNext: args.page < 2, warnings: null }) });
    await start();
    click(screen, "Buscar animes");
    const dialog = within(await screen.findByRole("dialog", { name: "Busca" }));
    fireEvent.change(dialog.getByRole("searchbox"), { target: { value: "fixture" } });
    click(dialog, "Buscar");
    fireEvent.click(await dialog.findByRole("button", { name: "Mais resultados" }));
    expect(await dialog.findByRole("button", { name: "Ver detalhes de Outro" })).toBeTruthy();
    expect(dialog.getByRole("button", { name: "Ver detalhes de Fixture Anime" })).toBeTruthy();
    click(dialog, "Limpar busca");
    expect(dialog.getByRole("button", { name: "fixture" })).toBeTruthy();
  });

  it("a resposta atrasada de uma categoria não substitui a busca", async () => {
    let release: (value: unknown) => void = () => undefined;
    installApi({
      "manga.category": () => new Promise((resolve) => { release = resolve; }),
      "manga.search": () => [{ ...mangaFixture, id: "mg-2", title: "Da busca" }],
    });
    await start();
    const tab = await openTab("Mangás");
    fireEvent.click(await tab.findByRole("button", { name: "Ação" }));
    fireEvent.change(tab.getByRole("searchbox"), { target: { value: "busca" } });
    click(tab, "Buscar");
    expect(await tab.findByRole("button", { name: "Ver capítulos de Da busca" })).toBeTruthy();
    await act(async () => release([mangaFixture]));
    expect(tab.queryByRole("button", { name: "Ver capítulos de Manga Fixture" })).toBeNull();
  });
});

describe("anime", () => {
  it("mostra os dados em português e prepara o episódio", async () => {
    installApi({ "catalog.details": () => ({ anime: { ...providerAnime, status: "airing" }, episodes: [episodeOne, episodeTwo] }) });
    await start();
    const dialog = await openAnime();
    expect(dialog.getByText("Em exibição")).toBeTruthy();
    click(dialog, "Reproduzir episódio 1");
    expect(await screen.findByText("Abrindo episódio 1 · AnimeFire · Legendado · 1080p")).toBeTruthy();
  });

  it("depois de um episódio terminado oferece o seguinte", async () => {
    historyFixture = [{ key: "animefire:provider:1", anime: providerAnime, episode: episodeOne, position: 0, completed: true, updated: 1 }];
    await start();
    click(await openAnime(), "Próximo: Ep. 2");
    await waitFor(() => expect(called("player.prepare", { anime: providerAnime, episode: episodeTwo, audio: "legendado" })).toHaveLength(1));
  });

  it("diz por que o episódio não abriu", async () => {
    installApi({ "player.prepare": () => { throw new Error("nenhuma fonte de vídeo disponível"); } });
    await start();
    click(await openAnime(), "Reproduzir episódio 1");
    expect(await screen.findByText("Nenhuma fonte de vídeo disponível")).toBeTruthy();
  });

  it("põe e tira da Minha Lista", async () => {
    await start();
    const dialog = await openAnime();
    click(dialog, "Adicionar à Minha Lista");
    fireEvent.click(await dialog.findByRole("button", { name: "Remover da Minha Lista" }));
    await waitFor(() => expect(called("library.favorite", { anime: providerAnime, enabled: false })).toHaveLength(1));
  });

  it("baixa um episódio, a temporada e pergunta antes de uma série longa", async () => {
    const long = Array.from({ length: 20 }, (_, index) => ({ ...episodeOne, id: `l-${index}`, number: index + 1, season: 2 }));
    installApi({ "catalog.details": () => ({ anime: providerAnime, episodes: [episodeOne, episodeTwo, ...long] }) });
    await start();
    const dialog = await openAnime();
    click(dialog, "Baixar episódio 1");
    await dialog.findByRole("button", { name: "Cancelar download do episódio 1" });
    click(dialog, "Baixar 1");
    await waitFor(() => expect(called("download.enqueue")).toHaveLength(2));
    fireEvent.click(dialog.getByRole("tab", { name: "Temporada 2" }));
    click(dialog, "Baixar 20");
    expect(called("download.enqueue")).toHaveLength(2);
    click(within(dialog.getByRole("alertdialog")), "Baixar");
    await waitFor(() => expect(called("download.enqueue").at(-1)?.[1].episodes).toHaveLength(20));
  });
});

describe("biblioteca", () => {
  it("assiste ao baixado no áudio dele, repete o que falhou e remove tudo", async () => {
    const failed = download(episodeTwo, { audio: "dublado", status: "failed", error: "fonte recusou a conexão" });
    installApi({ "download.list": () => [download(episodeOne), failed], "settings.get": () => ({ ...defaults, audio: "dublado" }) });
    await start();
    click(screen, "Ver downloads");
    const tab = within(await screen.findByRole("main", { name: "Biblioteca" }));
    expect(tab.getByText("Ep. 1 · Baixado · Legendado · 300 MB")).toBeTruthy();
    click(tab, "Assistir Fixture Anime episódio 1");
    await waitFor(() => expect(called("player.prepare", { anime: providerAnime, episode: episodeOne, audio: "legendado" })).toHaveLength(1));
    expect(tab.getByText("Ep. 2 · fonte recusou a conexão")).toBeTruthy();
    click(tab, "Baixar Fixture Anime episódio 2 de novo");
    await waitFor(() => expect(called("download.enqueue", { anime: providerAnime, episodes: [episodeTwo], audio: "dublado" })).toHaveLength(1));
    click(tab, "Remover tudo");
    click(within(tab.getByRole("alertdialog")), "Remover");
    await waitFor(() => expect(called("download.remove").at(-1)?.[1].keys).toContain("animefire:ep-2"));
  });

  it("repete de uma vez os que falharam, cada um no seu áudio", async () => {
    const failed = [download(episodeOne, { status: "failed" }), download(episodeTwo, { status: "failed", audio: "dublado" })];
    installApi({ "download.list": () => failed });
    await start();
    click(screen, "Ver downloads");
    fireEvent.click(await screen.findByRole("button", { name: "Repetir os 2 que falharam" }));
    await waitFor(() => expect(called("download.enqueue").map(([, args]) => args.audio)).toEqual(["legendado", "dublado"]));
    expect(await screen.findByText("2 downloads voltaram para a fila.")).toBeTruthy();
  });

  it("resume os downloads por estado, com o progresso dos ativos", async () => {
    installApi({ "download.list": () => [
      download(episodeOne, { status: "downloading", progress: 40 }),
      download(episodeTwo, { status: "queued", progress: 0 }),
    ] });
    await start();
    click(screen, "Ver downloads: 1 em andamento");
    const summary = within(await screen.findByRole("region", { name: "Resumo dos downloads" }));
    expect(summary.getByText(/^1 baixando · 1 na fila/)).toBeTruthy();
    expect(summary.getByRole("progressbar").getAttribute("aria-valuenow")).toBe("20");
  });

  it("acompanha o download pelos eventos do Android", async () => {
    let items = [download(episodeOne, { status: "downloading", progress: 45 })];
    installApi({ "download.list": () => items });
    await start();
    click(screen, "Ver downloads: 1 em andamento");
    expect(await screen.findByText("Ep. 1 · Baixando 45% · Legendado · 300 MB de 300 MB")).toBeTruthy();
    items = [download(episodeOne)];
    emit("download.changed");
    expect(await screen.findByRole("button", { name: "Assistir Fixture Anime episódio 1" })).toBeTruthy();
  });

  it("remove do histórico", async () => {
    historyFixture = [{ key: "animefire:provider:1", anime: providerAnime, episode: episodeThree, position: 600, duration: 1440, updated: 100 }];
    await start();
    const tab = await openTab("Biblioteca");
    click(tab, "Histórico");
    expect(tab.getByText("Ep. 3 · 10:00 de 24:00")).toBeTruthy();
    click(tab, "Remover Fixture Anime do histórico");
    await waitFor(() => expect(called("history.remove", { key: "animefire:provider:1" })).toHaveLength(1));
  });
});

describe("mangás", () => {
  it("lê por páginas, salva onde parou e vai ao próximo capítulo", async () => {
    window.localStorage.setItem("animecaos.readerMode", "ltr");
    await start();
    const detail = await openManga();
    click(detail, "Ler Cap. 1 · O começo");
    const reader = await screen.findByRole("dialog", { name: "Leitor de Manga Fixture" });
    await within(reader).findByRole("img", { name: "Página 1" });
    const swipe = () => {
      const area = reader.querySelector(".reader-scroll")!;
      fireEvent.touchStart(area, { touches: [{ clientX: 300, clientY: 10 }] });
      fireEvent.touchEnd(area, { changedTouches: [{ clientX: 100, clientY: 12 }] });
    };
    swipe();
    expect(within(reader).getByRole("img", { name: "Página 2" })).toBeTruthy();
    swipe();
    expect(within(reader).getByText("FIM DO CAPÍTULO")).toBeTruthy();
    fireEvent.click(within(reader).getAllByRole("button", { name: "Próximo capítulo" })[0]);
    await waitFor(() => expect(called("manga.progress.save", { manga: mangaFixture, chapter: chapterOne, page: 1 })).toHaveLength(1));
    await waitFor(() => expect(callNative).toHaveBeenCalledWith("manga.pages", { chapterId: "chap-2" }, expect.anything()));
    window.history.back();
    await waitFor(() => expect(screen.queryByRole("dialog", { name: "Leitor de Manga Fixture" })).toBeNull());
    expect(screen.getByRole("dialog", { name: "Detalhes de Manga Fixture" })).toBeTruthy();
  });

  it("recarrega só a página que falhou", async () => {
    await start();
    click(await openManga(), "Ler Cap. 1 · O começo");
    const reader = within(await screen.findByRole("dialog", { name: "Leitor de Manga Fixture" }));
    fireEvent.error(await reader.findByRole("img", { name: "Página 2" }));
    click(reader, "Carregar a página 2");
    expect(reader.getByRole("img", { name: "Página 2" }).getAttribute("src")).toContain("?tentativa=1");
  });

  it("baixa os próximos capítulos e abre os baixados sem internet", async () => {
    await start();
    const detail = await openManga();
    click(detail, "Baixar 2");
    await waitFor(() => expect(called("manga.download.enqueue", { manga: mangaFixture, chapters: [chapterOne, chapterTwo] })).toHaveLength(1));
    emit("mangaDownload.changed", { key: "chap-1", manga: mangaFixture, chapter: chapterOne, status: "downloading", page: 1, pages: 2 });
    expect(await detail.findByText(/Baixando 1\/2/)).toBeTruthy();
    cleanup();

    installApi({
      "manga.chapters": () => { throw new Error("sem internet"); },
      "manga.download.list": () => [{ key: "chap-1", manga: mangaFixture, chapter: chapterOne, status: "completed", page: 2, pages: 2, createdAt: 1, updatedAt: 1 }],
    });
    await start();
    expect((await openManga()).queryByRole("button", { name: /O encontro/ })).toBeNull();
  });
});

describe("ajustes", () => {
  it("salva em ordem, aplica o tema e avisa quando o banco recusa", async () => {
    installApi({ "settings.save": (args) => { if (!args.autoplay) throw new Error("banco indisponível"); return args; } });
    await start();
    const tab = await openTab("Ajustes");
    click(tab, "Claro");
    click(tab, "Automático");
    await waitFor(() => expect(called("settings.save", { ...defaults, theme: "light", skipMode: "auto" })).toHaveLength(1));
    expect(document.documentElement.dataset.theme).toBe("light");
    fireEvent.click(tab.getByRole("switch"));
    expect(await tab.findByText("Banco indisponível")).toBeTruthy();
  });

  it("conecta as contas e importa a lista", async () => {
    installApi({ "accounts.login": (args) => [{ provider: args.provider, connected: true, name: "fixture-user" }] });
    await start();
    const tab = await openTab("Ajustes");
    click(tab, "Conectar MyAnimeList");
    expect(await tab.findByText("fixture-user")).toBeTruthy();
    click(tab, "Importar a lista do MyAnimeList");
    expect(await screen.findByText("2 animes adicionados · 1 já na lista · 1 não encontrado")).toBeTruthy();
  });

  it("avisa o resultado do backup, oferece desfazer e baixa a atualização", async () => {
    let undoable = false;
    installApi({ "backup.last": () => ({ undoable, restoredAt: "" }) });
    await start();
    const tab = await openTab("Ajustes");
    click(tab, "Salvar backup");
    await waitFor(() => expect(called("backup.export")).toHaveLength(1));
    undoable = true;
    const none = { added: 0, updated: 0, kept: 0 };
    emit("backup.restored", { library: { ...none, added: 3 }, history: none, manga: none, activity: none });
    expect(await screen.findByText("Backup restaurado: 3 itens atualizados.")).toBeTruthy();
    fireEvent.click(await tab.findByRole("button", { name: "Desfazer a última restauração" }));
    click(within(tab.getByRole("alertdialog")), "Desfazer");
    await waitFor(() => expect(called("backup.undo")).toHaveLength(1));
    click(tab, "Procurar atualização");
    fireEvent.click(await tab.findByRole("button", { name: "Baixar a versão 3.5.0" }));
    await waitFor(() => expect(called("system.openLink")).toHaveLength(1));
  });
});
