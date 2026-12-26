# Mapa do código

Mapa conferido em 06/12/2026. Atualize junto com mudanças de responsabilidade, telas, métodos ou scripts. O conteúdo de `Legacy/` não entra no runtime Go. Este mapa cobre as branches `main` e `dev`; a pasta `mobile/` só existe na `android-mobile` e tem mapa próprio em `mobile/docs/CODE_MAP.md`.

## Raiz e empacotamento

| Caminho | Responsabilidade |
|---|---|
| `main.go` | Entry point Wails, embed do frontend/ícone, janela com fundo preto para evitar flash antes da splash, prioridade em primeiro plano sincronizada com a splash, reexibição da splash na segunda instância, geometria visível, diálogos (inclusive `Desktop.ExportBackup` e `Desktop.RestoreBackup`, que levam o caminho escolhido a `app.ExportBackup` e `app.RestoreBackup`), ciclo da bandeja Windows, reinício por reload no modo dev e relançamento visível no pacote, início do auto-update em builds instaladas, nova checagem ao reabrir pela segunda instância ou pela bandeja, `Desktop.RestartApp` (apaga o registro de uma instalação que falhou antes de reiniciar), single-instance e helper de atualização; `runDesktop` devolve a falha de abertura e `reportStartupFailure` a grava em `startup-error.log`, mostra a caixa de erro (adiada por 2,5 s no processo aberto pelo helper, marcado por `ANIMECAOS_LAUNCHED_BY_UPDATER`) e encerra com código 1 |
| `startup_failure_test.go` | Falha de abertura gravada e mostrada, caixa adiada só dentro da janela do helper e marca do helper apagada ao abrir |
| `build_identity_dev.go`, `build_identity_production.go` | IDs de mutex e seleção do comportamento de reinício conforme os build tags dev/produção |
| `build_identity_dev_test.go`, `build_identity_production_test.go` | Testes dos IDs de instância e da estratégia de reinício selecionados pelos build tags |
| `assets_budget_test.go` | Exige que todo arquivo de `frontend/public` seja referenciado pela interface, que toda referência exista e que cada imagem, o vídeo e o total caibam no orçamento (256 KiB, 3 MiB e 4 MiB), porque o `dist` vai embutido no executável |
| `version_consistency_test.go` | Exige que `internal/update.Version`, `frontend/package.json`/`package-lock.json` e o padrão do `deploy/go/windows.iss` acompanhem o `info.productVersion` do `wails.json`, e que `frontend/src/whatsNew.ts` tenha a entrada dessa versão |
| `go.mod`, `go.sum` | Versão do Go e dependências |
| `wails.json` | Configuração do projeto Wails e comandos do frontend |
| `cmd/animecaos/main.go` | CLI e navegação interativa com os mesmos serviços do app |
| `cmd/package/main.go` | Criação do stage; compilação do app via CLI Wails no Windows para incorporar ícone, manifesto e metadados PE, com a estratégia `-webview2 download` explícita; inclusão de MPV/FFmpeg/Firefox/GeckoDriver, licenças e manifestos SHA-256; recusa Python, yt-dlp e runtime WebView2 no stage; sem `-version`, usa o `info.productVersion` do `wails.json` |
| `cmd/package/main_test.go` | Exige `-webview2 download` no build Wails e a recusa do WebView2 fixo, de Python e de yt-dlp no stage |
| `deploy/go/download-browser-runtime.ps1`, `download-browser-runtime-linux.sh` | Baixar e conferir versões/hashes oficiais de Firefox e GeckoDriver usados na release |
| `deploy/go/download-webview2-bootstrapper.ps1` | Baixar o bootstrapper Evergreen do WebView2 pelo link permanente da Microsoft para `bin/`, conferir assinatura Authenticode e produto e registrar versão e SHA-256; só o instalador o usa |
| `deploy/go/build-appimage.sh` | Geração de AppImage com Firefox/GeckoDriver preservados sem RPATH reescrito, executáveis, licenças, bibliotecas GTK/WebKitGTK e patch do diretório dos auxiliares WebKit em `libwebkit2gtk` (após o `linuxdeploy`, com checagem de tamanho) |
| `deploy/go/com.animecaos.App.desktop` | Desktop entry Linux |
| `deploy/go/windows.iss` | Definição Inno Setup; apaga o `bin/webview2` de instalações até a v3.1.x e, sem o valor `pv` do WebView2 Runtime, roda o bootstrapper embutido com `/silent /install` |
| `deploy/go/verify-windows-install.ps1` | Smoke test do instalador e do portátil: remoção do `bin/webview2` antigo, WebView2 Runtime presente depois do setup, processo WebView2 do app vindo do runtime do sistema, updater com o WebView2 ainda fechando, reinício, desinstalação e preservação de dados |
| `deploy/go/verify-appimage.sh` | Testa os MPV/FFmpeg/FFprobe/Firefox/GeckoDriver extraídos do AppImage, iframe JS, abertura com `WebKitWebProcess` ativo de dentro do AppImage, aplicação do update e preservação de `state.db` |
| `deploy/go/bootstrap-appimage-tools.sh` | Obtém ferramentas AppImage com versões e SHA-256 fixados |
| `scripts/write-release-manifest.ps1` | Gera inventário SHA-256 e tamanho dos arquivos do stage após assinatura |
| `.github/workflows/ci.yml`, `.github/workflows/release.yml` | CI multiplataforma em toda PR e em push para `main`, `dev` e `android-mobile`; builds de release com smoke tests, notas específicas por versão, checksums assinados com Sigstore e Authenticode Windows quando os secrets de certificado existem; a release registra explicitamente quando Windows não tem assinatura Authenticode; as notas da release começam por `docs/release-notes/<tag>.md`, e a lista gerada parte da última release final; os jobs de Windows e Linux do release rodam o download HLS de ponta a ponta com o FFmpeg empacotado |
| `THIRD-PARTY-NOTICES.md`, `licenses/` | Avisos, textos de licença e fontes/metadados de dependências distribuídas |
| `build/appicon.png`, `build/windows/icon.ico` | Recursos-fonte de ícone do Wails |
| `build/windows/info.json` | Metadados de identidade usados pela integração Windows do Wails |
| `build/windows/wails.exe.manifest` | Manifesto do executável Windows |
| `assets/icons/icon.png`, `assets/icons/icon.ico` | Fonte do ícone quadrado da janela e dos pacotes |
| `assets/icons/wordmark.png` | Lettering AnimeCaos recortado com fundo transparente |
| `assets/readme-banner.png` | Banner de marca do README com slogan em lettering pixelado e retículas/linhas de mangá discretas |
| `assets/x-profile-banner.png` | Capa de perfil do AnimeCaos no X, exportada em 1500 × 500 px com área inferior esquerda reservada para a foto de perfil |
| `assets/readme/` | Capturas da Home, busca, detalhes, lista, histórico, downloads e catálogo/leitor de mangás exibidas no README |
| `assets/x-profile-banner.png` | Banner horizontal da identidade AnimeCaos para perfil social |
| `public/icon.png`, `public/icon.ico` | Ícones copiados para pacotes |
| `assets/mascots/` | Artes-mestre da mascote: PNGs em alta resolução, poses, reações e o vídeo original da splash. Não entram no pacote; `frontend/public` recebe só os derivados usados |
| `assets/screenshots/` | Capturas usadas como material visual do projeto; não são telas do runtime |
| `README.md`, `CHANGELOG.md` | Apresentação do app, galeria de telas, instalação, uso, arquitetura e histórico da aplicação Go |
| `docs/release-notes/` | Notas publicadas por versão (`vX.Y.Z.md`); o workflow de release as coloca no topo da release, e uma tag `-rc` usa o arquivo da versão base |
| `AGENTS.md` | Regras de trabalho, branches, commits e atualização da documentação para sessões de agentes |
| `CLAUDE.md` | Entrada do Claude Code: importa `AGENTS.md` e repete as regras de branch e commit |
| `CONTRIBUTING.md` | Branches `main`/`dev`/`android-mobile`, worktree por tarefa, nomes de branch, commits, PRs, sincronização do core, releases e issues |
| `.github/PULL_REQUEST_TEMPLATE.md` | Template de PR com conferência da base, testes executados e documentação atualizada |
| `.github/ISSUE_TEMPLATE/` | Formulários de bug no desktop, bug no Android e sugestão; `config.yml` encaminha dúvidas ao Q&A do Discussions |
| `docs/specs/oauth-account-login.md` | Requisitos do login OAuth de AniList, MAL e Discord, evidência da issue #4, mapa requisito → teste e pendências de configuração nos provedores |
| `docs/architecture/SEARCH_PIPELINE_PLAN.md` | Arquitetura, comportamento implementado e próximos alvos para busca em lote, latência, identidade e preflight |
| `docs/architecture/CATALOG_EXPANSION.md` | Contrato, registro, fluxo e critérios para integrar novos provedores de anime |
| `.gitignore` | Exclusões do repositório; os ícones-fonte Wails têm exceções explícitas. Inclui `.task-cache/` e os artefatos locais de `mobile/`, para que não apareçam no `git status` da `main` e da `dev` |

