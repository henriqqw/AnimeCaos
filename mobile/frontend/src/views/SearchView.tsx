import { useState } from "react";
import { callNative } from "../bridge";
import { AnimeCard, Chips, EmptyState, ErrorBanner, ScreenFrame, SearchField, SkeletonCards } from "../components/ui";
import { useApp } from "../lib/app";
import { keyOf, providerLabel } from "../lib/format";
import { readList, writePreference } from "../lib/preferences";
import { useRequest } from "../lib/useRequest";
import type { SearchResult } from "../types";

const RECENT = "recentSearches";
const MAX_RECENT = 8;

/** Searches the video sources, unlike the catalog, which lists AniList. */
export default function SearchView() {
  const app = useApp();
  const [query, setQuery] = useState("");
  const [asked, setAsked] = useState("");
  const [recent, setRecent] = useState(() => readList(RECENT));
  const { data, loading, error, run, reset } = useRequest<SearchResult>("Não foi possível pesquisar agora.");

  function remember(terms: string[]) {
    setRecent(terms);
    writePreference(RECENT, terms);
  }

  function search(text: string, page = 1) {
    const term = text.trim();
    if (!term) return;
    if (page === 1) {
      reset();
      remember([term, ...recent.filter((item) => item.toLowerCase() !== term.toLowerCase())].slice(0, MAX_RECENT));
    }
    setQuery(term);
    setAsked(term);
    void run(
      (signal) => callNative<SearchResult>("catalog.search", { query: term, page }, { signal }),
      page === 1 ? undefined : (current, next) => {
        const seen = new Set(current?.items.map(keyOf));
        return { ...next, items: [...(current?.items ?? []), ...next.items.filter((item) => !seen.has(keyOf(item)))] };
      },
    );
  }

  function clear() {
    setQuery("");
    setAsked("");
    reset();
  }

  return (
    <ScreenFrame label="Busca" title="Busca" onBack={app.back}>
      <SearchField label="Buscar anime" placeholder="Nome do anime" value={query} busy={loading} autoFocus onChange={setQuery} onSubmit={() => search(query)} onClear={clear} />
      {!asked && recent.length > 0 ? (
        <section className="shelf" aria-label="Buscas recentes">
          <div className="shelf-head"><h2>Buscas recentes</h2><button type="button" className="text-button" onClick={() => remember([])}>Limpar</button></div>
          <Chips label="Buscas recentes" options={recent.map((term) => ({ value: term, label: term }))} onChange={(term) => search(term)} />
        </section>
      ) : null}
      {!asked && recent.length === 0 ? <EmptyState mascot="wink" title="O que vamos assistir?" text="Digite o nome em português, inglês ou japonês." /> : null}
      {loading && !data ? <><p className="hint" role="status">Procurando “{asked}” nas fontes…</p><SkeletonCards /></> : null}
      {error ? <ErrorBanner message={error} onRetry={() => search(asked, (data?.page ?? 0) + 1)} /> : null}
      {data ? (
        <section aria-label="Resultados da pesquisa">
          {data.items.length > 0 ? <div className="shelf-head"><h2>Resultados para “{asked}”</h2></div> : null}
          {(data.warnings ?? []).map((warning) => <p className="notice" key={warning}>{warning}</p>)}
          {data.items.length === 0 ? <EmptyState mascot="searchEmpty" title="Nada encontrado" text="Tente outro título, em português ou inglês." /> : null}
          <div className="grid">
            {data.items.map((anime) => <AnimeCard key={keyOf(anime)} anime={anime} badge={providerLabel(anime.provider)} onSelect={(item) => app.open({ kind: "anime", anime: item })} />)}
          </div>
          {data.hasNext ? (
            <button type="button" className="ghost-button wide" disabled={loading} onClick={() => search(asked, data.page + 1)}>{loading ? "Carregando…" : "Mais resultados"}</button>
          ) : null}
        </section>
      ) : null}
    </ScreenFrame>
  );
}
