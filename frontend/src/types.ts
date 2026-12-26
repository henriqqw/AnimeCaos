export type Anime = {
  id: string;
  provider: string;
  title: string;
  titles: string[];
  variants?: Anime[];
  url: string;
  cover: string;
  banner: string;
  description: string;
  audio: string;
  status: string;
  score: number;
  year: number;
  format: string;
  episodeCount: number;
  anilistId: number;
  malId: number;
  season: number;
  availability?: {
    maxHeight: number;
    quality: string;
    sourcesVerified: string[];
    sampleEpisode: string;
  };
};
export type Episode = {
  id: string;
  animeId: string;
  provider: string;
  title: string;
  number: number;
  season: number;
  url: string;
  audio: string;
};
export type Detail = { anime: Anime; episodes: Episode[] };
export type SearchResult = {
  items: Anime[];
  page: number;
  hasNext: boolean;
  warnings: string[];
};
export type History = {
  anime: Anime;
  episode: Episode;
  position: number;
  updated: number;
  legacyIndex: number;
  needsResolve: boolean;
};
export type Settings = {
  uiScale: number;
  theme: "system" | "light" | "dark";
  playerMode: string;
  playerPath: string;
  downloadsDir: string;
  concurrent: number;
  autoClose: boolean;
  autoCloseMs: number;
  autoplay: boolean;
  /** Skipping openings and endings: docs/specs/skip-intro.md. */
  skipMode: "ask" | "auto" | "off";
  audio: string;
  discord: boolean;
  width: number;
  height: number;
  x: number;
  y: number;
};
export type Download = {
  id: string;
  anime: Anime;
  episode: Episode;
  status: string;
  percent: number;
  speed: string;
  eta: string;
  error: string;
  path: string;
  kind: string;
};
export type LocalFile = {
  path: string;
  title: string;
  episode: number;
  size: number;
  cover: string;
  kind: string;
};
export type Account = {
  provider: string;
  connected: boolean;
  id: number;
  externalId?: string;
  name: string;
  avatar: string;
  animeCount: number;
  episodes: number;
  minutes: number;
  error: string;
};
export type Manga = {
  id: string;
  title: string;
  description: string;
  cover: string;
  banner?: string;
  status: string;
  languages: string[];
};
export type MangaCategory = { id: string; name: string };
export type MangaDiscovery = {
  featured: Manga[];
  popular: Manga[];
  recentlyUpdated: Manga[];
  publishing: Manga[];
  categories: MangaCategory[];
  warning: string;
};
export type Chapter = {
  id: string;
  title: string;
  number: string;
  volume: string;
  language: string;
  pages: number;
  group?: string;
};
export type MangaProgress = {
  manga: Manga;
  chapter: Chapter;
  page: number;
  updated: number;
};
/** Manga page on screen in the reader, for the Discord presence. `page` is 0-based. */
export type ReadingActivity = {
  title: string;
  chapter: string;
  cover: string;
  page: number;
  pages: number;
};
export type PlayerEvent = {
  state: {
    playing: boolean;
    paused: boolean;
    position: number;
    duration: number;
    eof: boolean;
    watched: boolean;
    error: string;
    session: string;
    videoCodec: string;
    audioCodec: string;
    width: number;
    height: number;
  };
  anime: Anime;
  episode: Episode;
};
export type Update = {
  version: string;
  notes: string;
  url: string;
  name: string;
  checksumUrl: string;
  available: boolean;
  managed: boolean;
};
/** What Desktop.ExportBackup wrote. `skipped` counts entries that could not be read and stayed out. */
export type BackupSummary = {
  path: string;
  library: number;
  history: number;
  manga: number;
  /** Episodes watched and chapters read in the activity log, one per day. */
  activity: number;
  skipped: number;
};
/** Entries of one list a restore added, replaced with the backup's newer copy, or kept because the copy here was as new or newer. */
export type RestoreCount = { added: number; updated: number; kept: number };
export type RestoreSummary = {
  /** When the backup was made (RFC 3339); "" when the file does not say. */
  createdAt: string;
  library: RestoreCount;
  history: RestoreCount;
  manga: RestoreCount;
  /** Activity log: episodes watched and chapters read, one per day. */
  activity: RestoreCount;
  /** Entries this version does not restore. */
  ignored: number;
  preferences: "applied" | "unchanged" | "ignored";
  /** Settings in force after the restore. */
  settings: Settings;
};
export type UndoSummary = {
  restored: number;
  /** Entries left as they are because they changed after the restore. */
  kept: number;
  preferences: boolean;
  settings: Settings;
};
export type LastRestore = { undoable: boolean; restoredAt: string };
/** What importing the AniList or MyAnimeList list did to Minha Lista; unmatched has MyAnimeList titles without an AniList entry. */
export type ListImport = {
  provider: string;
  added: number;
  existing: number;
  adult: number;
  unmatched: string[];
};
export const key = (a: Anime) => a.provider + ":" + a.id;
