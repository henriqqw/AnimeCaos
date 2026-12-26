import { useState } from "react";
import type { ReactNode } from "react";
import { Icon } from "../components/Icon";
import { AnimeCard, Confirm, EmptyState, Mascot, PageHead, Poster, Progress, Segments } from "../components/ui";
import { useApp } from "../lib/app";
import {
  audioLabel, chapterLabel, downloadLabel, downloadProgress, formatBytes, formatEpisodeNumber, historyLabel, historyProgress, isDownloading, keyOf,
  mangaCoverUrl, plural,
} from "../lib/format";
import { chapterDownloadLabel } from "./MangaDetail";
import { readingProgress } from "./MangaView";
import type { DownloadItem, LibrarySection } from "../types";

const SECTIONS: Array<{ value: LibrarySection; label: string }> = [
  { value: "list", label: "Lista" },
  { value: "history", label: "Histórico" },
  { value: "downloads", label: "Downloads" },
  { value: "manga", label: "Mangás" },
];

type Removal = { title: string; text: string; run: () => void };

export default function LibraryView() {
  const app = useApp();
  const [removal, setRemoval] = useState<Removal>();
  const section = app.librarySection;
  return (
    <>
      <PageHead eyebrow="SEU ACERVO" title="Biblioteca" />
      <Segments label="Seções da biblioteca" value={section} options={SECTIONS} onChange={app.showLibrary} />
      {section === "list" ? <Favorites /> : null}
      {section === "history" ? <History /> : null}
      {section === "downloads" ? <Downloads ask={setRemoval} /> : null}
      {section === "manga" ? <Readings /> : null}
      {removal ? (
        <Confirm mascot="offline" title={removal.title} text={removal.text} action="Remover" onCancel={() => setRemoval(undefined)} onConfirm={() => { removal.run(); setRemoval(undefined); }} />
      ) : null}
    </>
  );
}

function Favorites() {
  const app = useApp();
  const [filter, setFilter] = useState("");
  const progress = new Map(app.history.map((item) => [keyOf(item.anime), historyProgress(item)]));
  if (app.library.length === 0) {
    return (
      <EmptyState
        mascot="listEmpty"
        title="Sua lista está vazia"
        text="Toque em Minha Lista nos detalhes de um anime, ou importe a lista da sua conta em Ajustes."
        action={<button type="button" className="primary-button" onClick={() => app.selectTab("catalog")}>Ver o catálogo</button>}
      />
    );
  }
  const wanted = filter.trim().toLowerCase();
  const items = app.library.filter((anime) => anime.title.toLowerCase().includes(wanted));
  return (
    <section aria-label="Minha Lista">
      {app.library.length > 12 ? (
        <div className="search-field"><Icon name="search" size={18} /><input type="search" aria-label="Filtrar a lista" placeholder="Filtrar a lista" value={filter} onChange={(event) => setFilter(event.target.value)} /></div>
      ) : null}
      <p className="hint">{plural(items.length, "anime", "animes")}</p>
      <div className="grid">{items.map((anime) => <AnimeCard key={keyOf(anime)} anime={anime} progress={progress.get(keyOf(anime))} onSelect={(item) => app.open({ kind: "anime", anime: item })} />)}</div>
      <div className="page-end"><Mascot name="heart" /></div>
    </section>
  );
}

function History() {
  const app = useApp();
  if (app.history.length === 0) return <EmptyState mascot="listEmpty" title="Nada por aqui ainda" text="Os episódios que você assistir aparecem aqui para continuar de onde parou." />;
  return (
    <section className="list" aria-label="Histórico de animes">
      {app.history.map((item) => (
        <Row
          key={item.key}
          cover={item.anime.cover}
          title={item.anime.title}
          detail={historyLabel(item)}
          progress={historyProgress(item)}
          onOpen={() => app.open({ kind: "anime", anime: item.anime })}
          openLabel={`Ver detalhes de ${item.anime.title}`}
        >
          <button type="button" className="icon-button accent" disabled={Boolean(app.playingKey)} aria-label={`${item.completed ? "Assistir novamente" : "Continuar"} ${item.anime.title}`} onClick={() => void app.play(item.anime, item.episode)}><Icon name="play" size={19} filled /></button>
          <button type="button" className="icon-button" aria-label={`Remover ${item.anime.title} do histórico`} onClick={() => void app.removeHistory(item.key)}><Icon name="trash" size={18} /></button>
        </Row>
      ))}
    </section>
  );
}