## Frontend

| Arquivo | Conteúdo |
|---|---|
| `frontend/package.json`, `frontend/package-lock.json` | Dependências e scripts npm |
| `frontend/tsconfig.json` | Configuração TypeScript |
| `frontend/index.html` | Documento HTML de entrada do Vite/Wails; inicia o preload do vídeo da splash |
| `frontend/public/animecaos-icon.webp` | Ícone quadrado da sidebar recolhida, derivado de `assets/icons/icon.png` em 128 px |
| `frontend/public/animecaos-wordmark.webp` | Lettering transparente da sidebar expandida, da tela de carregamento e da splash, derivado de `assets/icons/wordmark.png` com 720 px de largura |
| `frontend/public/avatar_loop.webm` | Loop VP9 com alfa da mascote na splash (802 × 1040, 8 s a 60 fps, 2,3 MB), derivado de `assets/mascots/avatar_loop.webm` e pré-carregado no HTML. Quando o WebView não toca WebM VP9, a splash usa a pose estática |
| `frontend/public/anilist.ico`, `frontend/public/myanimelist.ico`, `frontend/public/discord.svg` | Ícones locais oficiais para identificar as integrações de conta e Rich Presence |
| `frontend/public/mascots/` | Derivados WebP das seis artes da mascote que a interface usa (pose estática da splash e reações de busca e lista vazias, erro, feedback, Home e Mangás), no dobro do tamanho exibido |
| `frontend/src/main.tsx` | Inicialização do React |
| `frontend/src/App.tsx` | Splash de inicialização com vídeo local (ou pose estática quando o WebView não decodifica WebM VP9) e wordmark em fade sincronizado, retry de vídeo que não bloqueia a abertura após a segunda falha, barra de progresso responsiva e estado de download do auto-update enquanto a interface fica bloqueada; navegação local, sidebar com links sociais, cabeçalho com busca contextual de anime/mangá, telas, estados vazios com reações e atalhos externos por ícones, cards com ano/episódios e preview de sinopse local-first, CTA “Ver anime” na Home e mascotes no fim do conteúdo rolável, descoberta de mangás com banner/categorias/prateleiras, busca compartilhada, reações contextuais em erros, retomada, capítulos/leitor, contas com "Importar lista" no AniList e no MyAnimeList (o resumo vem de `listImportText`), Minha Lista vazia com atalho para Contas, Configurações com autosave e feedback via GitHub; `PlayerBar` lê o evento do player de um store próprio, e `Rail` só mede o layout quando muda o número de cards; fila de downloads com ativos primeiro, percentual truncado, erro traduzido com "Detalhes" (`downloadError`) e ações Tentar de novo, Remover da lista e Limpar finalizados; cada rota abre do topo |
| `frontend/src/api.ts` | Proxy tipado para Wails, métodos Desktop e eventos, incluindo sinal de fim da splash, status do auto-update, descoberta MangaDex, filtro de categoria, AniList ID na prévia e operações de contas sem setters de credenciais MAL e com `ImportList`; `RetryDownload`, `RemoveDownload` e `ClearDownloads` |
| `frontend/src/types.ts` | Tipos dos DTOs compartilhados com Go, incluindo manga/categoria/prateleiras, metadados de ano/formato, ID externo das contas e resumo da importação da lista (`ListImport`); configurações não contêm Client ID MAL editável |
| `frontend/src/store.ts` | Store externo mínimo (`createStore`) para valores que mudam com frequência, lido com `useSyncExternalStore` sem renderizar o App inteiro |
| `frontend/src/WhatsNewDialog.tsx` | Diálogo "O que há de novo": destaques, correções, versões puladas recolhidas, notas completas; fica fora do `.app`, segura os atalhos e devolve o foco |
| `frontend/src/whatsNew.ts` | Conteúdo de cada versão para o diálogo de novidades, comparação de versões pela base e URL das notas no GitHub |
| `frontend/src/whatsNew.test.ts` | Versão base dos ensaios, URL das notas e formato do conteúdo (três ou quatro destaques curtos, versões únicas) |
| `frontend/src/Image.tsx` | Imagens com carregamento via backend e fallback; cache das 96 imagens resolvidas mais recentes e requisição compartilhada entre quem mostra a mesma imagem |
| `frontend/src/style.css` | Temas, splash responsiva com fade-in/fade-out sincronizado entre vídeo e wordmark, barra de progresso espessa com percentual e estado de retry, componentes, layout responsivo, sidebar com atalhos sociais, carrosséis, previews, tiles monocromáticos responsivos de categorias, selo de qualidade, reações da mascote e atalhos iconográficos de links externos, descoberta de mangás e Configurações com switches, autosave e feedback; regras `:root[data-platform="linux"]` que desligam o desfoque de fundo e o brilho dos skeletons no Linux |
| `frontend/src/App.test.tsx` | Testes DOM da interface; splash (fade, retry, falha do vídeo e WebView sem VP9), busca, CTA das capas na Home, prévia de sinopse MangaDex, leitor, integrações e configurações (autosave, debounce, serialização, retry, índice, navegação Contas e a opção de abertura e encerramento); backup (exportar, cancelar o diálogo, restaurar sem salvar por cima a alteração pendente, desfazer e erro); isolamento da barra do player e medição das prateleiras só quando muda o número de cards; fila de downloads (ordem, percentual, erro, tentar de novo, limpar, tooltip) e rolagem ao trocar de tela |

