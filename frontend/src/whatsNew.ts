/**
 * "O que há de novo": what each version brings, written for the person using
 * the app. The GitHub release notes (docs/release-notes/) stay the technical
 * record; the dialog links to them. The dialog opens once after an update, so
 * every release adds its entry here when the version is bumped
 * (CONTRIBUTING.md, release step 1); version_consistency_test.go checks it.
 */
export type WhatsNewIcon = "downloads" | "refresh" | "list" | "play" | "manga" | "history" | "search" | "settings" | "external" | "discord" | "folder";
export type WhatsNewItem = { icon: WhatsNewIcon; title: string; text: string };
export type WhatsNewRelease = {
  version: string;
  /** Release date, ISO (yyyy-mm-dd). */
  date: string;
  /** One sentence that sums up the version. */
  headline: string;
  /** Art beside the headline, when the version calls for one. */
  mascot?: string;
  /** Three or four highlights, one sentence each. */
  items: WhatsNewItem[];
  /** Short fixes worth knowing about. */
  fixes?: string[];
};

export const releases: WhatsNewRelease[] = [
  {
    version: "3.4.4",
    date: "2026-12-27",
    headline: "AnimesFHD de endereço novo",
    items: [
      { icon: "refresh", title: "Fonte atualizada", text: "A fonte AnimesFHD passa a usar o endereço novo do site, animesfhd.org." },
      { icon: "play", title: "Player sem bloqueio", text: "Desde a v3.4.3, o vídeo abre mesmo se antivírus, firewall ou VPN bloqueia a conexão interna." },
      { icon: "downloads", title: "Downloads também", text: "Nesse caso, o download vem direto da fonte do vídeo." },
    ],
  },
  {
    version: "3.4.3",
    date: "2026-12-26",
    headline: "Episódios que ficavam em 0:00 voltam a abrir",
    items: [
      { icon: "play", title: "Player sem bloqueio", text: "O vídeo abre mesmo quando antivírus, firewall ou VPN bloqueia a conexão interna do app." },
      { icon: "downloads", title: "Downloads também", text: "Nesse caso, o download vem direto da fonte do vídeo." },
      { icon: "settings", title: "Diagnóstico", text: "A tela de Diagnóstico mostra se a conexão interna está bloqueada." },
    ],
  },
  {
    version: "3.4.1",
    date: "2026-12-26",
    headline: "Episódios abrem também com internet lenta",
    items: [
      { icon: "play", title: "Player mais paciente", text: "O player espera a fonte que está enviando vídeo, em vez de trocar a cada 10 segundos." },
      { icon: "downloads", title: "Download tenta outra fonte", text: "Quando uma fonte falha, o download recomeça na próxima com o mesmo áudio." },
      { icon: "external", title: "Login no Android", text: "Entrar no Discord, no AniList e no MyAnimeList não perde mais a conexão no meio." },
    ],
    fixes: [
      "Uma falha rápida do servidor de vídeo não derruba mais o episódio.",
      "No Android, os downloads continuam com o app fora da tela.",
    ],
  },
  {
    version: "3.4.0",
    date: "2026-12-26",
    headline: "O AnimeCaos chegou ao Android",
    mascot: "/mascots/reactions/animecaos-reaction-show-logo-phone-v2.webp",
    items: [
      { icon: "external", title: "App para Android", text: "Animes, mangás, downloads e Minha Lista no celular. O APK sai na mesma página da release." },
      { icon: "folder", title: "Leve seus dados", text: "O backup do computador abre no celular, e o do celular abre no computador." },
      { icon: "play", title: "Episódio abre mais rápido", text: "O app não espera mais a fonte mais lenta quando outra já respondeu com o áudio pedido." },
      { icon: "search", title: "Mais fontes encontradas", text: "Cada fonte é procurada por todos os títulos do anime." },
    ],
    fixes: [
      "Um episódio visto até o fim volta a abrir do começo em Continuar assistindo.",
      "O AniList mantém a marca de releitura enquanto o progresso sobe.",
      "Downloads terminam também em pendrives exFAT e FAT32.",
    ],
  },
  {
    version: "3.3.0",
    date: "2026-12-15",
    headline: "Sua lista e seu progresso andam com você",
    items: [
      { icon: "list", title: "Importar a lista", text: "“Importar lista”, em Contas, traz o que você assiste ou planeja ver no AniList ou no MyAnimeList." },
      { icon: "manga", title: "Mangá nas contas", text: "Terminar um capítulo atualiza o progresso do mangá no AniList e no MyAnimeList, como os episódios." },
      { icon: "play", title: "Pular abertura", text: "Quando a abertura ou o encerramento é conhecido, o player avisa e a tecla Tab pula o trecho." },
      { icon: "folder", title: "Backup", text: "Configurações › Backup leva sua lista, seu histórico e suas preferências para outro computador." },
    ],
    fixes: [
      "Se uma atualização não abrir, o app volta para a versão anterior e avisa, em vez de ficar fechado.",
      "O Windows passa a usar o WebView2 do sistema, e o download do app ficou bem menor.",
    ],
  },
  {
    version: "3.2.0",
    date: "2026-12-07",
    headline: "O Discord acompanha o app inteiro",
    items: [
      { icon: "discord", title: "Presença em todo o app", text: "Fora de um anime, o Discord mostra a seção aberta, como “Explorando mangás”, sem citar obras." },
      { icon: "manga", title: "Mangá no Discord", text: "Lendo, aparecem o título, o capítulo e a página, com a capa do mangá." },
      { icon: "external", title: "Link para o site", text: "Toda presença tem o botão “Conhecer o AnimeCaos”, que leva quem vê o seu perfil ao site." },
      { icon: "history", title: "Novidades a cada versão", text: "Esta janela aparece uma vez depois de cada atualização; a versão na barra lateral a reabre." },
    ],
    fixes: [
      "“Tentar de novo” logo depois de uma falha não é mais recusado.",
      "Se o Discord recusar uma presença, o motivo aparece no Diagnóstico.",
    ],
  },
  {
    version: "3.1.1",
    date: "2026-12-07",
    headline: "Downloads confiáveis no Windows",
    items: [
      { icon: "downloads", title: "Downloads concluem", text: "Episódios não param mais em 99%; o arquivo fica inteiro na pasta." },
      { icon: "refresh", title: "Tentar de novo", text: "Recomece no mesmo item um download que falhou ou foi interrompido." },
      { icon: "list", title: "Fila mais clara", text: "O que está baixando fica no topo, com velocidade em MB/s e tempo restante legível." },
      { icon: "discord", title: "Capa no Discord", text: "O Rich Presence mostra a capa do anime e o logo do AnimeCaos." },
    ],
    fixes: [
      "Fechar o app deixa os downloads como interrompidos, não cancelados.",
      "Limpar finalizados tira da lista o que terminou, sem apagar o arquivo.",
      "Erros de download aparecem como uma frase curta, com o texto técnico em Detalhes.",
    ],
  },
];

