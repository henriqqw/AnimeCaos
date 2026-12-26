import { useCallback, useEffect, useRef, useState } from "react";
import { callNative, subscribeNativeEvents } from "./bridge";
import CatalogView from "./CatalogView";
import MangaView from "./MangaView";
import { popOverlay, pushOverlay } from "./overlayHistory";
import type {
  Account,
  Anime,
  Detail,
  Discovery,
  DownloadItem,
  Episode,
  Health,
  HistoryItem,
  MangaProgress,
  MobileSettings,
  PlayerAck,
  SearchResult,
  Tab,
} from "./types";
import {
  animeMeta,
  audioLabel,
  chapterLabel,
  EmptyState,
  ErrorBanner,
  formatDuration,
  formatEpisodeNumber,
  Icon,
  LoadingLine,
  mangaCoverUrl,
  Poster,
  PosterCard,
  posterOf,
  providerLabel,
  Shelf,
  ShelfRow,
  SkeletonRow,
  type IconName,
} from "./ui";

type DetailsState = { anime: Anime; detail?: Detail; loading: boolean; error: string };

const TABS: Array<{ id: Tab; label: string; icon: IconName }> = [
  { id: "home", label: "Início", icon: "home" },
  { id: "catalog", label: "Catálogo", icon: "grid" },
  { id: "search", label: "Busca", icon: "search" },
  { id: "manga", label: "Mangás", icon: "book" },
  { id: "library", label: "Biblioteca", icon: "library" },
  { id: "settings", label: "Ajustes", icon: "settings" },
];

const EPISODE_CHUNK = 60;
const DOWNLOAD_CHUNK = 100;
const DETAILS_OVERLAY = "anime-details";

