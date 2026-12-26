# Estado persistente da execução Android

Atualizado em 25/12/2026. Este documento registra somente observações desta execução; histórico antigo do desktop não conta como validação mobile.

## Marco do port 3.1.0 — catálogo online AniList (25/12/2026)

- **Pedido:** o usuário pediu "a lista completa de todos os animes do mundo e dos q tem no app" e escolheu, entre as opções apresentadas, **"Catálogo online no app (Recomendado)"**: uma aba que navega o catálogo online da AniList, abre detalhes e verifica a fonte disponível ao tocar em assistir. "Todos os animes do mundo" não é uma lista fechada nem embutível no APK: a AniList cobre dezenas de milhares de títulos, mas limita cada consulta a 5.000 entradas, e os provedores de vídeo só são consultados sob demanda.
- **Go (`mobile/core`):** novo `catalog_browse.go` registra `catalog.browse` na allowlist compartilhada (`Call` da WebView e `CallHost`). Recebe `query?`, `page` (1–166), `sort` (`az`, `relevance`, `popular`, `score`, `newest`, `trending`), `format` (`TV`, `TV_SHORT`, `MOVIE`, `OVA`, `ONA`, `SPECIAL`, `MUSIC`), `status` (`FINISHED`, `RELEASING`, `NOT_YET_RELEASED`, `CANCELLED`, `HIATUS`), `year` (1917–ano atual+2) e `genre` (18 gêneros allowlisted); usa `integrations.Metadata.Query` com a query GraphQL `Page(page,perPage,pageInfo){media(type:ANIME,isAdult:false,...)}`, 30 itens por página, cache SQLite `catalog:browse:v1:...` de 30 min (stale 7 dias), timeout de 35 s, erros `invalid_arguments`/`cancelled`/`catalog_timeout`/`catalog_unavailable` e mapeia `catalogBrowseMedia` para `domain.Anime` (`provider:"anilist"`, ID/AniListID/MALID, títulos e sinônimos sem duplicatas, descrição sem HTML, capa `extraLarge`/`large`, banner, nota/10, ano, formato, status em português, episódios, URL AniList). `query` com `sort=az` é promovida a `relevance` (`SEARCH_MATCH`) porque a AniList ignorou a busca com `TITLE_ROMAJI` na sondagem; sem `query`, `relevance` cai para `az`. `hasNext` é forçado a `false` na página 166 ou quando a página vem vazia, porque a AniList sinaliza `hasNextPage=true` na página 166 (4.980 itens) e rejeita a 167 com HTTP 400 (limite de 5.000 entradas).
- **Frontend (`mobile/frontend`):** `types.ts` ganhou `Tab` `"catalog"`, `CatalogPage` e ícone `grid`; `App.tsx` passou a seis abas (Início, Catálogo, Busca, Mangás, Biblioteca, Ajustes) e abriu `CatalogView` no mesmo `openDetails`; `CatalogView.tsx` é autocontido (`active`, `onSelect`) com busca por título, chips de ordenação/formato (A–Z oculto com busca ativa, Relevância só com busca), selects de status/ano/gênero, "Limpar filtros", grade de pôsteres, rolagem infinita via `IntersectionObserver` com botão reserva "Carregar mais títulos", aviso do limite de 5.000 da AniList, estados loading/erro-append/erro/retry/vazio e descarte de resposta antiga. `style.css` ajustou `.tab-bar`/`.tab-button` para seis abas e adicionou estilos de filtros; `App.tsx` exibe versão 3.1.0 em Ajustes.
- **Build e versão:** `versionCode 3`, `versionName 3.1.0`. AAR ARM64/x86_64 regenerado (20.717.022 bytes). Após a renomeação do app para **Anime Caos Edition Mobile** (label, `<title>`, marca no topo, mensagens de inicialização e Ajustes; IDs e certificado mantidos), o release foi reconstruído: assinado em v2 com o mesmo certificado `CN=AnimeCaos Mobile` (SHA-256 `1d1bf7057427174492552c7feb672aad0a7fe3175cb6bcdf2b564c82b890d73a`), 34.404.298 bytes, SHA-256 `0931A189EBFECBE1636AA6AEEC79F7763457DDE2F795B9C07098052D7407283A`, em `mobile/artifacts/AnimeCaosEditionMobile-3.1.0.apk` e na raiz (`AnimeCaosEditionMobile-3.1.0.apk`).
- **Fora do código:** a sondagem live da AniList foi feita por programa Go temporário fora do app/módulo, com a mesma query; não validou o Engine no aparelho. Não houve instalação/execução do APK 3.1.0 em aparelho físico nem emulador nesta rodada. Login real, autoplay, fallback, atualização de versão e demais itens não confirmados do 3.0.2 continuam pendentes.

### Comandos e resultados desta rodada (3.1.0)

