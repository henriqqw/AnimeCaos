# Arquitetura Android

**Estado:** em 25/12/2026 o APK release 3.1.0 tem host Kotlin, AAR Go, UI React, player ExoPlayer/Media3, mangás MangaDex, proxies de imagem, a aba **Catálogo** (índice online da AniList via `catalog.browse`) e **downloads offline de episódios**: o usuário baixa um episódio, uma temporada ou todos os episódios de um anime e assiste pelo cache Media3 sem internet. Na rodada de downloads passaram `tsc --noEmit`, Vitest 22/22, `go vet ./...`, `go test -count=1 ./...`, testes unitários Gradle 5/5, `lintRelease` (0 erros, 17 avisos), `gomobile bind`, `assembleRelease` (`BUILD SUCCESSFUL in 1m 22s`), `apksigner` v2, `zipalign` e `aapt2`; AAR com 20.764.301 bytes e APK final com 34.504.874 bytes (SHA-256 `DEFF20E5C47AF47C2B1E92717E0FB1F4021E219745C0BD148ABB9F531D8F7915`). A query de `catalog.browse` foi sondada live na AniList e os downloads foram cobertos por testes de fila/offline no Go e na UI. Em relato do usuário de 25/12/2026, o APK 3.0.2 foi instalado e usado em aparelho físico (abertura, Home/busca/detalhes, reprodução de vídeo, histórico/progresso e mangás) sem problemas relatados; o APK 3.1.0 com catálogo e downloads offline ainda não foi instalado nem exercitado em aparelho/emulador. Autoplay, fallback, troca de áudio/legenda, login real, atualização de versão e reprodução offline real não foram confirmados individualmente.

## Decisões

| Tema | Decisão | Evidência/estado |
|---|---|---|
| Host | Activity principal WebView + `PlayerActivity` (Media3) + `DownloadCoordinator`/`AnimeCaosDownloadService` + handlers de proxy de mangá | Compila em release; MainActivity foi validada no AVD API 36 em outubro; instalação, abertura, busca/detalhes, player e mangás confirmados em aparelho físico por relato do usuário em 25/12/2026; downloads offline compilam e têm testes de host/Go, mas ainda não foram exercitados em aparelho |
| Regras e serviços | Go exposto por AAR `gomobile bind` | Engine compõe health, settings, contas, descoberta, catálogo online (`catalog.browse`), pesquisa, detalhes, biblioteca, histórico com progresso, player (`prepare`/`plan`), downloads offline (`list`/`enqueue`/`remove`/`claim`/`update`/`sync`/`plan`), mangás e limpeza de cache; `CallHost` separa métodos exclusivos do host |
| Interface | React/TypeScript servido via WebViewAssetLoader e bridge de origem restrita | Seis abas inferiores Início/Catálogo/Busca/Mangás/Biblioteca/Ajustes, detalhes, player nativo e leitor vertical de mangá; `tsc` e 18 testes Vitest passaram; Home, busca, detalhes e mangás exercitados em aparelho (relato do usuário, APK 3.0.2); aba Catálogo ainda não exercitada em aparelho |
| Mídia | ExoPlayer/Media3 1.11.2 em Kotlin com HLS master, headers por fonte, fallback e cache de downloads; MPV/FFmpeg nativos não são usados pelo player | `PlayerActivity` compilado e integrado ao AAR; reprodução online confirmada em aparelho (relato do usuário, 25/12/2026); reprodução offline pelo cache Media3 tem testes Go/TS, mas não foi exercitada em aparelho; autoplay e fallback não confirmados individualmente |
| Banco | Mesmo esquema/regras, driver selecionado por build tag; Android com `mattn/go-sqlite3` + NDK | `store.OpenMobile` não importa dados legado; o AAR compila o driver; `history`, `history_meta`, `manga_history`, `cache`, `watchlist` e `downloads` ficam no SQLite privado. Os bytes baixados ficam no cache Media3 em `filesDir/downloads/cache` |
| Credenciais | Cofre Android cifrado com chave Keystore, solicitado pelo broker Go via evento nativo privado | Broker/AES-GCM/Keystore passou no AVD e `integrations.Accounts` foi composto com o broker no AAR; login real ainda não testado |
| Web dinâmico | WebView Android separada da UI, sem bridge | Desktop usa Selenium/Firefox/GeckoDriver e chromedp |
| Arquivos | Sandbox para dados + SAF para seleção/compartilhamento | Desktop usa paths e abertura de pasta |
| Identidade | `com.animecaos.mobile`; debug com sufixo `.debug` | Configuração Gradle criada e debug instalado |
| SDK | `compileSdk=36`, `targetSdk=36`, `minSdk=26` | APK debug ARM64/x86_64 compilado e instalado no AVD API 36; Moto g06 físico ainda não validado |
| Toolchain | Gradle 8.13, AGP 8.13.2, Kotlin 2.3.21, JDK 21; NDK r29 fixado no patch estável `29.0.14206865` | Seleção inicial usando matriz oficial; validar ao compilar o host e gomobile. SDK local já inclui JDK 21 Temurin 21.0.12. |
| ABIs | ARM64 para dispositivo, x86_64 para emulador | AAR e APK debug incluem ambas; page-size 16 KB segue sem validação |