As telas e suas chamadas estão em [FRONTEND.md](architecture/FRONTEND.md). Atualmente, várias telas ainda vivem no mesmo `App.tsx`.

## Backend Go: `internal/app`

| Arquivo | Conteúdo |
|---|---|
| `service.go` | Composição, casos de uso, presença do Discord por tela e página (`SetSection`, `SetReading`), cancelamento, busca com limites por fase, prévia de metadados ancorada opcionalmente no AniList ID, descoberta MangaDex com cache, filtro por categoria, reprodução, consolidação do histórico de downloads offline, abertura segura da pasta de arquivos locais, ciclo de sessão do player, sincronização com Client ID MAL interno, iniciada por `goSync` (que `Close` espera) e com erros por `syncFailed` (que se cala no fechamento), e eventos |
| `updater.go` | Checagem automática na inicialização e ao reabrir para Windows/AppImage (uma execução por vez, intervalo de uma hora depois de checagem sem versão nova, só anúncio com player aberto, download pendente ou reabertura pela bandeja), progresso/status da splash, validação e instalação do pacote, além do fluxo manual e saída para reinício; registro da tentativa em `updates/update-status.json` antes do helper, leitura dele na abertura (`lastUpdateAttempt`), pausa de 6 h da versão que falhou com o erro no estado `pending` (`updateFailure`) e `ClearUpdateFailure` |
| `updater_test.go` | Cobertura das plataformas elegíveis, do comportamento de seguir com a inicialização se a checagem de release falhar, do intervalo ao reabrir, do anúncio sem download com player aberto ou pela bandeja e de `Initial().Restartable`; plataforma em `Initial()`; versão que falhou anunciada com o erro e sem download, nova tentativa depois de 6 h, falha de outra versão que não pausa, tentativa em andamento sem erro nos primeiros 10 min, registro apagado quando a versão instalada abre, `ClearUpdateFailure` e versão do registro tirada do nome do pacote |
| `images.go` | Busca/cache de imagem e recuperação de capas; cada leitura do cache marca o uso para a poda |
| `maintenance.go` | Manutenção de disco dois minutos depois de abrir: restos de atualizações (instalação anterior, cópias que não abriram, `.failed-<data>` e o `.failed` de até a v3.2.0, pacotes, cópias do helper, WebView2 fixo que sobrou em `bin/webview2`) e poda do cache de imagens para 120 MB quando passa de 150 MB |
| `service_test.go` | Busca canônica, cancelamento, autoplay concorrente, limpeza da sessão do player, mídia offline e live opt-in; o teste de stream registra o título/episódio de entrada e a resolução real |
| `availability_test.go` | Preflight de disponibilidade: concorrência, cancelamento, cache, prazos e publicação parcial sem cards não validados; preenchimento do cache de detalhes |
| `history_cover_test.go` | Aliases legados e persistência de capa recuperada |
| `history_offline_test.go` | Consolidação de progresso duplicado de arquivo baixado e retomada offline pela identidade canônica |
| `images_test.go` | Cache de falhas e imagens legadas offline |
| `manga_test.go` | Leitor de mangá atrás do desafio anti-bot do MangaDex: lista de páginas pela API e página servida pelo gateway |
| `whatsnew.go` | Estado do diálogo de novidades (`loadWhatsNew`, `WhatsNew`, `MarkWhatsNewSeen`) na chave `app_state/whats_new_seen` |
| `whatsnew_test.go` | Instalação nova, instalação usada sem chave, versão anterior, ensaio da mesma versão, downgrade, `MarkWhatsNewSeen` e segunda abertura sem gravação |
| `backup.go` | Ligação do `Service` ao pacote `internal/backup`: `ExportBackup` e `RestoreBackup` (funções chamadas só pelo `Desktop`, fora dos bindings), `LastRestore` e `UndoRestore` |
| `backup_test.go` | Exportar e restaurar entre duas instalações, cópia mais nova, histórico comparado pelo progresso, arquivos recusados, registros deixados de fora, desfazer, registro para desfazer que não pode ser salvo, classificação de toda configuração e registro de episódios e capítulos no backup |
| `activity_test.go` | Episódio assistido entra uma vez por dia, 80% conta e metade não, episódio baixado entra com a identidade do anime, arquivo local sem anime fica de fora, última página do capítulo, capas que não são endereço web |
| `main_test.go` | `TestMain` troca `newAccounts` por contas com cofre vazio e `newAniSkip` por um servidor local sem tempos, para que nenhum teste do pacote alcance as contas do cofre do computador nem o aniskip.com; `TestServiceAccountsUseTheEmptyVault` e `TestServiceAniSkipIsLocal` conferem |
| `skip.go` | Pular abertura e encerramento (`docs/specs/skip-intro.md`): episódio que o AniSkip conhece (`tracking.SkipEpisode`), consulta por sessão (`lookupSkips`), aviso ou pulo ao entrar num trecho (`followSkips`) e a tecla Tab (`onPlayerMessage`) |
| `skip_test.go` | Aviso e Tab, "Pular sozinho" uma vez por trecho, trecho misturado só com aviso, episódios sem consulta, nada ligado sem tempos que servem e consulta de uma sessão que já acabou; a opção nas configurações |
| `mangasync_test.go` | Número do capítulo; uma sincronização por capítulo e dia com MangaDex, AniList e MyAnimeList de fixture; IDs do cache no capítulo seguinte; oneshot sem sincronização; nenhum pedido sem conta; `Close` esperando as sincronizações |
| `listimport_test.go` | Item `anilist:` igual, item de fonte com o mesmo ID do AniList ou do MyAnimeList, item sem ID com o mesmo título, título adulto, segunda importação sem novidade e conta não conectada |
| `presence_test.go` | `SetSection` e `SetReading` levam a tela e a página ao Rich Presence; sair do leitor volta à seção |
| `maintenance_test.go` | O que a manutenção apaga e o que preserva (inclusive o WebView2 fixo de pacotes antigos), poda por uso e marcação de uso no cache de imagens |