| Comando | Resultado |
|---|---|
| `mobile/frontend`: `tsc --noEmit`; `vitest run` | `tsc` exit 0; Vitest 2 arquivos, 18 testes (13 de `App.test.tsx` + 5 de `bridge`). |
| `mobile/core`: `go vet ./...`; `go test -count=1 ./...` | Passaram nos quatro pacotes; inclui `catalog_browse_test.go` (3 testes novos) e os testes existentes. |
| `gomobile bind -target 'android/arm64,android/amd64' -androidapi 26 -javapkg com.animecaos.mobile.bindings -o '..\android\app\libs\animecaos.aar' .` | Exit 0; AAR com 20.717.022 bytes. |
| `gradlew :app:assembleRelease :app:testDebugUnitTest :app:lintRelease --no-daemon` via `subst X:` com `ANIMECAOS_KEYSTORE_PROPERTIES='C:\Users\SnyX\.animecaos\android-release\keystore.properties'` | `BUILD SUCCESSFUL in 2m 8s`; testes unitários 5/5; `lintRelease` com 0 erros e 17 avisos; `app-release.apk` com 34.404.194 bytes e SHA-256 `35DF07E635ADB7A45CB65165CF9854A382E8B0DA955F05A6E4B9939FB4A0522B` (build antes da renomeação). |
| Novo `gradlew :app:assembleRelease :app:testDebugUnitTest :app:lintRelease --no-daemon` após a renomeação | `BUILD SUCCESSFUL in 1m 8s`; Vite gerou o bundle com o nome Anime Caos Edition Mobile; testes unitários 5/5; `lintRelease` com 0 erros e 17 avisos; `app-release.apk` com 34.404.298 bytes e SHA-256 `0931A189EBFECBE1636AA6AEEC79F7763457DDE2F795B9C07098052D7407283A`. |
| `apksigner verify --verbose --print-certs`, `zipalign -c -P 16 -v 4`, `aapt2 dump badging` no release final | `Verifies`; v2 `true`; 1 signer `CN=AnimeCaos Mobile, ...` (SHA-256 `1d1bf7057427174492552c7feb672aad0a7fe3175cb6bcdf2b564c82b890d73a`); `Verification successful`; package `com.animecaos.mobile`, versionCode 3, versionName 3.1.0, minSdk 26, targetSdk 36, `arm64-v8a`/`x86_64`, label `Anime Caos Edition Mobile`. |
| Sondagem direta `graphql.anilist.co` (Go, fora do app, mesma query) | `one piece` p1 `SEARCH_MATCH`: 30 itens, `total=5000`, `lastPage=166`, primeiro `ONE PIECE`; `search=one piece` com `TITLE_ROMAJI` retornou `HUNGRY DAYS: Aoharu ka yo.` primeiro (busca ignorada); p166: 30 itens, `hasNext=true`; p167: HTTP 400 `Page depth exceeds maximum allowed for API requests (5000 entries)`; `TV`+`seasonYear=2020`: 30 itens, primeiro `Jujutsu Kaisen`; p11: 0 itens, `total=300`; `seasonYear=2026`: 30 itens; `Action`: 30 itens, primeiro `.hack//G.U. Trilogy`; busca `one piece` p3/p10: 0 itens, `total` 60/270. |
| Cópia do release para entrega | `mobile/artifacts/AnimeCaosEditionMobile-3.1.0.apk` e `AnimeCaosEditionMobile-3.1.0.apk` na raiz, 34.404.298 bytes, SHA-256 `0931A189EBFECBE1636AA6AEEC79F7763457DDE2F795B9C07098052D7407283A`. `AnimeCaos-3.1.0.apk` foi removido da raiz e de `mobile/artifacts/`. |
| Runtime em aparelho/emulador (3.1.0) | Não executado nesta rodada; sem dispositivo ADB e sem hipervisor na máquina. O relato do usuário cobre o 3.0.2 (instalação, abertura, Home/busca/detalhes, reprodução, histórico/progresso e mangás). |

O `catalog.browse` foi verificado por testes de fixture/cache e por sondagem direta da AniList; a aba Catálogo do APK 3.1.0 ainda precisa ser exercitada em aparelho para confirmar rolagem infinita, filtros e a abertura de detalhes/player na prática. Detalhes em [`TESTING.md`](TESTING.md).

## Marco do port 3.0.2 — player, mangás e interface (25/12/2026)

