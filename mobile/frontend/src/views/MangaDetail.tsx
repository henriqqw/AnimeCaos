import { useEffect, useState } from "react";
import { callNative } from "../bridge";
import { Icon } from "../components/Icon";
import { Chips, EmptyState, ErrorBanner, Poster, Progress, ScreenFrame, SkeletonList } from "../components/ui";
import { useApp } from "../lib/app";
import { chapterLabel, isDownloading, languageLabel, mangaCoverUrl, mangaStatusLabel, plainText, plural } from "../lib/format";
import { listOf } from "../lib/errors";
import { useRequest } from "../lib/useRequest";
import type { Chapter, Manga, MangaDownload } from "../types";

const CHAPTER_CHUNK = 80;
const NEXT_CHAPTERS = 10;
const DEFAULT_LANGUAGE = "";

export default function MangaDetail({ manga }: { manga: Manga }) {
  const app = useApp();
  const saved = app.mangaProgress.find((item) => item.manga.id === manga.id);
  const offline = app.mangaDownloads.filter((item) => item.manga.id === manga.id);
  const { data, loading, error, run } = useRequest<Chapter[]>("Não foi possível carregar os capítulos.");
  // Without a choice, Go looks for Portuguese first and then for English.
  const [language, setLanguage] = useState(DEFAULT_LANGUAGE);
  const [limit, setLimit] = useState(CHAPTER_CHUNK);
  const [newestFirst, setNewestFirst] = useState(false);
  const [expanded, setExpanded] = useState(false);

  const load = () => void run(async (signal) => listOf(await callNative<Chapter[]>("manga.chapters", { mangaId: manga.id, ...(language ? { language } : {}) }, { signal })));
  // eslint-disable-next-line react-hooks/exhaustive-deps
  useEffect(load, [manga.id, language]);

  // With no connection the downloaded chapters still open.
  const chapters = data ?? (error ? offline.filter((item) => item.status === "completed").map((item) => item.chapter) : []);
  const ordered = newestFirst ? [...chapters].reverse() : chapters;
  const downloads = new Map(offline.map((item) => [item.key, item]));
  const position = Math.max(0, chapters.findIndex((chapter) => chapter.id === saved?.chapter.id));
  const upcoming = chapters.slice(position).filter((chapter) => !downloads.has(chapter.id)).slice(0, NEXT_CHAPTERS);
  const shown = language || chapters[0]?.language || "";
  const languages = Array.from(new Set(["pt-br", "en", ...listOf(manga.languages), shown])).filter((code) => code && (code === shown || listOf(manga.languages).includes(code)));
  const description = plainText(manga.description);

  function read(chapter: Chapter, page: number) {
    const list = chapters.some((item) => item.id === chapter.id) ? chapters : [chapter];
    app.open({ kind: "reader", manga, chapter, chapters: list, page });
  }

  return (
    <ScreenFrame label={`Detalhes de ${manga.title}`} title="" onBack={app.back}>
      <div className="backdrop" aria-hidden="true"><img src={mangaCoverUrl(manga.banner || manga.cover)} alt="" onError={(event) => { event.currentTarget.hidden = true; }} /></div>
      <div className="detail-head">
        <Poster src={mangaCoverUrl(manga.cover)} title={manga.title} />
        <div>
          <h1>{manga.title}</h1>
          <p className="facts">{[mangaStatusLabel(manga.status), chapters.length > 0 ? plural(chapters.length, "capítulo", "capítulos") : ""].filter(Boolean).map((fact) => <span key={fact}>{fact}</span>)}</p>
        </div>
      </div>
      <div className="actions">
        <button type="button" className="primary-button grow" disabled={!saved && chapters.length === 0} onClick={() => (saved ? read(saved.chapter, saved.page) : read(chapters[0], 0))}>
          <Icon name="manga" size={17} /> {saved ? `Continuar · ${saved.chapter.number ? `Cap. ${saved.chapter.number}` : chapterLabel(saved.chapter)} · pág. ${saved.page + 1}` : "Começar a ler"}
        </button>
      </div>
      {description ? (
        <div className="description">
          <p className={expanded ? "" : "clamped"}>{description}</p>
          {description.length > 220 ? <button type="button" className="text-button" onClick={() => setExpanded(!expanded)}>{expanded ? "Ler menos" : "Ler mais"}</button> : null}
        </div>
      ) : null}
      {languages.length > 1 ? (
        <Chips label="Idioma dos capítulos" value={shown} options={languages.map((code) => ({ value: code, label: languageLabel(code) }))} onChange={(code) => { setLanguage(code); setLimit(CHAPTER_CHUNK); }} />
      ) : null}
      {error ? <ErrorBanner message={error} onRetry={load} /> : null}
      {loading && !data ? <SkeletonList /> : null}
      {data && data.length === 0 ? <EmptyState mascot="searchEmpty" title="Sem capítulos" text="O MangaDex não hospeda capítulos deste mangá neste idioma." /> : null}
      {chapters.length > 0 ? (
        <section aria-label="Capítulos">
          <div className="shelf-head">
            <h2>Capítulos</h2>
            <div className="tools">
              <button type="button" className="icon-button" aria-label={newestFirst ? "Mostrar do primeiro ao último" : "Mostrar do último ao primeiro"} onClick={() => setNewestFirst(!newestFirst)}><Icon name="sort" size={18} /></button>
              <button type="button" className="ghost-button small" disabled={upcoming.length === 0} onClick={() => void app.enqueueChapters(manga, upcoming)}><Icon name="download" size={16} /> {upcoming.length > 0 ? `Baixar ${upcoming.length}` : "Baixados"}</button>
            </div>
          </div>
          <div className="list">
            {ordered.slice(0, limit).map((chapter) => (
              <ChapterRow
                key={chapter.id}
                chapter={chapter}
                current={saved?.chapter.id === chapter.id}
                download={downloads.get(chapter.id)}
                onRead={() => read(chapter, saved?.chapter.id === chapter.id ? saved.page : 0)}
                onDownload={() => void app.enqueueChapters(manga, [chapter])}
                onRemove={() => void app.removeChapters([chapter.id])}
              />
            ))}
          </div>
          {limit < ordered.length ? <button type="button" className="ghost-button wide" onClick={() => setLimit(limit + CHAPTER_CHUNK)}>Mostrar mais ({ordered.length - limit} restantes)</button> : null}
        </section>
      ) : null}
    </ScreenFrame>
  );
}

