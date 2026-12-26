import { useCallback, useEffect, useRef, useState } from "react";
import type { FormEvent } from "react";
import { callNative } from "./bridge";
import type { Anime, CatalogPage } from "./types";
import { EmptyState, ErrorBanner, Icon, LoadingLine, PosterCard } from "./ui";

// Backend page size (catalog.browse). AniList rejects pages beyond 5000
// entries, which is page 166 with 30 items per page (4980 entries).
const PAGE_SIZE = 30;
const PAGE_DEPTH_LIMIT = 166 * PAGE_SIZE;

const SORTS: Array<{ value: string; label: string }> = [
  { value: "az", label: "A–Z" },
  { value: "relevance", label: "Relevância" },
  { value: "popular", label: "Populares" },
  { value: "score", label: "Melhor nota" },
  { value: "newest", label: "Recentes" },
  { value: "trending", label: "Em alta" },
];

const FORMATS: Array<{ value: string; label: string }> = [
  { value: "", label: "Todos" },
  { value: "TV", label: "TV" },
  { value: "TV_SHORT", label: "TV curta" },
  { value: "MOVIE", label: "Filme" },
  { value: "OVA", label: "OVA" },
  { value: "ONA", label: "ONA" },
  { value: "SPECIAL", label: "Especial" },
  { value: "MUSIC", label: "Música" },
];

const STATUSES: Array<{ value: string; label: string }> = [
  { value: "", label: "Todos os status" },
  { value: "RELEASING", label: "Em exibição" },
  { value: "FINISHED", label: "Concluído" },
  { value: "NOT_YET_RELEASED", label: "Em breve" },
  { value: "HIATUS", label: "Em hiato" },
  { value: "CANCELLED", label: "Cancelado" },
];

const GENRES: Array<{ value: string; label: string }> = [
  { value: "", label: "Todos os gêneros" },
  { value: "Action", label: "Ação" },
  { value: "Adventure", label: "Aventura" },
  { value: "Comedy", label: "Comédia" },
  { value: "Drama", label: "Drama" },
  { value: "Fantasy", label: "Fantasia" },
  { value: "Horror", label: "Terror" },
  { value: "Mecha", label: "Mecha" },
  { value: "Music", label: "Música" },
  { value: "Mystery", label: "Mistério" },
  { value: "Psychological", label: "Psicológico" },
  { value: "Romance", label: "Romance" },
  { value: "Sci-Fi", label: "Ficção científica" },
  { value: "Slice of Life", label: "Cotidiano" },
  { value: "Sports", label: "Esportes" },
  { value: "Supernatural", label: "Sobrenatural" },
  { value: "Thriller", label: "Suspense" },
  { value: "Ecchi", label: "Ecchi" },
  { value: "Mahou Shoujo", label: "Mahou Shoujo" },
];

const YEARS: number[] = (() => {
  const latest = new Date().getFullYear() + 1;
  const years: number[] = [];
  for (let year = latest; year >= 1960; year -= 1) years.push(year);
  return years;
})();

type Filters = {
  query: string;
  sort: string;
  format: string;
  status: string;
  year: string;
  genre: string;
};

const INITIAL_FILTERS: Filters = { query: "", sort: "az", format: "", status: "", year: "", genre: "" };

type CatalogViewProps = {
  active: boolean;
  onSelect: (anime: Anime) => void;
};