- **Origem:** o usuário anexou o pacote desktop AnimeCaos 3.0.2 (`C:\Users\SnyX\AppData\Local\Programs\AnimeCaos\AnimeCaos.exe`, `release-manifest.json` 3.0.2) e pediu um APK Android funcional. A base foi o ZIP da branch oficial `android-mobile`, copiado para o workspace; nesta máquina o workspace não tem `.git`, então não houve commit, branch nem push.
- **Ambiente portátil** em `C:\Users\SnyX\AppData\Local\Temp\opencode\tools`: Go 1.26.12, Node v24.24.0, Temurin JDK 21.0.13.1+2. SDK em `...\opencode\android-sdk`: platform-tools 37.0.3, platforms/android-36, build-tools 35.0.0 e 36.1.0, NDK 29.0.14206865, emulator 37.3.10 e system-image `android-34/default/x86_64`. Caches em `...\opencode\gradle-home`, `gocache` e `gopath` (com `gomobile`). `android.overridePathCheck=true` foi necessário em `mobile/android/gradle.properties` pelo caminho com “ã”.
- **Player:** `PlayerActivity.kt` (ExoPlayer/Media3 1.11.2) com headers por fonte, HLS master para ABR, fallback entre fontes via `player.plan`, retomada, gravação de progresso a cada 10 s e em `onPause`/`onStop`/`onDestroy`, conclusão em `STATE_ENDED` e autoplay do próximo episódio. O plano com URLs assinadas fica em memória em `AnimeCaosApplication.activePlayerPlan` e nunca passa por `Intent` nem pelo JS; `player.prepare` devolve só o ack.
- **Core Go:** `playback.go` (`history.save`, `player.prepare`, `player.plan`, `system.clearCache`), `manga_mobile.go` (`manga.discover/search/category/chapters/pages/page/progress.get/progress.save`) e `engine.go` com dois dispatchers: `Call` (WebView, 64 KB) e `CallHost` (host confiável, 256 KB). `history.save`, `player.plan` e `manga.page` são exclusivos de `CallHost`; `Engine.Call` os recusa com `method_not_allowed`. `PublishEvent` aceita só `history.changed`, `player.closed` e `player.state`. `history.get` devolve `duration`, `completed` e `progress` via `history_meta`.
- **Mangá no Android:** páginas servidas pelo proxy `/manga/<chapterId>/<índice>` e capas `uploads.mangadex.org` por `/mangacover/<url em base64url>` no `WebViewAssetLoader` (origem `https://appassets.androidplatform.net`). `MangaAssetHandler` chama `manga.page` no host e baixa a imagem com o User-Agent `AnimeCaos (+https://github.com/henriqqw/AnimeCaos)`; `MangaCoverHandler` rejeita qualquer host que não seja `uploads.mangadex.org`.
- **Frontend:** `App.tsx`, `style.css`, `ui.tsx`, `types.ts`, `MangaView.tsx` e `MangaReader.tsx` reescritos: abas Início/Busca/Mangás/Biblioteca/Ajustes, destaque e prateleiras, busca paginada, detalhes com temporadas/episódios em blocos, player via `player.prepare`, Biblioteca com Minha Lista/Histórico/Mangás, leitor vertical com retomada e salvamento de página, ajustes de tema/escala/áudio/autoplay/contas/cache. A marca `.brand-mark` continua no cabeçalho para o gate de renderização.
- **Build e versão:** `versionCode 2`, `versionName 3.0.2`, app Android com `usesCleartextTraffic="true"` para fontes HTTP. `build.gradle.kts` assina `release` quando `ANIMECAOS_KEYSTORE_PROPERTIES` aponta para um properties de keystore (ou existe `mobile/android/keystore.properties`, ignorado pelo novo `mobile/android/.gitignore`); sem isso o release fica sem assinatura.
- **Chave release:** gerada fora do repositório em `C:\Users\SnyX\.animecaos\android-release\` (`animecaos-release.jks`, alias `animecaos`, RSA 4096, 10000 dias; `keystore.properties` com permissão só para `SNYX-PC\SnyX`). A senha não é registrada aqui. Perder essa chave impede atualizar o app instalado com a mesma assinatura.

### Comandos e resultados desta rodada

| Comando | Resultado |
|---|---|
| `mobile/frontend`: `tsc --noEmit`; `vitest run` | `tsc` exit 0; Vitest 2 arquivos, 16 testes (11 de `App.test.tsx` + 5 de `bridge`). |
| `mobile/core`: `go vet ./...`; `go test -count=1 ./...` | Passaram; `ok` em `mobile` (inclui `host_methods_test.go`), `mobile/bridge`, `mobile/credentials`, `mobile/nativeactions`. |
| `gomobile bind -target 'android/arm64,android/amd64' -androidapi 26 -javapkg com.animecaos.mobile.bindings -o '..\android\app\libs\animecaos.aar' .` | Exit 0; AAR com 20.695.983 bytes. |
| `gradlew :app:assembleRelease --no-daemon` com `ANIMECAOS_KEYSTORE_PROPERTIES='C:\Users\SnyX\.animecaos\android-release\keystore.properties'` | `BUILD SUCCESSFUL in 1m 17s`; `app-release.apk` com 34.364.022 bytes, SHA-256 `1632C3B4A3D4D8A7D0ECD3FC890D7807A16BC4CDC4C75237CA5A6473956B41BE`. |
| `apksigner verify --verbose --print-certs`, `zipalign -c -P 16 -v 4`, `aapt2 dump badging` no release | `Verifies`; v2 `true`; 1 signer `CN=AnimeCaos Mobile, ...` (certificado SHA-256 `1d1bf7057427174492552c7feb672aad0a7fe3175cb6bcdf2b564c82b890d73a`); `Verification successful`; package `com.animecaos.mobile`, versionCode 2, versionName 3.0.2, minSdk 26, targetSdk 36, `arm64-v8a`/`x86_64`, label `AnimeCaos`. |
| `gradlew :app:testDebugUnitTest :app:lintRelease --no-daemon` via `subst X:` para o workspace | Exit 0; 5/5 testes unitários (`LocalBridgePolicyTest` 2, `OAuthUrlPolicyTest` 1, `StartupReadinessTest` 2); lint release com 0 erros e 17 avisos. A primeira tentativa pelo caminho com “ã” falhou no worker JUnit com `ClassNotFoundException`; contornado com a unidade temporária. |
| Cópia do release para entrega | `mobile/artifacts/AnimeCaos-3.0.2.apk`, 34.364.022 bytes, mesmo SHA-256. |
| Sondagem de rede (mesma sessão, `ANIMECAOS_LIVE_PROBE=1`) | AnimeFire (HLS), Otakulogia (MP4) e AnimesFHD (HLS/MP4) com stream validado; SushiAnimes 404; OnlineCC cai no fallback de navegador (falha no Android). MangaDex: descoberta, capítulos, páginas e capa (PNG 200 com o User-Agent do projeto). `TestLiveProbe` só roda com `ANIMECAOS_LIVE_PROBE=1`. |
| Emulador (sem runtime nesta máquina) | `adb devices` vazio; sem hipervisor (`HypervisorPresent False`, WHPX/Hyper-V desativados, sem AEHD no SDK e downloads 404). O AVD `AnimeCaos_API34` (480×854@240) em TCG com `-accel off`/`ANDROID_I_WANT_MY_TCG=yes` ficou `offline` com ~0,5 s de CPU em 5 min; processos encerrados. O aparelho físico foi validado por relato do usuário (linha anterior). |

O player, os proxies de mangá e a interface foram verificados por compilação, testes de unidade/fixtures e sondagem de rede. A execução em Android foi confirmada depois por relato do usuário em aparelho físico: instalação/abertura, Home/busca/detalhes, reprodução de vídeo, histórico/progresso salvo e mangás funcionaram sem problemas relatados. Modelo, versão do Android e fluxos não citados (login real, autoplay, fallback, atualização de versão) não foram confirmados individualmente. Detalhes e limitações em [`TESTING.md`](TESTING.md) e [`CODE_REVIEW.md`](CODE_REVIEW.md).

## Marco de outubro/2026 (histórico, anterior ao port 3.0.2)

> Registro das rodadas até 26/10/2026; o player previsto era MPV+FFmpeg e o APK era debug. O estado vigente é o marco 3.0.2 acima.

- Branch ativa: `android-mobile`, que contém a `dev` mais `mobile/`. Até 05/12/2026 o trabalho ficava na `codex/android-mobile`, criada a partir de `main` em 23/10/2026; o código desta área só foi commitado na reorganização de 05/12/2026. Fluxo em `../../CONTRIBUTING.md`.
- Etapa de trabalho atual: 3 — a UI das etapas 5–9 segue parcial. A lock declara FFmpeg LGPL-3-or-later (mbedTLS 3 exige `--enable-version3`, com GPL/nonfree desativados). O container usa Meson 1.11.0 fixado por wheel/SHA-256, pois Fontconfig 2.18.3 requer essa versão mínima. A normalização resolve CRLF em metadados FFmpeg, Unicode e Autotools; a última compilação cruzou FFmpeg/FriBidi/HarfBuzz/FreeType/libunibreak e mostrou `RELEASEVERSION` CRLF no libass. A suíte nativa está em 24/24, e esse metadado agora é coberto pelo teste existente. Ainda não há biblioteca final validada.
- Em 26/10, a janela cinza/preta entre o splash do sistema e o React foi reproduzida no AVD. AndroidX SplashScreen 1.2.0 agora permanece até a UI React estar pronta; o overlay da WebView aguarda o primeiro quadro e apresenta retry para falha local. `build-debug.ps1` passou (Vitest 22/22, AAR, unit tests, lint e assemble); os seis testes instrumentados passaram. Instalação fria no AVD API36 mostrou a marca em 1–2 s e a interface carregando aos 3 s. APK debug, não release, SHA-256 `31CD453E24F5B8A01396D088BA4B3A8124CA96476B1A3F414B740830B0A21B57`; evidências em `docs/TESTING.md`. Moto g06 não estava conectado. Playback, retomada/progresso e paridade geral seguem pendentes.
- A pasta `.task-cache/` estava pré-existente e permanece intocada.
- Aparelho físico: não estava presente nas verificações ADB usadas para instalar/exercitar o APK final; `adb devices -l` listou somente `emulator-5554`. Um Moto g06 chegou a aparecer transitoriamente após reiniciar o servidor ADB, mas não permaneceu conectado e não recebeu este APK. Emulador `AnimeCaos_API36` foi exercitado.

## Ambiente conferido

| Item | Observação desta sessão |
|---|---|
| Windows | 10.0.19045 |
| Go host | go1.26.5 windows/amd64 |
| Node/npm | Node v24.18.0; npm 11.16.0 |
| Java | Temurin OpenJDK 25.0.4 no PATH; Temurin JDK 21.0.12 encontrado e usado nos builds Android |
| SDK selecionada | `C:\Users\caosdev\AppData\Local\UberZ\android-sdk` |
| Android SDK | API 36 e Build Tools 36.1.0 instaladas; AGP também instalou Build Tools 35.0.0 |
| NDK | r29 patch `29.0.14206865` instalada; NDK 27.2 permanece |
| ADB | 37.0.1; AVD `AnimeCaos_API36` x86_64, Android 16/API 36, `320x640` a 160 dpi, WebView 133.0.6943.137 reaberto durante o smoke desta rodada; Moto g06 físico ausente |
| WSL Ubuntu 24.04 | Go 1.26.0 já estava em `/usr/local/go` fora do PATH; com GCC 13.3 e caminho explícito, a suíte `-race` passou na raiz e no `mobile/core` |
| Gradle | Wrapper 8.13 gerado; AGP 8.13.2 e Kotlin 2.3.21 fixados; Gradle test/lint/assemble passou |
| Ambiente Java Gradle | O `JAVA_HOME` global aponta para Temurin 25.0.4; Gradle Kotlin DSL falha ao interpretar essa versão. O build passou ao fixar `JAVA_HOME` no Temurin 21.0.12 do projeto. `scripts/build-debug.ps1` seleciona esse JDK explicitamente. |
| Docker | 29.8.2 linux/x86_64 ativo; `hello-world` passou. Ubuntu 24.04 candidato está baixado por digest, mas ainda não há toolchain Android Linux construída |

## Baseline registrada nesta execução

| Comando | Resultado observado |
|---|---|
| `git status --short --branch` | Branch inicial `main`; alterações locais em `AGENTS.md`, `CHANGELOG.md`, `docs/CODE_MAP.md`, `docs/README.md`; `mobile/` e `.task-cache/` não rastreados. Preservadas. |
| `git switch -c codex/android-mobile` | Passou; não descartou arquivos locais. |
| `go test ./...` | Passou em todos os pacotes no Windows amd64; terminou durante a sessão. |
| `go test -race ./...` (tentativa baseline no Windows) | Não executou: `go: -race requires cgo; enable cgo by setting CGO_ENABLED=1`. Em validação posterior no WSL Linux com Go 1.26.0, o race passou. |
| `npm exec -- tsc --noEmit` (frontend) | Passou; comando encadeado prosseguiu para Vitest. |
| `npm test -- --run` (frontend) | Passou: 1 arquivo, 35 testes. |
| `sdkmanager.bat --list_installed` | Confirmou apenas Android 34, Build Tools 30.0.3, NDK 27.2, Emulator, Platform Tools e imagem x86_64 API 34. |
| `adb devices -l` | Nenhum dispositivo conectado. |
| `sdkmanager.bat --install platforms;android-36 build-tools;36.1.0 ndk;29.0.14206865 system-images;android-36;google_apis;x86_64` | Passou; instalou os quatro pacotes. |
| `scripts/check-environment.ps1` | Passou para Go 1.26.5, Node 24.18.0, JDK 21, SDK 36, Build Tools 36.1.0 e NDK r29. |
| `scripts/build-aar.ps1` | Passou; `gomobile bind` gerou AAR para ARM64/x86_64, 4.194.872 bytes. A primeira tentativa falhou porque gomobile não estava registrado no grafo de ferramentas; versão fixada em `core/go.mod` e build repetido passou. |
| `mobile/frontend`: `npm ci`, `npm test -- --run`, `npm run build` | Passou: 3 testes Vitest e bundle TypeScript/Vite; assets em `android/app/build/generated/webAssets`. |
| `mobile/core`: `go test ./...`, `go vet ./...` | Passou nos pacotes `mobile` e `mobile/bridge`. |
| `Gradle 9.3.0 wrapper --gradle-version 8.13` | Passou; wrapper aponta para `gradle-8.13-bin.zip`. |
| `gradlew.bat testDebugUnitTest lintDebug assembleDebug --no-daemon` | Passou em execução posterior. Primeira compilação corrigiu referências WebKit/BuildConfig; segundo lint corrigiu callback Back preditivo API 36. Resultado final `BUILD SUCCESSFUL`; sete avisos de dependências mais recentes. |
| `scripts/build-debug.ps1` | Passou como fluxo consolidado e copiou APK debug local. Hash em `docs/TESTING.md`. |
| `aapt dump badging`, `apksigner verify --verbose --print-certs` | Passaram; package `.debug`, min 26, target 36 e certificado Debug confirmados. |
| Emulador API 36 e bridge | APK instalado/aberto em `sdk_gphone64_x86_64`. Primeira captura preta expôs `base=/` incompatível com URL local em `/assets/`; Vite `base: "./"` corrigido e captura posterior mostra health retornado por Go 1.26.5. |
| Eventos e contratos após retomada | Core Go emite `system.ready`/`system.health.checked` com versão e sequência. `NextEvent` foi incluído no AAR regenerado; Application faz polling bloqueante fora da UI e MainActivity encaminha apenas à origem local. Vitest 6/6, Go tests/vet e Gradle unit/lint/assemble passaram. Captura atual mostra `Evento Go #2: system.health.checked`. |
| Cancelamento pelo contrato | Teste Vitest primeiro falhou por ausência de suporte a `AbortSignal`; após a mudança, 5 testes passaram e a UI envia `system.cancel` com o ID original. Go testa que o método encerra operação ativa com erro `cancelled`. Ainda sem teste instrumentado da jornada UI→Kotlin→JNI. |
| Store desktop/mobile | `store.OpenMobile` compartilha schema/driver SQL, evita `ImportLegacy`, é coberto por fixture de `config.json`; driver build-tag `android` usa `mattn/go-sqlite3`, desktop preserva `modernc.org/sqlite`. `Engine.Start` abre store e `Close` cancela/aguarda chamadas e fecha a conexão. |
| AAR Android com SQLite | `scripts/build-aar.ps1` passou compilando CGO Android para ARM64/x86_64 com NDK r29 e dependência `mattn/go-sqlite3`. |
| Race detector | WSL Ubuntu 24.04 com Go 1.26.0/GCC 13.3 passou `go test -race ./...` na raiz e no módulo `mobile/core`; `go vet ./...` também passou no core. |
| Preferências via APK | A tela lê `system.health` e `settings.get`; toque em tema dark chamou `settings.save`, recebeu `settings.updated`; depois de `am force-stop` e relançamento, `settings.get` recuperou `dark`. Capturas antes/depois: `mobile/artifacts/emulator-theme-saved.png` e `mobile/artifacts/emulator-api36.png`. |
| APK anterior após teste do cofre | `mobile/artifacts/AnimeCaos-debug.apk`, SHA-256 `55F1458260869CB81683E63007960047F06FC647D294459DAE4A606D12C2FF3D`; substituído em 24/10 pelo build de contas abaixo. |
| Inspeção do APK | `aapt`, `apksigner` e `zipalign -c -P 16 -v 4` passaram; `llvm-readelf` mostra LOAD align 0x4000 nas duas ABIs. APK tem 76.956.028 bytes. |
| Banco runtime | `adb shell run-as com.animecaos.mobile.debug ls -l files/mobile` mostrou `state.db` (4.096 bytes), WAL e SHM depois da inicialização do Engine. |
| Preferências expandidas | Testes Vitest 9/9 cobrem tema, escala, áudio, concorrência, autoplay, ordem serial, resposta atrasada e retry. O APK recém-gerado instalou no AVD; escolher “Dublado”, encerrar o processo e reabrir manteve o valor. Capturas: `mobile/artifacts/emulator-settings-api36.png`, `mobile/artifacts/emulator-settings-reopened-api36.png` e `mobile/artifacts/emulator-settings-disclaimer-api36.png`. O aviso da tela informa que player e fila ainda não consomem áudio/autoplay/concorrência. |
| Cofre Keystore | `mobile/core/credentials.Broker` implementa `securestore.Store` por evento Go→Kotlin. `AndroidCredentialVault` persiste AES-GCM em `noBackupFilesDir`, com chave Android Keystore e `AtomicFile`. Teste instrumentado verifica CRUD, substituição, ausência de texto claro, limites e que `credentials.request` não alcança listeners da WebView. `connectedDebugAndroidTest lintDebug`: 3 testes, zero falhas. OAuth ainda não usa o cofre. |
| AAR/APK atualizado | AAR recompilado após ajuste de timeout/correlação; APK final instalado no AVD API 36: SHA-256 `55F1458260869CB81683E63007960047F06FC647D294459DAE4A606D12C2FF3D`, 81.908.732 bytes. A instrumentação 3/3 foi repetida no AAR final; `apksigner` e alinhamento 16KiB passaram. Assinatura permanece Debug. |
| Race após broker | `wsl.exe -d Ubuntu-24.04 ... go test -race ./...` passou em `mobile/core` e na raiz (Ubuntu 24.04, Go 1.26.0, GCC 13.3). |

