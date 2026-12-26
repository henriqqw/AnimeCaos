import { useCallback, useEffect, useRef, useState } from "react";
import type { MouseEvent as ReactMouseEvent, TouchEvent as ReactTouchEvent } from "react";
import { callNative } from "../bridge";
import { Icon } from "../components/Icon";
import { ErrorBanner, LoadingLine, Mascot, Segments } from "../components/ui";
import { useApp } from "../lib/app";
import { chapterLabel, languageLabel } from "../lib/format";
import { listOf } from "../lib/errors";
import { readPreference, writePreference } from "../lib/preferences";
import { useRequest } from "../lib/useRequest";
import type { Chapter, Manga, MangaPageRef } from "../types";

const MODES = [
  { value: "vertical", label: "Rolagem" },
  { value: "rtl", label: "Mangá ←" },
  { value: "ltr", label: "Página →" },
] as const;
type Mode = (typeof MODES)[number]["value"];

const SAVE_DELAY_MS = 700;
const DOUBLE_TAP_MS = 240;
const SWIPE_PX = 50;
const PRELOADED_PAGES = 2;
// From here on the first pages of the next chapter are fetched.
const NEXT_CHAPTER_AT = 0.7;

type Props = { manga: Manga; chapter: Chapter; chapters: Chapter[]; initialPage: number };

/**
 * Reads one chapter; the shell mounts another reader for another chapter. The
 * page addresses belong to the app, and the Android host fetches the image.
 */