export function chapterDownloadLabel(item: MangaDownload) {
  if (item.status === "completed") return "Baixado";
  if (item.status === "failed") return "Download falhou";
  return item.status === "downloading" && item.pages > 0 ? `Baixando ${item.page}/${item.pages}` : "Na fila";
}

function ChapterRow({ chapter, current, download, onRead, onDownload, onRemove }: { chapter: Chapter; current: boolean; download?: MangaDownload; onRead: () => void; onDownload: () => void; onRemove: () => void }) {
  const active = isDownloading(download?.status);
  const done = download?.status === "completed";
  const name = chapterLabel(chapter);
  const detail = [chapter.pages ? plural(chapter.pages, "página", "páginas") : "", chapter.group, current ? "Lendo" : "", download ? chapterDownloadLabel(download) : ""].filter(Boolean).join(" · ");
  return (
    <div className={`item ${current ? "current" : ""}`}>
      <button type="button" className="item-main" onClick={onRead} aria-label={`Ler ${name}`}>
        <span className="item-number">{chapter.number || "—"}</span>
        <span className="item-text">
          <strong>{chapter.title || name}</strong>
          <span>{detail}</span>
          <Progress value={active && download && download.pages > 0 ? (download.page / download.pages) * 100 : 0} />
        </span>
      </button>
      <button type="button" className="icon-button" aria-label={`${done ? "Remover download de" : active ? "Cancelar download de" : "Baixar"} ${name}`} onClick={done || active ? onRemove : onDownload}>
        <Icon name={done ? "trash" : active ? "close" : "download"} size={19} />
      </button>
    </div>
  );
}
