import type {
  Anime,
  Episode,
  Detail,
  SearchResult,
  History,
  Settings,
  Download,
  LocalFile,
  Account,
  Manga,
  Chapter,
  MangaProgress,
  MangaDiscovery,
  ReadingActivity,
  Update,
  BackupSummary,
  RestoreSummary,
  UndoSummary,
  LastRestore,
  ListImport,
} from "./types";
export interface API {
  Image(source: string): Promise<string>;
  InstallUpdate(path: string): Promise<void>;
  Diagnose(): Promise<unknown>;
  OfflinePages(path: string): Promise<string[]>;
  Initial(): Promise<{
    settings: Settings;
    version: string;
    accounts: Account[];
    /** Desktop.RestartApp can reopen the app (Windows only). */
    restartable?: boolean;
    /** runtime.GOOS of the backend; "linux" turns off effects WebKitGTK paints on the CPU. */
    platform?: string;
    /** Set when the "O que há de novo" dialog should open once, after an update. */
    whatsNew?: WhatsNewState;
  }>;
  Cancel(id: string): Promise<void>;
  Search(id: string, q: string, page: number, preferred?: Anime | null): Promise<SearchResult>;
  Discover(
    id: string,
  ): Promise<{ trending: Anime[]; seasonal: Anime[]; warning: string }>;
  Details(id: string, a: Anime): Promise<Detail>;
  Preview(id: string, title: string, preferredAniListID: number): Promise<Anime>;
  Library(): Promise<Anime[]>;
  Favorite(a: Anime, enabled: boolean): Promise<void>;
  History(): Promise<History[]>;
  SaveHistoryCover(key: string, cover: string): Promise<void>;
  RemoveHistory(key: string): Promise<void>;
  Resume(id: string, key: string): Promise<void>;
  Play(
    id: string,
    a: Anime,
    episodes: Episode[],
    index: number,
    resume: boolean,
  ): Promise<void>;
  PlayerCommand(name: string, value: number): Promise<void>;
  Adjacent(delta: number): Promise<void>;
  Enqueue(a: Anime, episodes: Episode[]): Promise<Download[]>;
  Downloads(): Promise<Download[]>;
  CancelDownload(id: string): Promise<void>;
  /** Puts a failed, cancelled or interrupted download back in the queue; returns the item that will run. */
  RetryDownload(id: string): Promise<Download>;
  /** Removes a finished download from the list (the file stays) and returns the list left. */
  RemoveDownload(id: string): Promise<Download[]>;
  /** Removes every finished download from the list and returns the downloads still queued or running. */
  ClearDownloads(): Promise<Download[]>;
  LocalFiles(): Promise<LocalFile[]>;
  DeleteFile(path: string): Promise<void>;
  PlayLocal(path: string): Promise<void>;
  OpenDownloads(): Promise<void>;
  OpenLocalFolder(path: string): Promise<void>;
  MangaSearch(id: string, q: string): Promise<Manga[]>;
  MangaDiscover(id: string): Promise<MangaDiscovery>;
  MangaByCategory(id: string, categoryID: string): Promise<Manga[]>;
  Chapters(id: string, mangaId: string): Promise<Chapter[]>;
  ChaptersLanguage(id: string, mangaId: string, language: string): Promise<Chapter[]>;
  Pages(id: string, chapterId: string): Promise<string[]>;
  MangaHistory(): Promise<MangaProgress[]>;
  SaveMangaProgress(p: MangaProgress): Promise<void>;
  /** Discord presence: the open screen, by route name. Leaving "reader" ends the reading. */
  SetSection(route: string): Promise<void>;
  /** Discord presence: the manga page on screen; null ends the reading. */
  SetReading(activity: ReadingActivity | null): Promise<void>;
  /** Records the installed version as seen; Initial stops returning whatsNew. */
  MarkWhatsNewSeen(): Promise<void>;
  DownloadManga(id: string, m: Manga, ch: Chapter[]): Promise<void>;
  Accounts(): Promise<Account[]>;
  Login(id: string, provider: string): Promise<void>;
  Logout(provider: string): Promise<void>;
  RefreshAccount(id: string, provider: string): Promise<Account>;
  /** Adds to Minha Lista the anime the AniList or MyAnimeList account has as watching or planning; removes nothing. */
  ImportList(id: string, provider: string): Promise<ListImport>;
  SaveSettings(v: Settings): Promise<void>;
  ClearCache(): Promise<void>;
  /** Whether the last restore can still be undone. Export and restore are Desktop methods: they open the file dialog. */
  LastRestore(): Promise<LastRestore>;
  /** Puts back what the last restore changed, except what changed again after it. */
  UndoRestore(): Promise<UndoSummary>;
  CheckUpdate(id: string): Promise<Update>;
  DownloadUpdate(id: string, info: Update): Promise<string>;
  StartupUpdateStatus(): Promise<StartupUpdateStatus>;
}
/** Version whose "O que há de novo" dialog opens, and the last version whose dialog was closed ("" when the install came from a version without it). */
export interface WhatsNewState {
  version: string;
  since: string;
}
export interface StartupUpdateStatus {
  /** "pending": a newer version exists but was not installed, because the window was reopened from the tray or a restart would interrupt a download or the player. */
  state: "ready" | "checking" | "downloading" | "installing" | "failed" | "pending";
  percent: number;
  version: string;
  done: boolean;
  /** With state "pending": installing this version failed a short while ago, so it is not installed again by itself for a few hours. */
  error?: string;
}
declare global {
  interface Window {
    go: {
      app: { Service: API };
      main: {
        Desktop: {
          ChooseDirectory(): Promise<string>;
          ChoosePlayer(): Promise<string>;
          /** Opens the save dialog and writes the backup there; null when the dialog is cancelled. */
          ExportBackup(): Promise<BackupSummary | null>;
          /** Opens the open dialog and merges the chosen backup; null when the dialog is cancelled. */
          RestoreBackup(): Promise<RestoreSummary | null>;
          OpenLink(url: string): Promise<void>;
          StartupSplashToken(): Promise<number>;
          StartupSplashFinished(token: number): Promise<void>;
          RestartApp(): Promise<void>;
        };
      };
    };
    runtime: {
      EventsOn(name: string, callback: (data: any) => void): () => void;
    };
  }
}
export const api: API = new Proxy({} as API, {
  get:
    (_, name) =>
    (...args: unknown[]) => {
      const method = window.go?.app?.Service?.[name as keyof API];
      if (!method)
        return Promise.reject(
          new Error("Abra esta interface pelo aplicativo AnimeCaos (Wails)."),
        );
      return (method as (...a: unknown[]) => unknown)(...args);
    },
});
export const desktop = () => window.go.main.Desktop;
export function on<T>(name: string, callback: (data: T) => void) {
  return window.runtime?.EventsOn(name, callback) || (() => {});
}
export const op = () => crypto.randomUUID();