## Marco de contas e OAuth — 24/10/2026

- O `Engine` compõe `integrations.Accounts` sobre `store.OpenMobile`, o broker de credenciais e um `netx.Client`; metadata encerra no ciclo de vida do Engine.
- Os métodos allowlisted `accounts.profiles/login/logout/profile` chamam o serviço compartilhado. Token e Client Secret não são retornados ao frontend.
- `mobile/core/nativeactions.ExternalOpener` permite apenas rotas HTTPS específicas de autorização dos três provedores, porta padrão 443, sem userinfo ou fragment; o resultado vem do host com ID correlacionado e expiração. `OAuthUrlPolicyTest` verifica o mesmo contrato em Kotlin.
- O `AnimeCaosApplication` abre Custom Tabs, filtra `system.browser.open` antes dos listeners da WebView e completa o pedido. O `AndroidManifest` registra `animecaos://oauth/complete`; os callbacks existentes permanecem loopback.
- A UI agora mostra estados e ações AniList/Discord. MAL está gated para login porque o cliente OAuth exige configuração do usuário que ainda não existe na tela; uma sessão MAL existente pode ser desconectada.
- Fixtures provam callback Discord com PKCE e deep link fixo, filtro de URLs, resposta do host, state da UI e bloqueio MAL. Não foi iniciado login real.
- `go test ./...` passou na raiz e no core em 24/10; `go test -race ./...` passou na raiz e em `mobile/core` via WSL Ubuntu 24.04, Go 1.26.0 e GCC 13.3. Vitest passou 10/10 e `tsc` sem diagnósticos.
- AAR recompilado para ARM64/x86_64; `testDebugUnitTest connectedDebugAndroidTest lintDebug assembleDebug --no-daemon` passou, 3 instrumentados/0 falhas. APK atual instalado no AVD e tela de contas inspecionada; `animecaos://oauth/complete` resolveu para MainActivity e foi entregue à instância existente. `logcat -s AndroidRuntime:E` não mostrou crash.
- APK atual `mobile/artifacts/AnimeCaos-debug.apk`: SHA-256 `EE5B17F9312DECCD38DECEB0D39F06E0495A2941080C64B753737715C5379111`, 91.140.381 bytes, pacote debug/min 26/target 36, certificado debug SHA-256 `254b17f279812ed7748e2b517c5cc234acc417d22eaf3d17506c3d5c7416be95`. `apksigner verify` e `zipalign -c -P 16 -v 4` passaram. Não é build release nem login live.
- Captura da seção Contas após scroll: `mobile/artifacts/emulator-accounts-final-api36.png`. A tela mostra AniList/Discord desconectados e MyAnimeList bloqueado para novo login, conforme estado do cofre.

