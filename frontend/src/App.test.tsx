// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  act,
  cleanup,
  fireEvent,
  render,
  screen,
  within,
  waitFor,
} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import App from "./App";
import WhatsNewDialog from "./WhatsNewDialog";
import type { WhatsNewRelease } from "./whatsNew";
import { api } from "./api";
import type { Anime, Episode, Settings, SearchResult, History, Download, LocalFile, Manga, MangaProgress, Chapter, Account, RestoreSummary } from "./types";
const events = vi.hoisted(() => new Map<string, (data: unknown) => void>());
const desktopMock = vi.hoisted(() => ({ OpenLink: vi.fn(), RestartApp: vi.fn(), ExportBackup: vi.fn(), RestoreBackup: vi.fn() }));
vi.mock("./api", () => ({
  api: {
    Initial: vi.fn(),
    Library: vi.fn(),
    Downloads: vi.fn(),
    CancelDownload: vi.fn(),
    RetryDownload: vi.fn(),
    RemoveDownload: vi.fn(),
    ClearDownloads: vi.fn(),
    LocalFiles: vi.fn(),
    OpenLocalFolder: vi.fn(),
    PlayLocal: vi.fn(),
    DeleteFile: vi.fn(),
    Discover: vi.fn(),
    Search: vi.fn(),
    Preview: vi.fn(),
    Cancel: vi.fn(),
    Image: vi.fn(),
    MangaSearch: vi.fn(),
    MangaDiscover: vi.fn(),
    MangaByCategory: vi.fn(),
    Chapters: vi.fn(),
    ChaptersLanguage: vi.fn(),
    Pages: vi.fn(),
    MangaHistory: vi.fn(),
    SaveMangaProgress: vi.fn(),
    SetSection: vi.fn(),
    SetReading: vi.fn(),
    MarkWhatsNewSeen: vi.fn(),
    OfflinePages: vi.fn(),
    DownloadManga: vi.fn(),
    Accounts: vi.fn(),
    Login: vi.fn(),
    Logout: vi.fn(),
    RefreshAccount: vi.fn(),
    ImportList: vi.fn(),
    History: vi.fn(),
    SaveHistoryCover: vi.fn(),
    Resume: vi.fn(),
    SaveSettings: vi.fn(),
    ClearCache: vi.fn(),
    LastRestore: vi.fn(),
    UndoRestore: vi.fn(),
    StartupUpdateStatus: vi.fn(),
  },
  desktop: () => desktopMock,
  op: () => crypto.randomUUID(),
  on: (name: string, cb: (data: unknown) => void) => {
    events.set(name, cb);
    return () => events.delete(name);
  },
}));
const settings: Settings = {
  uiScale: 1,
  theme: "system",
  playerMode: "mpv",
  playerPath: "",
  downloadsDir: "D:\\Downloads",
  concurrent: 2,
  autoClose: false,
  autoCloseMs: 3000,
  autoplay: true,
  skipMode: "ask",
  audio: "legendado",
  discord: false,
  width: 1280,
  height: 820,
  x: 0,
  y: 0,
};
beforeEach(() => {
  vi.resetAllMocks();
  events.clear();
  localStorage.removeItem("animecaos-sidebar-collapsed");
  vi.mocked(api.Initial).mockResolvedValue({
    settings,
    version: "test",
    accounts: [],
  });
  vi.mocked(api.Library).mockResolvedValue([]);
  vi.mocked(api.Downloads).mockResolvedValue([]);
  vi.mocked(api.LocalFiles).mockResolvedValue([]);
  vi.mocked(api.History).mockResolvedValue([]);
  vi.mocked(api.Preview).mockResolvedValue({} as Anime);
  vi.mocked(api.Resume).mockResolvedValue();
  vi.mocked(api.SaveSettings).mockResolvedValue();
  vi.mocked(api.ClearCache).mockResolvedValue();
  vi.mocked(api.LastRestore).mockResolvedValue({ undoable: false, restoredAt: "" });
  vi.mocked(api.Accounts).mockResolvedValue([]);
  vi.mocked(api.Login).mockResolvedValue();
  vi.mocked(api.Logout).mockResolvedValue();
  vi.mocked(api.RefreshAccount).mockResolvedValue({ provider: "anilist", connected: true, id: 1, name: "Conta", avatar: "", animeCount: 0, episodes: 0, minutes: 0, error: "" });
  vi.mocked(api.OpenLocalFolder).mockResolvedValue();
  vi.mocked(api.PlayLocal).mockResolvedValue();
  vi.mocked(api.DeleteFile).mockResolvedValue();
  vi.mocked(api.Discover).mockResolvedValue({
    trending: [],
    seasonal: [],
    warning: "",
  });
  vi.mocked(api.Cancel).mockResolvedValue();
  vi.mocked(api.Image).mockResolvedValue("");
  vi.mocked(api.MangaSearch).mockResolvedValue([]);
  vi.mocked(api.MangaDiscover).mockResolvedValue({ featured: [], popular: [], recentlyUpdated: [], publishing: [], categories: [], warning: "" });
  vi.mocked(api.MangaByCategory).mockResolvedValue([]);
  vi.mocked(api.Chapters).mockResolvedValue([]);
  vi.mocked(api.ChaptersLanguage).mockResolvedValue([]);
  vi.mocked(api.Pages).mockResolvedValue([]);
  vi.mocked(api.MangaHistory).mockResolvedValue([]);
  vi.mocked(api.SaveMangaProgress).mockResolvedValue();
  vi.mocked(api.SetSection).mockResolvedValue();
  vi.mocked(api.SetReading).mockResolvedValue();
  vi.mocked(api.MarkWhatsNewSeen).mockResolvedValue();
  vi.mocked(api.DownloadManga).mockResolvedValue();
  globalThis.IntersectionObserver = class {
    observe() {}
    disconnect() {}
    unobserve() {}
  } as unknown as typeof IntersectionObserver;
  Element.prototype.scrollIntoView = vi.fn();
  // jsdom answers "" for every media type; the existing splash tests model a WebView that decodes the mascot video.
  vi.spyOn(HTMLMediaElement.prototype, "canPlayType").mockReturnValue("probably");
});
afterEach(cleanup);
// "stalled" fires no media event at all, as a WebView whose media pipeline hangs.
async function renderReadyApp({ mascotVideo = "loaded" }: { mascotVideo?: "loaded" | "failed" | "unsupported" | "stalled" } = {}) {
  const originalSetTimeout = window.setTimeout;
  const expediteStartupTimers: typeof window.setTimeout = (handler, timeout, ...args) =>
    originalSetTimeout(handler, Math.min(timeout ?? 0, 1), ...args);
  window.setTimeout = expediteStartupTimers;
  try {
    const rendered = render(<App />);
    rendered.container.querySelectorAll<HTMLImageElement>(".startup-splash img").forEach((image) => fireEvent.load(image));
    if (mascotVideo === "loaded") {
      rendered.container.querySelectorAll<HTMLVideoElement>(".startup-splash video").forEach((video) => fireEvent.loadedData(video));
    } else if (mascotVideo === "failed") {
      // The first attempt and the automatic retry both fail, as in a WebView without a WebM decoder.
      fireEvent.error(rendered.container.querySelector<HTMLVideoElement>(".startup-splash video")!);
      fireEvent.error(rendered.container.querySelector<HTMLVideoElement>(".startup-splash video")!);
    }
    await act(async () => {
      await new Promise<void>((resolve) => originalSetTimeout(resolve, 20));
    });
    return rendered;
  } finally {
    window.setTimeout = originalSetTimeout;
  }
}
describe("splash de inicialização", () => {
  it("sincroniza o fade da wordmark com o primeiro quadro pronto do vídeo", () => {
    const { container } = render(<App />);
    const wordmark = container.querySelector<HTMLImageElement>(".startup-splash-wordmark");
    const video = container.querySelector<HTMLVideoElement>(".startup-splash-mascot-video");
    expect(wordmark).toBeTruthy();
    expect(video).toBeTruthy();
    expect(container.querySelector(".startup-splash-mascot-poster")).toBeNull();

    fireEvent.load(wordmark!);
    expect(wordmark!.classList.contains("startup-splash-art-loaded")).toBe(false);
    expect(video!.classList.contains("startup-splash-art-loaded")).toBe(false);

    fireEvent.loadedData(video!);
    expect(wordmark!.classList.contains("startup-splash-art-loaded")).toBe(true);
    expect(video!.classList.contains("startup-splash-art-loaded")).toBe(true);
  });

  it("tenta recarregar o vídeo e não revela a logo se a animação falhar", () => {
    const { container } = render(<App />);
    const firstVideo = container.querySelector<HTMLVideoElement>(".startup-splash-mascot-video")!;
    const wordmark = container.querySelector<HTMLImageElement>(".startup-splash-wordmark")!;

    fireEvent.load(wordmark);
    fireEvent.error(firstVideo);

    const retriedVideo = container.querySelector<HTMLVideoElement>(".startup-splash-mascot-video")!;
    expect(retriedVideo.getAttribute("src")).toBe("/avatar_loop.webm?retry=1");
    expect(wordmark.classList.contains("startup-splash-art-loaded")).toBe(false);

    fireEvent.error(retriedVideo);
    expect(screen.getByRole("alert").textContent).toContain("Não foi possível carregar a animação.");
    fireEvent.click(screen.getByRole("button", { name: "Tentar novamente" }));
    expect(container.querySelector(".startup-splash-video-error")).toBeNull();
    expect(container.querySelector<HTMLVideoElement>(".startup-splash-mascot-video")!.getAttribute("src")).toBe("/avatar_loop.webm?retry=2");
  });

  it("libera a interface quando o vídeo do mascote não pode ser decodificado", async () => {
    const { container } = await renderReadyApp({ mascotVideo: "failed" });
    expect(await screen.findByRole("navigation", { name: "Navegação principal" })).toBeTruthy();
    expect(container.querySelector(".startup-splash")).toBeNull();
  });

  // WebKitGTK inside the AppImage answers "" here and aborts WebKitWebProcess if a <video> is created anyway.
  it("mostra o mascote estático em vez do vídeo quando o WebView não toca WebM VP9", () => {
    vi.mocked(HTMLMediaElement.prototype.canPlayType).mockReturnValue("");
    const { container } = render(<App />);
    expect(container.querySelector(".startup-splash")).toBeTruthy();
    expect(container.querySelector(".startup-splash video")).toBeNull();
    const still = container.querySelector<HTMLImageElement>(".startup-splash-mascot-still");
    expect(still?.getAttribute("src")).toBe("/mascots/poses/animecaos-pose-startup-v2.webp");
  });

  it("libera a interface quando o WebView não toca o vídeo do mascote", async () => {
    vi.mocked(HTMLMediaElement.prototype.canPlayType).mockReturnValue("");
    const { container } = await renderReadyApp({ mascotVideo: "unsupported" });
    expect(await screen.findByRole("navigation", { name: "Navegação principal" })).toBeTruthy();
    expect(container.querySelector(".startup-splash")).toBeNull();
  });

  it("libera a interface quando o vídeo do mascote nunca responde", async () => {
    const { container } = await renderReadyApp({ mascotVideo: "stalled" });
    expect(await screen.findByRole("navigation", { name: "Navegação principal" })).toBeTruthy();
    expect(container.querySelector(".startup-splash")).toBeNull();
  });
});
describe("aviso de atualização", () => {
  afterEach(() => {
    delete (window as { go?: unknown }).go;
  });

  // Reopening with the player open: the backend finds the version but does not restart the app.
  it("anuncia a versão que não foi instalada e reinicia pelo aviso", async () => {
    (window as { go?: unknown }).go = { app: { Service: { StartupUpdateStatus: () => undefined } } };
    vi.mocked(api.StartupUpdateStatus).mockResolvedValue({ state: "pending", percent: 0, version: "3.0.7", done: true });
    vi.mocked(api.Initial).mockResolvedValue({ settings, version: "3.0.6", accounts: [], restartable: true });

    await renderReadyApp();
    act(() => events.get("player")?.({
      state: { playing: true, paused: false, position: 0, duration: 1440, eof: false, error: "" },
      anime: { title: "Frieren", provider: "animefire" },
      episode: { season: 1, number: 3 },
    }));
    const notice = await screen.findByText("Versão 3.0.7 disponível. Reinicie o AnimeCaos para instalar. O episódio aberto será fechado.");
    expect(notice.closest('[role="status"]')?.classList.contains("update-notice")).toBe(true);

    fireEvent.click(screen.getByRole("button", { name: "Reiniciar e atualizar" }));
    expect(desktopMock.RestartApp).toHaveBeenCalledTimes(1);
    fireEvent.click(screen.getByRole("button", { name: "Fechar aviso de atualização" }));
    expect(screen.queryByText(/Versão 3\.0\.7 disponível/)).toBeNull();
  });

  // The helper reopened the previous version after a failed update; the backend paused that version.
  it("mostra a atualização que falhou com o erro e tenta de novo pelo aviso", async () => {
    (window as { go?: unknown }).go = { app: { Service: { StartupUpdateStatus: () => undefined } } };
    vi.mocked(api.StartupUpdateStatus).mockResolvedValue({ state: "pending", percent: 0, version: "3.3.0", done: true, error: "processos ainda usam a pasta" });
    vi.mocked(api.Initial).mockResolvedValue({ settings, version: "3.2.1", accounts: [], restartable: true });

    await renderReadyApp();
    const notice = await screen.findByText("A atualização para a versão 3.3.0 não foi concluída, e o AnimeCaos continua na versão 3.2.1. Ele tenta de novo sozinho em algumas horas.");
    expect(notice.closest('[role="status"]')?.textContent).toContain("processos ainda usam a pasta");
    expect(screen.queryByRole("button", { name: "Reiniciar e atualizar" })).toBeNull();

    fireEvent.click(screen.getByRole("button", { name: "Tentar de novo" }));
    expect(desktopMock.RestartApp).toHaveBeenCalledTimes(1);
  });

  // The tray menu shows the window without reloading it, so the status arrives as an event.
  it("mostra a versão encontrada ao reabrir pela bandeja sem oferecer reinício onde ele não existe", async () => {
    await renderReadyApp();
    act(() => events.get("startup-update")?.({ state: "pending", percent: 0, version: "3.0.7", done: true }));

    expect(await screen.findByText("Versão 3.0.7 disponível. Feche e abra o AnimeCaos para instalar.")).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Reiniciar e atualizar" })).toBeNull();
  });
});
async function searchScreen() {
  await renderReadyApp();
  const navigation = await screen.findByRole("navigation", { name: "Navegação principal" });
  fireEvent.click(within(navigation).getByRole("button", { name: "Pesquisar" }));
  return screen.getAllByRole("searchbox", { name: "Buscar animes" })[0];
}
describe("interface funcional", () => {
  it("mostra o fallback do catálogo da Home com o estilo de aviso e a chibi", async () => {
    const warning = "AniList indisponível; exibindo catálogo do MyAnimeList.";
    vi.mocked(api.Discover).mockResolvedValue({ trending: [], seasonal: [], warning });

    const { container } = await renderReadyApp();
    const notice = await screen.findByText(warning);

    expect(notice.closest('[role="status"]')?.classList.contains("alert")).toBe(true);
    expect(container.querySelector(".home-catalog-warning .unexpected-error-mascot")).toBeTruthy();
  });

  it("mostra descoberta de mangás no padrão da Home e filtra uma categoria", async () => {
    const popular = { id: "popular-1", title: "One Piece", description: "Aventura no mar", cover: "", banner: "", status: "ongoing", languages: ["pt-br"] } as Manga;
    const result = { id: "genre-1", title: "Dandadan", description: "Mistério e ação", cover: "", status: "ongoing", languages: ["pt-br"] } as Manga;
    vi.mocked(api.MangaDiscover).mockResolvedValue({
      featured: [popular], popular: [popular], recentlyUpdated: [], publishing: [],
      categories: [{ id: "genre-id", name: "Ação" }], warning: "",
    });
    vi.mocked(api.MangaHistory).mockResolvedValue([{
      manga: popular,
      chapter: { id: "chapter-12", title: "", number: "12", volume: "", language: "pt-br", pages: 40 },
      page: 16,
      updated: 10,
    } as MangaProgress]);
    vi.mocked(api.MangaByCategory).mockResolvedValue([result]);
    const { container } = await renderReadyApp();
    const navigation = await screen.findByRole("navigation", { name: "Navegação principal" });
    fireEvent.click(within(navigation).getByRole("button", { name: "Mangás" }));
    expect(await screen.findByRole("heading", { name: "Top mangás" })).toBeTruthy();
    expect(screen.getByRole("heading", { name: "Categorias" })).toBeTruthy();
    expect(container.querySelector(".manga-library > .spotlight")).toBeTruthy();
    expect(screen.getAllByRole("searchbox", { name: "Buscar mangás" })).toHaveLength(1);
    expect(container.querySelector(".manga-category-list")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Ação" }).classList.contains("manga-category-chip")).toBe(true);
    expect(container.querySelector(".manga-history-card.card .card-poster")).toBeTruthy();
    expect(screen.queryByText("As obras mais acompanhadas no catálogo.")).toBeNull();
    expect(screen.queryByText("Escolha um gênero e encontre sua próxima leitura.")).toBeNull();
    const mangaCard = container.querySelector(".manga-shelf-card") as HTMLButtonElement;
    fireEvent.mouseEnter(mangaCard);
    const mangaPreview = await screen.findByRole("tooltip");
    expect(mangaPreview.textContent).toContain("One Piece");
    expect(mangaPreview.textContent).toContain("Aventura no mar");
    expect(mangaCard.getAttribute("aria-describedby")).toBe(mangaPreview.id);
    expect(api.Preview).not.toHaveBeenCalled();
    fireEvent.click(screen.getByRole("button", { name: "Ação" }));
    expect(await screen.findByRole("heading", { name: "Ação" })).toBeTruthy();
    expect(await screen.findByRole("button", { name: /Dandadan/ })).toBeTruthy();
    expect(api.MangaByCategory).toHaveBeenCalledWith(expect.any(String), "genre-id");
  });

  it("pesquisa, abre capítulos, lê páginas e salva o progresso do mangá", async () => {
    const manga = { id: "manga-1", title: "One Piece", description: "A tripulação parte em uma aventura.", cover: "", status: "ongoing", languages: ["pt-br"] } as Manga;
    const chapter = { id: "chapter-1", title: "Romance Dawn", number: "1", volume: "1", language: "pt-br", pages: 2 } as Chapter;
    vi.mocked(api.MangaSearch).mockResolvedValue([manga]);
    vi.mocked(api.Chapters).mockResolvedValue([chapter]);
    vi.mocked(api.Pages).mockResolvedValue(["http://127.0.0.1/page-1", "http://127.0.0.1/page-2"]);
    await renderReadyApp();
    const navigation = await screen.findByRole("navigation", { name: "Navegação principal" });
    fireEvent.click(within(navigation).getByRole("button", { name: "Mangás" }));
    expect(await screen.findByRole("heading", { name: "Sua próxima história começa aqui" })).toBeTruthy();
    const headerSearch = screen.getByRole("searchbox", { name: "Buscar mangás" });
    expect(headerSearch.getAttribute("placeholder")).toBe("Buscar mangás...");
    expect(screen.queryByRole("searchbox", { name: "Buscar animes" })).toBeNull();
    expect(api.MangaSearch).not.toHaveBeenCalled();
    fireEvent.change(headerSearch, { target: { value: "One Piece" } });
    fireEvent.submit(headerSearch.closest("form")!);
    const result = await screen.findByRole("button", { name: /One Piece/ });
    expect(api.MangaSearch).toHaveBeenCalledWith(expect.any(String), "One Piece");
    fireEvent.keyDown(window, { key: "k", ctrlKey: true });
    await waitFor(() => expect(document.activeElement).toBe(screen.getByRole("searchbox", { name: "Buscar mangás" })));
    expect(screen.getByRole("heading", { name: "Sua próxima história começa aqui" })).toBeTruthy();
    fireEvent.click(result);
    expect(await screen.findByRole("heading", { name: "Capítulos" })).toBeTruthy();
    expect(screen.getByRole("searchbox", { name: "Buscar mangás" })).toBeTruthy();
    expect(screen.queryByRole("searchbox", { name: "Buscar animes" })).toBeNull();
    expect(await screen.findByText(/Romance Dawn/)).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Ler capítulo" }));
    expect(await screen.findByAltText("Página 1")).toBeTruthy();
    expect(screen.getByRole("searchbox", { name: "Buscar mangás" })).toBeTruthy();
    expect(screen.queryByRole("searchbox", { name: "Buscar animes" })).toBeNull();
    expect(screen.getByRole("combobox", { name: "Modo de leitura" })).toBeTruthy();
    await waitFor(() => expect(api.SaveMangaProgress).toHaveBeenCalledWith(expect.objectContaining({ manga, chapter, page: 0 })));
  });

  it("mostra falha do capítulo e permite recarregar as páginas", async () => {
    const manga = { id: "manga-retry", title: "Mangá de teste", cover: "", languages: ["pt-br"] } as Manga;
    const chapter = { id: "chapter-retry", title: "Capítulo", number: "1", language: "pt-br", pages: 1 } as Chapter;
    vi.mocked(api.MangaSearch).mockResolvedValue([manga]);
    vi.mocked(api.Chapters).mockResolvedValue([chapter]);
    vi.mocked(api.Pages).mockRejectedValueOnce(new Error("servidor de imagens indisponível")).mockResolvedValue(["http://127.0.0.1/recovered"]);
    await renderReadyApp();
    const navigation = await screen.findByRole("navigation", { name: "Navegação principal" });
    fireEvent.click(within(navigation).getByRole("button", { name: "Mangás" }));
    const searchbox = screen.getByRole("searchbox", { name: "Buscar mangás" });
    fireEvent.change(searchbox, { target: { value: "Mangá de teste" } });
    fireEvent.submit(searchbox.closest("form")!);
    fireEvent.click(await screen.findByRole("button", { name: /Mangá de teste/ }));
    fireEvent.click(await screen.findByRole("button", { name: "Ler capítulo" }));
    expect(await screen.findByRole("alert")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Tentar novamente" }));
    expect(await screen.findByAltText("Página 1")).toBeTruthy();
    expect(api.Pages).toHaveBeenCalledTimes(2);
  });

  it("continua pelo identificador salvo sem escolher episódio por posição", async () => {
    vi.mocked(api.History).mockResolvedValue([{anime:{id:"anime",provider:"animefire",title:"Continuar teste"},episode:{id:"episode",season:2,number:3},position:120,updated:1,needsResolve:false}] as History[]);
    await renderReadyApp();
    const shelfButton = await screen.findByRole("button",{name:"Continuar"});
    expect(shelfButton.querySelector("svg.nav-icon path")?.getAttribute("d")).toBe("m8 5 11 7-11 7V5Z");
    fireEvent.click(await screen.findByRole("button",{name:"Histórico"}));
    const continueButton = await screen.findByRole("button",{name:"Continuar"});
    expect(continueButton.querySelector("svg.nav-icon path")?.getAttribute("d")).toBe("m8 5 11 7-11 7V5Z");
    fireEvent.click(continueButton);
    await waitFor(()=>expect(api.Resume).toHaveBeenCalledWith(expect.any(String),"animefire:anime"));
  });
  it("exige escolher o episódio quando o histórico antigo não tem identidade segura", async () => {
    vi.mocked(api.History).mockResolvedValue([{anime:{id:"old",provider:"legacy",title:"Legado"},episode:{},position:0,updated:0,needsResolve:true}] as History[]);
    await renderReadyApp();
    await screen.findByText("Histórico antigo");
    expect(screen.queryByRole("button",{name:"Escolher episódio"})).toBeNull();
    expect(screen.queryByRole("button",{name:"Continuar"})).toBeNull();
    expect(api.Resume).not.toHaveBeenCalled();
  });
  it("recupera a capa dos itens antigos do histórico", async () => {
    vi.mocked(api.History).mockResolvedValue([{anime:{id:"old-cover",provider:"legacy",title:"Bleach"},episode:{},position:0,updated:0,needsResolve:true}] as History[]);
    vi.mocked(api.Preview).mockResolvedValue({ cover: "https://images.example/bleach.jpg" } as Anime);
    const { container } = await renderReadyApp();
    await waitFor(() => expect(api.Preview).toHaveBeenCalledWith(expect.any(String), "Bleach", 0));
    await waitFor(() => expect(container.querySelector(".continue-shelf .card img")).toBeTruthy());
    await waitFor(() => expect(api.SaveHistoryCover).toHaveBeenCalledWith("legacy:old-cover", "https://images.example/bleach.jpg"));
  });
  it("substitui e salva uma capa antiga cujo endereço falhou", async () => {
    vi.mocked(api.History).mockResolvedValue([{anime:{id:"stale-cover",provider:"legacy",title:"Anime legado",cover:"https://images.example/broken.jpg"},episode:{},position:0,updated:0,needsResolve:true}] as History[]);
    vi.mocked(api.Preview).mockResolvedValue({ cover: "https://images.example/recovered.jpg" } as Anime);
    vi.mocked(api.Image).mockRejectedValue(new Error("imagem antiga indisponível"));
    globalThis.IntersectionObserver = class {
      constructor(private callback: IntersectionObserverCallback) {}
      observe(target: Element) { this.callback([{ isIntersecting: true, target } as IntersectionObserverEntry], this as unknown as IntersectionObserver); }
      disconnect() {}
    } as unknown as typeof IntersectionObserver;
    await renderReadyApp();
    await waitFor(() => expect(api.Preview).toHaveBeenCalledWith(expect.any(String), "Anime legado", 0));
    await waitFor(() => expect(api.SaveHistoryCover).toHaveBeenCalledWith("legacy:stale-cover", "https://images.example/recovered.jpg"));
  });
  it("mostra o histórico como uma estante de capas com ações compactas", async () => {
    vi.mocked(api.History).mockResolvedValue([{anime:{id:"old-history",provider:"legacy",title:"Bleach: Temporada longa"},episode:{},position:0,updated:10,needsResolve:true}] as History[]);
    await renderReadyApp();
    fireEvent.click(await screen.findByRole("button", { name: "Histórico" }));
    expect(await screen.findByRole("region", { name: "Histórico de animes" })).toBeTruthy();
    expect(screen.getByText("Assistidos recentemente")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Encontrar episódios" })).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Escolher episódio" })).toBeNull();
    expect(document.querySelector(".history-grid .history-poster")).toBeTruthy();
    expect(document.querySelector(".history-page .row")).toBeNull();
  });
  it("pagina o histórico em blocos de 24 e mantém a ordem mais recente", async () => {
    const history = Array.from({ length: 25 }, (_, index) => ({
      anime: { id: `history-${index}`, provider: "animefire", title: `Anime ${index + 1}`, cover: "cover" },
      episode: { season: 1, number: index + 1 },
      position: 0,
      updated: index,
      needsResolve: true,
    })) as History[];
    vi.mocked(api.History).mockResolvedValue(history);
    await renderReadyApp();
    fireEvent.click(await screen.findByRole("button", { name: "Histórico" }));
    const cards = await screen.findAllByRole("button", { name: /^Abrir Anime/ });
    expect(cards).toHaveLength(24);
    expect(screen.getAllByText("Mostrando 1–24 de 25")).toHaveLength(2);
    fireEvent.click(screen.getAllByRole("button", { name: "Próxima página" })[0]);
    await waitFor(() => expect(screen.getByRole("button", { name: "Abrir Anime 1" })).toBeTruthy());
    expect(screen.getAllByRole("button", { name: /^Abrir Anime/ })).toHaveLength(1);
    expect(screen.getAllByText("Mostrando 25–25 de 25")).toHaveLength(2);
    expect(screen.getAllByRole("button", { name: "Página anterior" }).every((button) => !button.hasAttribute("disabled"))).toBe(true);
  });
  it("recolhe a sidebar e mantém acessível a ação para expandi-la", async () => {
    const { container } = await renderReadyApp();
    await screen.findAllByRole("button", { name: "Recolher menu" });
    const toggle = container.querySelector(".brand .sidebar-toggle") as HTMLButtonElement;
    fireEvent.click(toggle);
    expect(container.querySelector(".app")?.classList.contains("sidebar-collapsed")).toBe(true);
    expect(container.querySelector('.brand .sidebar-toggle[aria-label="Expandir menu"]')).toBeTruthy();
    expect(localStorage.getItem("animecaos-sidebar-collapsed")).toBe("true");
  });
  it("leva a pesquisa da navegação e do atalho ao campo único da home", async () => {
    await renderReadyApp();
    const navigation = await screen.findByRole("navigation", { name: "Navegação principal" });
    fireEvent.click(within(navigation).getByRole("button", { name: "Pesquisar" }));
    expect(screen.getByRole("heading", { name: "Início" })).toBeTruthy();
    expect(screen.getAllByRole("searchbox")).toHaveLength(1);
    await waitFor(() => expect(document.activeElement).toBe(screen.getByRole("searchbox", { name: "Buscar animes" })));
    fireEvent.keyDown(window, { key: "f", ctrlKey: true });
    expect(document.activeElement).toBe(screen.getByRole("searchbox", { name: "Buscar animes" }));
  });
  it("envia a busca pelo campo compacto do cabeçalho", async () => {
    vi.mocked(api.Search).mockResolvedValue({ items: [], page: 1, hasNext: false, warnings: [] });
  vi.mocked(api.Preview).mockResolvedValue({} as Anime);
    await renderReadyApp();
    const input = await screen.findByRole("searchbox", { name: "Buscar animes" });
    fireEvent.change(input, { target: { value: "Frieren" } });
    fireEvent.submit(input.closest("form")!);
    await waitFor(() => expect(api.Search).toHaveBeenCalledWith(expect.any(String), "Frieren", 1, undefined));
  });
  it("ao selecionar um destaque da home, pesquisa pelo título canônico", async () => {
    const featured = { id: "anilist:101", provider: "anilist", title: "Demon Slayer", anilistId: 101, titles: ["Kimetsu no Yaiba"] } as Anime;
    vi.mocked(api.Discover).mockResolvedValue({ trending: [featured], seasonal: [], warning: "" });
    vi.mocked(api.Search).mockResolvedValue({ items: [], page: 1, hasNext: false, warnings: [] });
    await renderReadyApp();
    fireEvent.click(await screen.findByRole("button", { name: "Assistir" }));
    await waitFor(() => expect(api.Search).toHaveBeenCalledWith(expect.any(String), "Demon Slayer", 1, featured));
  });
  it("mostra Ver anime nas capas das prateleiras da Home e mantém a ação do card", async () => {
    const trending = { id: "anime-trending", provider: "anilist", title: "Demon Slayer", anilistId: 101 } as Anime;
    const seasonal = { id: "anime-seasonal", provider: "anilist", title: "Frieren" } as Anime;
    vi.mocked(api.Discover).mockResolvedValue({ trending: [trending], seasonal: [seasonal], warning: "" });
    vi.mocked(api.History).mockResolvedValue([{
      anime: { id: "anime-history", provider: "anilist", title: "Mob Psycho 100" },
      episode: { id: "episode-1", season: 1, number: 1 },
      position: 30,
      updated: 10,
      needsResolve: false,
    } as History]);
    vi.mocked(api.Search).mockResolvedValue({ items: [], page: 1, hasNext: false, warnings: [] });
    await renderReadyApp();

    await waitFor(() => expect(screen.getAllByText("Ver anime", { exact: true })).toHaveLength(3));
    const labels = screen.getAllByText("Ver anime", { exact: true });
    fireEvent.click(labels[1]);
    await waitFor(() => expect(api.Search).toHaveBeenCalledWith(expect.any(String), "Demon Slayer", 1, trending));
  });
  it("navega os destaques com as setas do teclado", async () => {
    const first = { id: "a", provider: "anilist", title: "Anime A" } as Anime;
    const second = { id: "b", provider: "anilist", title: "Anime B" } as Anime;
    vi.mocked(api.Discover).mockResolvedValue({ trending: [first, second], seasonal: [], warning: "" });
    await renderReadyApp();
    const hero = await screen.findByRole("button", { name: "Assistir" });
    fireEvent.keyDown(hero, { key: "ArrowRight" });
    expect(screen.getByRole("button", { name: "Destaque 2: Anime B" }).getAttribute("aria-pressed")).toBe("true");
  });
  it("renderiza a prévia acima dos carrosséis em uma camada de viewport", async () => {
    const featured = { id: "anime-1", provider: "anilist", title: "Frieren" } as Anime;
    vi.mocked(api.Discover).mockResolvedValue({ trending: [featured], seasonal: [], warning: "" });
    vi.mocked(api.Preview).mockResolvedValue({ title: "Frieren", description: "Resumo" } as Anime);
    await renderReadyApp();
    await screen.findByText("Frieren", { selector: ".card-title" });
    const card = document.querySelector(".card > button") as HTMLButtonElement;
    fireEvent.mouseEnter(card.closest("article")!);
    const preview = await screen.findByRole("tooltip");
    expect(preview.parentElement).toBe(document.body);
    expect((preview as HTMLElement).style.position).toBe("fixed");
    expect(preview.textContent).toContain("Resumo");
  });
  it("abre os downloads em cards com progresso e ação para o anime", async () => {
    vi.mocked(api.Downloads).mockResolvedValue([{
      id: "job-1",
      anime: { id: "anime-1", provider: "animefire", title: "Frieren", cover: "" },
      episode: { id: "ep-1", season: 2, number: 4, title: "A jornada", audio: "Dublado" },
      status: "downloading", percent: 42, speed: "2 MB/s", eta: "00:30", error: "", path: "", kind: "anime",
    }] as Download[]);
    await renderReadyApp();
    fireEvent.click(await screen.findByRole("button", { name: "Downloads, 1 ativos" }));
    expect(await screen.findByText("Frieren")).toBeTruthy();
    expect(screen.getByText("Temporada 2 · Episódio 4 · Dublado")).toBeTruthy();
    expect(screen.getByText("42%")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Abrir anime" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "Fechar downloads" })).toBeTruthy();
  });
  it("mostra ações de ícone acessíveis para arquivos offline e abre a pasta do arquivo", async () => {
    const file = { path: "D:\\Downloads\\Frieren\\Frieren - S01E1-JP.mkv", title: "Frieren", episode: 1, size: 1024, cover: "", kind: "anime" } as LocalFile;
    vi.mocked(api.LocalFiles).mockResolvedValue([file]);
    await renderReadyApp();
    const navigation = await screen.findByRole("navigation", { name: "Navegação principal" });
    fireEvent.click(within(navigation).getByRole("button", { name: "Downloads" }));
    expect(await screen.findByRole("heading", { name: "Disponíveis offline" })).toBeTruthy();
    fireEvent.click(await screen.findByRole("button", { name: "Abrir pasta de Frieren" }));
    await waitFor(() => expect(api.OpenLocalFolder).toHaveBeenCalledWith(file.path));
    expect(screen.getByRole("button", { name: "Reproduzir Frieren" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "Excluir Frieren" })).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Reproduzir" })).toBeNull();
    expect(screen.queryByRole("button", { name: "Excluir" })).toBeNull();
  });
  it("não exibe identificação das fontes na navegação nem nos cards", async () => {
    const result = {
      id: "1",
      provider: "animefire",
      title: "Resultado",
      titles: [],
      variants: [],
      url: "",
      cover: "",
      banner: "",
      description: "",
      audio: "",
      status: "",
      score: 0,
      year: 0,
      format: "",
      episodeCount: 0,
      anilistId: 0,
      malId: 0,
      season: 0,
    } satisfies Anime;
    vi.mocked(api.Search).mockResolvedValue({ items: [result], page: 1, hasNext: false, warnings: [] });
    const input = await searchScreen();
    fireEvent.change(input, { target: { value: "Resultado" } });
    fireEvent.submit(input.closest("form")!);
    await screen.findByText("Resultado");
    expect(document.body.textContent).not.toMatch(/AnimeFire|AnimesOnlineCC|BetterAnime/);
  });
  it("mostra skeletons discretos e permite cancelar a busca", async () => {
    let finishSearch!: (result: SearchResult) => void;
    vi.mocked(api.Search).mockImplementation(() => new Promise((resolve) => { finishSearch = resolve; }));
    const input = await searchScreen();
    fireEvent.change(input, { target: { value: "Naruto" } });
    fireEvent.submit(input.closest("form")!);
    expect(await screen.findByRole("status", { name: "Buscando animes" })).toBeTruthy();
    expect(document.querySelectorAll(".search-skeleton-grid .skeleton-card")).toHaveLength(10);
    fireEvent.click(screen.getByRole("button", { name: "Cancelar pesquisa" }));
    expect(api.Cancel).toHaveBeenCalledWith(expect.any(String));
    expect(screen.queryByRole("status", { name: "Buscando animes" })).toBeNull();
    await act(async () => finishSearch({ items: [], page: 1, hasNext: false, warnings: [] }));
    expect(screen.queryByRole("status", { name: "Buscando animes" })).toBeNull();
  });
  it("preserva resultados enquanto carrega a próxima página da busca", async () => {
    const first = { id: "first", provider: "animefire", title: "Primeiro resultado" } as Anime;
    const second = { id: "second", provider: "animefire", title: "Segundo resultado" } as Anime;
    let finishMore!: (result: SearchResult) => void;
    vi.mocked(api.Search)
      .mockResolvedValueOnce({ items: [first], page: 1, hasNext: true, warnings: [] })
      .mockImplementationOnce(() => new Promise((resolve) => { finishMore = resolve; }));
    const input = await searchScreen();
    fireEvent.change(input, { target: { value: "Anime" } });
    fireEvent.submit(input.closest("form")!);
    expect(await screen.findByText("Primeiro resultado")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Carregar mais" }));
    expect(screen.getByRole("status", { name: "Carregando mais resultados" })).toBeTruthy();
    expect(screen.getByText("Primeiro resultado")).toBeTruthy();
    expect(document.querySelector(".search-skeleton-grid")).toBeNull();
    await act(async () => finishMore({ items: [second], page: 2, hasNext: false, warnings: [] }));
    expect(await screen.findByText("Segundo resultado")).toBeTruthy();
  });
  it("exibe o lote da busca de uma vez, após receber a qualidade confirmada", async () => {
    const result = {
      id: "verified", provider: "animefire", title: "Verificado", titles: [], variants: [], url: "", cover: "", banner: "", description: "", audio: "", status: "", score: 0, year: 2011, format: "TV", episodeCount: 148, anilistId: 11061, malId: 0, season: 0,
    } satisfies Anime;
    let finishSearch!: (result: SearchResult) => void;
    vi.mocked(api.Search).mockImplementation(() => new Promise((resolve) => { finishSearch = resolve; }));
    const input = await searchScreen();
    fireEvent.change(input, { target: { value: "Verificado" } });
    fireEvent.submit(input.closest("form")!);
    await waitFor(() => expect(api.Search).toHaveBeenCalled());
    expect(screen.queryByText("Verificado")).toBeNull();
    expect(events.get("search-item")).toBeUndefined();
    await act(async () => finishSearch({ items: [{ ...result, availability: { maxHeight: 1080, quality: "Até 1080p", sourcesVerified: ["animefire", "onlinecc"], sampleEpisode: "E1" } }], page: 1, hasNext: false, warnings: [] }));
    expect(await screen.findByText("Verificado")).toBeTruthy();
    expect(screen.getByText("Até 1080p")).toBeTruthy();
    expect(screen.getByText("2011 · 148 eps.")).toBeTruthy();
    expect(document.querySelector(".quality-badge")?.getAttribute("title")).toContain("2 fonte(s) validada(s)");
  });
  it("busca a prévia pelo ID canônico para manter os episódios da adaptação correta", async () => {
    const anime = {
      id: "hunter-2011", provider: "animesonlinecc", title: "Hunter x Hunter", titles: [], variants: [], url: "", cover: "", banner: "", description: "", audio: "", status: "", score: 8.9, year: 2011, format: "TV", episodeCount: 148, anilistId: 11061, malId: 0, season: 0,
    } satisfies Anime;
    vi.mocked(api.Search).mockResolvedValue({ items: [anime], page: 1, hasNext: false, warnings: [] });
    vi.mocked(api.Preview).mockResolvedValue({ title: anime.title, score: 8.9, episodeCount: 148 } as Anime);
    const input = await searchScreen();
    fireEvent.change(input, { target: { value: "hunter" } });
    fireEvent.submit(input.closest("form")!);
    const title = await screen.findByText("Hunter x Hunter", { selector: ".card-title" });
    fireEvent.mouseEnter(title.closest("article")!);
    await waitFor(() => expect(api.Preview).toHaveBeenCalledWith(expect.any(String), "Hunter x Hunter", 11061));
    expect((await screen.findByRole("tooltip")).textContent).toContain("148 episódios");
  });
  it("mostra índice, aplica o tema imediatamente e salva preferências automaticamente", async () => {
    await renderReadyApp();
    await screen.findByRole("navigation", { name: "Navegação principal" });
    const main = await screen.findByRole("main");
    expect(main.closest(".app")?.getAttribute("data-theme")).toBe("system");
    fireEvent.click(await screen.findByRole("button", { name: "Configurações" }));
    expect(screen.getByRole("heading", { name: "Aparência" })).toBeTruthy();
    const settingsIndex = screen.getByRole("navigation", { name: "Índice das configurações" });
    expect(settingsIndex).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Salvar alterações" })).toBeNull();
    expect(api.SaveSettings).not.toHaveBeenCalled();
    fireEvent.click(within(settingsIndex).getByRole("button", { name: "Downloads" }));
    expect(within(settingsIndex).getByRole("button", { name: "Downloads" }).getAttribute("aria-current")).toBe("location");
    fireEvent.click(screen.getByRole("button", { name: "Claro" }));
    expect(main.closest(".app")?.getAttribute("data-theme")).toBe("light");
    expect(screen.getByText("Salvando…").textContent).toBe("Salvando…");
    await waitFor(() => expect(api.SaveSettings).toHaveBeenCalledWith({ ...settings, theme: "light" }));
    expect((await screen.findByText("Salvo")).textContent).toBe("Salvo");
  });
  it("coalesce mudanças rápidas em um salvamento com o estado mais recente", async () => {
    await renderReadyApp();
    fireEvent.click(await screen.findByRole("button", { name: "Configurações" }));
    fireEvent.click(screen.getByRole("button", { name: "Escuro" }));
    fireEvent.change(screen.getByLabelText("Escala da interface"), { target: { value: "1.25" } });
    await waitFor(() => expect(api.SaveSettings).toHaveBeenCalledTimes(1));
    expect(api.SaveSettings).toHaveBeenCalledWith({ ...settings, theme: "dark", uiScale: 1.25 });
    expect(await screen.findByText("125%")).toBeTruthy();
  });
  it("salva a opção de abertura e encerramento", async () => {
    await renderReadyApp();
    fireEvent.click(await screen.findByRole("button", { name: "Configurações" }));
    const skip = screen.getByLabelText("Abertura e encerramento") as HTMLSelectElement;
    expect(skip.value).toBe("ask");
    expect(Array.from(skip.options).map((option) => option.textContent)).toEqual(["Avisar e pular com Tab", "Pular sozinho", "Não pular"]);
    fireEvent.change(skip, { target: { value: "auto" } });
    await waitFor(() => expect(api.SaveSettings).toHaveBeenCalledTimes(1));
    expect(api.SaveSettings).toHaveBeenCalledWith({ ...settings, skipMode: "auto" });
  });
  it("serializa gravações enquanto uma chamada anterior ainda está em andamento", async () => {
    let finishFirst!: () => void;
    vi.mocked(api.SaveSettings).mockImplementationOnce(() => new Promise<void>((resolve) => { finishFirst = resolve; })).mockResolvedValue();
    await renderReadyApp();
    fireEvent.click(await screen.findByRole("button", { name: "Configurações" }));
    fireEvent.click(screen.getByRole("button", { name: "Escuro" }));
    await waitFor(() => expect(api.SaveSettings).toHaveBeenCalledTimes(1));
    fireEvent.click(screen.getByRole("switch", { name: "Próximo episódio automático" }));
    await act(async () => new Promise((resolve) => window.setTimeout(resolve, 400)));
    expect(api.SaveSettings).toHaveBeenCalledTimes(1);
    await act(async () => finishFirst());
    await waitFor(() => expect(api.SaveSettings).toHaveBeenCalledTimes(2));
    expect(api.SaveSettings).toHaveBeenNthCalledWith(2, { ...settings, theme: "dark", autoplay: false });
  });
  it("preserva uma preferência após falha e permite tentar salvar novamente", async () => {
    vi.mocked(api.SaveSettings).mockRejectedValueOnce(new Error("falha temporária")).mockResolvedValueOnce();
    await renderReadyApp();
    fireEvent.click(await screen.findByRole("button", { name: "Configurações" }));
    fireEvent.click(screen.getByRole("button", { name: "Escuro" }));
    expect(await screen.findByText("Não foi possível salvar.")).toBeTruthy();
    expect((screen.getByRole("button", { name: "Escuro" }) as HTMLButtonElement).getAttribute("aria-pressed")).toBe("true");
    fireEvent.click(screen.getByRole("button", { name: "Tentar novamente" }));
    await waitFor(() => expect(api.SaveSettings).toHaveBeenCalledTimes(2));
    expect(await screen.findByText("Salvo")).toBeTruthy();
  });
  it("mantém switches acessíveis, mostra campos condicionais e navega para gerenciar contas", async () => {
    const disconnected = [
      { provider: "discord", connected: false, id: 0, name: "", avatar: "", animeCount: 0, episodes: 0, minutes: 0, error: "" },
      { provider: "anilist", connected: false, id: 0, name: "", avatar: "", animeCount: 0, episodes: 0, minutes: 0, error: "" },
      { provider: "mal", connected: false, id: 0, name: "", avatar: "", animeCount: 0, episodes: 0, minutes: 0, error: "" },
    ] satisfies Account[];
    const connected = [
      disconnected[0],
      { ...disconnected[1], connected: true, id: 42, name: "Perfil AniList", animeCount: 12, episodes: 76 },
      disconnected[2],
    ] satisfies Account[];
    vi.mocked(api.Accounts).mockResolvedValueOnce(disconnected).mockResolvedValueOnce(disconnected).mockResolvedValueOnce(connected);
    await renderReadyApp();
    fireEvent.click(await screen.findByRole("button", { name: "Configurações" }));

    await screen.findByText("AniList");
    expect(Array.from(document.querySelectorAll<HTMLImageElement>(".settings-account-summary img")).map((img) => img.getAttribute("src"))).toEqual(["/discord.svg", "/anilist.ico", "/myanimelist.ico"]);
    expect(screen.getByRole("switch", { name: "Discord Rich Presence" })).toBeTruthy();
    expect(screen.getByText(/pelo menos 80%/)).toBeTruthy();
    const autoplay = screen.getByRole("switch", { name: "Próximo episódio automático" }) as HTMLInputElement;
    autoplay.focus();
    await userEvent.keyboard(" ");
    expect(autoplay.checked).toBe(false);
    fireEvent.click(screen.getByRole("switch", { name: "Fechar painel ao concluir" }));
    expect(screen.getByLabelText("Aguardar antes de fechar")).toBeTruthy();
    fireEvent.change(screen.getByLabelText("Player"), { target: { value: "custom" } });
    expect(screen.getByLabelText("Executável")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Gerenciar contas" }));
    expect(await screen.findByRole("heading", { name: "Contas conectadas" })).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Conectar AniList" }));
    await screen.findByText("Perfil AniList");
    expect(api.Login).toHaveBeenCalledWith("login", "anilist");
    expect(screen.getByText(/76 episódios/)).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Conectar MyAnimeList" }));
    await waitFor(() => expect(api.Login).toHaveBeenLastCalledWith("login", "mal"));
    fireEvent.click(screen.getByRole("button", { name: "Conectar Discord" }));
    await waitFor(() => expect(api.Login).toHaveBeenLastCalledWith("login", "discord"));
  });
  it("oculta domínios das fontes em mensagens comuns", async () => {
    vi.mocked(api.Search).mockRejectedValue(new Error("GET https://api.animefire.one/animes/pesquisar falhou"));
    const input = await searchScreen();
    fireEvent.change(input, { target: { value: "naruto" } });
    fireEvent.submit(input.closest("form")!);
    const alert = await screen.findByRole("alert");
    expect(alert.textContent).not.toMatch(/animefire|animesonlinecc|https?:\/\//i);
    expect(alert.textContent).toContain("serviço externo");
  });
  it("encerra o carregamento quando a pesquisa falha", async () => {
    vi.mocked(api.Search).mockRejectedValue(
      new Error("Fonte temporariamente indisponível"),
    );
    const input = await searchScreen();
    fireEvent.change(input, { target: { value: "naruto" } });
    fireEvent.submit(input.closest("form")!);
    await screen.findByRole("alert");
    expect(screen.queryByRole("status")).toBeNull();
    expect(screen.getByRole("alert").textContent).toContain(
      "Fonte temporariamente indisponível",
    );
  });
  it("descarta uma resposta antiga após uma nova busca", async () => {
    let resolveOld!: (r: SearchResult) => void;
    vi.mocked(api.Search)
      .mockImplementationOnce(
        () =>
          new Promise((r) => {
            resolveOld = r;
          }),
      )
      .mockResolvedValueOnce({
        items: [],
        page: 1,
        hasNext: false,
        warnings: [],
      });
    const input = await searchScreen();
    fireEvent.change(input, { target: { value: "antigo" } });
    fireEvent.submit(input.closest("form")!);
    fireEvent.change(input, { target: { value: "atual" } });
    fireEvent.submit(input.closest("form")!);
    await screen.findByText(/Nenhum anime encontrado/);
    await act(async () =>
      resolveOld({
        items: [],
        page: 1,
        hasNext: true,
        warnings: ["RESPOSTA ANTIGA"],
      }),
    );
    expect(screen.queryByText("RESPOSTA ANTIGA")).toBeNull();
    expect(screen.queryByRole("button", { name: "Carregar mais" })).toBeNull();
    expect(api.Cancel).toHaveBeenCalled();
  });
  it("mantém o painel fechado enquanto o download avança", async () => {
    const { container } = await renderReadyApp();
    await screen.findByTitle("Downloads");
    const toggle = container.querySelector<HTMLButtonElement>(".download-toggle")!;
    fireEvent.click(toggle);
    fireEvent.click(screen.getByRole("button", { name: "Fechar downloads" }));
    act(() =>
      events.get("download")?.({
        id: "d1",
        anime: { title: "Teste" },
        episode: { number: 1 },
        status: "downloading",
        percent: 42,
        kind: "anime",
      }),
    );
    await waitFor(() =>
      expect(screen.getByRole("button", { name: "Downloads, 1 ativos" })).toBeTruthy(),
    );
    expect(
      screen.queryByRole("region", { name: "Downloads" }),
    ).toBeNull();
  });
});
// Rail measures its layout (scrollWidth) after each render of its parent, so a
// layout read marks a render of the page that holds the shelves.
describe("renderização", () => {
  async function homeWithShelves() {
    vi.mocked(api.Discover).mockResolvedValue({
      trending: [{ id: "t1", provider: "anilist", title: "Demon Slayer" } as Anime, { id: "t2", provider: "anilist", title: "Frieren" } as Anime],
      seasonal: [{ id: "s1", provider: "anilist", title: "Mob Psycho 100" } as Anime],
      warning: "",
    });
    await renderReadyApp();
    await waitFor(() => expect(screen.getAllByText("Ver anime", { exact: true }).length).toBeGreaterThan(0));
  }

  it("atualiza só a barra do player quando muda a posição do vídeo", async () => {
    await homeWithShelves();
    const playing = { state: { playing: true, paused: false, position: 0, duration: 1440, eof: false, error: "" }, anime: { title: "Frieren", provider: "animefire" }, episode: { season: 1, number: 3 } };
    act(() => events.get("player")?.(playing));
    const layoutReads = vi.spyOn(Element.prototype, "scrollWidth", "get");
    for (let second = 1; second <= 30; second++) {
      act(() => events.get("player")?.({ ...playing, state: { ...playing.state, position: second } }));
    }
    expect(screen.getByText("0:30")).toBeTruthy();
    expect(layoutReads).not.toHaveBeenCalled();
    layoutReads.mockRestore();
  });

  it("não mede de novo as prateleiras a cada tecla na busca do cabeçalho", async () => {
    await homeWithShelves();
    const layoutReads = vi.spyOn(Element.prototype, "scrollWidth", "get");
    const input = screen.getAllByRole("searchbox", { name: "Buscar animes" })[0];
    for (const value of ["F", "Fr", "Fri", "Frie"]) fireEvent.change(input, { target: { value } });
    expect(layoutReads).not.toHaveBeenCalled();
    layoutReads.mockRestore();
  });
});
describe("interface leve", () => {
  afterEach(() => {
    delete document.documentElement.dataset.platform;
  });

  // A skeleton that never leaves keeps its shimmer animation running forever.
  it("troca o skeleton da Home pelo conteúdo vazio quando os destaques falham", async () => {
    vi.mocked(api.Discover).mockRejectedValue(new Error("AniList fora do ar"));
    const { container } = await renderReadyApp();
    await waitFor(() => expect(screen.getByRole("alert").textContent).toContain("AniList fora do ar"));
    expect(container.querySelector(".skeleton-grid")).toBeNull();
  });

  it("encerra o carregamento do histórico quando a leitura falha", async () => {
    vi.mocked(api.History).mockRejectedValue(new Error("banco indisponível"));
    await renderReadyApp();
    const navigation = await screen.findByRole("navigation", { name: "Navegação principal" });
    fireEvent.click(within(navigation).getByRole("button", { name: "Histórico" }));
    await waitFor(() => expect(screen.getByRole("alert").textContent).toContain("banco indisponível"));
    expect(screen.queryByRole("status", { name: "Carregando…" })).toBeNull();
  });

  it("marca a plataforma para o CSS desligar efeitos caros no Linux", async () => {
    vi.mocked(api.Initial).mockResolvedValue({ settings, version: "test", accounts: [], platform: "linux" });
    await renderReadyApp();
    await waitFor(() => expect(document.documentElement.dataset.platform).toBe("linux"));
  });

  // Each api.Image call carries the whole image as base64 over the Wails bridge.
  it("não pede de novo as mesmas imagens ao voltar para a Home", async () => {
    const covers = ["https://images.example/cache-1.jpg", "https://images.example/cache-2.jpg"];
    vi.mocked(api.Discover).mockResolvedValue({
      trending: [{ id: "c1", provider: "anilist", title: "Demon Slayer", cover: covers[0] } as Anime, { id: "c2", provider: "anilist", title: "Frieren", cover: covers[1] } as Anime],
      seasonal: [],
      warning: "",
    });
    vi.mocked(api.Image).mockImplementation(async (source: string) => `data:image/png;base64,${btoa(source)}`);
    globalThis.IntersectionObserver = class {
      constructor(private callback: IntersectionObserverCallback) {}
      observe(target: Element) { this.callback([{ isIntersecting: true, target } as IntersectionObserverEntry], this as unknown as IntersectionObserver); }
      disconnect() {}
    } as unknown as typeof IntersectionObserver;
    await renderReadyApp();
    await waitFor(() => covers.forEach((cover) => expect(api.Image).toHaveBeenCalledWith(cover)));
    const navigation = screen.getByRole("navigation", { name: "Navegação principal" });
    fireEvent.click(within(navigation).getByRole("button", { name: "Configurações" }));
    fireEvent.click(within(navigation).getByRole("button", { name: "Início" }));
    await screen.findAllByText("Ver anime", { exact: true });
    await act(async () => { await new Promise((resolve) => setTimeout(resolve, 20)); });
    for (const cover of covers) {
      expect(vi.mocked(api.Image).mock.calls.filter(([source]) => source === cover)).toHaveLength(1);
    }
  });
});
// docs/specs/downloads.md: DL-6, DL-7, DL-12 and DL-16 to DL-19.
describe("fila de downloads", () => {
  const job = (id: string, status: string, extra: Partial<Download> = {}): Download => ({
    id,
    anime: { id: `a-${id}`, provider: "animefire", title: `Anime ${id}`, cover: "" } as Anime,
    episode: { id: `e-${id}`, animeId: `a-${id}`, provider: "animefire", title: "", number: 1, season: 1, url: "", audio: "legendado" } as Episode,
    status, percent: 0, speed: "", eta: "", error: "", path: "", kind: "anime",
    ...extra,
  });
  const card = (title: string) => screen.getByText(title).closest("article") as HTMLElement;
  async function openDrawer(items: Download[]) {
    vi.mocked(api.Downloads).mockResolvedValue(items);
    const rendered = await renderReadyApp();
    fireEvent.click(rendered.container.querySelector<HTMLButtonElement>(".download-toggle")!);
    return screen.findByRole("region", { name: "Downloads" });
  }

  it("mostra os ativos primeiro e os finalizados do mais recente para o mais antigo", async () => {
    const region = await openDrawer([
      job("1", "done", { percent: 100 }),
      job("2", "failed", { percent: 40, error: "fonte indisponível" }),
      job("3", "downloading", { percent: 10 }),
      job("4", "queued"),
    ]);
    const titles = Array.from(region.querySelectorAll(".job-title")).map((title) => title.textContent);
    expect(titles).toEqual(["Anime 3", "Anime 4", "Anime 2", "Anime 1"]);
  });

  it("trunca o percentual e só mostra 100% no item concluído", async () => {
    await openDrawer([
      job("1", "downloading", { percent: 99.6 }),
      job("2", "failed", { percent: 99.9, error: "fonte indisponível" }),
      job("3", "done", { percent: 100 }),
    ]);
    expect(within(card("Anime 1")).getByText("99%")).toBeTruthy();
    expect(within(card("Anime 2")).getByText("99%")).toBeTruthy();
    expect(within(card("Anime 3")).getByText("100%")).toBeTruthy();
  });

  it("explica o erro do FFmpeg e guarda o texto técnico em Detalhes", async () => {
    const raw = "FFmpeg: [in#0/hls @ 000001812e244380] Error during demuxing: I/O error\n[in#0/hls @ 000001812e244380] Task finished with error code: -5 (I/O error) (exit status 0xfffffffb)";
    await openDrawer([
      job("1", "failed", { percent: 99.9, error: raw }),
      job("2", "failed", { error: "o servidor de vídeo não encontrou o arquivo deste episódio (HTTP 404)" }),
      job("3", "cancelled", { percent: 30, error: "context canceled" }),
    ]);
    expect(within(card("Anime 3")).getByRole("alert").textContent).toBe("O download foi interrompido antes de terminar.");
    const alert = within(card("Anime 1")).getByRole("alert");
    expect(alert.textContent).toBe("O download parou antes de terminar. Tente de novo.");
    const details = within(card("Anime 1")).getByText("Detalhes").closest("details") as HTMLDetailsElement;
    expect(details.open).toBe(false);
    expect(details.textContent).toContain("Error during demuxing: I/O error");
    expect(within(card("Anime 2")).getByRole("alert").textContent).toBe("o servidor de vídeo não encontrou o arquivo deste episódio (HTTP 404)");
    expect(within(card("Anime 2")).queryByText("Detalhes")).toBeNull();
  });

  it("tenta de novo pelo próprio card", async () => {
    vi.mocked(api.RetryDownload).mockResolvedValue(job("1", "queued"));
    await openDrawer([
      job("1", "failed", { percent: 50, error: "fonte indisponível" }),
      job("2", "interrupted", { percent: 12 }),
      job("3", "cancelled"),
      job("4", "done", { percent: 100 }),
    ]);
    expect(within(card("Anime 2")).getByRole("button", { name: "Tentar de novo" })).toBeTruthy();
    expect(within(card("Anime 3")).getByRole("button", { name: "Tentar de novo" })).toBeTruthy();
    expect(within(card("Anime 4")).queryByRole("button", { name: "Tentar de novo" })).toBeNull();
    fireEvent.click(within(card("Anime 1")).getByRole("button", { name: "Tentar de novo" }));
    await waitFor(() => expect(api.RetryDownload).toHaveBeenCalledWith("1"));
    expect(await within(card("Anime 1")).findByText("Na fila")).toBeTruthy();
  });

  it("remove itens finalizados da lista, um a um ou todos", async () => {
    const running = job("3", "downloading", { percent: 5 });
    vi.mocked(api.RemoveDownload).mockResolvedValue([job("2", "failed", { error: "fonte indisponível" }), running]);
    vi.mocked(api.ClearDownloads).mockResolvedValue([running]);
    await openDrawer([job("1", "done", { percent: 100 }), job("2", "failed", { error: "fonte indisponível" }), running]);
    expect(within(card("Anime 3")).queryByRole("button", { name: "Remover da lista" })).toBeNull();
    fireEvent.click(within(card("Anime 1")).getByRole("button", { name: "Remover da lista" }));
    await waitFor(() => expect(screen.queryByText("Anime 1")).toBeNull());
    expect(api.RemoveDownload).toHaveBeenCalledWith("1");
    fireEvent.click(screen.getByRole("button", { name: "Limpar finalizados" }));
    await waitFor(() => expect(screen.queryByText("Anime 2")).toBeNull());
    expect(api.ClearDownloads).toHaveBeenCalled();
    expect(screen.getByText("Anime 3")).toBeTruthy();
  });

  it("mostra a linha completa do episódio no tooltip", async () => {
    await openDrawer([job("1", "downloading", { episode: { id: "e-1", animeId: "a-1", provider: "animefire", title: "", number: 1, season: 1, url: "", audio: "legendado & dublado" } as Episode })]);
    const line = within(card("Anime 1")).getByText("Temporada 1 · Episódio 1 · legendado & dublado");
    expect(line.getAttribute("title")).toBe("Temporada 1 · Episódio 1 · legendado & dublado");
  });

  it("volta ao topo ao trocar de tela", async () => {
    const { container } = await renderReadyApp();
    const main = container.querySelector(".app main") as HTMLElement;
    const scrolled = vi.fn();
    Object.defineProperty(main, "scrollTop", { configurable: true, get: () => 0, set: scrolled });
    const navigation = await screen.findByRole("navigation", { name: "Navegação principal" });
    fireEvent.click(within(navigation).getByRole("button", { name: "Downloads" }));
    await waitFor(() => expect(scrolled).toHaveBeenCalledWith(0));
  });
});

describe("presença no Discord", () => {
  it("informa a seção aberta e a página do mangá lido", async () => {
    const cover = "https://uploads.mangadex.org/covers/manga-1/cover.jpg.256.jpg";
    const manga = { id: "manga-1", title: "One Piece", description: "", cover, status: "ongoing", languages: ["pt-br"] } as Manga;
    const chapter = { id: "chapter-1", title: "Romance Dawn", number: "1", volume: "1", language: "pt-br", pages: 2 } as Chapter;
    vi.mocked(api.MangaSearch).mockResolvedValue([manga]);
    vi.mocked(api.Chapters).mockResolvedValue([chapter]);
    vi.mocked(api.Pages).mockResolvedValue(["http://127.0.0.1/page-1", "http://127.0.0.1/page-2"]);
    await renderReadyApp();
    expect(api.SetSection).toHaveBeenLastCalledWith("home");
    const navigation = await screen.findByRole("navigation", { name: "Navegação principal" });
    fireEvent.click(within(navigation).getByRole("button", { name: "Mangás" }));
    await waitFor(() => expect(api.SetSection).toHaveBeenLastCalledWith("manga"));
    const search = screen.getByRole("searchbox", { name: "Buscar mangás" });
    fireEvent.change(search, { target: { value: "One Piece" } });
    fireEvent.submit(search.closest("form")!);
    fireEvent.click(await screen.findByRole("button", { name: /One Piece/ }));
    await waitFor(() => expect(api.SetSection).toHaveBeenLastCalledWith("chapters"));
    fireEvent.click(await screen.findByRole("button", { name: "Ler capítulo" }));
    expect(await screen.findByAltText("Página 1")).toBeTruthy();
    expect(api.SetSection).toHaveBeenLastCalledWith("reader");
    await waitFor(() => expect(api.SetReading).toHaveBeenCalledWith({ title: "One Piece", chapter: "Cap. 1", cover, page: 0, pages: 2 }));
    fireEvent.click(screen.getByRole("button", { name: /Capítulos/ }));
    await waitFor(() => expect(api.SetSection).toHaveBeenLastCalledWith("chapters"));
  });

  it("usa o título e a capa do arquivo na leitura offline", async () => {
    const cover = "https://uploads.mangadex.org/covers/dandadan/cover.jpg.256.jpg";
    const file: LocalFile = { path: "D:\\Downloads\\Dandadan\\cap-12.cbz", title: "Dandadan / Cap. 12 · O retorno", episode: 0, size: 2_000_000, cover, kind: "manga" };
    vi.mocked(api.LocalFiles).mockResolvedValue([file]);
    vi.mocked(api.OfflinePages).mockResolvedValue(["http://127.0.0.1/offline-1", "http://127.0.0.1/offline-2", "http://127.0.0.1/offline-3"]);
    await renderReadyApp();
    const navigation = await screen.findByRole("navigation", { name: "Navegação principal" });
    fireEvent.click(within(navigation).getByRole("button", { name: "Downloads" }));
    fireEvent.click(await screen.findByRole("button", { name: `Ler ${file.title}` }));
    expect(await screen.findByAltText("Página 1")).toBeTruthy();
    await waitFor(() => expect(api.SetReading).toHaveBeenCalledWith({ title: "Dandadan", chapter: "Cap. 12", cover, page: 0, pages: 3 }));
  });
});

describe("novidades da versão", () => {
  afterEach(() => {
    delete (window as { go?: unknown }).go;
  });
  const withWhatsNew = () =>
    vi.mocked(api.Initial).mockResolvedValue({ settings, version: "3.1.1", accounts: [], whatsNew: { version: "3.1.1", since: "" } });

  it("abre depois da splash, prende o foco e registra a versão ao continuar", async () => {
    withWhatsNew();
    await renderReadyApp();
    const dialog = await screen.findByRole("dialog", { name: "Downloads confiáveis no Windows" });
    expect(within(dialog).getByText("v3.1.1")).toBeTruthy();
    expect(within(dialog).getByText("Downloads concluem")).toBeTruthy();
    expect(within(dialog).getByText("Capa no Discord")).toBeTruthy();
    expect(within(dialog).getByText("Também nesta versão")).toBeTruthy();
    expect(document.querySelector(".app")?.hasAttribute("inert")).toBe(true);
    const next = within(dialog).getByRole("button", { name: "Continuar" });
    expect(document.activeElement).toBe(next);
    fireEvent.click(next);
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
    expect(api.MarkWhatsNewSeen).toHaveBeenCalledTimes(1);
    expect(document.querySelector(".app")?.hasAttribute("inert")).toBe(false);
    expect(document.activeElement).toBe(document.querySelector("main"));
  });

  it("não abre sem novidades", async () => {
    await renderReadyApp();
    await screen.findByRole("navigation", { name: "Navegação principal" });
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("fecha com Esc e com clique fora do cartão", async () => {
    withWhatsNew();
    await renderReadyApp();
    await screen.findByRole("dialog");
    fireEvent.keyDown(window, { key: "Escape" });
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
    expect(api.MarkWhatsNewSeen).toHaveBeenCalledTimes(1);
    fireEvent.click(screen.getByRole("button", { name: "Novidades da versão 3.1.1" }));
    const dialog = await screen.findByRole("dialog");
    fireEvent.mouseDown(dialog.parentElement!);
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
    expect(api.MarkWhatsNewSeen).toHaveBeenCalledTimes(1);
  });

  it("segura os atalhos do app enquanto está aberto", async () => {
    withWhatsNew();
    await renderReadyApp();
    await screen.findByRole("dialog");
    fireEvent.keyDown(window, { key: "k", ctrlKey: true });
    expect(screen.getByRole("dialog")).toBeTruthy();
    expect(document.activeElement).toBe(screen.getByRole("button", { name: "Continuar" }));
  });

  it("reabre pela versão na barra lateral e pelas Configurações sem registrar nada", async () => {
    vi.mocked(api.Initial).mockResolvedValue({ settings, version: "3.1.1", accounts: [] });
    const user = userEvent.setup();
    await renderReadyApp();
    const version = await screen.findByRole("button", { name: "Novidades da versão 3.1.1" });
    await user.click(version);
    const dialog = await screen.findByRole("dialog", { name: "Downloads confiáveis no Windows" });
    await user.click(within(dialog).getByRole("button", { name: "Continuar" }));
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
    expect(document.activeElement).toBe(version);
    const navigation = screen.getByRole("navigation", { name: "Navegação principal" });
    fireEvent.click(within(navigation).getByRole("button", { name: "Configurações" }));
    fireEvent.click(await screen.findByRole("button", { name: "Novidades desta versão" }));
    expect(await screen.findByRole("dialog")).toBeTruthy();
    expect(api.MarkWhatsNewSeen).not.toHaveBeenCalled();
  });

  it("abre as notas completas da versão no navegador", async () => {
    withWhatsNew();
    desktopMock.OpenLink.mockResolvedValue(undefined);
    await renderReadyApp();
    const dialog = await screen.findByRole("dialog");
    fireEvent.click(within(dialog).getByRole("button", { name: /Notas completas/ }));
    expect(desktopMock.OpenLink).toHaveBeenCalledWith("https://github.com/henriqqw/AnimeCaos/releases/tag/v3.1.1");
  });

  it("espera a próxima abertura quando há uma atualização para instalar", async () => {
    withWhatsNew();
    (window as { go?: unknown }).go = { app: { Service: { StartupUpdateStatus: () => undefined } } };
    vi.mocked(api.StartupUpdateStatus).mockResolvedValue({ state: "pending", percent: 0, version: "3.2.0", done: true });
    await renderReadyApp();
    expect(await screen.findByText(/Versão 3\.2\.0 disponível/)).toBeTruthy();
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(api.MarkWhatsNewSeen).not.toHaveBeenCalled();
  });

  it("mostra recolhidas as versões que a pessoa pulou", () => {
    const releases: WhatsNewRelease[] = [
      { version: "3.3.0", date: "2027-02-01", headline: "Versão atual", items: [{ icon: "play", title: "Item atual", text: "Texto." }] },
      { version: "3.2.0", date: "2027-01-01", headline: "Versão pulada", items: [{ icon: "manga", title: "Item pulado", text: "Texto." }] },
      { version: "3.1.1", date: "2026-12-07", headline: "Versão já vista", items: [{ icon: "list", title: "Item visto", text: "Texto." }] },
    ];
    render(<WhatsNewDialog version="3.3.0-rc1" since="3.1.1" theme="dark" scale={1} releases={releases} renderIcon={() => null} openLink={() => {}} onClose={() => {}} />);
    const dialog = screen.getByRole("dialog", { name: "Versão atual" });
    expect(dialog.closest(".whats-new")?.getAttribute("data-theme")).toBe("dark");
    expect(within(dialog).getByText("Também desde a v3.1.1")).toBeTruthy();
    const skipped = within(dialog).getByText("Versão pulada").closest("details");
    expect(skipped?.open).toBe(false);
    expect(within(dialog).queryByText("Versão já vista")).toBeNull();
  });
});

describe("backup e restauração", () => {
  const openSettings = async () => {
    await renderReadyApp();
    fireEvent.click(await screen.findByRole("button", { name: "Configurações" }));
  };
  it("exporta pelo diálogo do sistema e diz o que o arquivo leva", async () => {
    desktopMock.ExportBackup.mockResolvedValueOnce(null).mockResolvedValueOnce({ path: "D:\\Backups\\animecaos.json", library: 3, history: 40, manga: 1, activity: 120, skipped: 0 });
    await openSettings();
    const exportButton = screen.getByRole("button", { name: "Exportar backup" }) as HTMLButtonElement;
    fireEvent.click(exportButton);
    await waitFor(() => expect(desktopMock.ExportBackup).toHaveBeenCalledTimes(1));
    await waitFor(() => expect(exportButton.disabled).toBe(false));
    expect(screen.queryByText(/Backup salvo/)).toBeNull();
    fireEvent.click(exportButton);
    expect(await screen.findByText("Backup salvo em D:\\Backups\\animecaos.json, com 3 animes da Minha Lista, 40 entradas do histórico, 1 mangá em leitura, 120 episódios e capítulos concluídos e as preferências.")).toBeTruthy();
  });
  it("restaura, aplica as preferências sem salvar as antigas por cima e permite desfazer", async () => {
    const restored = { ...settings, theme: "dark" as const, audio: "dublado" };
    desktopMock.RestoreBackup.mockResolvedValue({
      createdAt: "2026-12-10T12:00:00Z",
      library: { added: 2, updated: 0, kept: 1 },
      history: { added: 5, updated: 1, kept: 3 },
      manga: { added: 0, updated: 0, kept: 0 },
      activity: { added: 15, updated: 0, kept: 2 },
      ignored: 0,
      preferences: "applied",
      settings: restored,
    } satisfies RestoreSummary);
    vi.mocked(api.LastRestore).mockResolvedValueOnce({ undoable: false, restoredAt: "" }).mockResolvedValue({ undoable: true, restoredAt: "2026-12-14T15:04:00Z" });
    vi.mocked(api.UndoRestore).mockResolvedValue({ restored: 7, kept: 1, preferences: true, settings });
    await openSettings();
    const app = (await screen.findByRole("main")).closest(".app")!;
    expect(screen.queryByRole("button", { name: "Desfazer restauração" })).toBeNull();
    const libraryCalls = vi.mocked(api.Library).mock.calls.length;
    // A theme change still waiting to be saved holds the settings from before the restore.
    fireEvent.click(screen.getByRole("button", { name: "Claro" }));
    fireEvent.click(screen.getByRole("button", { name: "Restaurar backup" }));
    expect(await screen.findByText("Backup de 10/12/2026 restaurado. Novos: 2 animes da Minha Lista, 5 entradas do histórico e 15 episódios e capítulos concluídos. Atualizados pelo backup: 1 entrada do histórico. Já em dia: 6 itens. Preferências aplicadas.")).toBeTruthy();
    expect(app.getAttribute("data-theme")).toBe("dark");
    expect(localStorage.getItem("animecaos-theme")).toBe("dark");
    expect((screen.getByLabelText("Áudio preferido") as HTMLSelectElement).value).toBe("dublado");
    expect(vi.mocked(api.Library).mock.calls.length).toBe(libraryCalls + 1);
    await act(async () => new Promise((resolve) => window.setTimeout(resolve, 400)));
    expect(api.SaveSettings).not.toHaveBeenCalled();

    fireEvent.click(await screen.findByRole("button", { name: "Desfazer restauração" }));
    expect(await screen.findByText("Restauração desfeita. 7 itens voltaram ao que eram antes. 1 item mudou depois da restauração e ficou como está. As preferências que vieram do backup voltaram ao que eram.")).toBeTruthy();
    expect(app.getAttribute("data-theme")).toBe("system");
    expect(screen.queryByRole("button", { name: "Desfazer restauração" })).toBeNull();
    expect(api.SaveSettings).not.toHaveBeenCalled();
  });
  it("diz por que um arquivo não foi restaurado", async () => {
    desktopMock.RestoreBackup.mockRejectedValue("este arquivo não é um backup do AnimeCaos");
    await openSettings();
    fireEvent.click(screen.getByRole("button", { name: "Restaurar backup" }));
    expect((await screen.findByText("este arquivo não é um backup do AnimeCaos")).getAttribute("role")).toBe("alert");
  });
});

describe("importação da lista", () => {
  const accounts = [
    { provider: "discord", connected: true, id: 0, name: "Perfil Discord", avatar: "", animeCount: 0, episodes: 0, minutes: 0, error: "" },
    { provider: "anilist", connected: true, id: 42, name: "Perfil AniList", avatar: "", animeCount: 12, episodes: 76, minutes: 0, error: "" },
    { provider: "mal", connected: true, id: 7, name: "Perfil MAL", avatar: "", animeCount: 3, episodes: 10, minutes: 0, error: "" },
  ] satisfies Account[];
  const openAccountsFromEmptyList = async () => {
    vi.mocked(api.Accounts).mockResolvedValue(accounts);
    await renderReadyApp();
    fireEvent.click(await screen.findByRole("button", { name: "Minha Lista" }));
    fireEvent.click(await screen.findByRole("button", { name: "Abrir Contas" }));
    await screen.findByText("Perfil MAL");
  };
  it("abre Contas pela Minha Lista vazia, importa e diz o que entrou e o que ficou de fora", async () => {
    vi.mocked(api.ImportList).mockResolvedValue({ provider: "mal", added: 3, existing: 2, adult: 1, unmatched: ["Sem AniList", "Outro", "A", "B", "C", "D"] });
    await openAccountsFromEmptyList();
    expect(within(screen.getByText("Perfil Discord").closest("article")!).queryByRole("button", { name: "Importar lista" })).toBeNull();
    const libraryCalls = vi.mocked(api.Library).mock.calls.length;
    const mal = screen.getByText("Perfil MAL").closest("article")!;
    fireEvent.click(within(mal).getByRole("button", { name: "Importar lista" }));
    expect(await within(mal).findByText("3 animes entraram na Minha Lista. 2 já estavam lá. 1 título adulto ficou de fora. 6 títulos ficaram sem correspondência no AniList: Sem AniList, Outro, A, B, C e mais 1.")).toBeTruthy();
    expect(api.ImportList).toHaveBeenCalledWith(expect.any(String), "mal");
    expect(vi.mocked(api.Library).mock.calls.length).toBe(libraryCalls + 1);
  });
  it("diz quando a lista não tem nada para importar e não recarrega a Minha Lista", async () => {
    vi.mocked(api.ImportList).mockResolvedValue({ provider: "anilist", added: 0, existing: 0, adult: 0, unmatched: [] });
    await openAccountsFromEmptyList();
    const libraryCalls = vi.mocked(api.Library).mock.calls.length;
    const anilist = screen.getByText("Perfil AniList").closest("article")!;
    fireEvent.click(within(anilist).getByRole("button", { name: "Importar lista" }));
    expect(await within(anilist).findByText("Nada em Assistindo ou Planejo assistir no AniList.")).toBeTruthy();
    expect(vi.mocked(api.Library).mock.calls.length).toBe(libraryCalls);
  });
});