AGP 8.13 documenta suporte até API 36.1 e requer Gradle 8.13/JDK 17; Kotlin 2.3.20–2.3.21 documenta compatibilidade com AGP até 9.0. Assim, o par estável fixado aqui fica dentro das faixas publicadas. Revalidar matriz oficial se os plugins forem atualizados. ([AGP 8.13](https://developer.android.com/build/releases/agp-8-13-0-release-notes), [compatibilidade Kotlin/Gradle](https://kotlinlang.org/docs/gradle-configure-project.html)).

`gomobile bind -target android` gera um AAR com stubs Java e bibliotecas nativas. O AAR não é por si só a aplicação Android e não comprova que os serviços do desktop sejam compiláveis no alvo. ([documentação gomobile](https://pkg.go.dev/golang.org/x/mobile/cmd/gomobile)).

## Composição alvo

```mermaid
flowchart LR
  UI[React / TypeScript existente] <-->|JSON versionado, origem local restrita| HOST[Kotlin Activity / WebView]
  HOST <-->|AAR, chamadas serializadas| CORE[Fachada Go mobile]
  CORE --> DOMAIN[domain e regras Go compartilhadas]
  CORE --> CATALOG[provedores e integrações Go]
  CORE --> STORE[SQLite selecionado para Android]
  CORE --> PORTS[interfaces player / mídia / browser / arquivos / cofre]
  HOST --> RESOLVER[WebView de resolução isolada]
  HOST --> MPV[libmpv nativa / Surface]
  HOST --> MEDIA3[MediaSession e serviço de reprodução]
  HOST --> SAF[Storage Access Framework]
  HOST --> KEYSTORE[Android Keystore]
```

Não inicializar Wails, `internal/platform` desktop, tray, dependências D-Bus/Win32 ou executáveis MPV/FFmpeg/FFprobe no core mobile. Manter a WebView de UI e a WebView usada para executar provedores em instâncias e políticas separadas.

## Contratos e ciclo de vida

- `mobile/specs/001-android-host-and-bridge.md` especifica envelopes, requisitos e critérios de teste do primeiro bridge.
- O bridge usa allowlist, versão, ID de operação, validação de tamanho/tipos, cancelamento e erros estruturados. Resultado e eventos trazem IDs/sequence para descartar callbacks antigos.
- Chamadas Go e I/O rodam em executor fora da main thread. Não bloquear WebView/JNI esperando callback que dependa da main thread.
- Activity e WebView podem recriar; engine, fila, banco e sessão devem pertencer ao ciclo de vida Android adequado. Reabrir a interface consulta snapshot atual.
- Páginas externas nunca recebem interfaces `JavascriptInterface`/WebMessageListener do bridge interno.
- Eventos `credentials.request` seguem pela fila Go→Application somente para alcançar o cofre nativo. O host os consome antes de notificar listeners da Activity/WebView. Apenas `CompleteCredentialRequest` conclui uma operação correlacionada; o dispatcher React não permite métodos de cofre.
- `system.browser.open` usa uma allowlist de três origens OAuth HTTPS, é consumido pelo `Application` e abre Custom Tabs. Os callbacks continuam nos listeners loopback existentes; após retorno aceito e perfil obtido, a página abre `animecaos://oauth/complete`, sem transportar código ou token.

## Player, histórico e mangás no Android (25/12/2026)

O player Android usa ExoPlayer/Media3 em `PlayerActivity`, não libmpv. O Go continua sendo a única fonte de resolução de stream: `player.prepare` consulta a fonte do episódio, aplica fallback por `Catalog.ResolveCandidates`, valida os streams com `media.Validate` mantendo o HLS master para ABR, ordena por áudio preferido e altura e emite `player.open` somente ao loop de eventos do host. O plano contém URLs assinadas e headers e fica em memória no host (`AnimeCaosApplication.activePlayerPlan`); o JS recebe apenas o ack (sessão, áudio, qualidade, fonte, posição inicial, se há próximo episódio). `player.plan` permite ao player pedir outro episódio ou tentar novamente. O progresso é gravado por `history.save` em `history` e `history_meta`; o host publica `history.changed` via `Engine.PublishEvent` na mesma fila sequenciada dos eventos Go.

Para manter a fronteira, `Engine.Call` (bridge da WebView) e `Engine.CallHost` (código Kotlin confiável) usam dispatchers separados. `player.plan`, `history.save` e `manga.page` existem só no dispatcher do host; `Engine.Call` os recusa com `method_not_allowed`.

Mangás usam o serviço `internal/manga` compartilhado. A WebView só conhece URLs da própria origem (`https://appassets.androidplatform.net/manga/<capítulo>/<índice>` e `/mangacover/<url em base64url>`). `MangaAssetHandler` chama `manga.page` no host, baixa a imagem com os headers/User-Agent exigidos e devolve o stream ao WebView; `MangaCoverHandler` aceita somente `https://uploads.mangadex.org/...`. O progresso fica em `manga_history` e é retomado pela página salva.

O manifesto permite tráfego cleartext (`usesCleartextTraffic=true`) porque parte das fontes de vídeo ainda serve HTTP; a WebView continua restrita à origem `https://appassets.androidplatform.net` e à CSP local.

## Catálogo online no Android (25/12/2026)

A aba **Catálogo** (`mobile/frontend/src/CatalogView.tsx`) consulta `catalog.browse` no bridge para navegar o índice de animes da AniList (`type: ANIME`, `isAdult: false`), com 30 títulos por página, busca por texto, ordenação (`az`, `relevance`, `popular`, `score`, `newest`, `trending`) e filtros allowlisted de formato, status, ano e gênero. O Go (`mobile/core/catalog_browse.go`) usa o mesmo `integrations.Metadata.Query`/cliente da descoberta, aplica cache SQLite privado de 30 min com stale de 7 dias, timeout de 35 s e valida os argumentos. `catalog.browse` fica na allowlist compartilhada dos dispatchers `Call` e `CallHost`.

A AniList limita a consulta a 5.000 entradas: com 30 itens por página, a página 166 (4.980 entradas) é a última aceita e a 167 responde HTTP 400, embora a 166 ainda venha com `hasNextPage=true`. O Go força `hasNext=false` na página 166 e em página vazia, e a UI avisa o limite sugerindo filtros mais específicos. Com texto de busca, a ordenação A–Z é promovida a `relevance` (`SEARCH_MATCH`) porque a AniList ignorou o termo ao ordenar por `TITLE_ROMAJI` na sondagem live; sem texto, `relevance` cai para A–Z.

O catálogo é online e paginado, não uma lista completa embutida no APK. Quando a carga de uma página falha (inclusive a página seguinte com o sentinela visível), a UI mantém o erro no banner e não recria o `IntersectionObserver` até uma ação explícita (“Tentar novamente” ou “Carregar mais títulos”), evitando retentativas automáticas em ciclo. Os cards são `domain.Anime` com `provider:"anilist"`; ao tocar, a UI reutiliza `openDetails` → `catalog.details`, que resolve o título nos provedores de vídeo sob demanda. Se nenhum provedor tiver correspondência, o detalhe existente mostra o erro/retry; disponibilidade, áudio e legenda não são pré-calculados na listagem.

## Downloads offline no Android (25/12/2026)

O usuário pode baixar um episódio, a temporada selecionada ou todos os episódios de um anime nos detalhes e acompanhar a fila em **Biblioteca → Downloads**. O Go é dono dos registros e da fila lógica; o host Kotlin é dono da resolução das URLs assinadas, dos bytes no cache Media3 e do serviço em primeiro plano. URLs assinadas e headers de fonte nunca passam pela bridge da WebView.

- **Go (`mobile/core/downloads.go`):** registros no bucket SQLite `downloads` com chave `provider:episodeID`, status `queued`, `starting`, `downloading`, `completed` e `failed`, áudio normalizado (`legendado`/`dublado`) e erro limitado a 320 caracteres. `download.list`, `download.enqueue` (até 500 episódios por chamada; retry de `failed`, ignora `completed`/ativos) e `download.remove` estão na allowlist compartilhada. `download.claim`, `download.update`, `download.sync` e `download.plan` são exclusivos de `CallHost`. A fila mantém um download ativo por vez; `download.claim` devolve vazio enquanto existe registro `starting`/`downloading` e escolhe o pedido mais antigo, preservando a ordem de temporada/episódio quando vários episódios foram enfileirados no mesmo segundo. `download.remove` apaga o registro e emite `download.cancel`; `download.enqueue`/`claim`/`update`/`remove`/`sync` emitem `download.changed`.
- **Reconciliação a frio:** no início do Engine o host lê o `DefaultDownloadIndex` nativo e envia `download.sync`. Registro `completed` ausente no índice nativo vira `failed` com `"arquivo baixado não encontrado no aparelho"` e exige retry explícito; `starting`/`downloading` ausentes voltam para `queued`; estados nativos conhecidos atualizam o registro Go.
- **Plano offline:** `player.prepare` e `player.plan` preferem um download `completed` cujo áudio case com o pedido, sem consultar o catálogo online. O plano `player.open` leva `offline:true` e `downloadKey`, sem `sources`; o ack ao JS leva `offline` e `downloadKey`, sem URLs. Se o áudio pedido não for o baixado, o Go tenta o caminho online. O `nextEpisode` offline é o próximo episódio concluído do mesmo anime e do mesmo áudio; o autoplay continua usando `player.plan`. A retomada usa o mesmo `history_meta` do player online.
- **Kotlin (`DownloadStore.kt`, `DownloadCoordinator.kt`, `AnimeCaosDownloadService.kt`):** `DownloadStore` é singleton do processo e cria um `SimpleCache` sem evicção em `filesDir/downloads/cache`, `DefaultDownloadIndex`, `DownloadManager` com `maxParallelDownloads(1)`, `minRetryCount(3)` e `resumeDownloads()`. `AnimeDownloaderFactory` reconstrói o `DefaultHttpDataSource.Factory` (User-Agent, headers, timeouts, redirects) a partir do JSON `{"headers":{...}}` guardado em `DownloadRequest.data` e escolhe `HlsDownloader.Factory` ou `ProgressiveDownloader`. O `DownloadCoordinator` escuta `download.request`/`download.cancel`, chama `download.claim` → `download.plan`, prepara a mídia com `DownloadHelper.Factory` e envia o pedido ao `DownloadService`; o listener do `DownloadManager` atualiza o Go com throttle de ~1 s/1% e dispara o próximo claim após conclusão ou falha. Cancelamento durante `download.plan`/preparo é lembrado em `pendingCancels` para não adicionar um pedido depois que o registro Go foi apagado. O `download.changed` não dispara novo pump, evitando laço.
- **Serviço e permissões:** `AnimeCaosDownloadService` é um `DownloadService` Media3 em primeiro plano do tipo `dataSync` com canal e notificação de progresso. O manifesto declara `FOREGROUND_SERVICE`, `FOREGROUND_SERVICE_DATA_SYNC` e `POST_NOTIFICATIONS`; o app não pede `POST_NOTIFICATIONS` em runtime, então em Android 13+ a notificação pode ficar oculta se a permissão não tiver sido concedida, sem impedir o serviço.
- **Player offline (`PlayerActivity.kt`):** para plano `offline`, exige um `Download` nativo em `STATE_COMPLETED`, monta `CacheDataSource.Factory` somente leitura (`setCacheWriteDataSinkFactory(null)`) com upstream `OfflineOnlyDataSource` que sempre lança `IOException`, e cria a `MediaSource` com `DownloadHelper.createMediaSource`. Assim a reprodução não cai silenciosamente na rede; cache ausente ou incompleto mostra erro local com retry. `MainActivity` usa `AnimeCaos` também nos textos do splash.
- **Pausa ao sair do app (`PlayerActivity.kt`):** o player não tem serviço nem notificação de mídia em primeiro plano, então `onPause` e `onStop` chamam `pausePlayback()` (que pausa o ExoPlayer se `playWhenReady` ou `isPlaying`) antes de salvar o progresso. A flag `foreground` só permite `playWhenReady = true` ao preparar uma fonte com a Activity visível; ao retornar ao app o vídeo continua pausado até o usuário mandar reproduzir.
- **Interface:** `types.ts` ganhou `DownloadStatus`, `DownloadItem` e `offline`/`downloadKey` no ack; `ui.tsx` ganhou o ícone `download`. Cada episódio nos detalhes tem botão de baixar/cancelar/remover/tentar novamente com status e progresso; o toolbar oferece "Baixar todos" e, com múltiplas temporadas, "Baixar temporada X". A aba Downloads lista os registros, toca episódios concluídos com o áudio original do download, repete `failed` no áudio original e remove/cancela itens. Eventos `download.changed` recarregam `download.list`.
- **Limites atuais:** a preferência de concorrência de downloads ainda não altera o limite de um download ativo; o áudio é fixado pelas configurações no momento de enfileirar; não há escolha de diretório/SAF, cota, limpeza automática, pausa/retomada em massa ou reprodução offline de mangá/CBZ. `system.clearCache` continua limpando o cache de catálogo, não os downloads. O Android 15/16 impõe limite de execução de serviços `dataSync` e restrições para iniciar primeiro plano em segundo plano, então temporadas muito grandes precisam ser validadas em aparelho. A validação desta rodada cobre Go, UI e compilação/lint; falta exercitar download real e modo avião em aparelho/emulador.

## Voltar do Android e telas cheias (26/12/2026)

Os detalhes de anime (`App.tsx`), os detalhes de mangá e o leitor (`MangaView.tsx`/`MangaReader.tsx`) são overlays de tela cheia. Para que o botão Voltar do Android feche o overlay em vez de sair do app, `frontend/src/overlayHistory.ts` empilha uma entrada no histórico da WebView (`history.pushState` com a chave privada `__animecaosOverlay`) ao abrir cada overlay e registra `popstate` para fechar o overlay correspondente. Os botões “Voltar” da interface chamam `popOverlay`, que usa `history.back()` quando a chave está na entrada atual e fecha diretamente como fallback. `MainActivity.kt` mantém o `OnBackPressedCallback` que chama `webView.goBack()` quando `canGoBack()` é verdadeiro (voltando do leitor para os detalhes do mangá, daí para a lista, ou dos detalhes de anime para a aba) e só delega ao back padrão do sistema na raiz. O histórico é do documento local `https://appassets.androidplatform.net/assets/index.html`; a navegação entre overlays não recarrega a página.

## Preferências Android atualmente ligadas

`settings.get/save` reaproveita o DTO Go de `domain.Settings`, mantendo regras e persistência no core. O core força `DownloadsDir` para a pasta privada do aplicativo e zera caminho de executável e geometria de janela. A UI grava tema, escala, áudio preferido, concorrência e autoplay numa fila serial; erro oferece nova tentativa. Tema `system` acompanha `prefers-color-scheme`. O seletor de pasta SAF, escolha de player, Discord, diagnóstico completo e limpeza de cache ainda não estão disponíveis; a lista de capacidades não deve sugerir esses comportamentos antes de haver adaptador.

Credenciais usam `mobile/core/credentials.Broker` como implementação de `securestore.Store`; o armazenamento Android grava ciphertext AES-GCM em `noBackupFilesDir` e guarda a chave AES no Android Keystore. `integrations.Accounts` usa o broker, enquanto a abertura de navegador é injetada pelo host. Contas AniList/Discord têm ações iniciais; teste de fixture não equivale a login validado. MyAnimeList segue bloqueado até existir configuração segura fornecida pelo usuário; nenhum Client Secret é embutido.

## Adaptação progressiva

`internal/app.New` atualmente constrói todos os backends concretamente. Não é possível declarar esse serviço mobile por simples cross-compile. Extrair composição e portas gradualmente, sem alterar regras desktop, começando por player, operações de mídia, store/driver, secure store, resolução dinâmica, arquivos, OAuth e atualização. Cada extração exige testes de regressão da raiz e atualização das matrizes desktop.

O primeiro core AAR pode provar a fronteira de transporte. Só se chamará paridade de um fluxo depois que a implementação Go real desse fluxo for ligada ao mesmo domínio desktop e passar testes; métodos ainda não ligados devem retornar erro tipado de indisponibilidade e a matriz deve marcá-los como não implementados.