function Downloads({ ask }: { ask: (removal: Removal) => void }) {
  const app = useApp();
  if (app.downloads.length === 0 && app.mangaDownloads.length === 0) {
    return <EmptyState mascot="phone" title="Nenhum download ainda" text="Baixe episódios e capítulos para assistir e ler sem internet." />;
  }
  const failed = app.downloads.filter((item) => item.status === "failed");
  return (
    <>
      {app.downloads.length > 0 ? (
        <section aria-label="Episódios baixados">
          <div className="shelf-head">
            <h2>Episódios</h2>
            <button type="button" className="text-button" onClick={() => ask({ title: "Remover todos os episódios?", text: "Os arquivos saem do aparelho. O histórico continua.", run: () => void app.removeDownloads(app.downloads.map((item) => item.key)) })}>Remover tudo</button>
          </div>
          <DownloadSummary downloads={app.downloads} />
          {failed.length > 1 ? <button type="button" className="ghost-button wide" onClick={() => void app.retryDownloads(failed)}><Icon name="refresh" size={16} /> Repetir os {failed.length} que falharam</button> : null}
          <div className="list">
            {app.downloads.map((item) => {
              const name = `${item.anime.title} episódio ${formatEpisodeNumber(item.episode.number)}`;
              const detail = item.status === "failed" && item.error ? item.error : [downloadLabel(item), audioLabel(item.audio), downloadSize(item)].filter(Boolean).join(" · ");
              return (
                <Row
                  key={item.key}
                  cover={item.anime.cover}
                  title={item.anime.title}
                  detail={`Ep. ${formatEpisodeNumber(item.episode.number)} · ${detail}`}
                  progress={isDownloading(item.status) ? downloadProgress(item) : 0}
                  onOpen={() => app.open({ kind: "anime", anime: item.anime })}
                  openLabel={`Ver detalhes de ${item.anime.title}`}
                >
                  {item.status === "completed" ? <button type="button" className="icon-button accent" disabled={Boolean(app.playingKey)} aria-label={`Assistir ${name}`} onClick={() => void app.play(item.anime, item.episode, item.audio)}><Icon name="play" size={19} filled /></button> : null}
                  {item.status === "failed" ? <button type="button" className="icon-button accent" aria-label={`Baixar ${name} de novo`} onClick={() => void app.enqueue(item.anime, [item.episode], item.audio)}><Icon name="refresh" size={18} /></button> : null}
                  <button type="button" className="icon-button" aria-label={`Remover download de ${name}`} onClick={() => void app.removeDownloads([item.key])}><Icon name={isDownloading(item.status) ? "close" : "trash"} size={18} /></button>
                </Row>
              );
            })}
          </div>
        </section>
      ) : null}
      {app.mangaDownloads.length > 0 ? (
        <section aria-label="Capítulos baixados">
          <div className="shelf-head">
            <h2>Capítulos</h2>
            <button type="button" className="text-button" onClick={() => ask({ title: "Remover todos os capítulos?", text: "Os arquivos saem do aparelho. O progresso de leitura continua.", run: () => void app.removeChapters(app.mangaDownloads.map((item) => item.key)) })}>Remover tudo</button>
          </div>
          <div className="list">
            {app.mangaDownloads.map((item) => (
              <Row
                key={item.key}
                cover={mangaCoverUrl(item.manga.cover)}
                title={item.manga.title}
                detail={`${chapterLabel(item.chapter)} · ${item.error || chapterDownloadLabel(item)}`}
                progress={isDownloading(item.status) && item.pages > 0 ? (item.page / item.pages) * 100 : 0}
                onOpen={() => app.open({ kind: "manga", manga: item.manga })}
                openLabel={`Ver capítulos de ${item.manga.title}`}
              >
                {item.status === "completed" ? <button type="button" className="icon-button accent" aria-label={`Ler ${item.manga.title} ${chapterLabel(item.chapter)}`} onClick={() => app.open({ kind: "reader", manga: item.manga, chapter: item.chapter, chapters: offlineChapters(app.mangaDownloads, item.manga.id), page: 0 })}><Icon name="manga" size={18} /></button> : null}
                {item.status === "failed" ? <button type="button" className="icon-button accent" aria-label={`Baixar ${chapterLabel(item.chapter)} de novo`} onClick={() => void app.enqueueChapters(item.manga, [item.chapter])}><Icon name="refresh" size={18} /></button> : null}
                <button type="button" className="icon-button" aria-label={`Remover download de ${chapterLabel(item.chapter)}`} onClick={() => void app.removeChapters([item.key])}><Icon name={isDownloading(item.status) ? "close" : "trash"} size={18} /></button>
              </Row>
            ))}
          </div>
        </section>
      ) : null}
    </>
  );
}

