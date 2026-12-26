import { useEffect, useState } from "react";
import { callNative } from "../bridge";
import { Icon } from "../components/Icon";
import { Confirm, EmptyState, ErrorBanner, Poster, Progress, ScreenFrame, SkeletonList, Spinner } from "../components/ui";
import { useApp } from "../lib/app";
import {
  animeStatusLabel, audioLabel, downloadLabel, downloadProgress, formatDuration, formatEpisodeNumber, formatLabel, groupEpisodesBySeason,
  historyProgress, isDownloading, keyOf, plainText, plural,
} from "../lib/format";
import { useRequest } from "../lib/useRequest";
import type { Anime, Detail, DownloadItem, Episode } from "../types";

const EPISODE_CHUNK = 60;
// Above this the button asks first: a whole series can take tens of gigabytes.
const LARGE_DOWNLOAD = 12;

export default function AnimeDetail({ anime: opened }: { anime: Anime }) {
  const app = useApp();
  const { data, loading, error, run } = useRequest<Detail>("Não foi possível carregar os episódios agora.");
  const load = () => void run((signal) => callNative<Detail>("catalog.details", { anime: opened }, { signal }));
  const { cancelPlay } = app;
  // eslint-disable-next-line react-hooks/exhaustive-deps
  useEffect(load, [opened.provider, opened.id]);
  useEffect(() => cancelPlay, [cancelPlay]);

  const [season, setSeason] = useState<number>();
  const [limit, setLimit] = useState(EPISODE_CHUNK);
  const [newestFirst, setNewestFirst] = useState(false);
  const [expanded, setExpanded] = useState(false);
  const [asking, setAsking] = useState<Episode[]>();

  const anime = data?.anime ?? opened;
  const cover = anime.cover || opened.cover;
  const banner = anime.banner || opened.banner || cover;
  const score = anime.score || opened.score;
  const description = plainText(anime.description || opened.description);
  const same = (other: Anime) => keyOf(other) === keyOf(anime) || keyOf(other) === keyOf(opened);
  const saved = app.library.find(same);
  const watched = app.history.find((item) => same(item.anime));
  const downloads = new Map(app.downloads.map((item) => [item.key, item]));

  const seasons = groupEpisodesBySeason(data?.episodes ?? []);
  const started = seasons.findIndex((group) => group.episodes.some((episode) => watched && keyOf(episode) === keyOf(watched.episode)));
  const seasonIndex = Math.min(season ?? Math.max(0, started), Math.max(0, seasons.length - 1));
  const episodes = seasons[seasonIndex]?.episodes ?? [];
  const ordered = newestFirst ? [...episodes].reverse() : episodes;
  const missing = episodes.filter((episode) => !downloads.has(keyOf(episode)));

  // After a finished episode the button goes on to the one that follows it.
  const all = seasons.flatMap((group) => group.episodes);
  const watchedIndex = watched ? all.findIndex((episode) => keyOf(episode) === keyOf(watched.episode)) : -1;
  const next = watched?.completed ? all[watchedIndex + 1] : undefined;
  const target = watched && !watched.completed ? watched.episode : next ?? all[0];
  const number = target ? formatEpisodeNumber(target.number) : "";
  const playLabel = watched && !watched.completed
    ? `Continuar Ep. ${number} · ${formatDuration(watched.position)}`
    : next ? `Próximo: Ep. ${number}` : `Assistir Ep. ${number}`;

  function download(list: Episode[]) {
    if (list.length > LARGE_DOWNLOAD) setAsking(list);
    else void app.enqueue(anime, list);
  }

  return (
    <ScreenFrame label={`Detalhes de ${anime.title}`} title="" onBack={app.back}>
      <div className="backdrop" aria-hidden="true">{banner ? <img src={banner} alt="" referrerPolicy="no-referrer" onError={(event) => { event.currentTarget.hidden = true; }} /> : null}</div>
      <div className="detail-head">
        <Poster src={cover} title={anime.title} />
        <div>
          <h1>{anime.title}</h1>
          <p className="facts">
            {score ? <span className="score">★ {score.toFixed(1)}</span> : null}
            {[anime.year || opened.year, formatLabel(anime.format || opened.format), animeStatusLabel(anime.status || opened.status), audioLabel(anime.audio)]
              .filter(Boolean).map((fact) => <span key={fact}>{fact}</span>)}
          </p>
        </div>
      </div>
      <div className="actions">
        <button type="button" className="primary-button grow" disabled={!target || Boolean(app.playingKey)} onClick={() => target && void app.play(anime, target)}>
          {app.playingKey ? <><Spinner /> Preparando…</> : <><Icon name="play" size={17} filled /> {target ? playLabel : loading ? "Buscando episódios…" : "Assistir"}</>}
        </button>
        <button type="button" className="ghost-button" aria-pressed={Boolean(saved)} aria-label={saved ? "Remover da Minha Lista" : "Adicionar à Minha Lista"} onClick={() => void app.toggleFavorite(saved ?? anime, !saved)}>
          <Icon name={saved ? "check" : "list"} size={18} /> {saved ? "Na lista" : "Minha Lista"}
        </button>
      </div>
      {description ? (
        <div className="description">
          <p className={expanded ? "" : "clamped"}>{description}</p>
          {description.length > 220 ? <button type="button" className="text-button" onClick={() => setExpanded(!expanded)}>{expanded ? "Ler menos" : "Ler mais"}</button> : null}
        </div>
      ) : null}

      {error ? <ErrorBanner message={error} onRetry={load} /> : null}
      {loading && !data ? <><p className="hint" role="status">Procurando episódios nas fontes…</p><SkeletonList /></> : null}
      {data && all.length === 0 ? <EmptyState mascot="searchEmpty" title="Sem episódios" text="Nenhuma fonte tem episódios deste anime agora." /> : null}

      {episodes.length > 0 ? (
        <section aria-label="Episódios">
          <div className="shelf-head">
            <h2>Episódios</h2>
            <div className="tools">
              <button type="button" className="icon-button" aria-label={newestFirst ? "Mostrar do primeiro ao último" : "Mostrar do último ao primeiro"} onClick={() => setNewestFirst(!newestFirst)}><Icon name="sort" size={18} /></button>
              <button type="button" className="ghost-button small" disabled={missing.length === 0} onClick={() => download(missing)}><Icon name="download" size={16} /> {missing.length > 0 ? `Baixar ${missing.length}` : "Tudo na fila"}</button>
            </div>
          </div>
          {seasons.length > 1 ? (
            <div className="chips" role="tablist" aria-label="Temporadas">
              {seasons.map((group, index) => (
                <button key={group.season ?? "extras"} type="button" role="tab" className="chip" aria-selected={index === seasonIndex} onClick={() => { setSeason(index); setLimit(EPISODE_CHUNK); }}>
                  {group.season ? `Temporada ${group.season}` : "Extras"}
                </button>
              ))}
            </div>
          ) : null}
          <div className="list">
            {ordered.slice(0, limit).map((episode) => (
              <EpisodeRow
                key={keyOf(episode)}
                episode={episode}
                download={downloads.get(keyOf(episode))}
                progress={watched && keyOf(watched.episode) === keyOf(episode) ? historyProgress(watched) : undefined}
                busy={app.playingKey === keyOf(episode)}
                onPlay={() => void app.play(anime, episode)}
                onDownload={() => download([episode])}
                onRemove={() => void app.removeDownloads([keyOf(episode)])}
              />
            ))}
          </div>
          {limit < ordered.length ? <button type="button" className="ghost-button wide" onClick={() => setLimit(limit + EPISODE_CHUNK)}>Mostrar mais ({ordered.length - limit} restantes)</button> : null}
        </section>
      ) : null}
      {asking ? (
        <Confirm
          title={`Baixar ${asking.length} episódios?`}
          text="Eles podem ocupar vários gigabytes no aparelho. Prefira uma rede Wi-Fi."
          action="Baixar"
          onCancel={() => setAsking(undefined)}
          onConfirm={() => { void app.enqueue(anime, asking); setAsking(undefined); }}
        />
      ) : null}
      <p className="hint">{data && all.length > 0 ? plural(all.length, "episódio disponível", "episódios disponíveis") : ""}</p>
    </ScreenFrame>
  );
}

