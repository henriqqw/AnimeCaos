# Arquitetura Android

**Estado:** em 25/12/2026 o APK release 3.1.0 adiciona a aba **Catálogo** (índice online da AniList com busca, filtros e paginação via `catalog.browse`) ao app que já tinha host Kotlin, AAR Go, UI React reescrita, player ExoPlayer/Media3, mangás MangaDex e proxies de imagem. Na rodada 3.1.0 passaram `tsc`, Vitest 18/18, `go vet`, `go test -count=1 ./...`, testes unitários Gradle 5/5, `lintRelease` (0 erros, 17 avisos), AAR, `assembleRelease`, `apksigner`, `zipalign` e `aapt2`; a query do catálogo foi sondada live na AniList. Em relato do usuário de 25/12/2026, o APK 3.0.2 foi instalado e usado em aparelho físico (abertura, Home/busca/detalhes, reprodução de vídeo, histórico/progresso e mangás) sem problemas relatados; o APK 3.1.0 ainda não foi instalado nem exercitado em aparelho/emulador. Autoplay, fallback, troca de áudio/legenda, login real e atualização de versão não foram confirmados individualmente.

## Decisões

| Tema | Decisão | Evidência/estado |
|---|---|---|
| Host | Activity principal WebView + `PlayerActivity` (Media3) + handlers de proxy de mangá | Compila em release; MainActivity foi validada no AVD API 36 em outubro; instalação, abertura, busca/detalhes, player e mangás confirmados em aparelho físico por relato do usuário em 25/12/2026 |
| Regras e serviços | Go exposto por AAR `gomobile bind` | Engine compõe health, settings, contas, descoberta, catálogo online (`catalog.browse`), pesquisa, detalhes, biblioteca, histórico com progresso, player (`prepare`/`plan`), mangás e limpeza de cache; `CallHost` separa métodos exclusivos do host |
| Interface | React/TypeScript servido via WebViewAssetLoader e bridge de origem restrita | Seis abas inferiores Início/Catálogo/Busca/Mangás/Biblioteca/Ajustes, detalhes, player nativo e leitor vertical de mangá; `tsc` e 18 testes Vitest passaram; Home, busca, detalhes e mangás exercitados em aparelho (relato do usuário, APK 3.0.2); aba Catálogo ainda não exercitada em aparelho |
| Mídia | ExoPlayer/Media3 1.11.2 em Kotlin com HLS master, headers por fonte e fallback; MPV/FFmpeg nativos não são usados pelo player | `PlayerActivity` compilado e integrado ao AAR; reprodução de vídeo confirmada em aparelho (relato do usuário, 25/12/2026); autoplay e fallback não confirmados individualmente |
| Banco | Mesmo esquema/regras, driver selecionado por build tag; Android com `mattn/go-sqlite3` + NDK | `store.OpenMobile` não importa dados legado; o AAR compila o driver; `history`, `history_meta`, `manga_history`, `cache` e `watchlist` ficam no SQLite privado |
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

O catálogo é online e paginado, não uma lista completa embutida no APK. Os cards são `domain.Anime` com `provider:"anilist"`; ao tocar, a UI reutiliza `openDetails` → `catalog.details`, que resolve o título nos provedores de vídeo sob demanda. Se nenhum provedor tiver correspondência, o detalhe existente mostra o erro/retry; disponibilidade, áudio e legenda não são pré-calculados na listagem.

## Preferências Android atualmente ligadas

`settings.get/save` reaproveita o DTO Go de `domain.Settings`, mantendo regras e persistência no core. O core força `DownloadsDir` para a pasta privada do aplicativo e zera caminho de executável e geometria de janela. A UI grava tema, escala, áudio preferido, concorrência e autoplay numa fila serial; erro oferece nova tentativa. Tema `system` acompanha `prefers-color-scheme`. O seletor de pasta SAF, escolha de player, Discord, diagnóstico completo e limpeza de cache ainda não estão disponíveis; a lista de capacidades não deve sugerir esses comportamentos antes de haver adaptador.

Credenciais usam `mobile/core/credentials.Broker` como implementação de `securestore.Store`; o armazenamento Android grava ciphertext AES-GCM em `noBackupFilesDir` e guarda a chave AES no Android Keystore. `integrations.Accounts` usa o broker, enquanto a abertura de navegador é injetada pelo host. Contas AniList/Discord têm ações iniciais; teste de fixture não equivale a login validado. MyAnimeList segue bloqueado até existir configuração segura fornecida pelo usuário; nenhum Client Secret é embutido.

## Adaptação progressiva

`internal/app.New` atualmente constrói todos os backends concretamente. Não é possível declarar esse serviço mobile por simples cross-compile. Extrair composição e portas gradualmente, sem alterar regras desktop, começando por player, operações de mídia, store/driver, secure store, resolução dinâmica, arquivos, OAuth e atualização. Cada extração exige testes de regressão da raiz e atualização das matrizes desktop.

O primeiro core AAR pode provar a fronteira de transporte. Só se chamará paridade de um fluxo depois que a implementação Go real desse fluxo for ligada ao mesmo domínio desktop e passar testes; métodos ainda não ligados devem retornar erro tipado de indisponibilidade e a matriz deve marcá-los como não implementados.