export default function CatalogView({ active, onSelect }: CatalogViewProps) {
  const [filters, setFilters] = useState<Filters>(INITIAL_FILTERS);
  const filtersRef = useRef<Filters>(INITIAL_FILTERS);
  const [draftQuery, setDraftQuery] = useState("");
  const [items, setItems] = useState<Anime[]>([]);
  const [page, setPage] = useState(0);
  const [hasNext, setHasNext] = useState(false);
  const [loading, setLoading] = useState(false);
  const [loadingMore, setLoadingMore] = useState(false);
  const [error, setError] = useState("");
  const [errorAppend, setErrorAppend] = useState(false);
  const loadedRef = useRef(false);
  const controllerRef = useRef<AbortController | undefined>(undefined);
  const requestRef = useRef(0);
  const sentinelRef = useRef<HTMLDivElement>(null);

  const load = useCallback(async (targetPage: number, next: Filters, append: boolean) => {
    controllerRef.current?.abort();
    const controller = new AbortController();
    controllerRef.current = controller;
    const requestId = ++requestRef.current;
    if (append) setLoadingMore(true);
    else {
      setLoading(true);
      setLoadingMore(false);
    }
    setError("");
    setErrorAppend(append);
    const args: Record<string, unknown> = { page: targetPage, sort: next.sort };
    if (next.query) args.query = next.query;
    if (next.format) args.format = next.format;
    if (next.status) args.status = next.status;
    if (next.year) args.year = Number(next.year);
    if (next.genre) args.genre = next.genre;
    try {
      const value = await callNative<CatalogPage>("catalog.browse", args, { signal: controller.signal });
      if (requestId !== requestRef.current) return;
      if (!Array.isArray(value?.items) || typeof value.page !== "number" || typeof value.hasNext !== "boolean") {
        throw new Error("Resposta inválida do catálogo.");
      }
      if (value.page !== targetPage) throw new Error("O catálogo retornou uma página fora de ordem.");
      setItems((current) => {
        if (!append) return value.items;
        const seen = new Set(current.map((item) => `${item.provider}:${item.id}`));
        const merged = [...current];
        for (const item of value.items) {
          const key = `${item.provider}:${item.id}`;
          if (seen.has(key)) continue;
          seen.add(key);
          merged.push(item);
        }
        return merged;
      });
      setPage(value.page);
      setHasNext(value.hasNext && value.items.length > 0);
    } catch (reason) {
      if (controller.signal.aborted || (reason instanceof DOMException && reason.name === "AbortError")) return;
      if (requestId !== requestRef.current) return;
      setError(reason instanceof Error ? reason.message : "Não foi possível carregar o catálogo.");
      setErrorAppend(append);
    } finally {
      if (requestId === requestRef.current) {
        setLoading(false);
        setLoadingMore(false);
      }
    }
  }, []);

  useEffect(() => {
    if (!active || loadedRef.current) return;
    loadedRef.current = true;
    void load(1, filtersRef.current, false);
  }, [active, load]);

  useEffect(() => () => {
    controllerRef.current?.abort();
  }, []);

  function applyFilters(patch: Partial<Filters>) {
    const next = { ...filtersRef.current, ...patch };
    // A-Z with a text search is unreliable on AniList (search may be ignored
    // or mismatched), so searches default to relevance and the A-Z chip is
    // hidden while a query is active.
    if (next.query && next.sort === "az") next.sort = "relevance";
    if (!next.query && next.sort === "relevance") next.sort = "az";
    filtersRef.current = next;
    setFilters(next);
    void load(1, next, false);
  }

  function submitSearch(event: FormEvent) {
    event.preventDefault();
    const query = draftQuery.trim();
    setDraftQuery(query);
    applyFilters({ query });
  }

  function clearFilters() {
    setDraftQuery("");
    filtersRef.current = INITIAL_FILTERS;
    setFilters(INITIAL_FILTERS);
    void load(1, INITIAL_FILTERS, false);
  }

  const loadMore = useCallback(() => {
    if (loading || loadingMore || !hasNext) return;
    void load(page + 1, filtersRef.current, true);
  }, [loading, loadingMore, hasNext, page, load]);

  useEffect(() => {
    // Do not recreate the observer while an append error is showing: with the
    // sentinel still visible, each recreation would immediately retry the
    // failed page in a loop. The user retries explicitly through the banner.
    if (!active || !hasNext || loading || loadingMore || error) return;
    const node = sentinelRef.current;
    if (!node || typeof IntersectionObserver === "undefined") return;
    const observer = new IntersectionObserver((entries) => {
      if (entries.some((entry) => entry.isIntersecting)) loadMore();
    }, { rootMargin: "600px 0px" });
    observer.observe(node);
    return () => observer.disconnect();
  }, [active, hasNext, loading, loadingMore, error, loadMore]);

  function retry() {
    if (errorAppend && page > 0) void load(page + 1, filtersRef.current, true);
    else void load(1, filtersRef.current, false);
  }

  const hasActiveFilters = Boolean(
    filters.query || filters.format || filters.status || filters.year || filters.genre || filters.sort !== "az",
  );
  const hasQuery = Boolean(filters.query);
  const visibleSorts = SORTS.filter((option) => {
    if (option.value === "relevance") return hasQuery;
    if (option.value === "az") return !hasQuery;
    return true;
  });
  const initialLoading = loading && items.length === 0;
  const showEmpty = !loading && !error && page > 0 && items.length === 0;
  const depthLimit = !hasNext && !loading && !hasQuery && items.length >= PAGE_DEPTH_LIMIT;
  const summary = initialLoading
    ? "Carregando…"
    : `${items.length} ${hasNext ? "carregados" : "títulos"}`;

  return (
    <section className="tab-page catalog-tab" hidden={!active} aria-label="Catálogo de animes">
      <header className="page-head">
        <p className="eyebrow">CATÁLOGO ANILIST</p>
        <h1>Catálogo</h1>
      </header>

      <form className="search-box" role="search" onSubmit={submitSearch}>
        <Icon name="search" size={18} />
        <input
          type="search"
          aria-label="Buscar no catálogo"
          placeholder="Título do anime"
          maxLength={160}
          value={draftQuery}
          onChange={(event) => setDraftQuery(event.target.value)}
        />
        <button type="submit">Buscar</button>
      </form>

      <div className="catalog-filters">
        <div className="filter-row" role="group" aria-label="Ordenar catálogo">
          {visibleSorts.map((option) => (
            <button
              key={option.value}
              type="button"
              className={`chip ${filters.sort === option.value ? "active" : ""}`}
              aria-pressed={filters.sort === option.value}
              onClick={() => applyFilters({ sort: option.value })}
            >
              {option.label}
            </button>
          ))}
        </div>
        <div className="filter-row" role="group" aria-label="Formato">
          {FORMATS.map((option) => (
            <button
              key={option.value || "all"}
              type="button"
              className={`chip ${filters.format === option.value ? "active" : ""}`}
              aria-pressed={filters.format === option.value}
              onClick={() => applyFilters({ format: option.value })}
            >
              {option.label}
            </button>
          ))}
        </div>
        <div className="filter-row filter-selects">
          <select
            className="filter-select"
            aria-label="Status"
            value={filters.status}
            onChange={(event) => applyFilters({ status: event.target.value })}
          >
            {STATUSES.map((option) => <option key={option.value || "all"} value={option.value}>{option.label}</option>)}
          </select>
          <select
            className="filter-select"
            aria-label="Ano"
            value={filters.year}
            onChange={(event) => applyFilters({ year: event.target.value })}
          >
            <option value="">Todos os anos</option>
            {YEARS.map((year) => <option key={year} value={String(year)}>{year}</option>)}
          </select>
          <select
            className="filter-select"
            aria-label="Gênero"
            value={filters.genre}
            onChange={(event) => applyFilters({ genre: event.target.value })}
          >
            {GENRES.map((option) => <option key={option.value || "all"} value={option.value}>{option.label}</option>)}
          </select>
          {hasActiveFilters ? (
            <button type="button" className="ghost-button small filter-clear" onClick={clearFilters}>Limpar filtros</button>
          ) : null}
        </div>
      </div>

      <p className="catalog-note">
        A AniList limita cada consulta a 5.000 títulos. Use ano, formato ou gênero para ver listas mais específicas.
      </p>

      {initialLoading ? <LoadingLine label="Carregando catálogo…" /> : null}
      {error ? <ErrorBanner message={error} onRetry={retry} /> : null}
      {depthLimit ? (
        <p className="catalog-note catalog-limit" role="status">
          Limite de 5.000 títulos da AniList atingido nesta listagem. Escolha um ano, formato ou gênero para continuar explorando.
        </p>
      ) : null}

      {items.length > 0 ? (
        <>
          <div className="shelf-head">
            <h2>{hasQuery ? `Resultados para “${filters.query}”` : "Todos os animes"}</h2>
            <span>{summary}</span>
          </div>
          <div className="poster-grid">
            {items.map((anime) => (
              <PosterCard
                key={`catalog:${anime.provider}:${anime.id}`}
                anime={anime}
                badge={anime.year ? String(anime.year) : undefined}
                onSelect={onSelect}
              />
            ))}
          </div>
        </>
      ) : null}

      {showEmpty ? (
        <EmptyState
          icon="search"
          title="Nenhum anime encontrado"
          text="Tente outro termo ou remova alguns filtros."
          action={hasActiveFilters
            ? <button type="button" className="primary-button" onClick={clearFilters}>Limpar filtros</button>
            : undefined}
        />
      ) : null}

      <div ref={sentinelRef} className="catalog-sentinel" aria-hidden="true" />
      {hasNext && items.length > 0 ? (
        <div className="catalog-more">
          <button type="button" className="ghost-button wide" disabled={loadingMore || loading} onClick={loadMore}>
            {loadingMore ? "Carregando mais títulos…" : "Carregar mais títulos"}
          </button>
        </div>
      ) : null}
    </section>
  );
}
