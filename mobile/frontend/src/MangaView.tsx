import { useEffect, useRef, useState } from "react";
import { callNative } from "./bridge";
import MangaReader from "./MangaReader";
import { currentOverlay, popOverlay, pushOverlay } from "./overlayHistory";
import type { Chapter, Manga, MangaCategory, MangaDiscovery, MangaProgress } from "./types";
import { chapterLabel, EmptyState, ErrorBanner, Icon, languageLabel, LoadingLine, mangaCoverUrl, Poster, Shelf } from "./ui";

type MangaViewProps = {
  active: boolean;
  progress: MangaProgress[];
  onProgress: (items: MangaProgress[]) => void;
  onNotify: (message: string) => void;
  resumeRequest?: { item: MangaProgress; nonce: number } | null;
};

type SelectedManga = {
  manga: Manga;
  loading: boolean;
  error: string;
  chapters?: Chapter[];
};

type ReaderState = {
  manga: Manga;
  chapter: Chapter;
  chapters: Chapter[];
  initialPage: number;
};

const CHAPTER_CHUNK = 80;
const MANGA_DETAIL_OVERLAY = "manga-details";
const MANGA_READER_OVERLAY = "manga-reader";

function statusLabel(status: string) {
  const value = status.toLowerCase();
  if (value === "ongoing") return "Em publicação";
  if (value === "completed") return "Completo";
  if (value === "hiatus") return "Em hiato";
  if (value === "cancelled") return "Cancelado";
  return status || "Status desconhecido";
}