export default function App() {
  const [health, setHealth] = useState<Health>();
  const [healthError, setHealthError] = useState("");
  const [settings, setSettings] = useState<MobileSettings>();
  const [settingsError, setSettingsError] = useState("");
  const [saveState, setSaveState] = useState<"idle" | "saving" | "saved">("idle");
  const [accounts, setAccounts] = useState<Account[]>([]);
  const [accountsError, setAccountsError] = useState("");
  const [accountOperation, setAccountOperation] = useState("");
  const [tab, setTab] = useState<Tab>("home");
  const [discovery, setDiscovery] = useState<Discovery>();
  const [discoveryLoading, setDiscoveryLoading] = useState(true);
  const [discoveryError, setDiscoveryError] = useState("");
  const [library, setLibrary] = useState<Anime[]>([]);
  const [libraryError, setLibraryError] = useState("");
  const [history, setHistory] = useState<HistoryItem[]>([]);
  const [historyError, setHistoryError] = useState("");
  const [mangaProgress, setMangaProgress] = useState<MangaProgress[]>([]);
  const [mangaResume, setMangaResume] = useState<{ item: MangaProgress; nonce: number } | null>(null);
  const [downloads, setDownloads] = useState<DownloadItem[]>([]);
  const [downloadsError, setDownloadsError] = useState("");
  const [downloadBusy, setDownloadBusy] = useState(false);
  const [libraryTab, setLibraryTab] = useState<"list" | "history" | "downloads" | "manga">("list");
  const [searchQuery, setSearchQuery] = useState("");
  const [searchResult, setSearchResult] = useState<SearchResult>();
  const [searchResultQuery, setSearchResultQuery] = useState("");
  const [searchLoading, setSearchLoading] = useState(false);
  const [searchError, setSearchError] = useState("");
  const [details, setDetails] = useState<DetailsState>();
  const [playingKey, setPlayingKey] = useState("");
  const [playError, setPlayError] = useState("");
  const [toast, setToast] = useState("");
  const [clearingCache, setClearingCache] = useState(false);

  const contentRef = useRef<HTMLDivElement>(null);
  const settingsRef = useRef<MobileSettings | undefined>(undefined);
  const saveQueue = useRef<Promise<void>>(Promise.resolve());
  const saveRevision = useRef(0);
  const searchController = useRef<AbortController | undefined>(undefined);
  const searchRevision = useRef(0);
  const searchRequestedPage = useRef(1);
  const detailsController = useRef<AbortController | undefined>(undefined);
  const detailsRevision = useRef(0);
  const playController = useRef<AbortController | undefined>(undefined);
  const toastTimer = useRef<number | undefined>(undefined);
  const resumeNonce = useRef(0);

  function notify(message: string) {
    setToast(message);
    if (toastTimer.current) window.clearTimeout(toastTimer.current);
    toastTimer.current = window.setTimeout(() => setToast(""), 4500);
  }

  const refreshHistory = useCallback(async () => {
    try {
      const items = await callNative<HistoryItem[]>("history.get", {});
      if (!Array.isArray(items)) throw new Error("Resposta inválida do histórico.");
      setHistory(items);
      setHistoryError("");
    } catch (reason) {
      setHistoryError(reason instanceof Error ? reason.message : "Não foi possível carregar o histórico.");
    }
  }, []);

  const refreshDownloads = useCallback(async () => {
    try {
      const items = await callNative<DownloadItem[]>("download.list", {});
      if (!Array.isArray(items)) throw new Error("Resposta inválida dos downloads.");
      setDownloads(items);
      setDownloadsError("");
    } catch (reason) {
      setDownloadsError(reason instanceof Error ? reason.message : "Não foi possível carregar os downloads.");
    }
  }, []);

  // Theme and text scale are owned by the root element so overlays and portals
  // inherit them.
  useEffect(() => {
    const root = document.documentElement;
    const systemTheme = window.matchMedia?.("(prefers-color-scheme: light)");
    const applyTheme = () => {
      root.dataset.theme = settings?.theme === "system"
        ? systemTheme?.matches ? "light" : "dark"
        : settings?.theme === "light" ? "light" : "dark";
    };
    applyTheme();
    systemTheme?.addEventListener?.("change", applyTheme);
    // The stylesheet uses px sizes, so Chromium's CSS zoom applies the chosen
    // UI scale consistently across posters, lists and the manga reader.
    root.style.zoom = settings && settings.uiScale !== 1 ? String(settings.uiScale) : "";
    return () => systemTheme?.removeEventListener?.("change", applyTheme);
  }, [settings?.theme, settings?.uiScale, settings]);

  useEffect(() => {
    let active = true;
    const unsubscribe = subscribeNativeEvents((event) => {
      if (!active) return;
      if (event.name === "history.changed") void refreshHistory();
      if (event.name === "download.changed") void refreshDownloads();
    });

    callNative<Health>("system.health")
      .then((value) => { if (active) setHealth(value); })
      .catch((reason: unknown) => {
        if (active) setHealthError(reason instanceof Error ? reason.message : "Falha ao iniciar o AnimeCaos.");
      });
    callNative<MobileSettings>("settings.get")
      .then((value) => {
        if (!active) return;
        settingsRef.current = value;
        setSettings(value);
      })
      .catch((reason: unknown) => {
        if (active) setSettingsError(reason instanceof Error ? reason.message : "Não foi possível carregar as configurações.");
      });
    callNative<Account[]>("accounts.profiles")
      .then((items) => { if (active && Array.isArray(items)) setAccounts(items); })
      .catch((reason: unknown) => {
        if (active) setAccountsError(reason instanceof Error ? reason.message : "Não foi possível carregar as contas.");
      });
    callNative<Anime[]>("library.get", {})
      .then((items) => {
        if (!active) return;
        if (!Array.isArray(items)) throw new Error("Resposta inválida da Minha Lista.");
        setLibrary(items);
        setLibraryError("");
      })
      .catch((reason: unknown) => {
        if (active) setLibraryError(reason instanceof Error ? reason.message : "Não foi possível carregar a Minha Lista.");
      });
    void refreshHistory();
    void refreshDownloads();
    callNative<MangaProgress[]>("manga.progress.get", {})
      .then((items) => { if (active && Array.isArray(items)) setMangaProgress(items); })
      .catch(() => undefined);
    callNative<Discovery>("catalog.discover", {})
      .then((value) => {
        if (!active) return;
        if (!Array.isArray(value?.trending) || !Array.isArray(value?.seasonal)) throw new Error("Resposta inválida do catálogo.");
        setDiscovery(value);
        setDiscoveryError("");
      })
      .catch((reason: unknown) => {
        if (active) setDiscoveryError(reason instanceof Error ? reason.message : "Não foi possível carregar a descoberta.");
      })
      .finally(() => { if (active) setDiscoveryLoading(false); });

    return () => {
      active = false;
      searchController.current?.abort();
      detailsController.current?.abort();
      playController.current?.abort();
      unsubscribe();
    };
  }, [refreshDownloads, refreshHistory]);

  useEffect(() => () => {
    if (toastTimer.current) window.clearTimeout(toastTimer.current);
  }, []);

  const detailsOpen = details !== undefined;
  const downloadOverview = summarizeDownloads(downloads);
  const downloadOverviewParts = [
    downloadOverview.downloading > 0 ? `${downloadOverview.downloading} baixando` : "",
    downloadOverview.queued > 0 ? `${downloadOverview.queued} na fila` : "",
    downloadOverview.completed > 0 ? `${downloadOverview.completed} offline` : "",
    downloadOverview.failed > 0 ? `${downloadOverview.failed} com falha` : "",
  ].filter(Boolean);
  const downloadOverviewMeta = [
    ...downloadOverviewParts,
    downloadOverview.storedBytes > 0 ? `${formatBytes(downloadOverview.storedBytes)} usados` : "",
  ].filter(Boolean).join(" · ");

  useEffect(() => {
    if (!detailsOpen) return;
    pushOverlay(DETAILS_OVERLAY);
    const handlePopState = () => resetDetails();
    window.addEventListener("popstate", handlePopState);
    return () => window.removeEventListener("popstate", handlePopState);
  }, [detailsOpen]);

  function selectTab(next: Tab) {
    setTab(next);
    try {
      contentRef.current?.scrollTo({ top: 0 });
    } catch {
      // jsdom and older WebViews may not implement scrollTo; ignoring is safe.
    }
  }

  async function loadDiscovery() {
    setDiscoveryLoading(true);
    setDiscoveryError("");
    try {
      const value = await callNative<Discovery>("catalog.discover", {});
      if (!Array.isArray(value?.trending) || !Array.isArray(value?.seasonal)) throw new Error("Resposta inválida do catálogo.");
      setDiscovery(value);
    } catch (reason) {
      setDiscoveryError(reason instanceof Error ? reason.message : "Não foi possível carregar a descoberta.");
    } finally {
      setDiscoveryLoading(false);
    }
  }

  async function loadSettings() {
    setSettingsError("");
    try {
      const value = await callNative<MobileSettings>("settings.get");
      settingsRef.current = value;
      setSettings(value);
    } catch (reason) {
      setSettingsError(reason instanceof Error ? reason.message : "Não foi possível carregar as configurações.");
    }
  }

  async function openDetails(anime: Anime) {
    if (!anime.id || !anime.provider || !anime.title) {
      notify("Este item não tem dados suficientes para abrir os detalhes.");
      return;
    }
    detailsController.current?.abort();
    playController.current?.abort();
    const controller = new AbortController();
    detailsController.current = controller;
    const revision = ++detailsRevision.current;
    setDetails({ anime, loading: true, error: "" });
    setPlayError("");
    setPlayingKey("");
    setLibraryError("");
    try {
      const value = await callNative<Detail>("catalog.details", { anime }, { signal: controller.signal });
      if (!value?.anime || !Array.isArray(value.episodes)) throw new Error("Resposta inválida ao carregar os episódios.");
      if (revision === detailsRevision.current) {
        setDetails((current) => (current ? { ...current, detail: value, loading: false } : current));
      }
    } catch (reason) {
      if (controller.signal.aborted || (reason instanceof DOMException && reason.name === "AbortError")) return;
      if (revision === detailsRevision.current) {
        setDetails((current) => (current ? { ...current, error: reason instanceof Error ? reason.message : "Não foi possível carregar os detalhes agora.", loading: false } : current));
      }
    }
  }

  function resetDetails() {
    detailsController.current?.abort();
    detailsRevision.current++;
    playController.current?.abort();
    setDetails(undefined);
    setPlayError("");
    setPlayingKey("");
    setLibraryError("");
  }

  function closeDetails() {
    if (!popOverlay(DETAILS_OVERLAY)) resetDetails();
  }

  async function toggleFavorite(anime: Anime) {
    const enabled = !library.some((item) => item.provider === anime.provider && item.id === anime.id);
    setLibraryError("");
    try {
      const items = await callNative<Anime[]>("library.favorite", { anime, enabled });
      if (!Array.isArray(items)) throw new Error("Resposta inválida ao atualizar a Minha Lista.");
      setLibrary(items);
      notify(enabled ? "Adicionado à Minha Lista." : "Removido da Minha Lista.");
    } catch (reason) {
      const message = reason instanceof Error ? reason.message : "Não foi possível atualizar a Minha Lista.";
      setLibraryError(message);
      notify(message);
    }
  }

  async function removeHistory(key: string) {
    setHistoryError("");
    try {
      const items = await callNative<HistoryItem[]>("history.remove", { key });
      if (!Array.isArray(items)) throw new Error("Resposta inválida ao remover do histórico.");
      setHistory(items);
    } catch (reason) {
      setHistoryError(reason instanceof Error ? reason.message : "Não foi possível remover o histórico.");
    }
  }

  async function runSearch(page = 1, overrideQuery?: string) {
    const query = (overrideQuery ?? searchQuery).trim();
    if (!query) {
      setSearchError("Digite um título para pesquisar.");
      setSearchResult(undefined);
      return;
    }
    if (overrideQuery !== undefined) setSearchQuery(query);
    searchController.current?.abort();
    const controller = new AbortController();
    searchController.current = controller;
    const revision = ++searchRevision.current;
    searchRequestedPage.current = page;
    setSearchLoading(true);
    setSearchError("");
    setSearchResultQuery(query);
    setSearchResult(undefined);
    try {
      const value = await callNative<SearchResult>("catalog.search", { query, page }, { signal: controller.signal });
      if (!Array.isArray(value?.items) || !Array.isArray(value?.warnings) || value.page !== page) throw new Error("Resposta inválida da pesquisa.");
      if (revision === searchRevision.current) setSearchResult(value);
    } catch (reason) {
      if (controller.signal.aborted || (reason instanceof DOMException && reason.name === "AbortError")) return;
      if (revision === searchRevision.current) setSearchError(reason instanceof Error ? reason.message : "Não foi possível pesquisar agora.");
    } finally {
      if (revision === searchRevision.current) setSearchLoading(false);
    }
  }

  async function playEpisode(anime: Anime, episode: Episode, audioOverride?: string) {
    const key = `${episode.provider}:${episode.id}`;
    playController.current?.abort();
    const controller = new AbortController();
    playController.current = controller;
    setPlayingKey(key);
    setPlayError("");
    try {
      // A completed download is tied to the audio it was downloaded in, so
      // "Assistir offline" must not depend on the current settings audio.
      const audio = audioOverride === "legendado" || audioOverride === "dublado"
        ? audioOverride
        : settingsRef.current?.audio || "legendado";
      const ack = await callNative<PlayerAck>("player.prepare", {
        anime,
        episode,
        audio,
      }, { signal: controller.signal });
      if (controller.signal.aborted) return;
      const extras = [
        ack?.offline ? "Offline" : "",
        audioLabel(ack?.audio),
        ack?.quality && ack.quality !== "auto" ? ack.quality : "",
        ack?.selectedSource ? providerLabel(ack.selectedSource) : "",
      ].filter(Boolean).join(" · ");
      const episodeLabel = `episódio ${formatEpisodeNumber(episode.number)}`;
      if (ack?.resume && ack.startPosition > 3) {
        notify(`Retomando ${episodeLabel} de ${formatDuration(ack.startPosition)}${extras ? ` · ${extras}` : ""}`);
      } else {
        notify(`Abrindo ${episodeLabel}${extras ? ` · ${extras}` : ""}`);
      }
      void refreshHistory();
    } catch (reason) {
      if (controller.signal.aborted || (reason instanceof DOMException && reason.name === "AbortError")) return;
      const message = reason instanceof Error ? reason.message : "Não foi possível preparar este episódio.";
      setPlayError(message);
      notify(message);
    } finally {
      if (!controller.signal.aborted) setPlayingKey("");
    }
  }

  async function enqueueDownloads(anime: Anime, episodes: Episode[], audioOverride?: string) {
    if (episodes.length === 0) return;
    setDownloadBusy(true);
    setDownloadsError("");
    try {
      const chunks: Episode[][] = [];
      for (let index = 0; index < episodes.length; index += DOWNLOAD_CHUNK) {
        chunks.push(episodes.slice(index, index + DOWNLOAD_CHUNK));
      }
      const audio = audioOverride === "legendado" || audioOverride === "dublado"
        ? audioOverride
        : settingsRef.current?.audio || "legendado";
      let latest: DownloadItem[] = downloads;
      for (const chunk of chunks) {
        const items = await callNative<DownloadItem[]>("download.enqueue", {
          anime,
          episodes: chunk,
          audio,
        });
        if (!Array.isArray(items)) throw new Error("Resposta inválida ao enfileirar downloads.");
        latest = items;
      }
      setDownloads(latest);
      notify(`${episodes.length} ${episodes.length === 1 ? "episódio adicionado" : "episódios adicionados"} à fila de downloads offline.`);
    } catch (reason) {
      const message = reason instanceof Error ? reason.message : "Não foi possível adicionar o download.";
      setDownloadsError(message);
      notify(message);
      void refreshDownloads();
    } finally {
      setDownloadBusy(false);
    }
  }

  async function removeDownload(key: string) {
    setDownloadBusy(true);
    setDownloadsError("");
    try {
      const items = await callNative<DownloadItem[]>("download.remove", { key });
      if (!Array.isArray(items)) throw new Error("Resposta inválida ao remover o download.");
      setDownloads(items);
    } catch (reason) {
      const message = reason instanceof Error ? reason.message : "Não foi possível remover o download.";
      setDownloadsError(message);
      notify(message);
    } finally {
      setDownloadBusy(false);
    }
  }

  async function retryFailedDownloads() {
    const failed = downloads.filter((item) => item.status === "failed");
    if (failed.length === 0) return;
    setDownloadBusy(true);
    setDownloadsError("");
    try {
      let latest: DownloadItem[] = downloads;
      for (const item of failed) {
        const items = await callNative<DownloadItem[]>("download.enqueue", {
          anime: item.anime,
          episodes: [item.episode],
          audio: item.audio,
        });
        if (!Array.isArray(items)) throw new Error("Resposta inválida ao reenfileirar os downloads.");
        latest = items;
      }
      setDownloads(latest);
      notify(
        failed.length === 1
          ? "1 download falho adicionado de volta à fila."
          : `${failed.length} downloads falhos adicionados de volta à fila.`,
      );
    } catch (reason) {
      const message = reason instanceof Error ? reason.message : "Não foi possível reenfileirar os downloads falhos.";
      setDownloadsError(message);
      notify(message);
      void refreshDownloads();
    } finally {
      setDownloadBusy(false);
    }
  }

  function saveSettings(next: MobileSettings) {
    settingsRef.current = next;
    setSettings(next);
    setSettingsError("");
    setSaveState("saving");
    const revision = ++saveRevision.current;
    saveQueue.current = saveQueue.current.catch(() => undefined).then(async () => {
      try {
        const saved = await callNative<MobileSettings>("settings.save", next);
        if (revision === saveRevision.current) {
          settingsRef.current = saved;
          setSettings(saved);
          setSaveState("saved");
        }
      } catch (reason) {
        if (revision === saveRevision.current) {
          setSaveState("idle");
          setSettingsError(reason instanceof Error ? reason.message : "Não foi possível salvar as configurações.");
        }
      }
    });
  }

  function updateSetting<K extends keyof MobileSettings>(key: K, value: MobileSettings[K]) {
    const current = settingsRef.current;
    if (current) saveSettings({ ...current, [key]: value });
  }

  function retrySave() {
    const current = settingsRef.current;
    if (current) saveSettings(current);
  }

  async function accountAction(provider: string, action: "login" | "logout") {
    setAccountOperation(`${provider}.${action}`);
    setAccountsError("");
    try {
      const items = await callNative<Account[]>(`accounts.${action}`, { provider });
      setAccounts(items);
    } catch (reason) {
      setAccountsError(reason instanceof Error ? reason.message : "A operação de conta falhou.");
    } finally {
      setAccountOperation("");
    }
  }

  async function clearCache() {
    setClearingCache(true);
    try {
      await callNative("system.clearCache", {});
      notify("Cache de catálogo limpo.");
    } catch (reason) {
      notify(reason instanceof Error ? reason.message : "Não foi possível limpar o cache.");
    } finally {
      setClearingCache(false);
    }
  }

  function resumeManga(item: MangaProgress) {
    resumeNonce.current += 1;
    setMangaResume({ item, nonce: resumeNonce.current });
    selectTab("manga");
  }

  const featured = discovery?.trending[0] ?? discovery?.seasonal[0];
  const suggestions = Array.from(new Set([...(discovery?.trending ?? []), ...(discovery?.seasonal ?? [])].map((item) => item.title))).slice(0, 8);
  const historyByKey = new Map(history.map((item) => [item.key, item]));
  const hasBootError = Boolean(healthError);
  const bootMessage = healthError || (!health ? "Iniciando AnimeCaos…" : "");

  return (
    <div className="app-shell">
      <header className="top-bar">
        <div className="brand-mark" aria-label="AnimeCaos">
          <span className="brand-symbol" aria-hidden="true">A</span>
          <span className="brand-name">
            <span>Anime<span className="brand-accent">Caos</span></span>
          </span>
        </div>
        <button type="button" className="icon-button" aria-label="Abrir busca" onClick={() => selectTab("search")}>
          <Icon name="search" />
        </button>
      </header>

      <div className="app-content" ref={contentRef}>
        {!health && !healthError ? <div className="boot-status"><LoadingLine label={bootMessage} /></div> : null}
        {hasBootError ? <div className="boot-status"><ErrorBanner message={healthError} /></div> : null}

        <section className="tab-page home-tab" hidden={tab !== "home"} aria-label="Início">
          {discoveryLoading && !discovery ? (
            <div className="home-skeleton" aria-hidden="true">
              <span className="skeleton-hero" />
              <SkeletonRow />
              <Shelf title="Carregando catálogo…"><span className="sr-only">Carregando títulos…</span></Shelf>
            </div>
          ) : null}
          {discoveryError ? <ErrorBanner message={discoveryError} onRetry={() => void loadDiscovery()} /> : null}
          {discovery ? (
            <>
              {discovery.warning ? <p className="catalog-warning" role="status">{discovery.warning}</p> : null}
              {featured ? (
                <Hero anime={featured} onDetails={() => void openDetails(featured)} onSearch={() => selectTab("search")} />
              ) : null}
              {history.length > 0 ? (
                <Shelf title="Continuar assistindo">
                  <div className="continue-row">
                    {history.slice(0, 10).map((item) => {
                      const key = `${item.episode.provider}:${item.episode.id}`;
                      const busy = playingKey === key;
                      return (
                        <button
                          key={item.key}
                          type="button"
                          className="continue-card"
                          disabled={busy}
                          onClick={() => void playEpisode(item.anime, item.episode)}
                          aria-label={`${item.completed ? "Assistir novamente" : "Continuar"} ${item.anime.title} episódio ${formatEpisodeNumber(item.episode.number)}`}
                        >
                          <Poster src={posterOf(item.anime)} title={item.anime.title} />
                          <span className="continue-info">
                            <strong>{item.anime.title}</strong>
                            <span>Ep. {formatEpisodeNumber(item.episode.number)}{item.progress ? ` · ${Math.round(item.progress)}%` : ""}</span>
                            <span className="mini-progress" aria-hidden="true"><span style={{ width: `${historyProgress(item)}%` }} /></span>
                            <span className="continue-cta">
                              {busy ? <><span className="spinner tiny" /> Abrindo…</> : <><Icon name="play" size={14} filled /> {item.completed ? "Assistir novamente" : "Continuar"}</>}
                            </span>
                          </span>
                        </button>
                      );
                    })}
                  </div>
                </Shelf>
              ) : null}
              {discovery.trending.length > 0 ? (
                <Shelf title="Em alta">
                  <ShelfRow>
                    {discovery.trending.map((anime) => (
                      <PosterCard key={`trending:${anime.provider}:${anime.id}`} anime={anime} onSelect={(item) => void openDetails(item)} />
                    ))}
                  </ShelfRow>
                </Shelf>
              ) : null}
              {discovery.seasonal.length > 0 ? (
                <Shelf title="Temporada atual">
                  <ShelfRow>
                    {discovery.seasonal.map((anime) => (
                      <PosterCard key={`seasonal:${anime.provider}:${anime.id}`} anime={anime} onSelect={(item) => void openDetails(item)} />
                    ))}
                  </ShelfRow>
                </Shelf>
              ) : null}
              {discovery.trending.length === 0 && discovery.seasonal.length === 0 ? (
                <EmptyState icon="spark" title="Catálogo vazio" text="O catálogo de descoberta não retornou títulos agora. Use a busca para encontrar animes." action={<button type="button" className="primary-button" onClick={() => selectTab("search")}>Ir para a busca</button>} />
              ) : null}
            </>
          ) : null}
        </section>

        <CatalogView active={tab === "catalog"} onSelect={(anime) => void openDetails(anime)} />

        <section className="tab-page search-tab" hidden={tab !== "search"} aria-label="Busca">
          <header className="page-head">
            <p className="eyebrow">CATÁLOGO</p>
            <h1>Busca</h1>
          </header>
          <form className="search-box" role="search" onSubmit={(event) => { event.preventDefault(); void runSearch(1); }}>
            <Icon name="search" size={18} />
            <input
              type="search"
              aria-label="Buscar anime"
              placeholder="Nome do anime"
              maxLength={160}
              value={searchQuery}
              onChange={(event) => setSearchQuery(event.target.value)}
            />
            <button type="submit" disabled={!searchQuery.trim() || searchLoading}>Buscar</button>
          </form>

          {suggestions.length > 0 && !searchResult && !searchLoading ? (
            <div className="search-suggestions">
              <p className="eyebrow">SUGESTÕES</p>
              <div className="chip-row">
                {suggestions.map((title) => (
                  <button key={title} type="button" className="chip" onClick={() => void runSearch(1, title)}>{title}</button>
                ))}
              </div>
            </div>
          ) : null}
          {searchLoading ? <LoadingLine label="Pesquisando fontes…" /> : null}
          {searchError ? (
            <ErrorBanner
              message={searchError}
              onRetry={() => void runSearch(searchRequestedPage.current, searchResultQuery || searchQuery)}
            />
          ) : null}

          {searchResult ? (
            <section className="search-results" aria-label="Resultados da pesquisa">
              <div className="shelf-head">
                <h2>Resultados para “{searchResultQuery}”</h2>
                <span>{searchResult.items.length} nesta página</span>
              </div>
              {searchResult.warnings.filter((warning) => warning !== "A disponibilidade dos episódios não foi validada no Android.").map((warning) => (
                <p className="catalog-warning" role="status" key={warning}>{warning}</p>
              ))}
              {searchResult.items.length === 0 ? (
                <EmptyState icon="search" title="Nada encontrado" text="Tente outro título, em português ou inglês." />
              ) : (
                <div className="poster-grid">
                  {searchResult.items.map((anime) => (
                    <PosterCard
                      key={`${anime.provider}:${anime.id}`}
                      anime={anime}
                      badge={providerLabel(anime.provider)}
                      onSelect={(item) => void openDetails(item)}
                    />
                  ))}
                </div>
              )}
              <nav className="pagination" aria-label="Paginação da pesquisa">
                <button type="button" className="ghost-button" disabled={searchLoading || searchResult.page <= 1} onClick={() => void runSearch(searchResult.page - 1, searchResultQuery)}>Anterior</button>
                <span>Página {searchResult.page}</span>
                <button type="button" className="ghost-button" disabled={searchLoading || !searchResult.hasNext} onClick={() => void runSearch(searchResult.page + 1, searchResultQuery)}>Próxima</button>
              </nav>
            </section>
          ) : null}
        </section>

        <MangaView
          active={tab === "manga"}
          progress={mangaProgress}
          onProgress={setMangaProgress}
          onNotify={notify}
          resumeRequest={mangaResume}
        />

        <section className="tab-page library-tab" hidden={tab !== "library"} aria-label="Biblioteca">
          <header className="page-head">
            <p className="eyebrow">SEU ACERVO</p>
            <h1>Biblioteca</h1>
          </header>
          <div className="segment-control library-segments" role="tablist" aria-label="Seções da biblioteca">
            <button type="button" role="tab" aria-selected={libraryTab === "list"} className={libraryTab === "list" ? "active" : ""} onClick={() => setLibraryTab("list")}>Minha Lista</button>
            <button type="button" role="tab" aria-selected={libraryTab === "history"} className={libraryTab === "history" ? "active" : ""} onClick={() => setLibraryTab("history")}>Histórico</button>
            <button type="button" role="tab" aria-selected={libraryTab === "downloads"} className={libraryTab === "downloads" ? "active" : ""} onClick={() => setLibraryTab("downloads")}>Downloads</button>
            <button type="button" role="tab" aria-selected={libraryTab === "manga"} className={libraryTab === "manga" ? "active" : ""} onClick={() => setLibraryTab("manga")}>Mangás</button>
          </div>

          {libraryTab === "list" ? (
            <div role="tabpanel" aria-label="Minha Lista">
              {libraryError ? <ErrorBanner message={libraryError} /> : null}
              {library.length === 0 && !libraryError ? (
                <EmptyState
                  icon="heart"
                  title="Sua lista está vazia"
                  text="Toque em Minha Lista nos detalhes de um anime para guardar títulos aqui."
                  action={<button type="button" className="primary-button" onClick={() => selectTab("search")}>Encontrar animes</button>}
                />
              ) : (
                <div className="poster-grid">
                  {library.map((anime) => (
                    <PosterCard
                      key={`${anime.provider}:${anime.id}`}
                      anime={anime}
                      badge={providerLabel(anime.provider)}
                      progress={historyByKey.get(`${anime.provider}:${anime.id}`)?.progress}
                      onSelect={(item) => void openDetails(item)}
                    />
                  ))}
                </div>
              )}
            </div>
          ) : null}

          {libraryTab === "history" ? (
            <div role="tabpanel" aria-label="Histórico de animes">
              {historyError ? <ErrorBanner message={historyError} onRetry={() => void refreshHistory()} /> : null}
              {history.length === 0 && !historyError ? (
                <EmptyState
                  icon="clock"
                  title="Nada por aqui ainda"
                  text="Os episódios que você assistir aparecem aqui para continuar de onde parou."
                  action={<button type="button" className="primary-button" onClick={() => selectTab("search")}>Encontrar animes</button>}
                />
              ) : null}
              <div className="history-list">
                {history.map((item) => {
                  const key = `${item.episode.provider}:${item.episode.id}`;
                  const busy = playingKey === key;
                  const progress = historyProgress(item);
                  return (
                    <article className="history-card" key={item.key}>
                      <button type="button" className="history-cover" onClick={() => void openDetails(item.anime)} aria-label={`Ver detalhes de ${item.anime.title}`}>
                        <Poster src={posterOf(item.anime)} title={item.anime.title} />
                      </button>
                      <div className="history-body">
                        <button type="button" className="history-title" onClick={() => void openDetails(item.anime)}>{item.anime.title}</button>
                        <p className="history-meta">
                          {item.completed
                            ? `Ep. ${formatEpisodeNumber(item.episode.number)} concluído`
                            : item.duration && item.duration > 0
                              ? `Ep. ${formatEpisodeNumber(item.episode.number)} · ${formatDuration(item.position)} de ${formatDuration(item.duration)}`
                              : `Ep. ${formatEpisodeNumber(item.episode.number)}${item.position > 0 ? ` · ${formatDuration(item.position)}` : ""}`}
                        </p>
                        {progress > 0 ? <span className="progress-track" aria-hidden="true"><span style={{ width: `${progress}%` }} /></span> : null}
                        <div className="history-actions">
                          <button type="button" className="primary-button small" disabled={busy} onClick={() => void playEpisode(item.anime, item.episode)}>
                            {busy ? <><span className="spinner tiny" /> Abrindo…</> : <><Icon name="play" size={14} filled /> {item.completed ? "Assistir novamente" : "Continuar"}</>}
                          </button>
                          <button type="button" className="icon-button danger" aria-label={`Remover ${item.anime.title} do histórico`} onClick={() => void removeHistory(item.key)}>
                            <Icon name="trash" size={18} />
                          </button>
                        </div>
                      </div>
                    </article>
                  );
                })}
              </div>
            </div>
          ) : null}

          {libraryTab === "downloads" ? (
            <div role="tabpanel" aria-label="Downloads offline">
              {downloadsError ? <ErrorBanner message={downloadsError} onRetry={() => void refreshDownloads()} /> : null}
              {downloads.length > 0 ? (
                <section className="download-overview" aria-label="Resumo dos downloads">
                  <div className="download-overview-head">
                    <div>
                      <strong>{downloads.length} {downloads.length === 1 ? "episódio" : "episódios"}</strong>
                      <p className="download-overview-meta">{downloadOverviewMeta}</p>
                    </div>
                    {downloadOverview.failed > 1 ? (
                      <button
                        type="button"
                        className="ghost-button small"
                        disabled={downloadBusy}
                        onClick={() => void retryFailedDownloads()}
                      >
                        <Icon name="download" size={14} /> Repetir falhos ({downloadOverview.failed})
                      </button>
                    ) : null}
                  </div>
                  {downloadOverview.active > 0 ? (
                    <span
                      className="progress-track download-overview-track"
                      role="progressbar"
                      aria-label="Progresso dos downloads ativos"
                      aria-valuemin={0}
                      aria-valuemax={100}
                      aria-valuenow={Math.round(downloadOverview.activeProgress)}
                    >
                      <span style={{ width: `${downloadOverview.activeProgress}%` }} />
                    </span>
                  ) : null}
                </section>
              ) : null}
              {downloads.length === 0 && !downloadsError ? (
                <EmptyState
                  icon="download"
                  title="Nenhum download ainda"
                  text="Abra um anime, escolha uma temporada ou todos os episódios e toque em baixar para assistir sem internet."
                  action={<button type="button" className="primary-button" onClick={() => selectTab("home")}>Explorar animes</button>}
                />
              ) : null}
              <div className="history-list">
                {downloads.map((item) => {
                  const key = item.key;
                  const busy = playingKey === key;
                  const completed = item.status === "completed";
                  const active = item.status === "queued" || item.status === "starting" || item.status === "downloading";
                  const failed = item.status === "failed";
                  const number = formatEpisodeNumber(item.episode.number);
                  const progress = Math.max(0, Math.min(100, Number.isFinite(item.progress) ? item.progress : 0));
                  return (
                    <article className="history-card" key={item.key}>
                      <button type="button" className="history-cover" onClick={() => void openDetails(item.anime)} aria-label={`Ver detalhes de ${item.anime.title}`}>
                        <Poster src={posterOf(item.anime)} title={item.anime.title} />
                      </button>
                      <div className="history-body">
                        <button type="button" className="history-title" onClick={() => void openDetails(item.anime)}>{item.anime.title}</button>
                        <p className="history-meta">
                          {[
                            `Ep. ${number}`,
                            audioLabel(item.audio) || "Áudio original",
                            completed ? "Disponível offline" : downloadStatusLabel(item.status, progress),
                          ].filter(Boolean).join(" · ")}
                        </p>
                        {item.bytesDownloaded > 0 || item.totalBytes > 0 ? (
                          <p className="download-size">
                            {item.totalBytes > 0
                              ? `${formatBytes(item.bytesDownloaded)} de ${formatBytes(item.totalBytes)}`
                              : formatBytes(item.bytesDownloaded)}
                          </p>
                        ) : null}
                        {active && item.status === "downloading" ? (
                          <span className="progress-track" aria-hidden="true"><span style={{ width: `${progress}%` }} /></span>
                        ) : null}
                        {failed && item.error ? <p className="download-error" role="status">{item.error}</p> : null}
                        <div className="history-actions">
                          {completed ? (
                            <button type="button" className="primary-button small" disabled={busy} onClick={() => void playEpisode(item.anime, item.episode, item.audio)}>
                              {busy ? <><span className="spinner tiny" /> Abrindo…</> : <><Icon name="play" size={14} filled /> Assistir offline</>}
                            </button>
                          ) : failed ? (
                            <button type="button" className="ghost-button small" disabled={downloadBusy} onClick={() => void enqueueDownloads(item.anime, [item.episode], item.audio)}>
                              <Icon name="download" size={14} /> Tentar novamente
                            </button>
                          ) : null}
                          <button
                            type="button"
                            className="icon-button danger"
                            disabled={downloadBusy}
                            aria-label={`Remover download de ${item.anime.title} episódio ${number}`}
                            onClick={() => void removeDownload(item.key)}
                          >
                            <Icon name="trash" size={18} />
                          </button>
                        </div>
                      </div>
                    </article>
                  );
                })}
              </div>
            </div>
          ) : null}

          {libraryTab === "manga" ? (
            <div role="tabpanel" aria-label="Progresso de mangás">
              {mangaProgress.length === 0 ? (
                <EmptyState
                  icon="book"
                  title="Sem leituras recentes"
                  text="Abra um mangá na aba Mangás para acompanhar seu progresso aqui."
                  action={<button type="button" className="primary-button" onClick={() => selectTab("manga")}>Explorar mangás</button>}
                />
              ) : (
                <div className="history-list">
                  {mangaProgress.map((item) => (
                    <article className="history-card" key={item.manga.id}>
                      <button type="button" className="history-cover" onClick={() => resumeManga(item)} aria-label={`Continuar leitura de ${item.manga.title}`}>
                        <Poster src={mangaCoverUrl(item.manga.cover)} title={item.manga.title} />
                      </button>
                      <div className="history-body">
                        <button type="button" className="history-title" onClick={() => resumeManga(item)}>{item.manga.title}</button>
                        <p className="history-meta">{chapterLabel(item.chapter)} · página {item.page + 1}</p>
                        <div className="history-actions">
                          <button type="button" className="primary-button small" onClick={() => resumeManga(item)}>
                            <Icon name="book" size={14} /> Continuar leitura
                          </button>
                        </div>
                      </div>
                    </article>
                  ))}
                </div>
              )}
            </div>
          ) : null}
        </section>

        <section className="tab-page settings-tab" hidden={tab !== "settings"} aria-label="Ajustes">
          <header className="page-head">
            <p className="eyebrow">PREFERÊNCIAS</p>
            <h1>Ajustes</h1>
          </header>
          {!settings && !settingsError ? <LoadingLine label="Carregando configurações…" /> : null}
          {!settings && settingsError ? <ErrorBanner message={settingsError} onRetry={() => void loadSettings()} /> : null}
          {settings ? (
            <>
              <section className="settings-card" aria-label="Aparência">
                <h2>Aparência</h2>
                <div className="setting-row">
                  <div><strong>Tema</strong><span>Aparência do aplicativo</span></div>
                  <div className="segment-control compact" role="group" aria-label="Tema">
                    {(["system", "dark", "light"] as const).map((value) => (
                      <button
                        key={value}
                        type="button"
                        aria-pressed={settings.theme === value}
                        className={settings.theme === value ? "active" : ""}
                        onClick={() => updateSetting("theme", value)}
                      >
                        {value === "system" ? "Sistema" : value === "dark" ? "Escuro" : "Claro"}
                      </button>
                    ))}
                  </div>
                </div>
                <label className="setting-row slider-row">
                  <div><strong>Escala da interface</strong><span>{settings.uiScale.toFixed(2)}×</span></div>
                  <input
                    aria-label="Escala da interface"
                    type="range"
                    min="1"
                    max="1.5"
                    step="0.05"
                    value={settings.uiScale}
                    onChange={(event) => updateSetting("uiScale", Number(event.target.value))}
                  />
                </label>
              </section>

              <section className="settings-card" aria-label="Reprodução">
                <h2>Reprodução</h2>
                <div className="setting-row">
                  <div><strong>Áudio preferido</strong><span>Usado quando a fonte oferece as duas opções</span></div>
                  <div className="segment-control compact" role="group" aria-label="Áudio preferido">
                    {(["legendado", "dublado"] as const).map((value) => (
                      <button
                        key={value}
                        type="button"
                        aria-pressed={settings.audio === value}
                        className={settings.audio === value ? "active" : ""}
                        onClick={() => updateSetting("audio", value)}
                      >
                        {value === "legendado" ? "Legendado" : "Dublado"}
                      </button>
                    ))}
                  </div>
                </div>
                <label className="setting-row toggle-row">
                  <div><strong>Reproduzir próximo episódio</strong><span>Avança automaticamente ao terminar</span></div>
                  <input
                    aria-label="Reproduzir próximo episódio automaticamente"
                    type="checkbox"
                    checked={settings.autoplay}
                    onChange={(event) => updateSetting("autoplay", event.target.checked)}
                  />
                </label>
                {saveState !== "idle" ? <p className="save-state" role="status">{saveState === "saving" ? "Salvando…" : "Preferências salvas"}</p> : null}
                {settingsError ? <ErrorBanner message={settingsError} onRetry={retrySave} retryLabel="Tentar salvar novamente" /> : null}
              </section>

              <section className="settings-card accounts-panel" aria-label="Contas">
                <h2>Contas</h2>
                {(["anilist", "mal", "discord"] as const).map((provider) => {
                  const account = accounts.find((item) => item.provider === provider);
                  const label = provider === "anilist" ? "AniList" : provider === "mal" ? "MyAnimeList" : "Discord";
                  const action = account?.connected ? "logout" : "login";
                  const busy = accountOperation === `${provider}.${action}`;
                  return (
                    <div className="account-row" key={provider}>
                      <div>
                        <strong>{label}</strong>
                        <span>{account?.connected ? `Conectado${account.name ? ` como ${account.name}` : ""}` : "Desconectado"}</span>
                      </div>
                      {provider === "mal" && !account?.connected ? (
                        <button type="button" className="ghost-button small" disabled aria-label="Configurar MyAnimeList">Configuração pendente</button>
                      ) : (
                        <button type="button" className="ghost-button small" disabled={Boolean(accountOperation)} onClick={() => void accountAction(provider, action)}>
                          {busy ? "Aguarde…" : account?.connected ? "Desconectar" : "Conectar"}
                        </button>
                      )}
                    </div>
                  );
                })}
                <p className="setting-note">O login abre o navegador seguro do Android. AniList e Discord usam as integrações existentes. MyAnimeList permanece indisponível até configurar os dados OAuth; nenhum Client Secret é incluído no aplicativo.</p>
                {accountsError ? <p className="error-message" role="alert">{accountsError}</p> : null}
              </section>

              <section className="settings-card" aria-label="Sobre">
                <h2>Sobre</h2>
                <div className="about-row"><span>Versão</span><strong>AnimeCaos 3.1.0</strong></div>
                <div className="about-row"><span>Núcleo</span><strong>{health?.ready ? `Conectado · ${health.goVersion}` : healthError ? "Indisponível" : "Iniciando…"}</strong></div>
                <div className="about-row"><span>Contrato</span><strong>{health ? `v${health.contractVersion}` : "—"}</strong></div>
                <button type="button" className="ghost-button wide" disabled={clearingCache} onClick={() => void clearCache()}>
                  {clearingCache ? "Limpando…" : "Limpar cache de catálogo"}
                </button>
              </section>
            </>
          ) : null}
        </section>
      </div>

      <nav className="tab-bar" aria-label="Navegação principal">
        {TABS.map((item) => (
          <button
            key={item.id}
            type="button"
            className={`tab-button ${tab === item.id ? "active" : ""}`}
            aria-current={tab === item.id ? "page" : undefined}
            onClick={() => selectTab(item.id)}
          >
            <Icon name={item.icon} size={21} />
            <span>{item.label}</span>
          </button>
        ))}
      </nav>

      {details ? (
        <AnimeDetailOverlay
          key={`${details.anime.provider}:${details.anime.id}`}
          state={details}
          onClose={closeDetails}
          onRetry={() => void openDetails(details.anime)}
          favorite={library.some((item) => item.provider === (details.detail?.anime ?? details.anime).provider && item.id === (details.detail?.anime ?? details.anime).id)}
          onToggleFavorite={(anime) => void toggleFavorite(anime)}
          libraryError={libraryError}
          history={history}
          downloads={downloads}
          downloadBusy={downloadBusy}
          downloadError={downloadsError}
          playingKey={playingKey}
          playError={playError}
          onPlay={(anime, episode) => void playEpisode(anime, episode)}
          onDownload={(anime, episodes) => void enqueueDownloads(anime, episodes)}
          onRemoveDownload={(key) => void removeDownload(key)}
        />
      ) : null}

      {playingKey ? (
        <div className="preparing-pill" role="status">
          <span className="spinner tiny" aria-hidden="true" /> Preparando episódio…
        </div>
      ) : null}
      {toast ? <div className="toast" role="status" aria-live="polite">{toast}</div> : null}
    </div>
  );
}