## Marco de descoberta inicial — 24/10/2026

- `catalog.discover` foi adicionado à allowlist e chama `integrations.Metadata.Discover`; a UI mostra prateleiras separadas, loading, erro/retry, vazio e aviso do serviço. Nenhum parser ou fonte duplicada foi criado.
- O fixture Go percorre Engine → serviço Metadata → servidor GraphQL local. Vitest cobre renderização e a escala correta 0–10; o red test detectou e corrigiu apresentação incorreta de score como percentual.
- Validação datada, comandos e limitações constam em `mobile/docs/TESTING.md`. O APK debug agora tem SHA-256 `B8044338B45CF293342BD2F06F8AE9855F8C1824887E8363123A810B7EC9D160`, 91.219.229 bytes; foi instalado no AVD API 36. `apksigner`, alinhamento 16 KB e instrumentação 3/3 passaram.
- A Home mostrou conteúdo atual no DOM WebView após inicialização e preencheu o cache `discover:2026:FALL`; o aviso de fallback não apareceu. Não houve HAR/status HTTP. A captura do framebuffer em `mobile/artifacts/emulator-discovery-api36.png` ficou preta, então aparência não foi aprovada.
- Próximo: detalhes/temporadas e ação dos cards da busca; depois lista/histórico. Antes de integrar resolução de episódio, fazer inventário das dependências Android dos provedores e definir a porta da WebView resolver; Selenium/Firefox não pode virar dependência operacional Android.

