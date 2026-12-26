import { useCallback, useEffect, useState } from "react";
import type { ReactNode } from "react";
import { callNative } from "../bridge";
import { Icon, type IconName } from "../components/Icon";
import { Confirm, ErrorBanner, Mascot, PageHead, Segments, SkeletonList, Spinner } from "../components/ui";
import { useApp } from "../lib/app";
import { formatBytes, plural, providerLabel } from "../lib/format";
import type { AppUpdate, ImportResult, StorageUsage, UndoSummary } from "../types";

const THEMES = [{ value: "system", label: "Sistema" }, { value: "dark", label: "Escuro" }, { value: "light", label: "Claro" }] as const;
const AUDIOS = [{ value: "legendado", label: "Legendado" }, { value: "dublado", label: "Dublado" }] as const;
const SKIPS = [{ value: "ask", label: "Botão" }, { value: "auto", label: "Automático" }, { value: "off", label: "Desligado" }] as const;
const PARALLEL = ["1", "2", "3", "4", "5"].map((value) => ({ value, label: value }));

const REPOSITORY = "https://github.com/henriqqw/animecaos";
const LINKS: Array<{ icon: IconName; label: string; url: string }> = [
  { icon: "website", label: "Site", url: "https://www.animecaos.xyz/" },
  { icon: "github", label: "GitHub", url: REPOSITORY },
  { icon: "instagram", label: "Instagram", url: "https://www.instagram.com/getanimecaos/" },
  { icon: "x", label: "X", url: "https://x.com/getanimecaos" },
  { icon: "bug", label: "Relatar problema", url: `${REPOSITORY}/issues/new/choose` },
  { icon: "message", label: "Dúvidas", url: `${REPOSITORY}/discussions/categories/q-a` },
];

const ACCOUNTS = [
  { provider: "anilist", icon: "./anilist.ico", list: true },
  { provider: "mal", icon: "./myanimelist.ico", list: true },
  { provider: "discord", icon: "./discord.svg", list: false },
];

export default function SettingsView({ active }: { active: boolean }) {
  const app = useApp();
  const { settings, saveSettings } = app;
  return (
    <>
      <PageHead eyebrow="PREFERÊNCIAS" title="Ajustes" />
      {app.settingsError ? <ErrorBanner message={app.settingsError} onRetry={() => (settings ? saveSettings({}) : void app.refresh.settings())} /> : null}
      {!settings ? <SkeletonList count={4} /> : (
        <>
          <Card title="Aparência">
            <Setting title="Tema"><Segments label="Tema" value={settings.theme} options={THEMES} onChange={(theme) => saveSettings({ theme })} /></Setting>
            <Setting title="Tamanho da interface" detail={`${Math.round(settings.uiScale * 100)}%`}>
              <input type="range" aria-label="Tamanho da interface" min="1" max="1.5" step="0.05" value={settings.uiScale} onChange={(event) => saveSettings({ uiScale: Number(event.target.value) })} />
            </Setting>
          </Card>
          <Card title="Reprodução">
            <Setting title="Áudio preferido"><Segments label="Áudio preferido" value={settings.audio as "legendado" | "dublado"} options={AUDIOS} onChange={(audio) => saveSettings({ audio })} /></Setting>
            <Setting title="Abertura e encerramento" detail="Os tempos vêm do AniSkip, quando existem para o episódio."><Segments label="Abertura e encerramento" value={settings.skipMode || "ask"} options={SKIPS} onChange={(skipMode) => saveSettings({ skipMode })} /></Setting>
            <label className="setting inline">
              <span><strong>Próximo episódio automático</strong><small>Continua sozinho quando o episódio termina.</small></span>
              <input type="checkbox" role="switch" checked={settings.autoplay} onChange={(event) => saveSettings({ autoplay: event.target.checked })} />
            </label>
          </Card>
          <Storage active={active} />
          <Accounts />
          <Backup />
          <About />
        </>
      )}
    </>
  );
}

function Card({ title, children }: { title: string; children: ReactNode }) {
  return <section className="settings-card" aria-label={title}><h2>{title}</h2>{children}</section>;
}

function Setting({ title, detail, children }: { title: string; detail?: string; children: ReactNode }) {
  return <div className="setting"><span><strong>{title}</strong>{detail ? <small>{detail}</small> : null}</span>{children}</div>;
}

function Storage({ active }: { active: boolean }) {
  const app = useApp();
  const [usage, setUsage] = useState<StorageUsage>();
  const [busy, setBusy] = useState(false);
  const load = useCallback(() => callNative<StorageUsage>("system.storage").then(setUsage, () => undefined), []);
  useEffect(() => { if (active) void load(); }, [active, load, app.downloads.length, app.mangaDownloads.length]);

  async function clear() {
    setBusy(true);
    const done = await app.attempt("Não foi possível limpar o cache.", async () => { await callNative("system.clearCache"); return true; });
    if (done) app.notify("Cache do catálogo limpo.");
    await load();
    setBusy(false);
  }

  return (
    <Card title="Downloads e armazenamento">
      <Setting title="Downloads ao mesmo tempo"><Segments label="Downloads ao mesmo tempo" value={String(app.settings?.concurrent ?? 2)} options={PARALLEL} onChange={(value) => app.saveSettings({ concurrent: Number(value) })} /></Setting>
      <dl className="facts-list">
        <div><dt>Episódios{usage ? ` (${usage.animes})` : ""}</dt><dd>{usage ? formatBytes(usage.anime) : "…"}</dd></div>
        <div><dt>Capítulos{usage ? ` (${usage.mangas})` : ""}</dt><dd>{usage ? formatBytes(usage.manga) : "…"}</dd></div>
        <div><dt>Cache do catálogo</dt><dd>{usage ? formatBytes(usage.cache) : "…"}</dd></div>
      </dl>
      <div className="actions">
        <button type="button" className="ghost-button" onClick={() => app.showLibrary("downloads")}>Ver downloads</button>
        <button type="button" className="ghost-button" disabled={busy} onClick={() => void clear()}>{busy ? "Limpando…" : "Limpar cache"}</button>
      </div>
    </Card>
  );
}