function Hero({ anime, onDetails, onSearch }: { anime: Anime; onDetails: () => void; onSearch: () => void }) {
  return (
    <section className="hero" aria-label={`Destaque: ${anime.title}`}>
      {anime.banner || anime.cover ? (
        <img
          className="hero-backdrop"
          src={anime.banner || anime.cover}
          alt=""
          referrerPolicy="no-referrer"
          onError={(event) => { event.currentTarget.style.display = "none"; }}
        />
      ) : null}
      <div className="hero-shade" />
      <div className="hero-body">
        <p className="eyebrow">DESTAQUE</p>
        <h1>{anime.title}</h1>
        <p className="hero-meta">{animeMeta(anime) || "Catálogo AniList"}</p>
        <div className="hero-actions">
          <button type="button" className="primary-button" onClick={onDetails}><Icon name="play" size={16} filled /> Ver episódios</button>
          <button type="button" className="ghost-button on-dark" onClick={onSearch}>Buscar títulos</button>
        </div>
      </div>
    </section>
  );
}

type AnimeDetailOverlayProps = {
  state: DetailsState;
  onClose: () => void;
  onRetry: () => void;
  favorite: boolean;
  onToggleFavorite: (anime: Anime) => void;
  libraryError: string;
  history: HistoryItem[];
  downloads: DownloadItem[];
  downloadBusy: boolean;
  downloadError: string;
  playingKey: string;
  playError: string;
  onPlay: (anime: Anime, episode: Episode) => void;
  onDownload: (anime: Anime, episodes: Episode[]) => void;
  onRemoveDownload: (key: string) => void;
};

