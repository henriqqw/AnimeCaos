import React, { useEffect, useRef, useState } from "react";
import { callNative, subscribeNativeEvents, type NativeEvent } from "./bridge";

type Health = { ready: boolean; goVersion: string; contractVersion: number };
type Account = { provider: string; connected: boolean; name?: string; error?: string };
type DiscoveryAnime = { id: string; provider: string; title: string; cover: string; score: number; year: number; format: string; episodeCount: number; description?: string };
type Discovery = { trending: DiscoveryAnime[]; seasonal: DiscoveryAnime[]; warning: string };
type SearchResult = { items: DiscoveryAnime[]; page: number; hasNext: boolean; warnings: string[] };
type AnimeEpisode = { id: string; animeId: string; provider: string; title: string; number: number; season: number };
type AnimeDetails = { anime: DiscoveryAnime; episodes: AnimeEpisode[] };
type HistoryItem = { key: string; anime: DiscoveryAnime; episode: AnimeEpisode; position: number; updated: number };
type MainView = "discovery" | "library" | "history";
type MobileSettings = {
  uiScale: number;
  theme: "system" | "light" | "dark";
  playerMode: string;
  playerPath: string;
  downloadsDir: string;
  concurrent: number;
  autoClose: boolean;
  autoCloseMs: number;
  autoplay: boolean;
  audio: string;
  discord: boolean;
  width: number;
  height: number;
  x: number;
  y: number;
};

