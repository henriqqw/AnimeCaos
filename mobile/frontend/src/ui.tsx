import type React from "react";
import type { Anime, Chapter } from "./types";

export function chapterLabel(chapter: Chapter) {
  const number = chapter.number?.trim();
  const title = chapter.title?.trim();
  if (number && title && title !== number) return `Cap. ${number} · ${title}`;
  if (number) return `Capítulo ${number}`;
  return title || "Capítulo";
}

export function languageLabel(language: string) {
  const key = language.toLowerCase();
  if (key === "pt-br" || key === "pt") return "Português";
  if (key === "en") return "Inglês";
  if (key === "es-la" || key === "es") return "Espanhol";
  if (key === "ja") return "Japonês";
  if (!key) return "Outro";
  return key.toUpperCase();
}

export type IconName =
  | "home"
  | "search"
  | "book"
  | "library"
  | "settings"
  | "play"
  | "back"
  | "heart"
  | "close"
  | "clock"
  | "chevron"
  | "trash"
  | "check"
  | "spark"
  | "grid"
  | "download";

export function Icon({ name, size = 20, filled = false }: { name: IconName; size?: number; filled?: boolean }) {
  const stroke = filled ? 0 : 1.8;
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 24 24"
      fill={filled ? "currentColor" : "none"}
      stroke="currentColor"
      strokeWidth={stroke}
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
      focusable="false"
    >
      {name === "home" && (<><path d="M3 10.5 12 3l9 7.5" /><path d="M5 9.5V21h14V9.5" /><path d="M9.5 21v-6h5v6" /></>)}
      {name === "search" && (<><circle cx="11" cy="11" r="7" /><path d="m20 20-3.6-3.6" /></>)}
      {name === "book" && (<><path d="M4 5.5A2.5 2.5 0 0 1 6.5 3H20v15H6.5A2.5 2.5 0 0 0 4 20.5z" /><path d="M4 20.5A2.5 2.5 0 0 1 6.5 18H20v3H6.5" /></>)}
      {name === "library" && <path d="M6 3h12v18l-6-4.2L6 21z" />}
      {name === "settings" && (<><path d="M4 6h9" /><path d="M17 6h3" /><circle cx="15" cy="6" r="2" /><path d="M4 12h3" /><path d="M11 12h9" /><circle cx="9" cy="12" r="2" /><path d="M4 18h11" /><path d="M19 18h1" /><circle cx="17" cy="18" r="2" /></>)}
      {name === "play" && <path d="M7 4.5v15l12-7.5z" stroke="currentColor" strokeWidth={1.6} />}
      {name === "back" && <path d="m14.5 5-7 7 7 7" />}
      {name === "heart" && <path d="M12 20s-7-4.4-7-10a4 4 0 0 1 7-2.6A4 4 0 0 1 19 10c0 5.6-7 10-7 10z" />}
      {name === "close" && <path d="m6 6 12 12M18 6 6 18" />}
      {name === "clock" && (<><circle cx="12" cy="12" r="9" /><path d="M12 7v5l3.2 2" /></>)}
      {name === "chevron" && <path d="m9 5 7 7-7 7" />}
      {name === "trash" && (<><path d="M4 7h16" /><path d="M9 7V4h6v3" /><path d="M6 7l1 13h10l1-13" /></>)}
      {name === "check" && <path d="m5 12.5 4.5 4.5L19 7.5" />}
      {name === "spark" && <path d="M12 3.5 14 9l5.5 2-5.5 2-2 5.5-2-5.5L4.5 11 10 9z" />}
      {name === "grid" && (<><rect x="4" y="4" width="7" height="7" rx="1.6" /><rect x="13" y="4" width="7" height="7" rx="1.6" /><rect x="4" y="13" width="7" height="7" rx="1.6" /><rect x="13" y="13" width="7" height="7" rx="1.6" /></>)}
      {name === "download" && (<><path d="M12 4v11" /><path d="m7.5 11 4.5 4.5 4.5-4.5" /><path d="M5 19.5h14" /></>)}
    </svg>
  );
}

export function providerLabel(provider: string) {
  const key = provider.toLowerCase();
  if (key === "animefire") return "AnimeFire";
  if (key === "sushianimes") return "SushiAnimes";
  if (key === "animesonlinecc") return "OnlineCC";
  if (key === "otakulogia") return "Otakulogia";
  if (key === "animesfhd") return "AnimesFHD";
  if (key === "anilist") return "AniList";
  if (key === "legacy") return "Acervo local";
  return provider ? provider.charAt(0).toUpperCase() + provider.slice(1) : "";
}

export function audioLabel(audio?: string) {
  if (!audio) return "";
  const value = audio.toLowerCase();
  if (value.includes("dub") && value.includes("leg")) return "Dub & Leg";
  if (value.includes("dub")) return "Dublado";
  if (value.includes("leg")) return "Legendado";
  return audio;
}

