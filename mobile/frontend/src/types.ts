export type Health = { ready: boolean; goVersion: string; contractVersion: number };

export type Account = { provider: string; connected: boolean; name?: string; error?: string };

export type Anime = {
  id: string;
  provider: string;
  title: string;
  titles?: string[];
  cover?: string;
  banner?: string;
  description?: string;
  audio?: string;
  status?: string;
  score?: number;
  year?: number;
  format?: string;
  episodeCount?: number;
  anilistId?: number;
  malId?: number;
};

export type Episode = {
  id: string;
  animeId: string;
  provider: string;
  title: string;
  number: number;
  season: number;
  audio?: string;
};

export type Detail = { anime: Anime; episodes: Episode[] };

export type HistoryItem = {
  key: string;
  anime: Anime;
  episode: Episode;
  position: number;
  updated: number;
  duration?: number;
  completed?: boolean;
  progress?: number;
};

export type Discovery = { trending: Anime[]; seasonal: Anime[]; warning?: string };

export type SearchResult = { items: Anime[]; page: number; hasNext: boolean; warnings: string[] };

export type CatalogPage = {
  items: Anime[];
  page: number;
  perPage: number;
  total: number;
  hasNext: boolean;
  lastPage: number;
  sort: string;
};

export type PlayerAck = {
  session: string;
  audio: string;
  kind: string;
  quality?: string;
  selectedSource?: string;
  startPosition: number;
  resume: boolean;
  nextEpisode: boolean;
  offline?: boolean;
  downloadKey?: string;
};

export type DownloadStatus = "queued" | "starting" | "downloading" | "completed" | "failed";

export type DownloadItem = {
  key: string;
  anime: Anime;
  episode: Episode;
  audio: string;
  status: DownloadStatus;
  progress: number;
  bytesDownloaded: number;
  totalBytes: number;
  error?: string;
  createdAt: number;
  updatedAt: number;
};

export type MobileSettings = {
  uiScale: number;
  theme: "system" | "light" | "dark";
  playerMode: string;
  playerPath: string;
  downloadsDir: string;
  concurrent: number;
  autoClose: boolean;
  autoCloseMs: number;
  autoplay: boolean;
  audio: string;
  discord: boolean;
  width: number;
  height: number;
  x: number;
  y: number;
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
  warning?: string;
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

export type MangaProgress = { manga: Manga; chapter: Chapter; page: number; updated: number };

export type MangaPageRef = { index: number; url: string };

export type Tab = "home" | "catalog" | "search" | "manga" | "library" | "settings";