function AnimeDetailOverlay({
  state,
  onClose,
  onRetry,
  favorite,
  onToggleFavorite,
  libraryError,
  history,
  downloads,
  downloadBusy,
  downloadError,
  playingKey,
  playError,
  onPlay,
  onDownload,
  onRemoveDownload,
}: AnimeDetailOverlayProps) {
  const [seasonIndex, setSeasonIndex] = useState(0);
  const [episodeLimit, setEpisodeLimit] = useState(EPISODE_CHUNK);
  const [expanded, setExpanded] = useState(false);

  const anime = state.detail?.anime ?? state.anime;
  const title = anime.title || state.anime.title;
  const description = anime.description || state.anime.description || "";
  const episodes = state.detail?.episodes ?? [];
  const seasons = groupEpisodesBySeason(episodes);
  const downloadsByKey = new Map(downloads.map((item) => [item.key, item]));
  const safeSeasonIndex = Math.min(seasonIndex, Math.max(0, seasons.length - 1));
  const selectedSeason = seasons[safeSeasonIndex];
  const visibleEpisodes = selectedSeason ? selectedSeason.episodes.slice(0, episodeLimit) : [];
  const animeProgress = history.find((item) => item.anime.provider === anime.provider && item.anime.id === anime.id)
    ?? history.find((item) => item.anime.provider === state.anime.provider && item.anime.id === state.anime.id);
  const descriptionLong = description.length > 360;
  const meta = [
    anime.year ? String(anime.year) : "",
    anime.format || "",
    anime.status || "",
    anime.score ? `${anime.score.toFixed(1)}/10` : "",
    anime.episodeCount ? `${anime.episodeCount} episódios` : "",
  ].filter(Boolean).join(" · ");
  const backdrop = anime.banner || state.anime.banner || anime.cover || state.anime.cover || "";
  const cover = anime.cover || state.anime.cover || "";

  function selectSeason(index: number) {
    setSeasonIndex(index);
    setEpisodeLimit(EPISODE_CHUNK);
  }

  return (
    <div className="screen-overlay anime-detail" role="dialog" aria-modal="true" aria-label={`Detalhes de ${title}`}>
      <header className="overlay-bar">
        <button type="button" className="icon-button" onClick={onClose} aria-label="Voltar">
          <Icon name="back" />
        </button>
        <span>{providerLabel(anime.provider)}</span>
        <span className="overlay-bar-spacer" />
      </header>
      <div className="anime-detail-scroll">
        <div className="anime-backdrop" aria-hidden="true">
          {backdrop ? (
            <img src={backdrop} alt="" referrerPolicy="no-referrer" onError={(event) => { event.currentTarget.style.display = "none"; }} />
          ) : null}
          <span className="anime-backdrop-shade" />
        </div>
        <div className="anime-detail-content">
          <div className="anime-detail-head">
            <Poster src={cover} title={title} className="detail-poster" />
            <div className="anime-detail-info">
              <h1>{title}</h1>
              {meta ? <p className="meta-line">{meta}</p> : null}
              {audioLabel(anime.audio || state.anime.audio) ? <p className="audio-line">Áudio: {audioLabel(anime.audio || state.anime.audio)}</p> : null}
              <button
                type="button"
                className={`favorite-button ${favorite ? "active" : ""}`}
                aria-pressed={favorite}
                onClick={() => onToggleFavorite(anime)}
              >
                <Icon name="heart" size={18} filled={favorite} /> {favorite ? "Na Minha Lista" : "Minha Lista"}
              </button>
            </div>
          </div>

          {libraryError ? <ErrorBanner message={libraryError} /> : null}
          {description ? (
            <div className="detail-description-wrap">
              <p className={`detail-description ${!expanded && descriptionLong ? "clamped" : ""}`}>{description}</p>
              {descriptionLong ? (
                <button type="button" className="text-button" onClick={() => setExpanded((value) => !value)}>
                  {expanded ? "Ler menos" : "Ler mais"}
                </button>
              ) : null}
            </div>
          ) : null}

          {state.loading ? <LoadingLine label="Carregando temporadas e episódios…" /> : null}
          {state.error ? <ErrorBanner message={state.error} onRetry={onRetry} /> : null}
          {playError ? <ErrorBanner message={playError} /> : null}
          {downloadError ? <ErrorBanner message={downloadError} /> : null}

          {animeProgress && state.detail ? (
            <button
              type="button"
              className="primary-button wide resume-button"
              disabled={playingKey === `${animeProgress.episode.provider}:${animeProgress.episode.id}`}
              onClick={() => onPlay(animeProgress.anime, animeProgress.episode)}
            >
              <Icon name="play" size={16} filled />
              {animeProgress.completed
                ? `Assistir novamente · Ep. ${formatEpisodeNumber(animeProgress.episode.number)}`
                : `Continuar Ep. ${formatEpisodeNumber(animeProgress.episode.number)} · ${formatDuration(animeProgress.position)}`}
            </button>
          ) : null}

          {state.detail && episodes.length === 0 ? (
            <EmptyState icon="play" title="Sem episódios" text="Nenhum episódio disponível nesta fonte." />
          ) : null}

          {seasons.length > 0 ? (
            <section className="episodes-section" aria-label="Episódios">
              {seasons.length > 1 ? (
                <div className="chip-row season-row" role="tablist" aria-label="Temporadas">
                  {seasons.map((item, index) => (
                    <button
                      key={item.season ?? "unknown"}
                      type="button"
                      role="tab"
                      aria-selected={safeSeasonIndex === index}
                      className={`chip ${safeSeasonIndex === index ? "active" : ""}`}
                      onClick={() => selectSeason(index)}
                    >
                      {item.season ? `Temporada ${item.season}` : "Extras"}
                    </button>
                  ))}
                </div>
              ) : (
                <div className="shelf-head episode-head">
                  <h2>Episódios</h2>
                  <span>{episodes.length} disponíveis</span>
                </div>
              )}
              <div className="download-toolbar">
                <button
                  type="button"
                  className="ghost-button small"
                  disabled={downloadBusy || episodes.length === 0}
                  onClick={() => onDownload(anime, episodes)}
                >
                  <Icon name="download" size={16} /> Baixar todos ({episodes.length})
                </button>
                {seasons.length > 1 && selectedSeason ? (
                  <button
                    type="button"
                    className="ghost-button small"
                    disabled={downloadBusy || selectedSeason.episodes.length === 0}
                    onClick={() => onDownload(anime, selectedSeason.episodes)}
                  >
                    <Icon name="download" size={16} /> Baixar {selectedSeason.season ? `temporada ${selectedSeason.season}` : "extras"} ({selectedSeason.episodes.length})
                  </button>
                ) : null}
              </div>
              <div className="episode-list">
                {visibleEpisodes.map((episode) => {
                  const key = `${episode.provider}:${episode.id}`;
                  const busy = playingKey === key;
                  const current = animeProgress && animeProgress.episode.provider === episode.provider && animeProgress.episode.id === episode.id;
                  const download = downloadsByKey.get(key);
                  const downloadDone = download?.status === "completed";
                  const downloadActive = download?.status === "queued" || download?.status === "starting" || download?.status === "downloading";
                  const downloadFailed = download?.status === "failed";
                  const downloadProgress = download ? Math.max(0, Math.min(100, Number.isFinite(download.progress) ? download.progress : 0)) : 0;
                  const downloadMeta = downloadDone
                    ? "Disponível offline"
                    : downloadActive
                      ? downloadStatusLabel(download.status, downloadProgress)
                      : downloadFailed
                        ? "Download falhou"
                        : "";
                  const downloadLabel = downloadDone
                    ? `Remover download do episódio ${formatEpisodeNumber(episode.number)}`
                    : downloadActive
                      ? `Cancelar download do episódio ${formatEpisodeNumber(episode.number)}`
                      : downloadFailed
                        ? `Tentar baixar episódio ${formatEpisodeNumber(episode.number)} novamente`
                        : `Baixar episódio ${formatEpisodeNumber(episode.number)} para assistir offline`;
                  return (
                    <div key={key} className={`episode-row ${current ? "current" : ""}`.trim()}>
                      <button
                        type="button"
                        className="episode-play"
                        disabled={Boolean(playingKey)}
                        onClick={() => onPlay(anime, episode)}
                        aria-label={`Reproduzir episódio ${formatEpisodeNumber(episode.number)}${episode.title ? `: ${episode.title}` : ""}`}
                      >
                        <span className="episode-number">{formatEpisodeNumber(episode.number)}</span>
                        <span className="episode-info">
                          <strong>{episode.title || `Episódio ${formatEpisodeNumber(episode.number)}`}</strong>
                          <span>
                            {[
                              episode.audio ? audioLabel(episode.audio) : "",
                              downloadMeta,
                              current ? (animeProgress?.completed ? "Concluído" : "Em andamento") : "",
                            ].filter(Boolean).join(" · ")}
                          </span>
                          {downloadActive && download?.status === "downloading" && downloadProgress > 0 ? (
                            <span className="progress-track" aria-hidden="true"><span style={{ width: `${downloadProgress}%` }} /></span>
                          ) : null}
                          {current && animeProgress && !animeProgress.completed && historyProgress(animeProgress) > 0 ? (
                            <span className="progress-track" aria-hidden="true"><span style={{ width: `${historyProgress(animeProgress)}%` }} /></span>
                          ) : null}
                        </span>
                        <span className="episode-action">{busy ? <span className="spinner tiny" aria-hidden="true" /> : <Icon name="play" size={18} filled />}</span>
                      </button>
                      <button
                        type="button"
                        className={`icon-button episode-download ${downloadDone ? "done" : ""} ${downloadFailed ? "failed" : ""}`.trim()}
                        disabled={downloadBusy}
                        onClick={() => {
                          if (download && (downloadDone || downloadActive)) {
                            onRemoveDownload(download.key);
                          } else {
                            onDownload(anime, [episode]);
                          }
                        }}
                        aria-label={downloadLabel}
                        title={downloadLabel}
                      >
                        <Icon name={downloadDone ? "trash" : downloadActive ? "close" : "download"} size={17} />
                      </button>
                    </div>
                  );
                })}
              </div>
              {selectedSeason && episodeLimit < selectedSeason.episodes.length ? (
                <button type="button" className="ghost-button wide" onClick={() => setEpisodeLimit((value) => value + EPISODE_CHUNK)}>
                  Mostrar mais episódios ({selectedSeason.episodes.length - episodeLimit} restantes)
                </button>
              ) : null}
            </section>
          ) : null}
        </div>
      </div>
    </div>
  );
}

