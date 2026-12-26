import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { callNative, subscribeNativeEvents } from "../bridge";
import type {
  Account, Anime, Chapter, DownloadItem, Episode, Health, HistoryItem, LastRestore, Manga, MangaDownload, MangaProgress,
  MobileSettings, PlayerAck, RestoreSummary,
} from "../types";
import { isAbort, listOf, messageOf } from "./errors";
import { audioLabel, formatDuration, formatEpisodeNumber, keyOf, plural, providerLabel } from "./format";

const DOWNLOAD_CHUNK = 100;
const TOAST_MS = 4500;

const isAudio = (value?: string) => value === "legendado" || value === "dublado";

/** What the user keeps in the app, and every action that changes it. */
export function useAppData() {
  const [health, setHealth] = useState<Health>();
  const [bootError, setBootError] = useState("");
  const [loaded, setLoaded] = useState(0);
  const [settings, setSettings] = useState<MobileSettings>();
  const [settingsError, setSettingsError] = useState("");
  const [library, setLibrary] = useState<Anime[]>([]);
  const [history, setHistory] = useState<HistoryItem[]>([]);
  const [downloads, setDownloads] = useState<DownloadItem[]>([]);
  const [mangaProgress, setMangaProgress] = useState<MangaProgress[]>([]);
  const [mangaDownloads, setMangaDownloads] = useState<MangaDownload[]>([]);
  const [accounts, setAccounts] = useState<Account[]>([]);
  const [lastRestore, setLastRestore] = useState<LastRestore>();
  const [playingKey, setPlayingKey] = useState("");
  const [toast, setToast] = useState("");
  const settingsRef = useRef<MobileSettings | undefined>(undefined);
  const saveQueue = useRef(Promise.resolve());
  const saveRevision = useRef(0);
  const playController = useRef<AbortController | undefined>(undefined);
  const toastTimer = useRef(0);

  const notify = useCallback((message: string) => {
    window.clearTimeout(toastTimer.current);
    setToast(message);
    toastTimer.current = window.setTimeout(() => setToast(""), TOAST_MS);
  }, []);

  /** Runs an action of the user: on failure it says why and gives undefined. */
  const attempt = useCallback(async <T,>(fallback: string, action: () => Promise<T>): Promise<T | undefined> => {
    try {
      return await action();
    } catch (reason) {
      if (!isAbort(reason)) notify(messageOf(reason, fallback));
      return undefined;
    }
  }, [notify]);

  const applySettings = useCallback((value: MobileSettings) => {
    settingsRef.current = value;
    setSettings(value);
  }, []);

  const refresh = useMemo(() => ({
    settings: async () => {
      setSettingsError("");
      try {
        applySettings(await callNative<MobileSettings>("settings.get"));
      } catch (reason) {
        setSettingsError(messageOf(reason, "Não foi possível carregar os ajustes."));
      }
    },
    library: async () => setLibrary(listOf(await callNative<Anime[]>("library.get"))),
    history: async () => setHistory(listOf(await callNative<HistoryItem[]>("history.get"))),
    downloads: async () => setDownloads(listOf(await callNative<DownloadItem[]>("download.list"))),
    mangaProgress: async () => setMangaProgress(listOf(await callNative<MangaProgress[]>("manga.progress.get"))),
    mangaDownloads: async () => setMangaDownloads(listOf(await callNative<MangaDownload[]>("manga.download.list"))),
    accounts: async () => setAccounts(listOf(await callNative<Account[]>("accounts.profiles"))),
    lastRestore: async () => setLastRestore(await callNative<LastRestore>("backup.last")),
  }), [applySettings]);

  const boot = useCallback(async () => {
    setBootError("");
    setLoaded(0);
    try {
      setHealth(await callNative<Health>("system.health"));
    } catch (reason) {
      setBootError(messageOf(reason, "Falha ao iniciar o AnimeCaos."));
      return;
    }
    // One failure must not hold the rest: each screen shows what it has.
    const failures: string[] = [];
    await Promise.all(Object.entries(refresh).map(async ([name, load]) => {
      try {
        await load();
      } catch {
        failures.push(name);
      } finally {
        setLoaded((value) => value + 1);
      }
    }));
    if (failures.includes("library") || failures.includes("history")) notify("Não foi possível ler parte dos seus dados. Abra o app de novo.");
  }, [notify, refresh]);

  useEffect(() => {
    void boot();
    return () => {
      window.clearTimeout(toastTimer.current);
      playController.current?.abort();
    };
  }, [boot]);

  useEffect(() => subscribeNativeEvents((event) => {
    const quietly = (load: () => Promise<unknown>) => void load().catch(() => undefined);
    const message = (event.data as { message?: string } | null)?.message ?? "";
    switch (event.name) {
      case "history.changed":
        quietly(refresh.history);
        break;
      case "download.changed":
        quietly(refresh.downloads);
        break;
      case "mangaDownload.changed": {
        const item = event.data as MangaDownload;
        setMangaDownloads((current) => (current.some((other) => other.key === item.key)
          ? current.map((other) => (other.key === item.key ? item : other))
          : current));
        break;
      }
      case "sync.failed":
      case "mangaDownload.failed":
        notify(message);
        break;
      case "backup.failed":
        notify(messageOf(new Error(message), "Não foi possível restaurar o backup."));
        break;
      case "backup.restored": {
        const { library: anime, history: watched, manga } = event.data as RestoreSummary;
        const changed = [anime, watched, manga].reduce((total, count) => total + count.added + count.updated, 0);
        notify(changed > 0 ? `Backup restaurado: ${plural(changed, "item atualizado", "itens atualizados")}.` : "Backup lido: tudo já estava no app.");
        Object.values(refresh).forEach(quietly);
        break;
      }
    }
  }), [notify, refresh]);

  const actions = useMemo(() => {
    const audioFor = (audio?: string) => (isAudio(audio) ? audio! : settingsRef.current?.audio || "legendado");

    function saveSettings(patch: Partial<MobileSettings>) {
      if (!settingsRef.current) return;
      const next = { ...settingsRef.current, ...patch };
      applySettings(next);
      setSettingsError("");
      const revision = ++saveRevision.current;
      saveQueue.current = saveQueue.current.then(async () => {
        try {
          const saved = await callNative<MobileSettings>("settings.save", next);
          if (revision === saveRevision.current) applySettings(saved);
        } catch (reason) {
          if (revision === saveRevision.current) setSettingsError(messageOf(reason, "Não foi possível salvar os ajustes."));
        }
      });
    }

    async function play(anime: Anime, episode: Episode, audio?: string) {
      playController.current?.abort();
      const controller = new AbortController();
      playController.current = controller;
      setPlayingKey(keyOf(episode));
      const ack = await attempt("Não foi possível preparar este episódio.", () =>
        callNative<PlayerAck>("player.prepare", { anime, episode, audio: audioFor(audio) }, { signal: controller.signal }));
      if (controller.signal.aborted) return;
      setPlayingKey("");
      if (!ack) return;
      const details = [
        ack.offline ? "Baixado" : providerLabel(ack.selectedSource ?? ""),
        audioLabel(ack.audio),
        ack.quality && ack.quality !== "auto" ? ack.quality : "",
      ].filter(Boolean).join(" · ");
      const label = `episódio ${formatEpisodeNumber(episode.number)}`;
      const opening = ack.resume && ack.startPosition > 3 ? `Retomando ${label} de ${formatDuration(ack.startPosition)}` : `Abrindo ${label}`;
      notify(details ? `${opening} · ${details}` : opening);
    }

    return {
      saveSettings,
      play,
      cancelPlay() {
        playController.current?.abort();
        setPlayingKey("");
      },
      async toggleFavorite(anime: Anime, enabled: boolean) {
        const items = await attempt("Não foi possível atualizar a Minha Lista.", () => callNative<Anime[]>("library.favorite", { anime, enabled }));
        if (!items) return;
        setLibrary(listOf(items));
        notify(enabled ? "Adicionado à Minha Lista." : "Removido da Minha Lista.");
      },
      async removeHistory(key: string) {
        const items = await attempt("Não foi possível remover do histórico.", () => callNative<HistoryItem[]>("history.remove", { key }));
        if (items) setHistory(listOf(items));
      },
      async enqueue(anime: Anime, episodes: Episode[], audio?: string) {
        for (let index = 0; index < episodes.length; index += DOWNLOAD_CHUNK) {
          const items = await attempt("Não foi possível adicionar o download.", () =>
            callNative<DownloadItem[]>("download.enqueue", { anime, episodes: episodes.slice(index, index + DOWNLOAD_CHUNK), audio: audioFor(audio) }));
          if (!items) return;
          setDownloads(listOf(items));
        }
        notify(`${plural(episodes.length, "episódio adicionado", "episódios adicionados")} aos downloads.`);
      },
      // Each one goes back in the audio it was asked for.
      async retryDownloads(failed: DownloadItem[]) {
        for (const item of failed) {
          const items = await attempt("Não foi possível repetir os downloads.", () =>
            callNative<DownloadItem[]>("download.enqueue", { anime: item.anime, episodes: [item.episode], audio: item.audio }));
          if (!items) return;
          setDownloads(listOf(items));
        }
        notify(`${plural(failed.length, "download voltou", "downloads voltaram")} para a fila.`);
      },
      async removeDownloads(keys: string[]) {
        const items = await attempt("Não foi possível remover o download.", () => callNative<DownloadItem[]>("download.remove", { keys }));
        if (items) setDownloads(listOf(items));
      },
      async saveMangaProgress(manga: Manga, chapter: Chapter, page: number) {
        const items = await attempt("Não foi possível salvar a leitura.", () => callNative<MangaProgress[]>("manga.progress.save", { manga, chapter, page }));
        if (items) setMangaProgress(listOf(items));
      },
      async removeMangaProgress(mangaId: string) {
        const items = await attempt("Não foi possível remover a leitura.", () => callNative<MangaProgress[]>("manga.progress.remove", { mangaId }));
        if (items) setMangaProgress(listOf(items));
      },
      async enqueueChapters(manga: Manga, chapters: Chapter[]) {
        const items = await attempt("Não foi possível baixar o capítulo.", () => callNative<MangaDownload[]>("manga.download.enqueue", { manga, chapters }));
        if (!items) return;
        setMangaDownloads(listOf(items));
        notify(`${plural(chapters.length, "capítulo adicionado", "capítulos adicionados")} aos downloads.`);
      },
      async removeChapters(keys: string[]) {
        const items = await attempt("Não foi possível remover o capítulo.", () => callNative<MangaDownload[]>("manga.download.remove", { keys }));
        if (items) setMangaDownloads(listOf(items));
      },
      async account(provider: string, action: "login" | "logout") {
        const items = await attempt("A operação com a conta falhou.", () => callNative<Account[]>(`accounts.${action}`, { provider }));
        if (items) setAccounts(listOf(items));
      },
      openLink: (url: string) => void attempt("Não foi possível abrir o navegador.", () => callNative("system.openLink", { url })),
    };
  }, [applySettings, attempt, notify]);

  return {
    health, bootError, boot, bootProgress: health ? (loaded + 1) / (Object.keys(refresh).length + 1) : 0,
    settings, settingsError, library, history, downloads, mangaProgress, mangaDownloads, accounts, lastRestore, playingKey, toast,
    notify, attempt, refresh, ...actions,
  };
}

export type AppData = ReturnType<typeof useAppData>;
