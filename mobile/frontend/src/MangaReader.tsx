import { useCallback, useEffect, useRef, useState } from "react";
import { callNative } from "./bridge";
import type { Chapter, Manga, MangaPageRef } from "./types";
import { chapterLabel, ErrorBanner, Icon, languageLabel, LoadingLine } from "./ui";

type MangaReaderProps = {
  manga: Manga;
  chapter: Chapter;
  chapters: Chapter[];
  initialPage: number;
  onClose: () => void;
  onChangeChapter: (chapter: Chapter) => void;
  onSaveProgress: (manga: Manga, chapter: Chapter, page: number) => void;
};

// Vertical scroll reader. Pages are proxied through the app origin by the
// Android host, so MangaDex signed URLs and required headers never reach JS.
export default function MangaReader({ manga, chapter, chapters, initialPage, onClose, onChangeChapter, onSaveProgress }: MangaReaderProps) {
  const [pages, setPages] = useState<MangaPageRef[]>();
  const [error, setError] = useState("");
  const [index, setIndex] = useState(0);
  const [attempt, setAttempt] = useState(0);
  const scrollRef = useRef<HTMLDivElement>(null);
  const pageEls = useRef<Array<HTMLDivElement | null>>([]);
  const frameRef = useRef(0);
  const restoringRef = useRef(false);
  const indexRef = useRef(0);
  const lastSavedRef = useRef(-1);
  const saveRef = useRef(onSaveProgress);
  saveRef.current = onSaveProgress;

  useEffect(() => {
    const controller = new AbortController();
    setPages(undefined);
    setError("");
    callNative<MangaPageRef[]>("manga.pages", { chapterId: chapter.id }, { signal: controller.signal })
      .then((items) => {
        if (controller.signal.aborted) return;
        if (!Array.isArray(items) || items.length === 0) throw new Error("Nenhuma página disponível neste capítulo.");
        setPages(items);
      })
      .catch((reason: unknown) => {
        if (controller.signal.aborted || (reason instanceof DOMException && reason.name === "AbortError")) return;
        setError(reason instanceof Error ? reason.message : "Não foi possível carregar as páginas deste capítulo.");
      });
    return () => controller.abort();
  }, [chapter.id, attempt]);

  // Restore the saved page once after the page list renders. Lazy images start
  // loading for whatever enters the viewport after the jump.
  useEffect(() => {
    if (!pages || pages.length === 0) return;
    const target = Math.max(0, Math.min(initialPage, pages.length - 1));
    restoringRef.current = true;
    indexRef.current = target;
    setIndex(target);
    lastSavedRef.current = target;
    const timer = window.setTimeout(() => {
      const element = pageEls.current[target];
      const container = scrollRef.current;
      if (element && container) {
        try {
          const relativeTop = element.getBoundingClientRect().top - container.getBoundingClientRect().top + container.scrollTop;
          container.scrollTo({ top: Math.max(0, relativeTop - 6) });
        } catch {
          // Older WebViews may not expose scrollTo options; the reader still works without the jump.
        }
      }
      window.setTimeout(() => { restoringRef.current = false; }, 300);
    }, 80);
    return () => window.clearTimeout(timer);
  }, [pages, initialPage]);

  useEffect(() => {
    if (!pages || restoringRef.current || index === lastSavedRef.current) return;
    const timer = window.setTimeout(() => {
      if (lastSavedRef.current === indexRef.current) return;
      lastSavedRef.current = indexRef.current;
      saveRef.current(manga, chapter, indexRef.current);
    }, 700);
    return () => window.clearTimeout(timer);
  }, [index, pages, manga, chapter]);

  useEffect(() => () => {
    window.cancelAnimationFrame(frameRef.current);
    if (pages && lastSavedRef.current !== indexRef.current && indexRef.current >= 0) {
      saveRef.current(manga, chapter, indexRef.current);
    }
  }, [manga, chapter, pages]);

  const handleScroll = useCallback(() => {
    if (frameRef.current) return;
    frameRef.current = window.requestAnimationFrame(() => {
      frameRef.current = 0;
      const container = scrollRef.current;
      if (!container || restoringRef.current) return;
      const containerRect = container.getBoundingClientRect();
      const topLine = container.scrollTop + container.clientHeight * 0.35;
      let current = 0;
      for (let i = 0; i < pageEls.current.length; i++) {
        const element = pageEls.current[i];
        if (!element) continue;
        const relativeTop = element.getBoundingClientRect().top - containerRect.top + container.scrollTop;
        if (relativeTop <= topLine) current = i;
        else break;
      }
      if (current !== indexRef.current) {
        indexRef.current = current;
        setIndex(current);
      }
    });
  }, []);

  const sameLanguage = chapters.filter((item) => item.language === chapter.language);
  const languageIndex = sameLanguage.findIndex((item) => item.id === chapter.id);
  const previousChapter = languageIndex > 0 ? sameLanguage[languageIndex - 1] : undefined;
  const nextChapter = languageIndex >= 0 && languageIndex + 1 < sameLanguage.length ? sameLanguage[languageIndex + 1] : undefined;
  const pageCount = pages?.length ?? chapter.pages ?? 0;

  return (
    <div className="manga-reader" role="dialog" aria-modal="true" aria-label={`Leitor de ${manga.title}`}>
      <header className="reader-bar">
        <button className="icon-button" type="button" onClick={onClose} aria-label="Fechar leitor">
          <Icon name="close" />
        </button>
        <div className="reader-heading">
          <strong>{manga.title}</strong>
          <span>{chapterLabel(chapter)} · {languageLabel(chapter.language)}</span>
        </div>
        <span className="reader-counter" aria-live="polite">{pageCount > 0 ? `${Math.min(index + 1, pageCount)}/${pageCount}` : "…"}</span>
      </header>
      <div className="reader-scroll" ref={scrollRef} onScroll={handleScroll}>
        {!pages && !error ? <div className="reader-status"><LoadingLine label="Carregando páginas…" /></div> : null}
        {error ? (
          <div className="reader-status">
            <ErrorBanner message={error} onRetry={() => setAttempt((value) => value + 1)} />
          </div>
        ) : null}
        {pages ? (
          <>
            <div className="reader-pages">
              {pages.map((page, position) => (
                <div className="reader-page" key={page.index} ref={(element) => { pageEls.current[position] = element; }}>
                  <img src={page.url} alt={`Página ${position + 1}`} loading="lazy" decoding="async" />
                </div>
              ))}
            </div>
            <div className="reader-end">
              <span className="eyebrow">FIM DO CAPÍTULO</span>
              <strong>{chapterLabel(chapter)}</strong>
              <div className="reader-end-actions">
                <button type="button" className="ghost-button" disabled={!previousChapter} onClick={() => previousChapter && onChangeChapter(previousChapter)}>
                  <Icon name="back" size={16} /> Anterior
                </button>
                <button type="button" className="primary-button" disabled={!nextChapter} onClick={() => nextChapter && onChangeChapter(nextChapter)}>
                  Próximo capítulo <Icon name="chevron" size={16} />
                </button>
              </div>
            </div>
          </>
        ) : null}
      </div>
    </div>
  );
}