function EpisodeRow({ episode, download, progress, busy, onPlay, onDownload, onRemove }: {
  episode: Episode;
  download?: DownloadItem;
  progress?: number;
  busy: boolean;
  onPlay: () => void;
  onDownload: () => void;
  onRemove: () => void;
}) {
  const number = formatEpisodeNumber(episode.number);
  const active = isDownloading(download?.status);
  const done = download?.status === "completed";
  const watching = progress === undefined ? "" : progress >= 100 ? "Assistido" : "Assistindo";
  const detail = [audioLabel(episode.audio), download ? downloadLabel(download) : "", watching].filter(Boolean).join(" · ");
  const action = done ? `Remover download do episódio ${number}` : active ? `Cancelar download do episódio ${number}` : `Baixar episódio ${number}`;
  return (
    <div className={`item ${progress === undefined ? "" : "current"}`}>
      <button type="button" className="item-main" onClick={onPlay} aria-label={`Reproduzir episódio ${number}`}>
        <span className="item-number">{busy ? <Spinner /> : number}</span>
        <span className="item-text">
          <strong>{episode.title || `Episódio ${number}`}</strong>
          {detail ? <span>{detail}</span> : null}
          <Progress value={active && download ? downloadProgress(download) : progress ?? 0} />
        </span>
      </button>
      <button type="button" className="icon-button" aria-label={action} onClick={done || active ? onRemove : onDownload}>
        <Icon name={done ? "trash" : active ? "close" : "download"} size={19} />
      </button>
    </div>
  );
}