export default function App() {
  const [health, setHealth] = useState<Health>();
  const [settings, setSettings] = useState<MobileSettings>();
  const [accounts, setAccounts] = useState<Account[]>([]);
  const [discovery, setDiscovery] = useState<Discovery>();
  const [view, setView] = useState<MainView>("discovery");
  const [library, setLibrary] = useState<DiscoveryAnime[]>([]);
  const [libraryError, setLibraryError] = useState("");
  const [favoriteError, setFavoriteError] = useState("");
  const [history, setHistory] = useState<HistoryItem[]>([]);
  const [historyError, setHistoryError] = useState("");
  const [searchQuery, setSearchQuery] = useState("");
  const [searchResult, setSearchResult] = useState<SearchResult>();
  const [searchResultQuery, setSearchResultQuery] = useState("");
  const [searchError, setSearchError] = useState("");
  const [searchLoading, setSearchLoading] = useState(false);
  const [selectedAnime, setSelectedAnime] = useState<DiscoveryAnime>();
  const [animeDetails, setAnimeDetails] = useState<AnimeDetails>();
  const [detailsError, setDetailsError] = useState("");
  const [detailsLoading, setDetailsLoading] = useState(false);
  const [selectedEpisodeMessage, setSelectedEpisodeMessage] = useState("");
  const detailsSection = useRef<HTMLElement>(null);
  const discoverySection = useRef<HTMLElement>(null);
  const librarySection = useRef<HTMLElement>(null);
  const historySection = useRef<HTMLElement>(null);
  const previousView = useRef<MainView>("discovery");
  const settingsRef = useRef<MobileSettings | undefined>(undefined);
  const [error, setError] = useState("");
  const [settingsError, setSettingsError] = useState("");
  const [accountsError, setAccountsError] = useState("");
  const [accountOperation, setAccountOperation] = useState("");
  const [discoveryError, setDiscoveryError] = useState("");
  const [discoveryLoading, setDiscoveryLoading] = useState(true);
  const [saveState, setSaveState] = useState<"idle" | "saving" | "saved">("idle");
  const [lastEvent, setLastEvent] = useState<NativeEvent>();
  const saveQueue = useRef<Promise<void>>(Promise.resolve());
  const saveRevision = useRef(0);
  const searchRevision = useRef(0);
  const searchController = useRef<AbortController | undefined>(undefined);
  const detailsController = useRef<AbortController | undefined>(undefined);
  const detailsRevision = useRef(0);
  const searchRequestedPage = useRef(1);

  useEffect(() => {
    const root = document.documentElement;
    const systemTheme = window.matchMedia?.("(prefers-color-scheme: light)");
    const applyTheme = () => {
      root.dataset.theme = settings?.theme === "system"
        ? systemTheme?.matches ? "light" : "dark"
        : settings?.theme === "light" ? "light" : "dark";
    };
    applyTheme();
    systemTheme?.addEventListener("change", applyTheme);
    if (settings) document.documentElement.style.fontSize = `${settings.uiScale}rem`;
    return () => systemTheme?.removeEventListener("change", applyTheme);
  }, [settings?.theme, settings?.uiScale]);

  useEffect(() => {
    let active = true;
    const unsubscribe = subscribeNativeEvents((event) => active && setLastEvent(event));
    callNative<Health>("system.health")
      .then((value) => active && setHealth(value))
      .catch((reason: unknown) => active && setError(reason instanceof Error ? reason.message : "Falha ao iniciar o AnimeCaos."));
    callNative<MobileSettings>("settings.get")
      .then((value) => {
        if (!active) return;
        settingsRef.current = value;
        setSettings(value);
      })
      .catch((reason: unknown) => active && setSettingsError(reason instanceof Error ? reason.message : "Não foi possível carregar as configurações."));
    callNative<Account[]>("accounts.profiles")
      .then((items) => {
        if (!Array.isArray(items)) throw new Error("Resposta inválida ao carregar as contas.");
        if (active) setAccounts(items);
      })
      .catch((reason: unknown) => active && setAccountsError(reason instanceof Error ? reason.message : "Não foi possível carregar as contas."));
    callNative<DiscoveryAnime[]>("library.get", {})
      .then((items) => {
        if (!Array.isArray(items)) throw new Error("Resposta inválida da Minha Lista.");
        if (active) setLibrary(items);
      })
      .catch((reason: unknown) => active && setLibraryError(reason instanceof Error ? reason.message : "Não foi possível carregar a Minha Lista."));
    callNative<HistoryItem[]>("history.get", {})
      .then((items) => {
        if (!Array.isArray(items)) throw new Error("Resposta inválida do histórico.");
        if (active) setHistory(items);
      })
      .catch((reason: unknown) => active && setHistoryError(reason instanceof Error ? reason.message : "Não foi possível carregar o histórico."));
    callNative<Discovery>("catalog.discover", {})
      .then((value) => {
        if (!Array.isArray(value?.trending) || !Array.isArray(value?.seasonal)) throw new Error("Resposta inválida do catálogo.");
        if (active) setDiscovery(value);
      })
      .catch((reason: unknown) => active && setDiscoveryError(reason instanceof Error ? reason.message : "Não foi possível carregar a descoberta."))
      .finally(() => active && setDiscoveryLoading(false));
    return () => {
      active = false;
      searchController.current?.abort();
      detailsController.current?.abort();
      unsubscribe();
    };
  }, []);

  useEffect(() => {
    if (selectedAnime) detailsSection.current?.scrollIntoView?.({ behavior: "smooth", block: "start" });
  }, [selectedAnime]);

  useEffect(() => {
    if (previousView.current === view) return;
    previousView.current = view;
    const section = view === "discovery" ? discoverySection.current : view === "library" ? librarySection.current : historySection.current;
    section?.scrollIntoView?.({ behavior: "instant", block: "start" });
  }, [view]);

  async function openAnimeDetails(anime: DiscoveryAnime) {
    if (!anime.id || !anime.provider || !anime.title) {
      setDetailsError("Este card não tem identidade de catálogo suficiente para abrir detalhes.");
      return;
    }
    detailsController.current?.abort();
    const controller = new AbortController();
    detailsController.current = controller;
    const revision = ++detailsRevision.current;
    setSelectedAnime(anime);
    setAnimeDetails(undefined);
    setDetailsError("");
    setSelectedEpisodeMessage("");
    setDetailsLoading(true);
    try {
      const value = await callNative<AnimeDetails>("catalog.details", { anime }, { signal: controller.signal });
      if (!value?.anime || !Array.isArray(value.episodes)) throw new Error("Resposta inválida ao carregar os episódios.");
      if (revision === detailsRevision.current) setAnimeDetails(value);
    } catch (reason) {
      if (controller.signal.aborted || (reason instanceof DOMException && reason.name === "AbortError")) return;
      if (revision === detailsRevision.current) setDetailsError(reason instanceof Error ? reason.message : "Não foi possível carregar os detalhes agora.");
    } finally {
      if (revision === detailsRevision.current) setDetailsLoading(false);
    }
  }

  function closeAnimeDetails() {
    detailsController.current?.abort();
    detailsRevision.current++;
    setSelectedAnime(undefined);
    setAnimeDetails(undefined);
    setDetailsError("");
    setDetailsLoading(false);
    setSelectedEpisodeMessage("");
  }

  async function toggleFavorite(anime: DiscoveryAnime) {
    const enabled = !library.some((item) => item.provider === anime.provider && item.id === anime.id);
    setFavoriteError("");
    try {
      const items = await callNative<DiscoveryAnime[]>("library.favorite", { anime, enabled });
      if (!Array.isArray(items)) throw new Error("Resposta inválida ao atualizar a Minha Lista.");
      setLibrary(items);
    } catch (reason) {
      setFavoriteError(reason instanceof Error ? reason.message : "Não foi possível atualizar a Minha Lista.");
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

  async function runSearch(page = 1) {
    const query = searchQuery.trim();
    if (!query) {
      setSearchError("Digite um título para pesquisar.");
      setSearchResult(undefined);
      return;
    }
    searchController.current?.abort();
    const controller = new AbortController();
    searchController.current = controller;
    const revision = ++searchRevision.current;
    searchRequestedPage.current = page;
    setSearchLoading(true);
    setSearchError("");
    setSearchResult(undefined);
    setSearchResultQuery(query);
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

  function toggleTheme() {
    const current = settingsRef.current;
    if (!current) return;
    updateSetting("theme", current.theme === "dark" ? "light" : "dark");
  }

  function retrySave() {
    const current = settingsRef.current;
    if (current) saveSettings(current);
  }

  async function retryDiscovery() {
    setDiscoveryLoading(true);
    setDiscoveryError("");
    try {
      const value = await callNative<Discovery>("catalog.discover");
      if (!Array.isArray(value?.trending) || !Array.isArray(value?.seasonal)) throw new Error("Resposta inválida do catálogo.");
      setDiscovery(value);
    } catch (reason) {
      setDiscoveryError(reason instanceof Error ? reason.message : "Não foi possível carregar a descoberta.");
    } finally {
      setDiscoveryLoading(false);
    }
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

  return (
    <main className="mobile-shell" data-theme={settings?.theme ?? "dark"}>
      <header className="brand-mark" aria-label="AnimeCaos">
        <span className="brand-symbol" aria-hidden="true">A</span>
        <span>Anime<span className="brand-accent">Caos</span></span>
      </header>
      <section className="status-panel" aria-live="polite">
        <p className="eyebrow">ANDROID · NÚCLEO GO</p>
        <h1>{health?.ready ? "Aplicativo conectado" : error ? "Não foi possível iniciar" : "Iniciando AnimeCaos…"}</h1>
        {health && <p>Go {health.goVersion} · contrato {health.contractVersion}</p>}
        {error && <p className="error-message">{error}</p>}
        {!health && !error && <span className="progress-dot" aria-label="Carregando" />}
        <nav className="main-navigation" aria-label="Navegação principal">
          <button type="button" aria-current={view === "discovery" ? "page" : undefined} onClick={() => { closeAnimeDetails(); setView("discovery"); }}>Descoberta</button>
          <button type="button" aria-current={view === "library" ? "page" : undefined} onClick={() => { closeAnimeDetails(); setView("library"); }}>Minha Lista</button>
          <button type="button" aria-current={view === "history" ? "page" : undefined} onClick={() => { closeAnimeDetails(); setView("history"); }}>Histórico</button>
        </nav>
        {view === "discovery" && <section className="discovery-panel" aria-label="Descoberta" ref={discoverySection}>
          <div className="settings-heading"><div><p className="eyebrow">CATÁLOGO</p><h2>Descoberta</h2></div></div>
          {discoveryLoading && <p role="status">Carregando títulos…</p>}
          {discoveryError && <div className="save-error"><p className="error-message" role="alert">{discoveryError}</p><button type="button" onClick={() => void retryDiscovery()}>Tentar novamente</button></div>}
          {discovery?.warning && <p className="catalog-warning" role="status">{discovery.warning}</p>}
          {discovery && <>
            <DiscoveryShelf title="Em alta" items={discovery.trending} onSelect={openAnimeDetails} />
            <DiscoveryShelf title="Temporada atual" items={discovery.seasonal} onSelect={openAnimeDetails} />
          </>}
          <form className="mobile-search" role="search" onSubmit={(event) => { event.preventDefault(); void runSearch(1); }}>
            <label htmlFor="anime-search">Buscar animes</label>
            <div className="mobile-search-controls">
              <input id="anime-search" aria-label="Buscar anime" type="search" value={searchQuery} onChange={(event) => setSearchQuery(event.target.value)} maxLength={160} placeholder="Nome do anime" />
              <button type="submit" disabled={!searchQuery.trim()}>Buscar</button>
            </div>
          </form>
          {searchLoading && <p role="status">Pesquisando fontes…</p>}
          {searchError && <div className="save-error"><p className="error-message" role="alert">{searchError}</p><button type="button" onClick={() => void runSearch(searchRequestedPage.current)}>Tentar novamente</button></div>}
          {searchResult && searchResultQuery === searchQuery.trim() && <section className="search-results" aria-label="Resultados da pesquisa">
            <h2>Resultados</h2>
            <p className="search-availability-note">Disponibilidade de reprodução não verificada no Android.</p>
            {searchResult.warnings.filter((warning) => warning !== "A disponibilidade dos episódios não foi validada no Android.").map((warning) => <p className="catalog-warning" role="status" key={warning}>{warning}</p>)}
            {searchResult.items.length === 0 ? <p role="status">Nenhum título encontrado nesta página.</p> : <DiscoveryShelf title="Animes encontrados" items={searchResult.items} onSelect={openAnimeDetails} />}
            <nav className="search-pagination" aria-label="Paginação da pesquisa">
              <button type="button" disabled={searchLoading || searchResult.page <= 1} onClick={() => void runSearch(searchResult.page - 1)}>Página anterior</button>
              <span>Página {searchResult.page}</span>
              <button type="button" disabled={searchLoading || !searchResult.hasNext} onClick={() => void runSearch(searchResult.page + 1)}>Próxima página</button>
            </nav>
          </section>}
        </section>}
        {selectedAnime && <section className="anime-detail" aria-label="Detalhes do anime" ref={detailsSection} tabIndex={-1}>
          <button className="detail-back" type="button" onClick={closeAnimeDetails}>Voltar aos resultados</button>
          <h2>Detalhes de {animeDetails?.anime.title ?? selectedAnime.title}</h2>
          <button className="favorite-toggle" type="button" onClick={() => void toggleFavorite(animeDetails?.anime ?? selectedAnime)}>
            {library.some((item) => item.provider === (animeDetails?.anime ?? selectedAnime).provider && item.id === (animeDetails?.anime ?? selectedAnime).id) ? "Remover da Minha Lista" : "Adicionar à Minha Lista"}
          </button>
          {favoriteError && <p className="error-message" role="alert">{favoriteError}</p>}
          {(animeDetails?.anime.description || selectedAnime.description) && <p className="detail-description">{animeDetails?.anime.description || selectedAnime.description}</p>}
          {detailsLoading && <p role="status">Carregando temporadas e episódios…</p>}
          {detailsError && <div className="save-error"><p role="alert" className="error-message">{detailsError}</p><button type="button" onClick={() => void openAnimeDetails(selectedAnime)}>Tentar novamente</button></div>}
          {animeDetails && animeDetails.episodes.length === 0 && <p role="status">Nenhum episódio disponível nesta fonte.</p>}
          {animeDetails && groupEpisodesBySeason(animeDetails.episodes).map(({ season, episodes }) => <section className="detail-season" key={season ?? "unknown"}>
            <h3>{season ? `Temporada ${season}` : "Temporada sem número"}</h3>
            <div className="detail-episodes">{episodes.map((episode) => <button type="button" key={`${episode.provider}:${episode.id}`} onClick={() => setSelectedEpisodeMessage("A reprodução ainda não está integrada no Android.")}>
              Episódio {episode.number}: {episode.title || "Sem título"}
            </button>)}</div>
          </section>)}
          {selectedEpisodeMessage && <p className="setting-note" role="status">{selectedEpisodeMessage}</p>}
        </section>}
        {view === "library" && <section className="library-view" aria-label="Minha Lista" ref={librarySection}>
          <h2>Minha Lista</h2>
          {libraryError && <p className="error-message" role="alert">{libraryError}</p>}
          {!libraryError && library.length === 0 && <p role="status">Sua lista está vazia.</p>}
          {library.length > 0 && <DiscoveryShelf title="Animes salvos" items={library} onSelect={openAnimeDetails} />}
        </section>}
        {view === "history" && <section className="history-view" aria-label="Histórico" ref={historySection}>
          <h2>Histórico</h2>
          {historyError && <p className="error-message" role="alert">{historyError}</p>}
          {!historyError && history.length === 0 && <><p role="status">Seu histórico está vazio neste aparelho.</p><p className="setting-note">O histórico será criado quando a reprodução Android estiver integrada.</p></>}
          {history.map((item) => <article className="history-card" key={item.key}>
            <button className="history-title" type="button" onClick={() => { setView("discovery"); void openAnimeDetails(item.anime); }}>{item.anime.title}</button>
            <p>{`Episódio ${item.episode.number} · posição salva em ${formatDuration(item.position)}`}</p>
            <button className="history-remove" type="button" aria-label={`Remover ${item.anime.title} do histórico`} onClick={() => void removeHistory(item.key)}>Remover do histórico</button>
          </article>)}
        </section>}
        {settings && <section className="settings-panel" aria-label="Configurações">
          <div className="settings-heading">
            <div><p className="eyebrow">PREFERÊNCIAS</p><h2>Configurações</h2></div>
            <span role="status">{saveState === "saving" ? "Salvando…" : saveState === "saved" ? "Preferências salvas" : ""}</span>
          </div>
          <label className="setting-control">
            <span>Tema</span>
            <select aria-label="Tema" value={settings.theme} onChange={(event) => updateSetting("theme", event.target.value as MobileSettings["theme"])}>
              <option value="system">Do sistema</option><option value="dark">Escuro</option><option value="light">Claro</option>
            </select>
          </label>
          <label className="setting-control setting-range">
            <span>Escala da interface <strong>{settings.uiScale.toFixed(2)}×</strong></span>
            <input aria-label="Escala da interface" type="range" min="1" max="1.5" step="0.05" value={settings.uiScale} onChange={(event) => updateSetting("uiScale", Number(event.target.value))} />
          </label>
          <label className="setting-control">
            <span>Áudio preferido</span>
            <select aria-label="Áudio preferido" value={settings.audio} onChange={(event) => updateSetting("audio", event.target.value)}>
              <option value="legendado">Legendado</option><option value="dublado">Dublado</option>
            </select>
          </label>
          <label className="setting-control setting-range">
            <span>Downloads simultâneos <strong>{settings.concurrent}</strong></span>
            <input aria-label="Downloads simultâneos" type="range" min="1" max="5" step="1" value={settings.concurrent} onChange={(event) => updateSetting("concurrent", Number(event.target.value))} />
          </label>
          <label className="setting-toggle">
            <span>Reproduzir próximo episódio automaticamente</span>
            <input aria-label="Reproduzir próximo episódio automaticamente" type="checkbox" checked={settings.autoplay} onChange={(event) => updateSetting("autoplay", event.target.checked)} />
          </label>
          <p className="setting-note">As preferências ficam salvas no aparelho. Reprodução e fila de downloads ainda não estão conectadas no Android; áudio, autoplay e concorrência só terão efeito quando essas áreas forem integradas.</p>
        </section>}
        {settings && <section className="settings-panel accounts-panel" aria-label="Contas">
          <div className="settings-heading"><div><p className="eyebrow">INTEGRAÇÕES</p><h2>Contas</h2></div></div>
          {(["anilist", "mal", "discord"] as const).map((provider) => {
            const account = accounts.find((item) => item.provider === provider);
            const label = provider === "anilist" ? "AniList" : provider === "mal" ? "MyAnimeList" : "Discord";
            return <div className="account-row" key={provider}>
              <div><strong>{label}</strong><span>{account?.connected ? `Conectado${account.name ? ` como ${account.name}` : ""}` : "Desconectado"}</span></div>
              {provider === "mal" && !account?.connected ? <button type="button" disabled aria-label="Configurar MyAnimeList">Configuração pendente</button> : <button type="button" disabled={!!accountOperation} onClick={() => void accountAction(provider, account?.connected ? "logout" : "login")}>
                {accountOperation === `${provider}.${account?.connected ? "logout" : "login"}` ? "Aguarde…" : account?.connected ? "Desconectar" : "Conectar"}
              </button>}
            </div>;
          })}
          <p className="setting-note">O login abre o navegador seguro do Android. AniList e Discord usam as integrações existentes. MyAnimeList permanece indisponível até configurar os dados OAuth do usuário; nenhum Client Secret é incluído no aplicativo.</p>
          {accountsError && <p className="error-message" role="alert">{accountsError}</p>}
        </section>}
        {settingsError && <div className="save-error"><p className="error-message" role="alert">{settingsError}</p><button type="button" onClick={retrySave}>Tentar salvar novamente</button></div>}
        {lastEvent && <p className="event-note" data-testid="last-native-event">Evento Go #{lastEvent.sequence}: {lastEvent.name}</p>}
      </section>
    </main>
  );
}

function DiscoveryShelf({ title, items, onSelect }: { title: string; items: DiscoveryAnime[]; onSelect?: (anime: DiscoveryAnime) => void }) {
  return <section className="discovery-shelf" aria-label={title}>
    <h2>{title}</h2>
    {items.length === 0 ? <p className="setting-note">Nenhum título disponível nesta prateleira.</p> : <div className="discovery-items">
      {items.map((anime) => <button className="discovery-card" type="button" aria-label={`Ver detalhes: ${anime.title}`} onClick={() => onSelect?.(anime)} key={`${title}:${anime.id}`}>
        {anime.cover && <img src={anime.cover} alt="" loading="lazy" />}
        <strong>{anime.title}</strong>
        <span>{[anime.year || "", anime.format, anime.score ? `${anime.score.toFixed(1)}/10` : ""].filter(Boolean).join(" · ")}</span>
      </button>)}
    </div>}
  </section>;
}

function groupEpisodesBySeason(episodes: AnimeEpisode[]) {
  const grouped = new Map<number | null, AnimeEpisode[]>();
  for (const episode of episodes) {
    const season = episode.season > 0 ? episode.season : null;
    const group = grouped.get(season) ?? [];
    group.push(episode);
    grouped.set(season, group);
  }
  return [...grouped].map(([season, values]) => ({ season, episodes: values }));
}

function formatDuration(seconds: number) {
  const safeSeconds = Number.isFinite(seconds) && seconds > 0 ? Math.floor(seconds) : 0;
  const minutes = Math.floor(safeSeconds / 60);
  const remaining = safeSeconds % 60;
  return `${minutes}:${String(remaining).padStart(2, "0")}`;
}