function downloadStatusLabel(status: DownloadItem["status"], progress: number) {
  if (status === "completed") return "Disponível offline";
  if (status === "failed") return "Download falhou";
  if (status === "downloading") return `Baixando ${Math.round(progress)}%`;
  if (status === "starting") return "Preparando download…";
  return "Na fila de downloads";
}

type DownloadOverview = {
  active: number;
  downloading: number;
  queued: number;
  completed: number;
  failed: number;
  activeProgress: number;
  storedBytes: number;
};

function summarizeDownloads(items: DownloadItem[]): DownloadOverview {
  let downloading = 0;
  let queued = 0;
  let completed = 0;
  let failed = 0;
  let progressSum = 0;
  let storedBytes = 0;
  for (const item of items) {
    const progress = Number.isFinite(item.progress) ? Math.max(0, Math.min(100, item.progress)) : 0;
    const total = Number.isFinite(item.totalBytes) ? Math.max(0, item.totalBytes) : 0;
    const bytes = Number.isFinite(item.bytesDownloaded) ? Math.max(0, item.bytesDownloaded) : 0;
    if (item.status === "downloading") {
      downloading += 1;
      progressSum += progress;
    } else if (item.status === "queued" || item.status === "starting") {
      queued += 1;
      progressSum += progress;
    } else if (item.status === "completed") {
      completed += 1;
    } else if (item.status === "failed") {
      failed += 1;
    }
    if (item.status === "completed") {
      storedBytes += total > 0 ? Math.min(total, bytes > 0 ? bytes : total) : bytes;
    } else {
      storedBytes += bytes;
    }
  }
  const active = downloading + queued;
  return {
    active,
    downloading,
    queued,
    completed,
    failed,
    activeProgress: active > 0 ? Math.max(0, Math.min(100, progressSum / active)) : 0,
    storedBytes,
  };
}

