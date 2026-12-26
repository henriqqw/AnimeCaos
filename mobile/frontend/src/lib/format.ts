import type { Anime, Chapter, DownloadItem, Episode, HistoryItem } from "../types";

export const keyOf = (item: { provider: string; id: string }) => `${item.provider}:${item.id}`;

const PROVIDERS: Record<string, string> = {
  animefire: "AnimeFire",
  sushianimes: "SushiAnimes",
  animesonlinecc: "OnlineCC",
  otakulogia: "Otakulogia",
  animesfhd: "AnimesFHD",
  anilist: "AniList",
  mal: "MyAnimeList",
  discord: "Discord",
  legacy: "Acervo local",
};

export function providerLabel(provider: string) {
  return PROVIDERS[provider.toLowerCase()] ?? (provider ? provider.charAt(0).toUpperCase() + provider.slice(1) : "");
}

// The names of the desktop, in animeStatus and mangaStatus of frontend/src/App.tsx.
const STATUSES: Record<string, string> = {
  airing: "Em exibição",
  releasing: "Em exibição",
  upcoming: "Em breve",
  not_yet_released: "Em breve",
  completed: "Completo",
  complete: "Completo",
  finished: "Completo",
  hiatus: "Em pausa",
  cancelled: "Cancelado",
  canceled: "Cancelado",
};

const normalized = (value: string) => value.trim().toLowerCase().replace(/[\s-]+/g, "_");

export function animeStatusLabel(status = "") {
  return normalized(status) === "ongoing" ? "Em exibição" : STATUSES[normalized(status)] ?? status;
}

export function mangaStatusLabel(status = "") {
  const key = normalized(status);
  if (key === "ongoing") return "Em publicação";
  if (key === "completed") return "Concluído";
  return STATUSES[key] ?? status;
}

const FORMATS: Record<string, string> = { TV_SHORT: "TV curta", MOVIE: "Filme", SPECIAL: "Especial", MUSIC: "Música" };

export const formatLabel = (format = "") => FORMATS[format.toUpperCase()] ?? format;

export function audioLabel(audio = "") {
  const value = audio.toLowerCase();
  const dubbed = value.includes("dub");
  const subtitled = value.includes("leg");
  if (dubbed && subtitled) return "Dub e Leg";
  if (dubbed) return "Dublado";
  if (subtitled) return "Legendado";
  return audio;
}

const LANGUAGES: Record<string, string> = {
  "pt-br": "Português (BR)",
  pt: "Português",
  en: "Inglês",
  es: "Espanhol",
  "es-la": "Espanhol (LA)",
  ja: "Japonês",
  "ja-ro": "Japonês romanizado",
  ko: "Coreano",
  zh: "Chinês",
  "zh-hk": "Chinês (HK)",
  fr: "Francês",
  it: "Italiano",
  de: "Alemão",
  ru: "Russo",
  id: "Indonésio",
};

function otherLanguage(code: string) {
  try {
    const name = new Intl.DisplayNames("pt-BR", { type: "language" }).of(code) ?? code;
    return name.charAt(0).toUpperCase() + name.slice(1);
  } catch {
    return code.toUpperCase();
  }
}

export function languageLabel(language: string) {
  if (!language) return "Outro";
  return LANGUAGES[language.toLowerCase()] ?? otherLanguage(language);
}

export function chapterLabel(chapter: Chapter) {
  const number = chapter.number?.trim();
  const title = chapter.title?.trim();
  if (number && title && title !== number) return `Cap. ${number} · ${title}`;
  if (number) return `Capítulo ${number}`;
  return title || "Capítulo";
}

export function formatEpisodeNumber(value: number) {
  if (!Number.isFinite(value) || value <= 0) return "—";
  return Number.isInteger(value) ? String(value) : value.toFixed(1).replace(".", ",");
}

