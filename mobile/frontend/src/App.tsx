import { useEffect, useRef, useState } from "react";
import { Icon, type IconName } from "./components/Icon";
import { Splash } from "./components/Splash";
import { ErrorBanner, Spinner } from "./components/ui";
import { AppContext, type App as AppValue } from "./lib/app";
import { useAppData } from "./lib/useAppData";
import { useNavigation } from "./lib/useNavigation";
import type { LibrarySection, MobileSettings, Screen, Tab } from "./types";
import AnimeDetail from "./views/AnimeDetail";
import CatalogView from "./views/CatalogView";
import HomeView from "./views/HomeView";
import LibraryView from "./views/LibraryView";
import MangaDetail from "./views/MangaDetail";
import MangaReader from "./views/MangaReader";
import MangaView from "./views/MangaView";
import SearchView from "./views/SearchView";
import SettingsView from "./views/SettingsView";

const TABS: Array<{ id: Tab; label: string; icon: IconName }> = [
  { id: "home", label: "Início", icon: "home" },
  { id: "catalog", label: "Catálogo", icon: "catalog" },
  { id: "manga", label: "Mangás", icon: "manga" },
  { id: "library", label: "Biblioteca", icon: "list" },
  { id: "settings", label: "Ajustes", icon: "settings" },
];

const VIEWS: Record<Tab, (props: { active: boolean }) => React.JSX.Element> = {
  home: HomeView,
  catalog: CatalogView,
  manga: MangaView,
  library: LibraryView,
  settings: SettingsView,
};

function useTheme(settings?: MobileSettings) {
  const theme = settings?.theme;
  const scale = settings?.uiScale ?? 1;
  useEffect(() => {
    const light = window.matchMedia?.("(prefers-color-scheme: light)");
    const apply = () => {
      document.documentElement.dataset.theme = theme === "light" || (theme === "system" && light?.matches) ? "light" : "dark";
    };
    apply();
    light?.addEventListener?.("change", apply);
    return () => light?.removeEventListener?.("change", apply);
  }, [theme]);
  useEffect(() => {
    // The sizes are in px, so the zoom scales everything alike.
    document.documentElement.style.zoom = scale === 1 ? "" : String(scale);
  }, [scale]);
}

export default function App() {
  const data = useAppData();
  const { tab, screens, open, replace, back, selectTab } = useNavigation();
  const [librarySection, setLibrarySection] = useState<LibrarySection>("list");
  const [visited, setVisited] = useState<Tab[]>(["home"]);
  const pages = useRef(new Map<Tab, HTMLElement | null>());
  useTheme(data.settings);

  // A tab loads on its first visit and keeps its state after that.
  useEffect(() => setVisited((current) => (current.includes(tab) ? current : [...current, tab])), [tab]);

  const app: AppValue = {
    ...data, open, replace, back, selectTab, librarySection,
    showLibrary: (section) => {
      setLibrarySection(section);
      selectTab("library");
    },
  };

  const pressTab = (next: Tab) => {
    if (next === tab) pages.current.get(tab)?.scrollTo?.({ top: 0, behavior: "smooth" });
    else selectTab(next);
  };
  const active = data.downloads.filter((item) => item.status === "downloading" || item.status === "starting").length
    + data.mangaDownloads.filter((item) => item.status === "downloading").length;

  return (
    <AppContext.Provider value={app}>
      <div className="shell" inert={screens.length > 0}>
        <header className="top-bar">
          <img className="brand-mark wordmark" src="./animecaos-wordmark.webp" alt="AnimeCaos" />
          <button type="button" className="icon-button" aria-label={active > 0 ? `Ver downloads: ${active} em andamento` : "Ver downloads"} onClick={() => app.showLibrary("downloads")}>
            <Icon name="download" />{active > 0 ? <span className="count">{active}</span> : null}
          </button>
          <button type="button" className="icon-button" aria-label="Buscar animes" onClick={() => open({ kind: "search" })}><Icon name="search" /></button>
        </header>
        <div className="pages">
          {TABS.filter(({ id }) => id === tab || visited.includes(id)).map(({ id, label }) => {
            const View = VIEWS[id];
            return (
              <main key={id} className="page" hidden={id !== tab} aria-label={label} ref={(element) => { pages.current.set(id, element); }}>
                {data.bootError ? <ErrorBanner message={data.bootError} onRetry={() => void data.boot()} /> : <View active={id === tab && screens.length === 0} />}
              </main>
            );
          })}
        </div>
        <nav className="tab-bar" aria-label="Navegação principal">
          {TABS.map(({ id, label, icon }) => (
            <button key={id} type="button" aria-current={tab === id ? "page" : undefined} onClick={() => pressTab(id)}><Icon name={icon} size={22} /><span>{label}</span></button>
          ))}
        </nav>
      </div>
      {screens.map((screen, index) => (
        <div key={`${index}:${screenKey(screen)}`} className="layer" inert={index < screens.length - 1}>{renderScreen(screen)}</div>
      ))}
      {data.playingKey ? <div className="pill" role="status"><Spinner /> Preparando episódio…<button type="button" className="text-button" onClick={data.cancelPlay}>Cancelar</button></div> : null}
      {data.toast ? <div className="toast" role="status">{data.toast}</div> : null}
      <Splash progress={data.bootProgress} failed={Boolean(data.bootError)} />
    </AppContext.Provider>
  );
}

function screenKey(screen: Screen) {
  switch (screen.kind) {
    case "anime": return `${screen.anime.provider}:${screen.anime.id}`;
    case "manga": return screen.manga.id;
    case "reader": return screen.chapter.id;
    default: return screen.kind;
  }
}

function renderScreen(screen: Screen) {
  switch (screen.kind) {
    case "search": return <SearchView />;
    case "anime": return <AnimeDetail anime={screen.anime} />;
    case "manga": return <MangaDetail manga={screen.manga} />;
    case "reader": return <MangaReader manga={screen.manga} chapter={screen.chapter} chapters={screen.chapters} initialPage={screen.page} />;
  }
}