function formatBytes(value: number) {
  if (!Number.isFinite(value) || value <= 0) return "0 B";
  const units = ["B", "KB", "MB", "GB", "TB"];
  let size = value;
  let index = 0;
  while (size >= 1024 && index < units.length - 1) {
    size /= 1024;
    index += 1;
  }
  const digits = index === 0 ? 0 : size >= 100 ? 0 : size >= 10 ? 1 : 2;
  const formatted = new Intl.NumberFormat("pt-BR", { maximumFractionDigits: digits }).format(size);
  return `${formatted} ${units[index]}`;
}

function historyProgress(item: HistoryItem) {
  if (item.completed) return 100;
  if (typeof item.progress === "number" && Number.isFinite(item.progress)) return Math.max(0, Math.min(100, item.progress));
  if (item.duration && item.duration > 0) return Math.max(0, Math.min(100, (item.position / item.duration) * 100));
  return 0;
}

function groupEpisodesBySeason(episodes: Episode[]) {
  const grouped = new Map<number | null, Episode[]>();
  for (const episode of episodes) {
    const season = episode.season > 0 ? episode.season : null;
    const list = grouped.get(season) ?? [];
    list.push(episode);
    grouped.set(season, list);
  }
  return [...grouped.entries()]
    .map(([season, values]) => ({
      season,
      episodes: [...values].sort((left, right) => (left.number || 0) - (right.number || 0)),
    }))
    .sort((left, right) => (left.season ?? Number.MAX_SAFE_INTEGER) - (right.season ?? Number.MAX_SAFE_INTEGER));
}