export function formatDuration(seconds: number) {
  const safe = Number.isFinite(seconds) && seconds > 0 ? Math.floor(seconds) : 0;
  const hours = Math.floor(safe / 3600);
  const minutes = Math.floor((safe % 3600) / 60);
  const rest = String(safe % 60).padStart(2, "0");
  return hours > 0 ? `${hours}:${String(minutes).padStart(2, "0")}:${rest}` : `${minutes}:${rest}`;
}

export function formatBytes(bytes: number) {
  if (!Number.isFinite(bytes) || bytes <= 0) return "0 MB";
  const units = ["KB", "MB", "GB", "TB"];
  let value = bytes / 1024;
  let unit = 0;
  while (value >= 1000 && unit < units.length - 1) {
    value /= 1024;
    unit += 1;
  }
  return `${value.toLocaleString("pt-BR", { maximumFractionDigits: value < 10 && unit > 0 ? 1 : 0 })} ${units[unit]}`;
}

export const plural = (count: number, one: string, many: string) => `${count} ${count === 1 ? one : many}`;

export function plainText(value = "") {
  return value.replace(/<br\s*\/?>/gi, "\n").replace(/<[^>]*>/g, "").replace(/\n{3,}/g, "\n\n").trim();
}

export function animeMeta(anime: Anime) {
  return [
    anime.year ? String(anime.year) : "",
    formatLabel(anime.format),
    anime.episodeCount ? plural(anime.episodeCount, "ep.", "eps.") : "",
  ].filter(Boolean).join(" · ");
}

const percent = (value: number) => Math.max(0, Math.min(100, value));

export function historyProgress(item: HistoryItem) {
  if (item.completed) return 100;
  if (typeof item.progress === "number" && Number.isFinite(item.progress)) return percent(item.progress);
  return item.duration && item.duration > 0 ? percent((item.position / item.duration) * 100) : 0;
}

export function historyLabel(item: HistoryItem) {
  const episode = `Ep. ${formatEpisodeNumber(item.episode.number)}`;
  if (item.completed) return `${episode} concluído`;
  if (item.duration && item.duration > 0) return `${episode} · ${formatDuration(item.position)} de ${formatDuration(item.duration)}`;
  return item.position > 0 ? `${episode} · ${formatDuration(item.position)}` : episode;
}

export const downloadProgress = (item: DownloadItem) => (Number.isFinite(item.progress) ? percent(item.progress) : 0);

export const isDownloading = (status?: string) => status === "queued" || status === "starting" || status === "downloading";

export function downloadLabel(item: DownloadItem) {
  if (item.status === "completed") return "Baixado";
  if (item.status === "failed") return "Download falhou";
  if (item.status === "downloading") return `Baixando ${Math.round(downloadProgress(item))}%`;
  return item.status === "starting" ? "Preparando download" : "Na fila";
}

export type Season = { season: number | null; episodes: Episode[] };

export function groupEpisodesBySeason(episodes: Episode[]): Season[] {
  const grouped = new Map<number | null, Episode[]>();
  for (const episode of episodes) {
    const season = episode.season > 0 ? episode.season : null;
    grouped.set(season, [...(grouped.get(season) ?? []), episode]);
  }
  return [...grouped.entries()]
    .map(([season, values]) => ({ season, episodes: values.sort((left, right) => (left.number || 0) - (right.number || 0)) }))
    .sort((left, right) => (left.season ?? Number.MAX_SAFE_INTEGER) - (right.season ?? Number.MAX_SAFE_INTEGER));
}

// MangaDex refuses images asked for with a browser User-Agent, so the Android
// host fetches the covers. The path carries the address in URL-safe base64, and
// the host refuses any other destination.
export function mangaCoverUrl(cover = "") {
  if (!cover.startsWith("https://uploads.mangadex.org/")) return cover;
  const binary = String.fromCharCode(...new TextEncoder().encode(cover));
  const encoded = btoa(binary).replace(/\+/g, "-").replace(/\//g, "_").replace(/=+$/, "");
  return `https://appassets.androidplatform.net/mangacover/${encoded}`;
}
