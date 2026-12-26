import { useCallback, useEffect, useRef, useState } from "react";
import { callNative } from "../bridge";
import { AnimeCard, Chips, EmptyState, ErrorBanner, LoadingLine, PageHead, SearchField, SkeletonCards } from "../components/ui";
import { useApp } from "../lib/app";
import { keyOf } from "../lib/format";
import { useRequest } from "../lib/useRequest";
import type { CatalogPage } from "../types";

// AniList refuses pages past 5,000 entries. Filters open the rest.
const DEPTH_LIMIT = 4_980;

const SORTS = [
  { value: "popular", label: "Populares" },
  { value: "trending", label: "Em alta" },
  { value: "score", label: "Melhor nota" },
  { value: "newest", label: "Recentes" },
  { value: "az", label: "A–Z" },
];

const FORMATS = [
  { value: "", label: "Todos os formatos" },
  { value: "TV", label: "TV" },
  { value: "TV_SHORT", label: "TV curta" },
  { value: "MOVIE", label: "Filme" },
  { value: "OVA", label: "OVA" },
  { value: "ONA", label: "ONA" },
  { value: "SPECIAL", label: "Especial" },
  { value: "MUSIC", label: "Música" },
];

const STATUSES = [
  { value: "", label: "Todos os status" },
  { value: "RELEASING", label: "Em exibição" },
  { value: "FINISHED", label: "Completo" },
  { value: "NOT_YET_RELEASED", label: "Em breve" },
  { value: "HIATUS", label: "Em pausa" },
  { value: "CANCELLED", label: "Cancelado" },
];

const GENRES = [
  { value: "", label: "Todos os gêneros" },
  { value: "Action", label: "Ação" },
  { value: "Adventure", label: "Aventura" },
  { value: "Comedy", label: "Comédia" },
  { value: "Drama", label: "Drama" },
  { value: "Ecchi", label: "Ecchi" },
  { value: "Fantasy", label: "Fantasia" },
  { value: "Horror", label: "Terror" },
  { value: "Mahou Shoujo", label: "Mahou Shoujo" },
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
];

const NEWEST_YEAR = new Date().getFullYear() + 1;
const YEARS = [
  { value: "", label: "Todos os anos" },
  ...Array.from({ length: NEWEST_YEAR - 1959 }, (_, index) => String(NEWEST_YEAR - index)).map((year) => ({ value: year, label: year })),
];

type Filters = { query: string; sort: string; format: string; status: string; year: string; genre: string };

const INITIAL: Filters = { query: "", sort: "popular", format: "", status: "", year: "", genre: "" };

const SELECTS = [
  { name: "genre", label: "Gênero", options: GENRES },
  { name: "year", label: "Ano", options: YEARS },
  { name: "format", label: "Formato", options: FORMATS },
  { name: "status", label: "Status", options: STATUSES },
] as const;

export default function CatalogView({ active }: { active: boolean }) {
  const app = useApp();
  const [filters, setFilters] = useState(INITIAL);
  const [draft, setDraft] = useState("");
  const { data, loading, error, run, reset } = useRequest<CatalogPage>("Não foi possível carregar o catálogo.");
  const end = useRef<HTMLDivElement>(null);

  const load = useCallback((next: Filters, page: number) => {
    // Everything but the empty filters goes to Go as it is.
    const chosen = Object.fromEntries(Object.entries(next).filter(([, value]) => value));
    void run(
      (signal) => callNative<CatalogPage>("catalog.browse", { ...chosen, ...(next.year ? { year: Number(next.year) } : {}), page }, { signal }),
      page === 1 ? undefined : (current, more) => {
        const seen = new Set(current?.items.map(keyOf));
        return { ...more, items: [...(current?.items ?? []), ...more.items.filter((item) => !seen.has(keyOf(item)))] };
      },
    );
  }, [run]);

  useEffect(() => load(INITIAL, 1), [load]);

  function apply(patch: Partial<Filters>) {
    const next = { ...filters, ...patch };
    // AniList mixes the results of a text search sorted by anything else.
    if (patch.query !== undefined) next.sort = next.query ? "relevance" : INITIAL.sort;
    setFilters(next);
    reset();
    load(next, 1);
  }

  const more = useCallback(() => {
    if (data?.hasNext && !loading) load(filters, data.page + 1);
  }, [data, filters, load, loading]);

  useEffect(() => {
    // After a failure only the user asks again: the end of the list is still in
    // view and would repeat the request in a loop.
    if (!active || error || !end.current || typeof IntersectionObserver === "undefined") return;
    const observer = new IntersectionObserver((entries) => {
      if (entries.some((entry) => entry.isIntersecting)) more();
    }, { rootMargin: "600px 0px" });
    observer.observe(end.current);
    return () => observer.disconnect();
  }, [active, error, more]);

  const items = data?.items ?? [];
  const filtered = JSON.stringify(filters) !== JSON.stringify(INITIAL);
  const clear = () => {
    setDraft("");
    apply(INITIAL);
  };

  return (
    <>
      <PageHead eyebrow="ANILIST" title="Catálogo">
        {filtered ? <button type="button" className="text-button" onClick={clear}>Limpar filtros</button> : null}
      </PageHead>
      <SearchField
        label="Buscar no catálogo"
        placeholder="Título do anime"
        value={draft}
        onChange={setDraft}
        onSubmit={() => apply({ query: draft.trim() })}
        onClear={() => { setDraft(""); if (filters.query) apply({ query: "" }); }}
      />
      {filters.query ? null : <Chips label="Ordenar catálogo" value={filters.sort} options={SORTS} onChange={(sort) => apply({ sort })} />}
      <div className="selects">
        {SELECTS.map(({ name, label, options }) => (
          <select key={name} aria-label={label} value={filters[name]} className={filters[name] ? "active" : ""} onChange={(event) => apply({ [name]: event.target.value })}>
            {options.map((option) => <option key={option.value} value={option.value}>{option.label}</option>)}
          </select>
        ))}
      </div>
      {filters.query && items.length > 0 ? <div className="shelf-head"><h2>Resultados para “{filters.query}”</h2></div> : null}
      {loading && !data ? <SkeletonCards count={12} /> : null}
      <div className="grid">
        {items.map((anime) => <AnimeCard key={keyOf(anime)} anime={anime} onSelect={(item) => app.open({ kind: "anime", anime: item })} />)}
      </div>
      {error ? <ErrorBanner message={error} onRetry={() => load(filters, (data?.page ?? 0) + 1)} /> : null}
      {data && items.length === 0 ? (
        <EmptyState
          mascot="searchEmpty"
          title="Nenhum anime encontrado"
          text="Tente outro termo ou remova alguns filtros."
          action={filtered ? <button type="button" className="primary-button" onClick={clear}>Limpar filtros</button> : undefined}
        />
      ) : null}
      {data && !data.hasNext && items.length >= DEPTH_LIMIT ? <p className="hint">A AniList lista até 5.000 títulos por consulta. Escolha um ano, formato ou gênero para ver os outros.</p> : null}
      {loading && data ? <LoadingLine label="Carregando mais títulos…" /> : null}
      <div ref={end} aria-hidden="true" />
    </>
  );
}