export default function MangaReader({ manga, chapter, chapters, initialPage }: Props) {
  const app = useApp();
  const { data: pages, error, run } = useRequest<MangaPageRef[]>("Não foi possível carregar as páginas deste capítulo.");
  const [mode, setMode] = useState<Mode>(() => readPreference("readerMode", MODES.map((item) => item.value), "vertical"));
  const [index, setIndex] = useState(initialPage);
  const [bars, setBars] = useState(true);
  const [zoomed, setZoomed] = useState(false);
  const scroller = useRef<HTMLDivElement>(null);
  const lastTap = useRef(0);
  const tapTimer = useRef(0);
  const touch = useRef<{ x: number; y: number } | undefined>(undefined);

  const load = useCallback(() => void run(async (signal) => {
    const items = listOf(await callNative<MangaPageRef[]>("manga.pages", { chapterId: chapter.id }, { signal }));
    if (items.length === 0) throw new Error("Nenhuma página disponível neste capítulo.");
    return items;
  }), [chapter.id, run]);
  useEffect(load, [load]);

  const count = pages?.length ?? 0;
  const position = chapters.findIndex((item) => item.id === chapter.id);
  const previous = chapters[position - 1];
  const next = position >= 0 ? chapters[position + 1] : undefined;
  const page = Math.min(index, Math.max(0, count - 1));

  // Saves where the reader stopped, and once more on the way out.
  const pending = useRef<number | undefined>(undefined);
  const { saveMangaProgress } = app;
  const flush = useCallback(() => {
    if (pending.current === undefined) return;
    void saveMangaProgress(manga, chapter, pending.current);
    pending.current = undefined;
  }, [chapter, manga, saveMangaProgress]);
  useEffect(() => {
    if (count === 0) return;
    pending.current = page;
    const timer = window.setTimeout(flush, SAVE_DELAY_MS);
    return () => window.clearTimeout(timer);
  }, [count, flush, page]);
  useEffect(() => () => {
    window.clearTimeout(tapTimer.current);
    flush();
  }, [flush]);

  // Vertical mode loads as it scrolls; the paged modes ask ahead.
  useEffect(() => {
    if (!pages || mode === "vertical") return;
    pages.slice(index + 1, index + 1 + PRELOADED_PAGES).forEach((item) => { new Image().src = item.url; });
  }, [index, mode, pages]);
  const nextId = next?.id;
  const nearEnd = count > 0 && page >= Math.floor(count * NEXT_CHAPTER_AT);
  useEffect(() => {
    if (!nearEnd || !nextId) return;
    callNative<MangaPageRef[]>("manga.pages", { chapterId: nextId })
      .then((items) => listOf(items).slice(0, PRELOADED_PAGES).forEach((item) => { new Image().src = item.url; }))
      .catch(() => undefined);
  }, [nearEnd, nextId]);

  // Puts the scroll on the page being read when the list appears.
  const start = useRef(initialPage);
  start.current = page;
  useEffect(() => {
    if (mode !== "vertical" || !pages) return;
    scroller.current?.querySelectorAll<HTMLElement>(".reader-page")[start.current]?.scrollIntoView?.({ block: "start" });
  }, [mode, pages]);

  const frame = useRef(0);
  function onScroll() {
    if (mode !== "vertical" || frame.current) return;
    frame.current = window.requestAnimationFrame(() => {
      frame.current = 0;
      const container = scroller.current;
      if (!container) return;
      const line = container.getBoundingClientRect().top + container.clientHeight * 0.4;
      const passed = Array.from(container.querySelectorAll(".reader-page")).filter((element) => element.getBoundingClientRect().top <= line);
      setIndex(Math.max(0, passed.length - 1));
    });
  }

  // The page after the last one is the end of the chapter.
  const turn = (step: number) => {
    setZoomed(false);
    setIndex((value) => Math.max(0, Math.min(count, Math.min(value, count) + step)));
    scroller.current?.scrollTo?.({ top: 0, left: 0 });
  };

  function onTap(event: ReactMouseEvent<HTMLDivElement>) {
    if ((event.target as HTMLElement).closest("button")) return;
    window.clearTimeout(tapTimer.current);
    const x = event.clientX / window.innerWidth;
    if (event.timeStamp - lastTap.current < DOUBLE_TAP_MS) {
      lastTap.current = 0;
      setZoomed((value) => !value);
      return;
    }
    lastTap.current = event.timeStamp;
    tapTimer.current = window.setTimeout(() => {
      if (mode === "vertical" || zoomed || (x > 0.3 && x < 0.7)) setBars((value) => !value);
      else turn((x >= 0.7) === (mode === "ltr") ? 1 : -1);
    }, DOUBLE_TAP_MS);
  }

  function onTouchEnd(event: ReactTouchEvent) {
    const from = touch.current;
    touch.current = undefined;
    if (!from || mode === "vertical" || zoomed) return;
    const dx = event.changedTouches[0].clientX - from.x;
    const dy = event.changedTouches[0].clientY - from.y;
    if (Math.abs(dx) > SWIPE_PX && Math.abs(dx) > Math.abs(dy) * 1.5) turn((dx < 0) === (mode === "ltr") ? 1 : -1);
  }

  const change = (target: Chapter) => app.replace({ kind: "reader", manga, chapter: target, chapters, page: 0 });
  const ended = count > 0 && index >= count;
  const end = (
    <div className="reader-end">
      <Mascot name="thumbsUp" />
      <p className="eyebrow">FIM DO CAPÍTULO</p>
      <strong>{chapterLabel(chapter)}</strong>
      <div className="actions">
        <button type="button" className="ghost-button" disabled={!previous} onClick={() => previous && change(previous)}>Anterior</button>
        <button type="button" className="primary-button" disabled={!next} onClick={() => next && change(next)}>{next ? "Próximo capítulo" : "Último disponível"}</button>
      </div>
    </div>
  );

  return (
    <div className={`reader ${mode} ${bars ? "" : "bare"} ${zoomed ? "zoomed" : ""}`} role="dialog" aria-modal="true" aria-label={`Leitor de ${manga.title}`}>
      <header className="reader-top">
        <button className="icon-button" type="button" onClick={app.back} aria-label="Fechar leitor"><Icon name="close" /></button>
        <div><strong>{manga.title}</strong><span>{chapterLabel(chapter)} · {languageLabel(chapter.language)}</span></div>
      </header>
      <div
        className="reader-scroll"
        ref={scroller}
        onScroll={onScroll}
        onClick={onTap}
        onTouchStart={(event) => { touch.current = event.touches.length === 1 ? { x: event.touches[0].clientX, y: event.touches[0].clientY } : undefined; }}
        onTouchEnd={onTouchEnd}
      >
        {!pages && !error ? <div className="reader-status"><LoadingLine label="Carregando páginas…" /></div> : null}
        {error ? <div className="reader-status"><ErrorBanner message={error} onRetry={load} /></div> : null}
        {pages && mode === "vertical" ? <>{pages.map((item, number) => <ReaderPage key={item.index} url={item.url} number={number + 1} lazy />)}{end}</> : null}
        {pages && mode !== "vertical" ? (ended ? end : <ReaderPage key={page} url={pages[page].url} number={page + 1} />) : null}
      </div>
      <footer className="reader-bottom">
        <button type="button" className="icon-button" disabled={!previous} aria-label="Capítulo anterior" onClick={() => previous && change(previous)}><Icon name="back" /></button>
        <Segments label="Modo de leitura" value={mode} options={MODES} onChange={(value) => { setMode(value); setZoomed(false); setIndex(page); writePreference("readerMode", value); }} />
        <button type="button" className="icon-button flipped" disabled={!next} aria-label="Próximo capítulo" onClick={() => next && change(next)}><Icon name="back" /></button>
      </footer>
      {count > 0 && !ended ? <span className="reader-counter" aria-live="polite">{page + 1}/{count}</span> : null}
    </div>
  );
}

function ReaderPage({ url, number, lazy = false }: { url: string; number: number; lazy?: boolean }) {
  const [attempt, setAttempt] = useState(0);
  const [state, setState] = useState<"loading" | "ready" | "failed">("loading");
  return (
    <div className={`reader-page ${state}`}>
      {state === "failed" ? (
        <button type="button" className="ghost-button" onClick={() => { setAttempt(attempt + 1); setState("loading"); }}><Icon name="refresh" size={16} /> Carregar a página {number}</button>
      ) : (
        <img
          src={attempt > 0 ? `${url}?tentativa=${attempt}` : url}
          alt={`Página ${number}`}
          loading={lazy ? "lazy" : "eager"}
          decoding="async"
          onLoad={() => setState("ready")}
          onError={() => setState("failed")}
        />
      )}
    </div>
  );
}
