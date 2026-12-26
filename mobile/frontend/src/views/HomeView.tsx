import { useEffect } from "react";
import { callNative } from "../bridge";
import { AnimeCard, ContinueShelf, EmptyState, ErrorBanner, Mascot, Shelf, SkeletonCards } from "../components/ui";
import { Spotlight } from "../components/Spotlight";
import { useApp } from "../lib/app";
import { animeMeta, formatEpisodeNumber, historyLabel, historyProgress, keyOf, plainText } from "../lib/format";
import { listOf } from "../lib/errors";
import { useRequest } from "../lib/useRequest";
import type { Discovery } from "../types";

const SPOTLIGHTS = 5;

export default function HomeView({ active }: { active: boolean }) {
  const app = useApp();
  const { data, loading, error, run } = useRequest<Discovery>("Não foi possível carregar os destaques.");
  const load = () => void run((signal) => callNative<Discovery>("catalog.discover", {}, { signal }));
  // eslint-disable-next-line react-hooks/exhaustive-deps
  useEffect(load, []);

  const trending = listOf(data?.trending);
  const seasonal = listOf(data?.seasonal);
  const highlights = (trending.length > 0 ? trending : seasonal).slice(0, SPOTLIGHTS);

  return (
    <>
      {!data && loading ? (
        <><div className="spotlight skeleton" aria-hidden="true" /><p className="sr-only" role="status">Carregando catálogo…</p></>
      ) : (
        <Spotlight
          eyebrow="DESTAQUE"
          action="Assistir"
          active={active}
          items={highlights.map((anime) => ({
            key: keyOf(anime),
            title: anime.title,
            meta: animeMeta(anime),
            image: anime.banner || anime.cover,
            description: plainText(anime.description),
            onSelect: () => app.open({ kind: "anime", anime }),
          }))}
        />
      )}
      {error ? <ErrorBanner message={error} onRetry={load} /> : null}
      <ContinueShelf
        title="Continuar assistindo"
        items={app.history.slice(0, 10).map((item) => ({
          key: item.key,
          cover: item.anime.banner || item.anime.cover,
          title: item.anime.title,
          detail: historyLabel(item),
          progress: historyProgress(item),
          busy: app.playingKey === keyOf(item.episode),
          label: `${item.completed ? "Assistir novamente" : "Continuar"} ${item.anime.title} episódio ${formatEpisodeNumber(item.episode.number)}`,
          onSelect: () => void app.play(item.anime, item.episode),
        }))}
      />
      {!data && loading ? <Shelf title="Em alta"><SkeletonCards row count={5} /></Shelf> : null}
      {[{ title: "Em alta", items: trending }, { title: "Temporada atual", items: seasonal }].map(({ title, items }) => (items.length > 0 ? (
        <Shelf title={title} key={title}>
          <div className="row">
            {items.map((anime) => <AnimeCard key={keyOf(anime)} anime={anime} onSelect={(item) => app.open({ kind: "anime", anime: item })} />)}
          </div>
        </Shelf>
      ) : null))}
      {data && highlights.length === 0 ? (
        <EmptyState
          mascot="searchEmpty"
          title="Sem destaques agora"
          text="A AniList não devolveu títulos. A busca continua funcionando."
          action={<button type="button" className="primary-button" onClick={() => app.open({ kind: "search" })}>Buscar animes</button>}
        />
      ) : null}
      <div className="page-end"><Mascot name="wink" /></div>
    </>
  );
}