export function formatEpisodeNumber(value: number) {
  if (!Number.isFinite(value) || value <= 0) return "—";
  return Number.isInteger(value) ? String(value) : value.toFixed(1);
}

export function formatDuration(seconds: number) {
  const safe = Number.isFinite(seconds) && seconds > 0 ? Math.floor(seconds) : 0;
  const hours = Math.floor(safe / 3600);
  const minutes = Math.floor((safe % 3600) / 60);
  const rest = safe % 60;
  if (hours > 0) return `${hours}:${String(minutes).padStart(2, "0")}:${String(rest).padStart(2, "0")}`;
  return `${minutes}:${String(rest).padStart(2, "0")}`;
}

export function posterOf(anime: Anime) {
  return anime.cover || anime.banner || "";
}

// MangaDex cover art rejects browser User-Agents, so the Android host proxies
// uploads.mangadex.org images under the app origin with the required identity.
// The path carries the original URL as URL-safe base64; the host rejects any
// other destination.
export function mangaCoverUrl(cover: string) {
  if (!cover || !cover.startsWith("https://uploads.mangadex.org/")) return cover;
  try {
    const bytes = new TextEncoder().encode(cover);
    let binary = "";
    bytes.forEach((byte) => { binary += String.fromCharCode(byte); });
    const encoded = btoa(binary).replace(/\+/g, "-").replace(/\//g, "_").replace(/=+$/, "");
    return `https://appassets.androidplatform.net/mangacover/${encoded}`;
  } catch {
    return cover;
  }
}

export function posterFallback(title: string) {
  return (title || "?").trim().charAt(0).toUpperCase() || "?";
}

export function animeMeta(anime: Anime) {
  return [
    anime.year ? String(anime.year) : "",
    anime.format || "",
    anime.score ? `${anime.score.toFixed(1)}` : "",
    anime.episodeCount ? `${anime.episodeCount} eps` : "",
  ].filter(Boolean).join(" · ");
}

export function Poster({ src, title, className = "" }: { src?: string; title: string; className?: string }) {
  return (
    <div className={`poster ${className}`.trim()}>
      {src ? (
        <img
          src={src}
          alt=""
          loading="lazy"
          decoding="async"
          referrerPolicy="no-referrer"
          onError={(event) => { (event.currentTarget as HTMLImageElement).style.display = "none"; }}
        />
      ) : null}
      <span aria-hidden="true">{posterFallback(title)}</span>
    </div>
  );
}

export function PosterCard({
  anime,
  onSelect,
  progress,
  badge,
}: {
  anime: Anime;
  onSelect: (anime: Anime) => void;
  progress?: number;
  badge?: string;
}) {
  return (
    <button className="poster-card" type="button" onClick={() => onSelect(anime)} aria-label={`Ver detalhes de ${anime.title}`}>
      <span className="poster-wrap">
        <Poster src={posterOf(anime)} title={anime.title} />
        {badge ? <span className="poster-badge">{badge}</span> : null}
        {progress !== undefined && progress > 0 ? (
          <span className="poster-progress" aria-hidden="true"><span style={{ width: `${Math.max(4, Math.min(100, progress))}%` }} /></span>
        ) : null}
      </span>
      <strong>{anime.title}</strong>
      <span className="poster-sub">{animeMeta(anime) || audioLabel(anime.audio) || providerLabel(anime.provider)}</span>
    </button>
  );
}

export function Shelf({ title, subtitle, children }: { title: string; subtitle?: string; children: React.ReactNode }) {
  return (
    <section className="shelf" aria-label={title}>
      <div className="shelf-head">
        <h2>{title}</h2>
        {subtitle ? <span>{subtitle}</span> : null}
      </div>
      {children}
    </section>
  );
}

export function ShelfRow({ children }: { children: React.ReactNode }) {
  return <div className="shelf-row">{children}</div>;
}

export function EmptyState({ icon, title, text, action }: { icon: IconName; title: string; text: string; action?: React.ReactNode }) {
  return (
    <div className="empty-state">
      <span className="empty-icon"><Icon name={icon} size={26} /></span>
      <strong>{title}</strong>
      <p>{text}</p>
      {action}
    </div>
  );
}

export function ErrorBanner({ message, onRetry, retryLabel = "Tentar novamente" }: { message: string; onRetry?: () => void; retryLabel?: string }) {
  return (
    <div className="error-banner" role="alert">
      <p>{message}</p>
      {onRetry ? <button type="button" onClick={onRetry}>{retryLabel}</button> : null}
    </div>
  );
}

export function LoadingLine({ label }: { label: string }) {
  return (
    <div className="loading-line" role="status">
      <span className="spinner" aria-hidden="true" />
      <span>{label}</span>
    </div>
  );
}

export function SkeletonRow() {
  return (
    <div className="skeleton-row" aria-hidden="true">
      {[0, 1, 2, 3].map((item) => <span className="skeleton-card" key={item} />)}
    </div>
  );
}