function DownloadSummary({ downloads }: { downloads: DownloadItem[] }) {
  const count = (status: DownloadItem["status"]) => downloads.filter((item) => item.status === status).length;
  const active = downloads.filter((item) => isDownloading(item.status));
  const downloading = count("downloading");
  const size = downloads.reduce((total, item) => total + (item.status === "failed" ? 0 : item.bytesDownloaded), 0);
  const parts = ([
    [downloading, "baixando"],
    [active.length - downloading, "na fila"],
    [count("completed"), "offline"],
    [count("failed"), "com falha"],
  ] as const).filter(([total]) => total > 0).map(([total, label]) => `${total} ${label}`);
  if (size > 0) parts.push(formatBytes(size));
  const progress = Math.round(active.reduce((total, item) => total + downloadProgress(item), 0) / Math.max(1, active.length));
  return (
    <div className="download-summary" role="region" aria-label="Resumo dos downloads">
      <p>{parts.join(" · ")}</p>
      {active.length > 0 ? <div className="progress" role="progressbar" aria-label="Progresso dos downloads ativos" aria-valuemin={0} aria-valuemax={100} aria-valuenow={progress}><span style={{ width: `${progress}%` }} /></div> : null}
    </div>
  );
}

function downloadSize(item: DownloadItem) {
  if (item.status === "completed") return formatBytes(item.bytesDownloaded);
  if (item.status !== "downloading" || item.bytesDownloaded <= 0) return "";
  return item.totalBytes > 0 ? `${formatBytes(item.bytesDownloaded)} de ${formatBytes(item.totalBytes)}` : formatBytes(item.bytesDownloaded);
}

function offlineChapters(downloads: ReturnType<typeof useApp>["mangaDownloads"], mangaId: string) {
  return downloads
    .filter((item) => item.manga.id === mangaId && item.status === "completed")
    .map((item) => item.chapter)
    .sort((left, right) => (Number(left.number) || 0) - (Number(right.number) || 0));
}

function Readings() {
  const app = useApp();
  if (app.mangaProgress.length === 0) {
    return (
      <EmptyState
        mascot="reading"
        title="Sem leituras recentes"
        text="Abra um mangá para acompanhar o progresso aqui."
        action={<button type="button" className="primary-button" onClick={() => app.selectTab("manga")}>Ver mangás</button>}
      />
    );
  }
  return (
    <section className="list" aria-label="Progresso de mangás">
      {app.mangaProgress.map((item) => (
        <Row
          key={item.manga.id}
          cover={mangaCoverUrl(item.manga.cover)}
          title={item.manga.title}
          detail={`${chapterLabel(item.chapter)} · página ${item.page + 1}`}
          progress={readingProgress(item)}
          onOpen={() => app.open({ kind: "manga", manga: item.manga })}
          openLabel={`Ver capítulos de ${item.manga.title}`}
        >
          <button type="button" className="icon-button" aria-label={`Remover ${item.manga.title} das leituras`} onClick={() => void app.removeMangaProgress(item.manga.id)}><Icon name="trash" size={18} /></button>
        </Row>
      ))}
    </section>
  );
}

function Row({ cover, title, detail, progress, openLabel, onOpen, children }: { cover?: string; title: string; detail: string; progress: number; openLabel: string; onOpen: () => void; children: ReactNode }) {
  return (
    <article className="item">
      <button type="button" className="item-main" onClick={onOpen} aria-label={openLabel}>
        <Poster src={cover} title={title} className="thumb" />
        <span className="item-text"><strong>{title}</strong><span>{detail}</span><Progress value={progress} /></span>
      </button>
      {children}
    </article>
  );
}
