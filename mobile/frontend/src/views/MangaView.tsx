import { useEffect, useState } from "react";
import { callNative } from "../bridge";
import { Chips, ContinueShelf, EmptyState, ErrorBanner, MangaCard, Mascot, PageHead, SearchField, Shelf, SkeletonCards } from "../components/ui";
import { Spotlight } from "../components/Spotlight";
import { useApp } from "../lib/app";
import { chapterLabel, mangaCoverUrl, mangaStatusLabel, plainText } from "../lib/format";
import { listOf } from "../lib/errors";
import { useRequest } from "../lib/useRequest";
import type { Manga, MangaDiscovery, MangaProgress } from "../types";

const SPOTLIGHTS = 5;

type List = { title: string; items: Manga[] };

export const readingProgress = (item: MangaProgress) => (item.chapter.pages > 0 ? Math.min(100, ((item.page + 1) / item.chapter.pages) * 100) : 0);

export default function MangaView({ active }: { active: boolean }) {
  const app = useApp();
  const [query, setQuery] = useState("");
  const [category, setCategory] = useState<string>();
  const discovery = useRequest<MangaDiscovery>("Não foi possível carregar os mangás.");
  // A search or a category takes the place of the shelves.
  const list = useRequest<List>("Não foi possível carregar os mangás.");
  const [retry, setRetry] = useState<() => void>();
  const { run } = discovery;
  const load = () => void run((signal) => callNative<MangaDiscovery>("manga.discover", {}, { signal }));
  // eslint-disable-next-line react-hooks/exhaustive-deps
  useEffect(load, []);

  function show(title: string, method: string, args: object) {
    const ask = () => void list.run(async (signal) => ({ title, items: listOf(await callNative<Manga[]>(method, args, { signal })) }));
    list.reset();
    setRetry(() => ask);
    ask();
  }

  function search() {
    const term = query.trim();
    if (!term) return;
    setCategory(undefined);
    show(`Resultados para “${term}”`, "manga.search", { query: term });
  }

  function openCategory(id: string) {
    const found = categories.find((item) => item.id === id);
    if (!found || id === category) return clear();
    setQuery("");
    setCategory(id);
    show(found.name, "manga.category", { categoryId: id });
  }

  function clear() {
    setQuery("");
    setCategory(undefined);
    setRetry(undefined);
    list.reset();
  }

  const open = (manga: Manga) => app.open({ kind: "manga", manga });
  const data = discovery.data;
  const categories = listOf(data?.categories);
  const featured = listOf(data?.featured).length > 0 ? listOf(data?.featured) : listOf(data?.popular);
  const listing = Boolean(retry);

  return (
    <>
      <PageHead eyebrow="MANGADEX" title="Mangás" />
      <SearchField label="Buscar mangá" placeholder="Título do mangá" value={query} busy={list.loading} onChange={setQuery} onSubmit={search} onClear={clear} />
      {categories.length > 0 ? <Chips label="Categorias de mangá" value={category} options={categories.map((item) => ({ value: item.id, label: item.name }))} onChange={openCategory} /> : null}

      {listing ? (
        <section aria-label="Mangás encontrados">
          {list.loading && !list.data ? <SkeletonCards /> : null}
          {list.error ? <ErrorBanner message={list.error} onRetry={retry} /> : null}
          {list.data ? (
            <>
              <div className="shelf-head"><h2>{list.data.title}</h2><button type="button" className="text-button" onClick={clear}>Voltar</button></div>
              {list.data.items.length === 0 ? <EmptyState mascot="searchEmpty" title="Nenhum mangá encontrado" text="Tente outro título ou pesquise em inglês." /> : null}
              <div className="grid">{list.data.items.map((manga) => <MangaCard key={manga.id} manga={manga} onSelect={open} />)}</div>
            </>
          ) : null}
        </section>
      ) : (
        <>
          {discovery.loading && !data ? <div className="spotlight skeleton" aria-hidden="true" /> : null}
          <Spotlight
            eyebrow="MANGÁS PARA DESCOBRIR"
            action="Ver capítulos"
            active={active}
            items={featured.slice(0, SPOTLIGHTS).map((manga) => ({
              key: manga.id,
              title: manga.title,
              meta: mangaStatusLabel(manga.status),
              image: mangaCoverUrl(manga.banner || manga.cover),
              description: plainText(manga.description),
              onSelect: () => open(manga),
            }))}
          />
          <ContinueShelf
            title="Continuar lendo"
            items={app.mangaProgress.slice(0, 10).map((item) => ({
              key: item.manga.id,
              cover: mangaCoverUrl(item.manga.banner || item.manga.cover),
              title: item.manga.title,
              detail: `${chapterLabel(item.chapter)} · pág. ${item.page + 1}`,
              progress: readingProgress(item),
              label: `Continuar ${item.manga.title}`,
              onSelect: () => open(item.manga),
            }))}
          />
          {discovery.error ? <ErrorBanner message={discovery.error} onRetry={load} /> : null}
          {discovery.loading && !data ? <SkeletonCards /> : null}
          {data?.warning ? <p className="notice">{data.warning}</p> : null}
          {[
            { title: "Populares", items: listOf(data?.popular) },
            { title: "Atualizações recentes", items: listOf(data?.recentlyUpdated) },
            { title: "Em publicação", items: listOf(data?.publishing) },
          ].map(({ title, items }) => (items.length > 0 ? (
            <Shelf title={title} key={title}><div className="row">{items.map((manga) => <MangaCard key={manga.id} manga={manga} onSelect={open} />)}</div></Shelf>
          ) : null))}
          <div className="page-end"><Mascot name="reading" /></div>
        </>
      )}
    </>
  );
}