## Marco de pesquisa e correção visual — 24/10/2026

- A inspeção da imagem do usuário e do DOM diagnosticou o conteúdo deslocado: os cards horizontais aumentavam a coluna principal para 2.644 px e o documento chegava a `scrollX=710`. A correção usa `minmax(0,1fr)`, remove o mínimo fixo de 320 px do root e mantém as prateleiras no contêiner horizontal próprio. O APK final mediu `innerWidth=clientWidth=scrollWidth=320`, `scrollX=0` e painel de 280 px com margens de 20 px. Capturas em `artifacts/emulator-layout-fixed-final-api36.png` e `artifacts/emulator-search-final-api36.png`.
- `catalog.search` valida argumentos no Engine, usa prazo de 35 s, propaga cancelamento e chama a mesma função de candidatos que o desktop. O filtro UI suprime uma cópia textual do aviso de E1 já exibido como nota fixa; o contrato Go segue incluindo a advertência.
- APK final debug em `artifacts/AnimeCaos-debug.apk`, versão `0.1.0-dev-debug`, SHA-256 `A275C29726E7EE26308992A784920B8366E6BBCCC06FDB31D588D87FFED66F04`, 92.811.453 bytes; certificado de debug. Build, `aapt`, `apksigner`, `zipalign -P 16`, instalação, detalhe live e smoke passaram. Não é um APK release assinado.
- Próxima ação concreta: começar a etapa 3 de mídia: inventariar licenças, fontes e toolchains de libmpv/FFmpeg; escrever SPEC para receita reproduzível ARM64/x86_64 e validar Linux/container/NDK antes de integrar engine ao host. Player/Surface, E1/resolução dinâmica Android e validação física continuam pendentes.