## Domínio, provedores e integrações

| Caminho | Conteúdo |
|---|---|
| `internal/domain/models.go` | Modelos de anime, metadados canônicos de ano/formato/episódios, agrupamento provisório interno por consulta sazonal, títulos principais internos do AniList, episódio, stream, histórico, configurações sem credencial OAuth MAL editável, mangá/categoria/descoberta, capítulo com crédito do grupo de tradução, downloads, resumo da importação da lista (`ListImport`) e `AnimeProvider` |
| `internal/tracking/activity.go` | Registro de episódios e capítulos (`docs/specs/activity-log.md`): quando um episódio (`WatchedEntry`) ou capítulo (`ReadEntry`) entra, gravação por dia com `PutIfAbsent` (`RecordActivity`) e checagem dos itens que vêm de um backup (`CheckActivity`) |
| `internal/tracking/sync.go` | Progresso de anime e mangá nas contas (`docs/specs/manga-sync.md`): `Sync.Watched`, `Sync.Read`, IDs do mangá pelos links do MangaDex com cache, `ChapterNumber` e `SkipEpisode` (episódio que o AniSkip conhece). O desktop e o Android usam o mesmo código |
| `internal/tracking/listimport.go` | Importação da lista do AniList e do MyAnimeList (`docs/specs/list-import.md`): `Sync.ImportList` acrescenta à Minha Lista, com `PutIfAbsent`, os animes que não estão lá pela chave, pelo ID do AniList ou do MyAnimeList nem, para itens sem ID, pelo título |
| `internal/backup/backup.go` | Formato, exportação, restauração e desfazer do backup (`docs/specs/backup.md`): `Manager`, checagem de cada registro, preferências que viajam no arquivo e registro `restore-undo.json` |
| `internal/backup/backup_test.go` | Desfazer preferências sem tocar no que mudou depois da restauração |
| `internal/providers/animefire.go` | Busca, detalhes e streams AnimeFire |
| `internal/providers/animesfhd.go` | API pública AnimesFHD: busca paginada, versões explícitas buscadas com até três requisições simultâneas, descarte de versões ambíguas ou com partes sobrepostas, identidade de episódios, resolução nativa MP4/HLS e descarte de fontes legendadas que dependem de legenda externa; versão secundária com 404 é descartada, conferência de legenda que falha descarta a fonte e o áudio alternativo exige a mesma temporada |
| `internal/providers/onlinecc.go` | Busca HTML, episódios, temporadas, opções de áudio, resolução de páginas estáticas/dinâmicas e fallback do RPC Blogger para mídia renderizada |
| `internal/providers/sushi.go` | Busca HTML, episódios, temporadas e players AJAX; aceita `data-embed`/`data-id` e usa o extrator filtrado de player embutido como fallback |
| `internal/providers/otakulogia.go` | Busca GraphQL, detalhes, grupos de temporada, variantes de áudio e verificação de acesso antes de retornar streams |
| `internal/providers/player_candidates.go` | Escopo ao contêiner de player, seleção conservadora de iframes, filtragem de anúncios conhecidos, política de Referer e detecção de intersticial |
| `internal/providers/browser_ad_proxy.go` | Proxy HTTP loopback temporário para navegadores de scraping; bloqueia hosts de anúncios/rastreadores conhecidos e encaminha normalmente o restante |
| `internal/providers/browser.go` | Extração de players após execução de JavaScript; prefere Firefox/GeckoDriver empacotados e usa Chromium como fallback de desenvolvimento; um navegador por vez no app (`acquireBrowser`); o prazo de 12 s de cada consulta (`renderedPlayerTimeout`) é aplicado só aqui |
| `internal/providers/selenium.go` | Sessão WebDriver local para ler iframes/vídeos/JWPlayer renderizados, encerrar a árvore do GeckoDriver, Firefox incluído, no prazo, no cancelamento e no fim da sessão, e bloquear pop-ups; a sessão herda o prazo de quem chama |
| `internal/netx/advertising.go` | Lista de hosts conhecidos de anúncios/rastreadores e guarda contra redirecionamento HTTP a esses destinos |
| `internal/media/hls.go`, `gateway.go` | Rejeição de redirects de anúncios em manifesto, validação de mídia e proxy local usado pelo MPV |
| `internal/providers/selenium_process_test.go`, `process_alive_unix_test.go`, `process_alive_windows_test.go` | Usa o próprio binário de teste como GeckoDriver e Firefox falsos para provar que o prazo da sessão encerra a árvore inteira; testa o limite de um navegador por vez; um WebDriver falso que abre sessão confere que ela herda o prazo de quem chama, e o GeckoDriver falso confere que `renderedPlayerURLs` para o navegador no prazo do app |
| `internal/providers/selenium_test.go` | Preferências do Firefox, envelope WebDriver e inspeção de players renderizados; teste de fumaça do Firefox empacotado (`TestBundledFirefoxDynamicPlayerFixture`), com um minuto de prazo e o tempo registrado no log |
| `internal/providers/blogger.go` | Parser RPC e renditions Blogger |
| `internal/providers/catalog.go` | Busca paralela, cache curto de páginas por consulta/provedor, aliases, expansão de temporada/ano com filtro de identidade, metadados visuais aplicados apenas a IDs canônicos exatos, correspondência por sequência de palavras, ranking, deduplicação, variantes e correspondência segura de episódios entre fontes |
| `internal/catalogsearch/search.go` | Orquestração da pesquisa (candidatos, aliases, identidade canônica e paginação) chamada por `Service.Search`; o host Android da branch `android-mobile` reutiliza o pacote |
| `internal/providers/search_intent.go` | Reconhece sufixos explícitos de temporada e ano de lançamento, produzindo consulta base sem remover esses qualificadores da correspondência final |
| `internal/app/availability.go` | Preflight do E1 da temporada consultada, FFprobe opcional para faixas de áudio, pool 6/2, cache separado por temporada e comparação de qualidade para a resposta em lote; lê a lista de episódios pelo cache de detalhes do catálogo, pedindo só a fonte verificada |
| `internal/providers/animefire_test.go` | Contrato, streams offline, cancelamento/recuperação e live opt-in |
| `internal/providers/animesfhd_test.go` | Fixtures reais, busca sem N+1, versões/paginação, versões ambíguas, partes sobrepostas, concorrência limitada e propagação de erro, IDs, filtro de embeds, redirects MP4/HLS, legenda externa, `Format` no padrão AniList, erros, cancelamento e live opt-in |
| `internal/providers/testdata/animesfhd/` | Seis amostras JSON públicas sem BOM: busca, populares, série, filme e respectivos episódios |
| `internal/providers/onlinecc_test.go` | Números/temporadas explícitos, markup alternativo, áudio e política `no-referrer` |
| `internal/providers/player_candidates_test.go` | Isolamento do player, filtragem de wrappers/trackers e seleção conservadora sem raiz de vídeo |
| `internal/providers/browser_ad_proxy_test.go` | Bloqueio de hosts de anúncio em HTTP/CONNECT e passagem de requisições normais |
| `internal/netx/advertising_test.go`, `internal/media/hls_test.go`, `gateway_test.go` | Redirecionamento normal preservado; redirects conhecidos de anúncio param antes da validação e do MPV |
| `internal/providers/live_ad_audit_test.go` | Auditoria live opt-in da busca, player e validação de mídia em AnimeFire, AnimesOnlineCC, SushiAnimes e Otakulogia |
| `internal/providers/live_player_test.go` | Teste live opt-in específico por fonte: busca, detalhes, resolução, gateway local, codecs/dimensões, avanço e seek real no MPV |
| `internal/providers/browser_test.go` | Fixtures locais que injetam iframe por JavaScript, isolam tracker externo, rejeitam protector e simulam mídia HTML5 disponível após reprodução silenciada |
| `internal/providers/blogger_test.go` | Parser Blogger e testes live opt-in |
| `internal/providers/otakulogia_test.go` | Agrupamento de variantes de áudio, bloqueio de acesso VIP e rejeição de episódio malformado |
| `internal/providers/catalog_test.go` | Títulos relacionados, aliases, ano/adaptação, cache de página, ambiguidade, ranking, paginação, cancelamento e fallback de episódio por título único entre grupos de temporada |
| `internal/providers/sushi_test.go` | Busca/detalhes, AJAX com `data-id`, URL HLS em `srcdoc` e fallback para player embutido sem opção AJAX |
| `internal/providers/live_catalog_test.go` | Busca, detalhes, grupos de episódios e validação live opt-in de manifesto HLS/arquivo em amostras do início, meio e fim |
| `internal/integrations/anilist.go` | GraphQL, descoberta, aliases, consultas de título em lote/cache AniList (incluindo ano, formato e episódios), coalescência e tradução |
| `internal/integrations/mal_catalog.go` | Descoberta pública MyAnimeList para ranking e temporada, conversão de metadados, cache e rate gate |
| `internal/integrations/aniskip.go` | Tempos de abertura, encerramento e recapitulação do AniSkip por ID do MyAnimeList e episódio, com cache; `fitting` fica com os tempos do mesmo arquivo (3 s), corta no fim e resolve sobreposições |
| `internal/integrations/aniskip_test.go` | Filtro por duração, sobreposição, fim do arquivo, pedido com a duração e cache, episódio sem tempos, entradas sem consulta e resposta antiga quando o AniSkip falha |
| `internal/integrations/accounts.go` | OAuth AniList/MAL/Discord, perfil, logout e sync AniList/MAL de episódios (`Sync`) e de capítulos (`SyncManga`, com o total do tracker), pela regra comum `keepsEntry`. AniList usa fluxo implícito sem `redirect_uri`/`state` e página de retorno com `state` próprio; MAL usa cliente público, sem segredo na troca e no refresh, e apaga o segredo antigo no login; Discord usa PKCE e cofre seguro; abertura do navegador injetável (`NewAccountsWithCredentialsAndOpen`) e retorno opcional ao app por `animecaos://oauth/complete`; retorno local só no próprio loopback (`loopbackOnly`), recusa encerra o login, página de conclusão só mostra sucesso real e token sem perfil é apagado; `MALListenAddr` (padrão `127.0.0.1:9743`) |
| `internal/integrations/accounts_open_desktop.go`, `accounts_open_android.go` | Abertura padrão da URL OAuth por build tag: `platform.Open` no desktop; no Android, erro até o host injetar a abertura |
| `internal/integrations/accounts_test.go` | Fixtures HTTP para AniList (URL de autorização, página de retorno e `POST /token`), OAuth/renovação MAL como cliente público e remoção do segredo antigo, OAuth Discord/PKCE, recusa/cancelamento, atualização de progresso e validação da URL de retorno ao app |
| `internal/integrations/mangasync_test.go` | `SyncManga` com fixture de AniList e MyAnimeList: capítulo sem total, conclusão no total do tracker, lista à frente ou concluída sem gravação e argumentos recusados sem pedido |
| `internal/integrations/animelist.go` | Leitura das listas Assistindo e Planejo assistir para a importação (`ReadAnimeList`): `Viewer` e `MediaListCollection` em blocos de 500 no AniList; `GET /users/@me/animelist` por status no MyAnimeList, convertido para o AniList com `idMal_in`, 50 IDs por pedido; títulos adultos contados e fora |
| `internal/integrations/animelist_test.go` | Fixture de AniList e MyAnimeList: blocos e lista personalizada repetida, páginas do MyAnimeList com `nsfw=true`, conversão em dois pedidos, títulos sem correspondência, título adulto e conta não conectada |
| `internal/integrations/discord.go` | Rich Presence baseada em estado do MPV, relógio/pausa/seek, conexão e heartbeat; capa do anime como imagem grande e ícone do repositório no círculo pequeno (`discordAssets`, `discordLogo`); presença do mangá lido (`UpdateReading`) e da seção aberta (`UpdateSection`, `discordSections`), botão do site em toda presença, no máximo um envio a cada 4 s e último erro devolvido pelo Discord (`LastError`) |
| `internal/integrations/discord_windows.go`, `discord_unix.go` | IPC Discord por sistema operacional |
| `internal/integrations/anilist_test.go` | Cache/coalescência, consulta de títulos em lote, parcialidade e aliases |
| `internal/integrations/discord_test.go` | IPC simulado, atualização e reconexão; imagens da presença com e sem capa utilizável e troca de capa durante a reprodução |
| `internal/integrations/discord_presence_test.go` | Presença da seção aberta e do mangá lido, frases por rota, leitura só na rota do leitor, prioridade entre anime, mangá e seção, botão do site, atualizações juntadas dentro do intervalo e erro devolvido pelo Discord |

