import { useEffect, useState } from "react";
import type { ReactNode } from "react";
import type { Anime, Manga } from "../types";
import { animeMeta, animeStatusLabel, audioLabel, mangaCoverUrl, mangaStatusLabel } from "../lib/format";
import { Icon } from "./Icon";

const MASCOTS = {
  searchEmpty: "./mascots/reactions/animecaos-reaction-search-empty-v2.webp",
  listEmpty: "./mascots/reactions/animecaos-reaction-list-empty-v2.webp",
  error: "./mascots/reactions/animecaos-reaction-bug-report-v1.webp",
  offline: "./mascots/reactions/animecaos-reaction-crying-v2.webp",
  thumbsUp: "./mascots/reactions/animecaos-reaction-thumbs-up-v2.webp",
  heart: "./mascots/reactions/animecaos-reaction-heart-v2.webp",
  phone: "./mascots/reactions/animecaos-reaction-show-logo-phone-v2.webp",
  reading: "./mascots/reactions/animecaos-reaction-reading-focused-v3.webp",
  wink: "./mascots/reactions/animecaos-reaction-home-wink-v2.webp",
} as const;

export type MascotName = keyof typeof MASCOTS;

export function Mascot({ name, className = "" }: { name: MascotName; className?: string }) {
  return <img className={`mascot ${className}`} src={MASCOTS[name]} alt="" aria-hidden="true" loading="lazy" decoding="async" />;
}

/** An image that fades in over its skeleton and leaves the initial when it fails. */
export function Poster({ src, title, className = "" }: { src?: string; title: string; className?: string }) {
  const [state, setState] = useState<"loading" | "ready" | "failed">(src ? "loading" : "failed");
  useEffect(() => setState(src ? "loading" : "failed"), [src]);
  return (
    <span className={`poster ${state === "loading" ? "skeleton" : ""} ${className}`}>
      {src && state !== "failed" ? (
        <img
          src={src}
          alt=""
          loading="lazy"
          decoding="async"
          referrerPolicy="no-referrer"
          className={state}
          onLoad={() => setState("ready")}
          onError={() => setState("failed")}
        />
      ) : null}
      {state === "failed" ? <span aria-hidden="true">{title.trim().charAt(0).toUpperCase() || "?"}</span> : null}
    </span>
  );
}

export function Progress({ value }: { value: number }) {
  return value > 0 ? <span className="progress" aria-hidden="true"><span style={{ width: `${value}%` }} /></span> : null;
}

type CardProps = { cover?: string; title: string; detail: string; badge?: string; progress?: number; label: string; onSelect: () => void };

function Card({ cover, title, detail, badge, progress = 0, label, onSelect }: CardProps) {
  return (
    <button className="card" type="button" onClick={onSelect} aria-label={label}>
      <span className="card-cover">
        <Poster src={cover} title={title} />
        {badge ? <span className="badge">{badge}</span> : null}
        <Progress value={progress} />
      </span>
      <strong>{title}</strong>
      <span>{detail}</span>
    </button>
  );
}

export function AnimeCard({ anime, onSelect, progress, badge }: { anime: Anime; onSelect: (anime: Anime) => void; progress?: number; badge?: string }) {
  return (
    <Card
      cover={anime.cover || anime.banner}
      title={anime.title}
      detail={animeMeta(anime) || audioLabel(anime.audio) || animeStatusLabel(anime.status)}
      badge={badge ?? (anime.score ? `★ ${anime.score.toFixed(1)}` : undefined)}
      progress={progress}
      label={`Ver detalhes de ${anime.title}`}
      onSelect={() => onSelect(anime)}
    />
  );
}

export function MangaCard({ manga, onSelect }: { manga: Manga; onSelect: (manga: Manga) => void }) {
  return (
    <Card
      cover={mangaCoverUrl(manga.cover)}
      title={manga.title}
      detail={mangaStatusLabel(manga.status)}
      label={`Ver capítulos de ${manga.title}`}
      onSelect={() => onSelect(manga)}
    />
  );
}

export type ContinueItem = { key: string; cover?: string; title: string; detail: string; progress: number; label: string; busy?: boolean; onSelect: () => void };

/** The "Continuar" row of the home and manga tabs. */
export function ContinueShelf({ title, items }: { title: string; items: ContinueItem[] }) {
  if (items.length === 0) return null;
  return (
    <Shelf title={title}>
      <div className="row">
        {items.map((item) => (
          <button key={item.key} type="button" className="continue" disabled={item.busy} onClick={item.onSelect} aria-label={item.label}>
            <span className="continue-cover">
              <Poster src={item.cover} title={item.title} />
              <span className="continue-play">{item.busy ? <Spinner /> : <Icon name="play" size={18} filled />}</span>
              <Progress value={item.progress} />
            </span>
            <strong>{item.title}</strong>
            <span>{item.detail}</span>
          </button>
        ))}
      </div>
    </Shelf>
  );
}

export function Shelf({ title, detail, children }: { title: string; detail?: ReactNode; children: ReactNode }) {
  return (
    <section className="shelf" aria-label={title}>
      <div className="shelf-head"><h2>{title}</h2>{detail ? <span>{detail}</span> : null}</div>
      {children}
    </section>
  );
}