## Marco de detalhes — 24/10/2026

- SPEC-008 define `catalog.details`, identidade do card, temporadas desconhecidas, loading/erro/retry/vazio, cancelamento e a ausência explícita de reprodução.
- SPEC-009 define `library.get/favorite` e `history.get/remove`, persistência e UI acessível; o histórico mobile retorna uma chave para remoção sem acrescentar o campo aos dados persistidos.

## Marco Minha Lista, histórico e navegação vertical — 25/10/2026

- SPEC-009 implementa os métodos Go sobre o SQLite privado: chave canônica `provider:id`, remoção do resumo temporário de disponibilidade, persistência/reabertura da lista, chave explícita no DTO de histórico e exclusão de um registro. O modelo persistido `domain.History` não foi alterado.
- A interface tem abas táteis, alterna seções sem hover, abre detalhes, adiciona/remove favorito e remove itens existentes do histórico. A posição é rotulada como “posição salva”; não há ação de retomar nem progresso fabricado.
- TDD: fixture de navegação/lista/histórico primeiro falhou sem abas e handlers; passou após a implementação. Uma falha visual adicional foi capturada no AVD: a troca de tela a partir de detalhes deixava Minha Lista fora da área visível. O teste de scroll falhou, a navegação passou a cancelar a animação anterior e o alvo recebeu margem para as abas. A captura final mostra título e card da lista e cabeçalho/estado vazio do histórico. O AVD é 320×640, viewport/documento 320 px e sem overflow horizontal.
- APK final desta rodada instalado no AVD API 36. Hash/assinatura e testes estão em `docs/TESTING.md`; capturas `artifacts/emulator-home-final-api36.png`, `artifacts/emulator-library-populated-final-api36.png` e `artifacts/emulator-history-final-api36.png`. Um live favorito de catálogo foi incluído e removido pela UI; o histórico permaneceu vazio, pois playback Android não cria entradas ainda.
- Core Go valida provider e identidade, permite `anilist`/`legacy` passarem pelo resolvedor existente, usa limite 35 s e chama `providers.Catalog.Details`. Teste direto preserva provider/temporadas; teste AniList confirma resolução para provider e preserva AniList ID. TDD primeiro falhou para método ausente e para AniList recusado; ambos passam após a correção.
- React tornou os cards acessíveis por botão; mostra sinopse, episódios agrupados, título sem número para `season<=0`, retorno, loading e retry. Tocar episódio mostra que playback Android ainda não está ligado. Vitest cobre temporada desconhecida, retry, vazio e resposta tardia.
- AAR/APK foi gerado e instalado; `catalog.details` live Naruto retornou 220 episódios em quatro temporadas. A tela de episódio declarou que playback não está integrado e Voltar retornou à busca. Detalhe e retorno mediram `scrollWidth=clientWidth=320`, `scrollX=0`. Instrumentação Android passou 3/3.