## Persistência, rede e serviços

| Caminho | Conteúdo |
|---|---|
| `internal/store/store.go` | SQLite, records (`Put`, e `PutIfAbsent`, que só grava numa chave vazia), cache TTL e cópia de backup; `Open` (desktop, com importação legada) e `OpenMobile` (sem importação legada); `HasUserData` separa uma instalação usada de uma nova |
| `internal/store/user_data_test.go` | `HasUserData` ignora os marcadores de migração e o `app_state` e conta registros e cache |
| `internal/store/driver_desktop.go`, `driver_android.go` | Driver SQLite por build tag: `modernc.org/sqlite` no desktop e `github.com/mattn/go-sqlite3` (CGO/NDK) no Android |
| `internal/store/mobile_open_test.go` | Garante que `OpenMobile` não importe `config.json` legado nem altere o arquivo de origem |
| `internal/securestore/store.go`, `keyring.go`, `system_android.go` | Contrato `Store` e erros `ErrNotFound`/`ErrUnavailable`; `keyring.go` (build `!android`) usa Windows Credential Manager e Linux Secret Service; no Android, `System` devolve indisponível e o host injeta o cofre Keystore; `keyring_normalize_test.go` cobre a normalização de `ErrNotFound` |
| `internal/store/migrate.go` | Importação de JSON/cache da instalação antiga |
| `internal/store/migrate_test.go` | Idempotência, cache legado, imagens e arquivos inválidos |
| `internal/store/backup.go` | `Records` (linhas de alguns buckets com o `updated`), `Merge` (junta registros numa transação, mantém o `updated` de cada um e entrega as mudanças antes do commit) e `Undo` (devolve o estado anterior do que não mudou depois) |
| `internal/store/backup_test.go` | Filtro por bucket, cópia mais nova e ordem da lista, transação desfeita quando o registro das mudanças falha, desfazer que respeita mudanças posteriores e chave gravada duas vezes |
| `internal/store/records_test.go` | `PutIfAbsent` não sobrescreve o que já está na chave |
| `internal/netx/client.go` | Cliente HTTP, JSON, streaming, erros e rate gate |
| `internal/manga/service.go` | MangaDex: descoberta de prateleiras e tags, busca de títulos, capítulos/grupo de tradução, fontes de página validadas e CBZ; User-Agent próprio em todos os pedidos, levado pelas páginas (`Page.Headers`) ao gateway e ao CBZ; IDs do AniList e do MyAnimeList pelos links da obra (`TrackerLinks`) |
| `internal/manga/service_test.go` | CBZ, falha parcial, atribuição de grupo, páginas somente data-saver e live opt-in; descoberta e download atrás de uma borda que imita o desafio anti-bot do MangaDex |
| `internal/manga/links_test.go` | `TrackerLinks` com os formatos de `links` vistos no MangaDex: IDs como texto, objeto vazio, `null`, só outros sites e valores que não são ID |
| `internal/downloads/queue.go` | Fila de anime/mangá, próxima fonte quando uma falha (`run`, `episode`), slots, cancelamento, persistência e `Active`, consultado pelo atualizador; progresso publicado uma vez por percentual (`directProgress`, `hlsProgress`); `Close` deixa interrompidos os downloads em andamento, `Retry`, `Remove` e `ClearFinished`, limpeza dos temporários de downloads interrompidos ao abrir, velocidade em MB/s (`transferRate`) e tempo restante legível (`formatETA`); `finish` libera o slot e grava o estado final no mesmo passo, e `run` devolve o caminho do arquivo concluído |
| `internal/downloads/library.go` | Biblioteca local, descoberta e exclusão de arquivo |
| `internal/downloads/queue_test.go` | Cancelamento/concorrência, interrupção em restart e `Active`; frequência do progresso de downloads diretos e HLS; velocidade do HLS em MB/s a partir de `total_size`, nenhuma velocidade antes de 1 s e formato do tempo restante |
| `internal/downloads/state_test.go` | Estados da fila de `docs/specs/downloads.md`: pedido repetido, interrompido ao fechar, tentar de novo, remover e limpar finalizados, temporários de downloads interrompidos; tentar de novo e remover dentro do próprio evento do estado final |
| `internal/downloads/hls_integration_test.go` | Download HLS de ponta a ponta pela fila e pelo gateway, com FFmpeg real e fixture fMP4 de 40 segmentos; opt-in com `ANIMECAOS_DOWNLOAD_TEST=1`, rodado no workflow de release com o FFmpeg empacotado |
| `internal/media/source.go` | De onde MPV e FFmpeg leem o vídeo: gateway ou, com `127.0.0.1` bloqueado, a própria fonte (`Open`, `Reachable`), com as opções de cada programa |
| `internal/media/gateway.go` | Proxy de streams, nova tentativa em falha passageira (`fetch`), bytes de vídeo recebidos por sessão (`Received`), cabeçalhos do provedor (incluindo User-Agent), ranges e rewrite de playlists HLS; `RegisterImage` recebe os cabeçalhos da origem das páginas de mangá; a playlist reescrita sai com `Content-Length`, porque o FFmpeg 9 acusa erro de E/S no fim de um download cuja playlist chegou em blocos |
| `internal/media/hls.go` | Reconhecimento e manipulação HLS |
| `internal/media/probe.go` | Leitura de codecs, dimensões, bitrate e duração com FFprobe opcional; configuração por `ANIMECAOS_FFPROBE_PATH` |
| `internal/media/probe_test.go` | Parser de saída do FFprobe e rejeição de mídia sem faixas de áudio/vídeo válidas |
| `internal/media/hls_test.go` | Diagnóstico claro de manifesto remoto ausente |
| `internal/media/archive.go` | Conteúdo compactado offline |
| `internal/media/gateway_test.go` | Cabeçalhos e resposta Range; playlist reescrita longa sai com `Content-Length` e sem chunked |
| `internal/player/player.go` | Processo MPV (argumentos em `mpvArgs`, com cache de rede limitado e `--hwdec=auto-safe`), JSON IPC, estado, sessão, posição, codecs e dimensões; tecla ligada com `keybind` (`BindKey`, mensagens por `OnMessage`), texto sobre o vídeo (`ShowText`) e `SeekTo`, só para o MPV da sessão; `worthPublishing` publica o estado quando outro campo muda ou quando muda o segundo inteiro da posição |
| `internal/player/ipc_windows.go`, `ipc_unix.go` | IPC por sistema operacional |
| `internal/player/player_test.go` | EOF natural, sessão, regra de 80% para episódio assistido e integração audiovisual opt-in (com a tecla ligada por `keybind` chegando ao app); argumentos do MPV; frequência de publicação do estado |
| `internal/player/keys_test.go` | Mensagem de tecla ligada chega ao app com a sessão; comandos de pular só vão para o MPV da sessão |
| `internal/player/offline_test.go` | Reprodução offline |
| `internal/platform/system.go` | Diretórios, busca de binário, abertura no sistema e segurança de caminhos; encaminha revelação de arquivo para o adaptador nativo; `StartupErrorPath` e `LaunchedByUpdaterEnv`, compartilhados pelo `main.go` e pelo helper |
| `internal/platform/dialog_windows.go`, `dialog_other.go` | `ShowError`: caixa de erro nativa do Windows, usada quando o app não abre e quando o helper não tem versão para reabrir; sem ação nas demais plataformas |
| `internal/platform/process_windows.go`, `process_unix.go` | `HideConsole` para subprocessos sem janela de console (janelas gráficas filhas continuam visíveis no Windows), espera pelo processo anterior na reinicialização e `IsolateProcessTree`/`KillProcessTree`, que encerram um subprocesso junto com os filhos (grupo de processos fora do Windows, `taskkill /T` no Windows) |
| `internal/platform/process_windows_test.go` | Confirma que `HideConsole` não passa estado `SW_HIDE` ao processo gráfico |
| `internal/platform/reveal_windows.go`, `reveal_other.go` | Abre ou reutiliza a pasta no gerenciador nativo; no Windows localiza e ativa a janela do Explorer |
| `internal/platform/window_position*.go` | Valida posição salva contra as áreas de trabalho dos monitores no Windows; teste da interseção da barra de título |
| `internal/platform/webview.go`, `webview_windows.go`, `webview_other.go` | Opções Wails do Windows para o WebView2 Evergreen do sistema: pasta do perfil explícita (a mesma das versões anteriores), mensagens em português dos diálogos de runtime ausente e descarte do perfil escrito por um runtime mais novo que o instalado |
| `internal/platform/webview_test.go`, `webview_windows_test.go` | Descarte e preservação do perfil por versão, perfil em uso, comparação de versões, mensagens traduzidas e `WebViewOptions` ignorando um runtime fixo ao lado do executável |
| `internal/platform/tray_windows.go`, `tray_other.go` | Menu de notificação Windows para abrir, minimizar, ocultar na bandeja, reiniciar e sair; implementação sem ação nas demais plataformas |
| `internal/platform/publish.go` | Publica um arquivo temporário sem substituir o destino: hard link e, onde ele não existe (Android, exFAT, FAT32), reserva do nome seguida de renomeação |
| `internal/platform/publish_test.go` | Não sobrescrever arquivo já existente, com e sem hard link |
| `internal/update/update.go` | Releases, checksum, staging, helper com diretório de trabalho fora da instalação, espera por processos do pacote logo antes da troca, substituição com cada renomeação conferida (`swapInstall`: `.previous-<data>`, `.failed-<data>` com `-2`, `-3` quando o nome existe, nova tentativa por até 10 s no Windows), limpeza do stage e abertura da versão nova com `ANIMECAOS_LAUNCHED_BY_UPDATER`; depois de uma falha, grava o erro e reabre a versão que ficou na pasta ou mostra a caixa de erro (`RunHelper`, `reportFailure`); progresso reportado uma vez por percentual e cópia do AppImage por streaming |
| `internal/update/attempt.go` | Registro da última instalação (`update-status.json`): versão, versão de origem, hora e erro do helper |
| `internal/update/parent_windows.go`, `parent_unix.go` | Espera do processo pai; no Windows, localização dos processos dentro da instalação, encerramento do WebView2 empacotado de instalações até a v3.1.x e erros de renomeação que um bloqueio curto causa (`transientRenameError`) |
| `internal/update/update_test.go`, `parent_windows_test.go` | Regras de versão, staging, atualização e espera/encerramento de processos do pacote no Windows, inclusive instalação sem `bin/webview2`; progresso por percentual e troca do AppImage; três falhas seguidas que mantêm a versão anterior, renomeação que falha ao pôr a nova no lugar, ao afastá-la e ao devolver a anterior, versão a reabrir, registro gravado antes da reabertura, caixa quando nada pode ser reaberto, log de abertura só da versão nova e nova tentativa de renomeação com arquivo bloqueado (Windows) |

## Legado

`Legacy/README.python.md` descreve o arquivo do produto antigo. `Legacy/` contém app Python, testes, recursos de distribuição e assets históricos. O changelog antigo está em `Legacy/CHANGELOG.python.md`. Não execute seus scripts para desenvolver ou distribuir o produto Go.

Para conferir a lista de arquivos após uma mudança, execute `rg --files internal frontend/src cmd deploy/go` na raiz. Este mapa enumera todos os arquivos de código vigentes dessa árvore; resultados novos devem ganhar descrição aqui.

## Artefatos locais e gerados

Pastas como `bin/`, `dist/`, `release/`, `installer/` e partes de `build/` podem conter executáveis, bibliotecas de terceiros, logs, stages ou pacotes produzidos durante desenvolvimento. Elas não substituem os fontes em `internal/`, `frontend/`, `cmd/` e `deploy/go/`. O conteúdo pode variar entre máquinas e não é enumerado arquivo a arquivo neste mapa. Confira `.gitignore` e o script de empacotamento antes de tratar um artefato local como parte do produto.

O arquivo local `frontend/package.json.md5` não está versionado e não tem consumidor encontrado no código atual; não é uma fonte de versão nem uma dependência do runtime.