export default function MangaView({ active, progress, onProgress, onNotify, resumeRequest }: MangaViewProps) {
  const handledResumeRef = useRef(0);
  const [discovery, setDiscovery] = useState<MangaDiscovery>();
  const [discoveryLoading, setDiscoveryLoading] = useState(false);
  const [discoveryError, setDiscoveryError] = useState("");
  const [discoveryAttempt, setDiscoveryAttempt] = useState(0);
  const [category, setCategory] = useState<MangaCategory>();
  const [categoryItems, setCategoryItems] = useState<Manga[]>();
  const [categoryLoading, setCategoryLoading] = useState(false);
  const [categoryError, setCategoryError] = useState("");
  const [query, setQuery] = useState("");
  const [searchResults, setSearchResults] = useState<Manga[]>();
  const [searchLoading, setSearchLoading] = useState(false);
  const [searchError, setSearchError] = useState("");
  const [searchAttempt, setSearchAttempt] = useState("");
  const [selected, setSelected] = useState<SelectedManga>();
  const [reader, setReader] = useState<ReaderState>();
  const [chapterLimit, setChapterLimit] = useState(CHAPTER_CHUNK);
  const selectedOpen = selected !== undefined;
  const readerOpen = reader !== undefined;
  const overlayOpenRef = useRef({ selected: false, reader: false });
  overlayOpenRef.current = { selected: selectedOpen, reader: readerOpen };

  useEffect(() => {
    if (selectedOpen) pushOverlay(MANGA_DETAIL_OVERLAY);
  }, [selectedOpen]);

  useEffect(() => {
    if (readerOpen) pushOverlay(MANGA_READER_OVERLAY);
  }, [readerOpen]);

  useEffect(() => {
    const handlePopState = () => {
      const open = overlayOpenRef.current;
      if (open.reader) {
        // Back from the reader returns to the manga details; a reader opened
        // without that history entry closes both overlays instead of leaving
        // an invisible screen behind.
        setReader(undefined);
        if (currentOverlay() !== MANGA_DETAIL_OVERLAY) setSelected(undefined);
      } else if (open.selected) {
        setSelected(undefined);
      }
    };
    window.addEventListener("popstate", handlePopState);
    return () => window.removeEventListener("popstate", handlePopState);
  }, []);

  function closeReader() {
    if (!popOverlay(MANGA_READER_OVERLAY)) setReader(undefined);
  }

  function closeSelected() {
    if (!popOverlay(MANGA_DETAIL_OVERLAY)) setSelected(undefined);
  }

  useEffect(() => {
    if (!active || discovery) return;
    let cancelled = false;
    setDiscoveryLoading(true);
    setDiscoveryError("");
    callNative<MangaDiscovery>("manga.discover", {})
      .then((value) => {
        if (cancelled) return;
        setDiscovery({
          featured: Array.isArray(value?.featured) ? value.featured : [],
          popular: Array.isArray(value?.popular) ? value.popular : [],
          recentlyUpdated: Array.isArray(value?.recentlyUpdated) ? value.recentlyUpdated : [],
          publishing: Array.isArray(value?.publishing) ? value.publishing : [],
          categories: Array.isArray(value?.categories) ? value.categories : [],
          warning: value?.warning || "",
        });
      })
      .catch((reason: unknown) => {
        if (cancelled) return;
        setDiscoveryError(reason instanceof Error ? reason.message : "Não foi possível carregar o catálogo de mangás.");
      })
      .finally(() => { if (!cancelled) setDiscoveryLoading(false); });
    return () => { cancelled = true; };
    // discovery is intentionally read from the latest closure only when the tab
    // activates or a retry is requested; loading state changes must not cancel
    // the in-flight request.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [active, discoveryAttempt]);

  async function openManga(manga: Manga) {
    setSelected({ manga, loading: true, error: "" });
    setChapterLimit(CHAPTER_CHUNK);
    try {
      const chapters = await callNative<Chapter[]>("manga.chapters", { mangaId: manga.id });
      const list = Array.isArray(chapters) ? chapters : [];
      setSelected((current) => (current && current.manga.id === manga.id ? { ...current, loading: false, chapters: list } : current));
    } catch (reason) {
      const message = reason instanceof Error ? reason.message : "Não foi possível carregar os capítulos.";
      setSelected((current) => (current && current.manga.id === manga.id ? { ...current, loading: false, error: message } : current));
    }
  }

  function openChapter(manga: Manga, chapter: Chapter, chapters: Chapter[], initialPage: number) {
    setReader({ manga, chapter, chapters, initialPage });
    saveProgress(manga, chapter, initialPage);
  }

  function saveProgress(manga: Manga, chapter: Chapter, page: number) {
    callNative<MangaProgress[]>("manga.progress.save", { manga, chapter, page })
      .then((items) => { if (Array.isArray(items)) onProgress(items); })
      .catch(() => undefined);
  }

  async function resumeProgress(item: MangaProgress) {
    try {
      const chapters = await callNative<Chapter[]>("manga.chapters", { mangaId: item.manga.id });
      const list = Array.isArray(chapters) && chapters.length > 0 ? chapters : [item.chapter];
      setSelected({ manga: item.manga, loading: false, error: "", chapters: list });
      setChapterLimit(CHAPTER_CHUNK);
      const savedChapter = list.find((chapter) => chapter.id === item.chapter.id) ?? item.chapter;
      openChapter(item.manga, savedChapter, list, item.page);
    } catch (reason) {
      onNotify(reason instanceof Error ? reason.message : "Não foi possível abrir o capítulo agora.");
    }
  }

  // "Continuar leitura" from the Library tab asks this tab to open the saved
  // chapter. The nonce prevents reopening when the user merely switches tabs.
  useEffect(() => {
    if (!resumeRequest || !active || handledResumeRef.current === resumeRequest.nonce) return;
    handledResumeRef.current = resumeRequest.nonce;
    void resumeProgress(resumeRequest.item);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [resumeRequest, active]);

  async function openCategory(next: MangaCategory) {
    setCategory(next);
    setCategoryItems(undefined);
    setCategoryError("");
    setCategoryLoading(true);
    try {
      const items = await callNative<Manga[]>("manga.category", { categoryId: next.id });
      setCategoryItems(Array.isArray(items) ? items : []);
    } catch (reason) {
      setCategoryError(reason instanceof Error ? reason.message : "Não foi possível carregar esta categoria.");
    } finally {
      setCategoryLoading(false);
    }
  }

  async function runSearch(term: string) {
    const text = term.trim();
    if (!text) {
      setSearchResults(undefined);
      setSearchError("");
      return;
    }
    setSearchLoading(true);
    setSearchError("");
    setSearchAttempt(text);
    try {
      const items = await callNative<Manga[]>("manga.search", { query: text });
      setSearchResults(Array.isArray(items) ? items : []);
    } catch (reason) {
      setSearchResults(undefined);
      setSearchError(reason instanceof Error ? reason.message : "Não foi possível pesquisar mangás agora.");
    } finally {
      setSearchLoading(false);
    }
  }

  function clearSearch() {
    setQuery("");
    setSearchResults(undefined);
    setSearchError("");
    setSearchAttempt("");
  }

  const selectedProgress = selected ? progress.find((item) => item.manga.id === selected.manga.id) : undefined;
  const selectedChapters = selected?.chapters ?? [];

  return (
    <div className="tab-page manga-tab" hidden={!active}>
      <header className="page-head">
        <p className="eyebrow">MANGADEX</p>
        <h1>Mangás</h1>
      </header>
      <form
        className="search-box"
        role="search"
        onSubmit={(event) => { event.preventDefault(); void runSearch(query); }}
      >
        <Icon name="search" size={18} />
        <input
          type="search"
          aria-label="Buscar mangá"
          placeholder="Título do mangá"
          maxLength={160}
          value={query}
          onChange={(event) => setQuery(event.target.value)}
        />
        <button type="submit" disabled={!query.trim() || searchLoading}>Buscar</button>
      </form>

      {searchLoading ? <LoadingLine label="Pesquisando mangás…" /> : null}
      {searchError ? <ErrorBanner message={searchError} onRetry={() => void runSearch(searchAttempt)} /> : null}

      {searchResults ? (
        <section className="manga-results" aria-label="Resultados de mangás">
          <div className="shelf-head">
            <h2>Resultados</h2>
            <button type="button" className="text-button" onClick={clearSearch}>Limpar</button>
          </div>
          {searchResults.length === 0
            ? <EmptyState icon="book" title="Nenhum mangá encontrado" text="Tente outro título ou pesquise em inglês." />
            : <div className="manga-grid">{searchResults.map((manga) => <MangaCard key={manga.id} manga={manga} onSelect={openManga} />)}</div>}
        </section>
      ) : (
        <>
          {progress.length > 0 ? (
            <Shelf title="Continuar lendo">
              <div className="continue-row">
                {progress.slice(0, 8).map((item) => (
                  <button className="continue-card" type="button" key={item.manga.id} onClick={() => void resumeProgress(item)} aria-label={`Continuar ${item.manga.title}`}>
                    <Poster src={mangaCoverUrl(item.manga.cover)} title={item.manga.title} />
                    <span className="continue-info">
                      <strong>{item.manga.title}</strong>
                      <span>{chapterLabel(item.chapter)} · pág. {item.page + 1}</span>
                      <span className="continue-cta"><Icon name="play" size={14} filled /> Continuar</span>
                    </span>
                  </button>
                ))}
              </div>
            </Shelf>
          ) : null}

          {category ? (
            <section className="manga-category" aria-label={`Categoria ${category.name}`}>
              <div className="shelf-head">
                <h2>{category.name}</h2>
                <button type="button" className="text-button" onClick={() => { setCategory(undefined); setCategoryItems(undefined); setCategoryError(""); }}>Ver catálogo</button>
              </div>
              {categoryLoading ? <LoadingLine label="Carregando categoria…" /> : null}
              {categoryError ? <ErrorBanner message={categoryError} onRetry={() => void openCategory(category)} /> : null}
              {categoryItems && categoryItems.length === 0 ? <EmptyState icon="book" title="Categoria vazia" text="Nenhum mangá disponível nesta categoria agora." /> : null}
              {categoryItems && categoryItems.length > 0 ? (
                <div className="manga-grid">{categoryItems.map((manga) => <MangaCard key={manga.id} manga={manga} onSelect={openManga} />)}</div>
              ) : null}
            </section>
          ) : (
            <>
              {discoveryLoading && !discovery ? <SkeletonMangaGrid /> : null}
              {discoveryError ? (
                <ErrorBanner
                  message={discoveryError}
                  onRetry={() => { setDiscoveryError(""); setDiscoveryAttempt((value) => value + 1); }}
                />
              ) : null}
              {discovery ? (
                <>
                  {discovery.warning ? <p className="catalog-warning" role="status">{discovery.warning}</p> : null}
                  {discovery.categories.length > 0 ? (
                    <div className="chip-row" aria-label="Categorias de mangá">
                      {discovery.categories.map((item) => (
                        <button key={item.id} type="button" className="chip" onClick={() => void openCategory(item)}>{item.name}</button>
                      ))}
                    </div>
                  ) : null}
                  {discovery.popular.length > 0 ? (
                    <Shelf title="Populares">
                      <div className="manga-grid">{discovery.popular.slice(0, 12).map((manga) => <MangaCard key={manga.id} manga={manga} onSelect={openManga} />)}</div>
                    </Shelf>
                  ) : null}
                  {discovery.recentlyUpdated.length > 0 ? (
                    <Shelf title="Atualizações recentes">
                      <div className="manga-grid">{discovery.recentlyUpdated.slice(0, 9).map((manga) => <MangaCard key={manga.id} manga={manga} onSelect={openManga} />)}</div>
                    </Shelf>
                  ) : null}
                  {discovery.publishing.length > 0 ? (
                    <Shelf title="Em publicação">
                      <div className="manga-grid">{discovery.publishing.slice(0, 9).map((manga) => <MangaCard key={manga.id} manga={manga} onSelect={openManga} />)}</div>
                    </Shelf>
                  ) : null}
                </>
              ) : null}
            </>
          )}
        </>
      )}

      {selected ? (
        <div className="screen-overlay" role="dialog" aria-modal="true" aria-label={`Detalhes de ${selected.manga.title}`}>
          <header className="overlay-bar">
            <button className="icon-button" type="button" onClick={closeSelected} aria-label="Voltar">
              <Icon name="back" />
            </button>
            <span>Mangá</span>
            <span className="overlay-bar-spacer" />
          </header>
          <div className="manga-detail">
            <div className="manga-hero">
              <Poster src={mangaCoverUrl(selected.manga.banner || selected.manga.cover)} title={selected.manga.title} className="detail-poster" />
              <div>
                <h1>{selected.manga.title}</h1>
                <p className="meta-line">
                  {[statusLabel(selected.manga.status), selectedChapters[0] ? languageLabel(selectedChapters[0].language) : ""].filter(Boolean).join(" · ")}
                </p>
              </div>
            </div>
            {selectedProgress ? (
              <button
                type="button"
                className="primary-button wide"
                onClick={() => openChapter(selected.manga, selectedProgress.chapter, selectedChapters, selectedProgress.page)}
              >
                <Icon name="book" size={17} /> Continuar · {chapterLabel(selectedProgress.chapter)} · pág. {selectedProgress.page + 1}
              </button>
            ) : null}
            {selected.manga.description ? <p className="detail-description">{selected.manga.description}</p> : null}
            {selected.loading ? <LoadingLine label="Carregando capítulos…" /> : null}
            {selected.error ? <ErrorBanner message={selected.error} onRetry={() => void openManga(selected.manga)} /> : null}
            {!selected.loading && !selected.error && selected.chapters && selected.chapters.length === 0 ? (
              <EmptyState icon="book" title="Sem capítulos" text="Nenhum capítulo disponível neste mangá." />
            ) : null}
            {selectedChapters.length > 0 ? (
              <>
                <div className="shelf-head chapter-list-head">
                  <h2>Capítulos</h2>
                  <span>{selectedChapters.length} disponíveis</span>
                </div>
                <ul className="chapter-list">
                  {selectedChapters.slice(0, chapterLimit).map((chapter) => (
                    <li key={chapter.id}>
                      <button
                        type="button"
                        className="chapter-row"
                        onClick={() => openChapter(selected.manga, chapter, selectedChapters, 0)}
                      >
                        <span className="chapter-number">{chapter.number || "—"}</span>
                        <span className="chapter-info">
                          <strong>{chapter.title || chapterLabel(chapter)}</strong>
                          <span>{chapter.pages ? `${chapter.pages} páginas` : ""}{chapter.group ? ` · ${chapter.group}` : ""}</span>
                        </span>
                        {selectedProgress?.chapter.id === chapter.id
                          ? <span className="chapter-current">Lendo</span>
                          : <Icon name="chevron" size={16} />}
                      </button>
                    </li>
                  ))}
                </ul>
                {chapterLimit < selectedChapters.length ? (
                  <button type="button" className="ghost-button wide" onClick={() => setChapterLimit((value) => value + CHAPTER_CHUNK)}>
                    Mostrar mais capítulos ({selectedChapters.length - chapterLimit} restantes)
                  </button>
                ) : null}
              </>
            ) : null}
          </div>
        </div>
      ) : null}

      {reader ? (
        <MangaReader
          key={reader.chapter.id}
          manga={reader.manga}
          chapter={reader.chapter}
          chapters={reader.chapters}
          initialPage={reader.initialPage}
          onClose={closeReader}
          onChangeChapter={(chapter) => openChapter(reader.manga, chapter, reader.chapters, 0)}
          onSaveProgress={saveProgress}
        />
      ) : null}
    </div>
  );
}

function MangaCard({ manga, onSelect }: { manga: Manga; onSelect: (manga: Manga) => void }) {
  return (
    <button className="manga-card" type="button" onClick={() => onSelect(manga)} aria-label={`Ver capítulos de ${manga.title}`}>
      <Poster src={mangaCoverUrl(manga.cover)} title={manga.title} />
      <strong>{manga.title}</strong>
      <span>{statusLabel(manga.status)}</span>
    </button>
  );
}

function SkeletonMangaGrid() {
  return (
    <div className="manga-grid skeleton-manga" aria-hidden="true">
      {Array.from({ length: 9 }).map((_, index) => <span className="skeleton-poster" key={index} />)}
    </div>
  );
}