function Accounts() {
  const app = useApp();
  const [busy, setBusy] = useState("");

  async function run(name: string, action: () => Promise<unknown>) {
    setBusy(name);
    await action();
    setBusy("");
  }

  async function importList(provider: string) {
    const result = await app.attempt("Não foi possível importar a lista.", () => callNative<ImportResult>("library.import", { provider }));
    if (!result) return;
    await app.refresh.library().catch(() => undefined);
    const missing = result.unmatched?.length ?? 0;
    app.notify([
      result.added > 0 ? plural(result.added, "anime adicionado", "animes adicionados") : "Nenhum anime novo",
      result.existing > 0 ? `${result.existing} já na lista` : "",
      missing > 0 ? plural(missing, "não encontrado", "não encontrados") : "",
    ].filter(Boolean).join(" · "));
  }

  return (
    <Card title="Contas">
      {ACCOUNTS.map(({ provider, icon, list }) => {
        const account = app.accounts.find((item) => item.provider === provider);
        const connected = Boolean(account?.connected);
        const label = providerLabel(provider);
        return (
          <div className="account" key={provider}>
            <img src={account?.avatar || icon} alt="" referrerPolicy="no-referrer" onError={(event) => { event.currentTarget.src = icon; }} />
            <span><strong>{label}</strong><small>{connected ? account?.name || "Conectado" : "Desconectado"}</small></span>
            {connected && list ? (
              <button type="button" className="ghost-button small" disabled={Boolean(busy)} aria-label={`Importar a lista do ${label}`} onClick={() => void run(`${provider}.import`, () => importList(provider))}>{busy === `${provider}.import` ? <Spinner /> : "Importar"}</button>
            ) : null}
            <button type="button" className="ghost-button small" disabled={Boolean(busy)} aria-label={`${connected ? "Desconectar" : "Conectar"} ${label}`} onClick={() => void run(provider, () => app.account(provider, connected ? "logout" : "login"))}>{busy === provider ? <Spinner /> : connected ? "Sair" : "Conectar"}</button>
          </div>
        );
      })}
      <p className="hint">AniList e MyAnimeList recebem os episódios e capítulos que você termina. O login abre no navegador.</p>
    </Card>
  );
}

function Backup() {
  const app = useApp();
  const [asking, setAsking] = useState(false);

  async function undo() {
    setAsking(false);
    const result = await app.attempt("Não foi possível desfazer a restauração.", () => callNative<UndoSummary>("backup.undo"));
    if (!result) return;
    app.notify(`Restauração desfeita: ${plural(result.restored, "item voltou", "itens voltaram")}.`);
    Object.values(app.refresh).forEach((load) => void load().catch(() => undefined));
  }

  return (
    <Card title="Backup">
      <p className="hint">Um arquivo com a lista, os históricos e as preferências. O mesmo arquivo funciona no Windows e no Linux.</p>
      <div className="actions">
        <button type="button" className="ghost-button" onClick={() => void app.attempt("Não foi possível criar o backup.", () => callNative("backup.export"))}>Salvar backup</button>
        <button type="button" className="ghost-button" onClick={() => void app.attempt("Não foi possível abrir o seletor de arquivos.", () => callNative("backup.pick"))}>Restaurar</button>
      </div>
      {app.lastRestore?.undoable ? <button type="button" className="text-button" onClick={() => setAsking(true)}>Desfazer a última restauração</button> : null}
      {asking ? <Confirm title="Desfazer a restauração?" text="O que veio do backup sai do app. O que mudou depois dela continua como está." action="Desfazer" onConfirm={() => void undo()} onCancel={() => setAsking(false)} /> : null}
    </Card>
  );
}

function About() {
  const app = useApp();
  const [update, setUpdate] = useState<AppUpdate>();
  const [busy, setBusy] = useState(false);

  async function check() {
    setBusy(true);
    const found = await app.attempt("Não foi possível procurar atualizações.", () => callNative<AppUpdate>("system.checkUpdate"));
    setBusy(false);
    setUpdate(found);
    if (found && !found.available) app.notify("Você já tem a versão mais recente.");
  }

  return (
    <Card title="Sobre">
      <div className="about">
        <Mascot name="phone" />
        <div><img src="./animecaos-wordmark.webp" alt="AnimeCaos" className="wordmark" /><span>Versão {app.health?.appVersion || "…"}</span></div>
      </div>
      {update?.available ? (
        <button type="button" className="primary-button wide" onClick={() => app.openLink(update.url)}><Icon name="download" size={17} /> Baixar a versão {update.version.replace(/^v/, "")}</button>
      ) : (
        <button type="button" className="ghost-button wide" disabled={busy} onClick={() => void check()}>{busy ? "Procurando…" : "Procurar atualização"}</button>
      )}
      <div className="links">{LINKS.map((link) => <button key={link.label} type="button" onClick={() => app.openLink(link.url)}><Icon name={link.icon} size={18} /> {link.label}</button>)}</div>
      <p className="hint">Mangás do MangaDex, com os créditos dos grupos em cada capítulo. Catálogo da AniList. Versão Android iniciada por Deathfindyou.</p>
    </Card>
  );
}