/** The version without its pre-release suffix: "3.2.0-rc1" is "3.2.0". */
export const baseVersion = (version: string) => version.replace(/^v/, "").split("-")[0];

const parts = (version: string) => baseVersion(version).split(".").map((part) => Number(part) || 0);

/** Negative, zero or positive as `a` is older, the same or newer than `b`, ignoring suffixes. */
export function compareVersions(a: string, b: string) {
  const x = parts(a), y = parts(b);
  for (let i = 0; i < 3; i++) {
    const diff = (x[i] || 0) - (y[i] || 0);
    if (diff) return diff;
  }
  return 0;
}

/**
 * The entry of `version` and, newest first, the entries between `since` and
 * `version` that the person skipped. Without `since`, nothing counts as
 * skipped: the install came from a version without this dialog.
 */
export function releasesFor(version: string, since = "", list: WhatsNewRelease[] = releases) {
  const current = list.find((release) => release.version === baseVersion(version));
  const skipped = since
    ? list
      .filter((release) => compareVersions(release.version, since) > 0 && compareVersions(release.version, version) < 0)
      .sort((a, b) => compareVersions(b.version, a.version))
    : [];
  return { current, skipped };
}

/** The GitHub release of the installed build (an rc build links to its rc). */
export const releaseNotesURL = (version: string) => `https://github.com/henriqqw/AnimeCaos/releases/tag/v${version.replace(/^v/, "")}`;