## Fatos de arquitetura confirmados no código

- `internal/app.New` compõe concretamente SQLite, media gateway, os quatro provedores, integrações, manga, updater, player MPV, fila e Discord. Essa composição não é atualmente injetável para Android.
- `internal/store.Open` usa blank import `modernc.org/sqlite`, roda `ImportLegacy()` automaticamente e abre `state.db` em diretório de desktop.
- `internal/player` inicia MPV via `exec.CommandContext`; `internal/downloads` e `internal/media` iniciam FFmpeg/FFprobe; providers têm Selenium/Firefox/GeckoDriver e `chromedp`.
- `internal/securestore` usa `github.com/zalando/go-keyring`; platform e app incluem APIs desktop. A raiz contém Wails 2 e o frontend chama `window.go.*`.
- A UI é React/TypeScript e `frontend/src/App.tsx` implementa Home, busca, lista, detalhes, histórico, downloads, manga/capítulos/leitor, contas, configurações e diagnóstico.
- Esses fatos explicam as fronteiras necessárias; não provam compatibilidade Android dos pacotes compartilhados.

## Decisões e limitações atuais

- Seguir a arquitetura autorizada no `ONESHOT_PROMPT.md`: Kotlin + WebViewAssetLoader, Go AAR, React existente, libmpv/FFmpeg nativos, SAF e Keystore.
- Não usar Wails Android, browser externo como substituto de player, mocks de produção ou handlers vazios.
- O Moto g06 físico não apareceu no ADB; host, emulador e testes automatizados continuam disponíveis. Validação física segue pendente.
- O race está validado via WSL Go 1.26.0; execução nativa Windows continua indisponível com CGO 0.

## Próxima ação concreta

O release 3.0.2 (`mobile/artifacts/AnimeCaos-3.0.2.apk`, SHA-256 `1632C3B4A3D4D8A7D0ECD3FC890D7807A16BC4CDC4C75237CA5A6473956B41BE`) já foi instalado e usado em aparelho físico conforme relato do usuário em 25/12/2026 (abertura, Home/busca/detalhes, reprodução, histórico/progresso e mangás). Próximos passos: confirmar em aparelho os fluxos ainda não exercitados individualmente (login real, autoplay do próximo episódio, fallback entre fontes, troca de áudio/legenda), testar a atualização instalando uma nova versão assinada com o mesmo keystore de `C:\Users\SnyX\.animecaos\android-release\` e, quando houver nova versão, repetir build/testes e registrar comandos e evidências em `TESTING.md`. A receita nativa de libmpv/FFmpeg (Etapa 3, lock `candidate-not-built`) não é usada pelo player 3.0.2, que adotou ExoPlayer/Media3; o histórico anterior de build nativo permanece apenas como registro.