export function PageHead({ eyebrow, title, children }: { eyebrow: string; title: string; children?: ReactNode }) {
  return (
    <header className="page-head">
      <div><p className="eyebrow">{eyebrow}</p><h1>{title}</h1></div>
      {children}
    </header>
  );
}

/** The bar and the scrolling body of a screen that opens over the tabs. */
export function ScreenFrame({ label, title, onBack, actions, children }: { label: string; title: string; onBack: () => void; actions?: ReactNode; children: ReactNode }) {
  return (
    <div className="screen" role="dialog" aria-modal="true" aria-label={label}>
      <header className="screen-bar">
        <button type="button" className="icon-button" onClick={onBack} aria-label="Voltar"><Icon name="back" /></button>
        <span>{title}</span>
        {actions}
      </header>
      <div className="screen-body">{children}</div>
    </div>
  );
}

export function SearchField({ label, placeholder, value, busy, autoFocus, onChange, onSubmit, onClear }: {
  label: string;
  placeholder: string;
  value: string;
  busy?: boolean;
  autoFocus?: boolean;
  onChange: (value: string) => void;
  onSubmit: () => void;
  onClear: () => void;
}) {
  return (
    <form
      className="search-field"
      role="search"
      onSubmit={(event) => {
        event.preventDefault();
        // Puts the keyboard away so that the results show.
        (document.activeElement as HTMLElement | null)?.blur();
        onSubmit();
      }}
    >
      {busy ? <Spinner /> : <Icon name="search" size={18} />}
      <input
        type="search"
        enterKeyHint="search"
        autoFocus={autoFocus}
        aria-label={label}
        placeholder={placeholder}
        maxLength={160}
        value={value}
        onChange={(event) => onChange(event.target.value)}
      />
      {value ? <button type="button" className="icon-button" onClick={onClear} aria-label="Limpar busca"><Icon name="close" size={17} /></button> : null}
      <button type="submit" className="primary-button small" disabled={!value.trim()}>Buscar</button>
    </form>
  );
}

export function Segments<T extends string>({ label, value, options, onChange }: { label: string; value: T; options: ReadonlyArray<{ value: T; label: string }>; onChange: (value: T) => void }) {
  return (
    <div className="segments" role="group" aria-label={label}>
      {options.map((option) => (
        <button key={option.value} type="button" aria-pressed={value === option.value} onClick={() => onChange(option.value)}>{option.label}</button>
      ))}
    </div>
  );
}

export function Chips<T extends string>({ label, value, options, onChange }: { label: string; value?: T; options: ReadonlyArray<{ value: T; label: string }>; onChange: (value: T) => void }) {
  return (
    <div className="chips" role="group" aria-label={label}>
      {options.map((option) => (
        <button key={option.value} type="button" className="chip" aria-pressed={value === option.value} onClick={() => onChange(option.value)}>{option.label}</button>
      ))}
    </div>
  );
}

export function EmptyState({ mascot, title, text, action }: { mascot: MascotName; title: string; text: string; action?: ReactNode }) {
  return (
    <div className="empty">
      <Mascot name={mascot} />
      <strong>{title}</strong>
      <p>{text}</p>
      {action}
    </div>
  );
}

// What the core says when the network fails (readableError in mobile/core).
const OFFLINE = /conexão|internet|demorou/i;

export function ErrorBanner({ message, onRetry, retryLabel = "Tentar novamente" }: { message: string; onRetry?: () => void; retryLabel?: string }) {
  return (
    <div className="error-banner" role="alert">
      <Mascot name={OFFLINE.test(message) ? "offline" : "error"} />
      <div>
        <p>{message}</p>
        {onRetry ? <button type="button" className="text-button" onClick={onRetry}>{retryLabel}</button> : null}
      </div>
    </div>
  );
}

export const Spinner = () => <span className="spinner" aria-hidden="true" />;

export function LoadingLine({ label }: { label: string }) {
  return <div className="loading-line" role="status"><Spinner /><span>{label}</span></div>;
}

export function SkeletonCards({ count = 9, row = false }: { count?: number; row?: boolean }) {
  return (
    <div className={row ? "row" : "grid"} aria-hidden="true">
      {Array.from({ length: count }, (_, index) => (
        <span className="card" key={index}>
          <span className="poster skeleton" />
          <span className="line skeleton" />
          <span className="line short skeleton" />
        </span>
      ))}
    </div>
  );
}

export function SkeletonList({ count = 6 }: { count?: number }) {
  return (
    <div className="list" aria-hidden="true">
      {Array.from({ length: count }, (_, index) => <span className="skeleton-item skeleton" key={index} />)}
    </div>
  );
}

/** Asks before something that cannot be undone. */
export function Confirm({ title, text, action, mascot, onConfirm, onCancel }: { title: string; text: string; action: string; mascot?: MascotName; onConfirm: () => void; onCancel: () => void }) {
  return (
    <div className="confirm-shade" onClick={onCancel}>
      <div className="confirm" role="alertdialog" aria-modal="true" aria-label={title} onClick={(event) => event.stopPropagation()}>
        {mascot ? <Mascot name={mascot} /> : null}
        <strong>{title}</strong>
        <p>{text}</p>
        <div className="actions">
          <button type="button" className="ghost-button" onClick={onCancel}>Cancelar</button>
          <button type="button" className="primary-button" onClick={onConfirm}>{action}</button>
        </div>
      </div>
    </div>
  );
}
