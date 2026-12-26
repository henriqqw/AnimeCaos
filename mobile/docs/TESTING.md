# Testes e evidências Android

> As capturas citadas como `artifacts/...` foram salvas em `mobile/artifacts/` na máquina onde a rodada foi feita. Essa pasta é ignorada pelo Git, então os arquivos não estão no repositório.

## Rede em segundo plano (26/12/2026)

AVD Android 15 (API 35) x86_64, APK de debug. O mesmo roteiro rodou antes e depois da correção.

| Jornada | Antes | Depois |
|---|---|---|
| Login do Discord com o navegador na frente por 20 s e um código falso no retorno | `lookup discord.com: no such host` | O Discord respondeu `invalid_grant`: a chamada chegou ao servidor |
| 6 capítulos na fila e Home, medido após 40 s e 45 s | 6 falharam | 2 concluídos, 1 baixando, 3 na fila |
| Episódio em preparação e Home | Falhou (1 de 1) | 2 baixando e 1 preparado, de uma temporada, após 60 s |

| Comando | Resultado |
|---|---|
| `go vet ./...` e `go test ./...` em `mobile/core` | 4 pacotes passaram |
| `tsc --noEmit` e Vitest em `mobile/frontend` | 29 testes passaram |
| `gradlew :app:testDebugUnitTest :app:lintDebug` | Passou; 0 erros e 16 avisos |
| Testes instrumentados no AVD | Na primeira rodada, 5/6: o app fechou com `RejectedExecutionException` ao sair da tela. Depois da correção, 6/6 em duas rodadas |

**Não verificado:** login com conta real, aparelho físico, One UI e o limite de 6 horas do Android 15.

## Versão 3.4.0 (26/12/2026)

Ambiente: Windows 10 x64, Temurin JDK 21, SDK 36 e um AVD Android 15 (API 35) x86_64.

| Comando | Resultado |
|---|---|
| `go vet ./...` e `go test ./...` em `mobile/core` | 4 pacotes passaram |
| `tsc --noEmit` e Vitest em `mobile/frontend` | 29 testes passaram |
| `gradlew :app:testDebugUnitTest` | Passou |
| `gradlew :app:lintDebug` | 0 erros; os avisos que ficaram são de versões de dependência e estilo |
| Testes instrumentados no AVD | 6/6 |

**Jornadas no emulador, com fontes reais:** abertura, tema do sistema, escuro e claro, interface em 100% e 135%, catálogo, busca, detalhes, player (qualidade, fonte, toque duplo, próximo episódio, pular abertura, encerramento, próximo automático, janela flutuante, outro episódio com um flutuando, tela bloqueada), episódio baixado em modo avião, capítulo baixado e lido em modo avião, leitor por rolagem e por páginas com zoom, salvar e restaurar backup, procurar atualização e página de login da AniList.

**APK de release assinado:** instalado no mesmo emulador, com abertura, catálogo, detalhes, reprodução e um download que continuou depois de o app ser encerrado à força.

**Defeitos encontrados nessas jornadas e corrigidos:** ver [CODE_REVIEW.md](CODE_REVIEW.md).

**Não verificado:** aparelho físico, ARM64, login com conta real, atualização por cima de uma versão assinada e temporada inteira em segundo plano.

## Revisão "1000 vezes melhor" — permissão de notificação, resumo de downloads e retry de claim (26/12/2026)

Validação feita em Windows 11 Pro 10.0.26300 x64 com Node v24.24.0, Temurin JDK 21.0.13.1+2, Android SDK API 36/Build Tools 36.1.0 e NDK 29.0.14206865, usando o clone esparso com `mobile/`, `internal/` e `frontend/public`. Go e AAR não mudaram nesta rodada.

| Comando/observação | Resultado |
|---|---|
| `mobile/frontend`: `tsc --noEmit` | Exit 0, sem diagnósticos. |
| `mobile/frontend`: `npx vitest run` | 2 arquivos, 27/27 testes (22 de `App.test.tsx` + 5 de `bridge`), 7,67 s. Novo caso: resumo de 5 downloads (1 baixando 40%, 1 na fila, 1 concluído de 1 MB, 2 falhos), `aria-valuenow="20"` na barra dos ativos, textos "40 KB de 100 KB" e "1 MB de 1 MB", "Repetir falhos (2)" reenfileirando cada item no áudio original. |
| `gradlew :app:assembleRelease :app:testDebugUnitTest :app:lintRelease --no-daemon --console=plain` (com `ANIMECAOS_KEYSTORE_PROPERTIES` apontando para `%USERPROFILE%\.animecaos\android-release\keystore.properties`) | `BUILD SUCCESSFUL in 1m 35s`; testes unitários Gradle 5/5 (`LocalBridgePolicyTest` 2, `OAuthUrlPolicyTest` 1, `StartupReadinessTest` 2); `lintRelease` com 0 erros e 16 avisos (8 `SetTextI18n`, 6 `GradleDependency`, 1 `DiscouragedApi`, 1 `UseKtx`). Vite gerou `assets/assets/index-Bb7Lrcu0.js` (292.628 bytes) e `assets/assets/index-U89PEcys.css` (23.853 bytes), com "Repetir falhos" e "Resumo dos downloads" presentes no bundle do APK. |
| `apksigner verify --print-certs` | Certificado `CN=AnimeCaos Mobile, OU=Android, O=AnimeCaos, L=Sao Paulo, ST=SP, C=BR`; SHA-256 `1d1bf7057427174492552c7feb672aad0a7fe3175cb6bcdf2b564c82b890d73a` (mesmo keystore do 3.0.2). |
| `zipalign -c -P 16 -v 4` | `Verification successful`. |
| `aapt2 dump badging` | `com.animecaos.mobile`, versionCode 3, versionName 3.1.0, minSdk 26, targetSdk 36, label `AnimeCaos`, `arm64-v8a`/`x86_64`, permissões `INTERNET`, `FOREGROUND_SERVICE`, `FOREGROUND_SERVICE_DATA_SYNC`, `POST_NOTIFICATIONS` e `ACCESS_NETWORK_STATE`. |
| Artefato final | `app-release.apk` com 34.506.966 bytes e SHA-256 `05D197B0DBDEDD6A96CEF6DEBE096E81CEAB9768074EF294D9DF2D7E9287FBB1`; cópias em `mobile/artifacts/AnimeCaos-3.1.0.apk` (workspace) e `AnimeCaos-3.1.0.apk` na raiz do workspace. |
| Runtime em aparelho/emulador | Não executado: sem ADB e sem hipervisor na máquina. Diálogo de `POST_NOTIFICATIONS`, retry de claim em 5 s, painel de downloads, download real e temporada em segundo plano não foram exercitados em runtime. |

## Revisão da PR #56 — downloads em pipeline, polling, autoria e limpeza (26/12/2026)

Validação feita em Windows 11 Pro 10.0.26300 x64 com Go 1.26.12, Node v24.24.0, Temurin JDK 21.0.13.1+2 e Android SDK API 36/Build Tools 36.1.0/NDK 29.0.14206865. O clone de trabalho incluiu `mobile/`, `internal/` e `frontend/public` (assets compartilhados copiados pelo Vite). O frontend não mudou nesta rodada; o Go, o Kotlin e a documentação mudaram.

| Comando/observação | Resultado |
|---|---|
| `mobile/core`: `gofmt -w downloads.go downloads_test.go`; `go vet ./...`; `go test -count=1 ./...` | `gofmt` exit 0; `vet` exit 0; `test` exit 0 nos quatro pacotes (`mobile 2.155s`, `bridge 0.032s`, `credentials 0.053s`, `nativeactions 0.027s`). `TestDownloadQueueKeepsPipelineAndReconcilesWithHost` cobre dois claims em voo, bloqueio do terceiro, progresso, conclusão, remoção e falha. |
| `mobile/frontend`: `tsc --noEmit`; `vite build` | `tsc` exit 0, sem diagnósticos; Vite gerou `index-BUNhtEiy.css` (23.256 bytes) e `index-Bi01MuZN.js` (289.867 bytes) e copiou os 12 assets de `frontend/public` (ícones, wordmark, avatar, mascotes). Vitest 26/26 permanece da rodada anterior. |
| `gradlew :app:assembleRelease :app:testDebugUnitTest :app:lintRelease --no-daemon --console=plain` | `BUILD SUCCESSFUL in 2m 31s` na rodada completa; após regenerar os assets estáticos, nova execução do mesmo comando terminou `BUILD SUCCESSFUL in 58s` (testes/lint up-to-date). Testes unitários Gradle 5/5 (`LocalBridgePolicyTest` 2, `OAuthUrlPolicyTest` 1, `StartupReadinessTest` 2). `lintRelease`: 0 erros e 16 avisos. APK release com 34.506.082 bytes e SHA-256 `CD48DAA981EC6015C32E28762F9071ADD71F7346E86EE3A8ABCEBE7B0A916A0C`. |
| `apksigner verify --verbose --print-certs` no release | `Verifies`; esquema v2 `true`; 1 signer `CN=AnimeCaos Mobile, OU=Android, O=AnimeCaos, L=Sao Paulo, ST=SP, C=BR`; SHA-256 do certificado `1d1bf7057427174492552c7feb672aad0a7fe3175cb6bcdf2b564c82b890d73a` (mesmo keystore do 3.0.2). |
| `zipalign -c -P 16 -v 4` | `Verification successful`. |
| `aapt2 dump badging` | `com.animecaos.mobile`, versionCode `3`, versionName `3.1.0`, minSdk 26, targetSdk 36, `arm64-v8a`/`x86_64`, label `AnimeCaos`. |
| Conteúdo do APK | `lib/arm64-v8a/libgojni.so`, `lib/x86_64/libgojni.so`, `assets/avatar_loop.webm`, `assets/animecaos-icon.webp`, `assets/assets/index-Bi01MuZN.js` e `assets/index.html` presentes. |
| Varredura de caminhos pessoais | Nenhum caminho absoluto de perfil de usuário nem nome de máquina local em arquivos de `mobile/` fora de `node_modules`, `build`, `.gradle` e `artifacts`. |
| Runtime em aparelho/emulador | Não executado nesta rodada; sem ADB e sem hipervisor na máquina. Download real, bloqueio de FGS Android 12+, polling em aparelho e temporada completa em segundo plano não foram exercitados. |

## Correções de player, catálogo, Voltar e nome AnimeCaos — 26/12/2026

Validação feita em Windows 11 Pro 10.0.26300 x64 com Node v24.24.0, Temurin JDK 21.0.13.1+2 e Android SDK API 36/Build Tools 36.1.0, na mesma máquina e toolchain portátil da rodada 3.1.0. O workspace não era um repositório Git nesta máquina. O Go e o AAR não mudaram nesta rodada.

| Comando/observação | Resultado |
|---|---|
| `mobile/frontend`: `tsc --noEmit` | Exit 0, sem diagnósticos. |
| `mobile/frontend`: `npm test -- --run` | Passou: 2 arquivos, 26 testes (21 de `App.test.tsx` + 5 de `bridge`), 7,41 s. Novos casos: catálogo não repete a página 2 que falhou (1 chamada após 80 ms, nova tentativa só pelo botão “Tentar novamente”), Voltar do Android (`history.back()`) fecha detalhes de anime, botão Voltar da interface mantém o histórico sincronizado, Voltar fecha primeiro o leitor e depois os detalhes do mangá; teste de shell confere a marca “AnimeCaos” sem “Edition Mobile”. |
| `mobile/core`: Go / AAR | Não executados nesta rodada porque `mobile/core` e o AAR não mudaram; `gofmt -l .`, `go vet ./...`, `go test -count=1 ./...` e `gomobile bind` da rodada de downloads seguem registrados na seção abaixo. |
| `gradlew :app:assembleRelease :app:testDebugUnitTest :app:lintRelease --no-daemon --console=plain` (com `ANIMECAOS_KEYSTORE_PROPERTIES=%USERPROFILE%\.animecaos\android-release\keystore.properties`, via `subst X:` para o workspace) | `BUILD SUCCESSFUL in 1m 48s`. Vite gerou `index-Bi01MuZN.js` (289.867 bytes) sem “Edition Mobile” e `index.html` com `<title>AnimeCaos</title>`. Testes unitários Gradle 5/5 (`LocalBridgePolicyTest` 2, `OAuthUrlPolicyTest` 1, `StartupReadinessTest` 2). Lint release: 0 erros e 17 avisos. APK release com 34.505.178 bytes e SHA-256 `61ACAAE21F80D3E6A196D9F6C614FE9152D2723BB7EBFEB4EC0148D6E9BD3D9E`. |
| `apksigner verify --verbose --print-certs` no release | `Verifies`; esquema v2 `true`; 1 signer `CN=AnimeCaos Mobile, OU=Android, O=AnimeCaos, L=Sao Paulo, ST=SP, C=BR`; SHA-256 do certificado `1d1bf7057427174492552c7feb672aad0a7fe3175cb6bcdf2b564c82b890d73a` (mesmo keystore do 3.0.2). |
| `zipalign -c -P 16 -v 4` | `Verification successful`. |
| `aapt2 dump badging` | `com.animecaos.mobile`, versionCode `3`, versionName `3.1.0`, minSdk 26, targetSdk 36, código nativo `arm64-v8a`/`x86_64`, label `AnimeCaos` (labels localizados iguais). |
| Artefato final | `mobile/artifacts/AnimeCaos-3.1.0.apk` e cópia `AnimeCaos-3.1.0.apk` na raiz, 34.505.178 bytes, SHA-256 `61ACAAE21F80D3E6A196D9F6C614FE9152D2723BB7EBFEB4EC0148D6E9BD3D9E`. Substitui o build com o nome temporário Anime Caos Edition Mobile, removido da raiz e de `mobile/artifacts/`. |

Não foram executados nesta rodada: instalação/execução do APK 3.1.0 em aparelho físico ou emulador (sem dispositivo ADB e sem hipervisor nesta máquina), pausa do player ao apertar Home/bloquear a tela/trocar de app e retorno pausado, Voltar do Android fechando detalhes de anime/detalhes de mangá/leitor pelo histórico da WebView, catálogo real com falha de página sem retentativa em ciclo, download real de episódio/temporada/todos, reprodução offline em modo avião, autoplay offline, `connectedAndroidTest` e `go test -race`. Os três bugs relatados pelo usuário foram corrigidos no código e cobertos por testes de UI (jsdom) e compilação/lint; a confirmação em runtime depende de teste em aparelho. O relato do usuário cobre apenas o 3.0.2 online.

## Downloads offline de episódios e temporadas — 25/12/2026

Validação feita em Windows 11 Pro 10.0.26300 x64 com Go 1.26.12, Node v24.24.0, Temurin JDK 21.0.13.1+2 e Android SDK API 36/Build Tools 36.1.0/NDK 29.0.14206865, na mesma máquina e toolchain portátil da rodada 3.1.0. O workspace não era um repositório Git nesta máquina.

| Comando/observação | Resultado |
|---|---|
| `mobile/frontend`: `tsc --noEmit` | Exit 0, sem diagnósticos. |
| `mobile/frontend`: `npm test -- --run` | Passou: 2 arquivos, 22 testes (17 de `App.test.tsx`, incluindo baixar episódio/temporada/todos, lista Downloads, "Assistir offline" usando o áudio baixado mesmo com Ajustes em dublado, evento de progresso/remoção e retry preservando o áudio, + 5 de `bridge`), 5,80 s. |
| `mobile/core`: `gofmt -l .` | Sem saída. |
| `mobile/core`: `go vet ./...` | Exit 0. |
| `mobile/core`: `go test -count=1 ./...` | Exit 0 nos quatro pacotes: `mobile 0.791s`, `bridge 0.032s`, `credentials 0.051s`, `nativeactions 0.031s`. `downloads_test.go` cobre fila/claim/update/sync/remoção/persistência, preparo/plano offline, autoplay offline no mesmo áudio, mismatch de áudio, ordem `ep-1`/`ep-2`/`ep-10` em empates de horário, `download.plan` via servidor `httptest` e recusa de métodos host-only; `host_methods_test.go` cobre a fronteira `Call`/`CallHost` também para os métodos de download. |
| `gomobile bind -target 'android/arm64,android/amd64' -androidapi 26 -javapkg com.animecaos.mobile.bindings -o '..\android\app\libs\animecaos.aar' .` | Exit 0; AAR com 20.764.301 bytes. |
| `gradlew :app:assembleRelease :app:testDebugUnitTest :app:lintRelease --no-daemon --console=plain` (com `ANIMECAOS_KEYSTORE_PROPERTIES=%USERPROFILE%\.animecaos\android-release\keystore.properties`, via `subst X:` para o workspace) | `BUILD SUCCESSFUL in 1m 22s`. Testes unitários Gradle 5/5 (`LocalBridgePolicyTest` 2, `OAuthUrlPolicyTest` 1, `StartupReadinessTest` 2). Lint release: 0 erros e 17 avisos. APK release com 34.504.874 bytes e SHA-256 `DEFF20E5C47AF47C2B1E92717E0FB1F4021E219745C0BD148ABB9F531D8F7915`. |
| `apksigner verify --verbose --print-certs` no release | `Verifies`; esquema v2 `true`; 1 signer `CN=AnimeCaos Mobile, OU=Android, O=AnimeCaos, L=Sao Paulo, ST=SP, C=BR`; SHA-256 do certificado `1d1bf7057427174492552c7feb672aad0a7fe3175cb6bcdf2b564c82b890d73a` (mesmo keystore do 3.0.2). |
| `zipalign -c -P 16 -v 4` | `Verification successful`. |
| `aapt2 dump badging` e `aapt2 dump xmltree ... AndroidManifest.xml` | `com.animecaos.mobile`, versionCode `3`, versionName `3.1.0`, minSdk 26, targetSdk 36, `arm64-v8a`/`x86_64`, label `Anime Caos Edition Mobile`; manifesto contém `FOREGROUND_SERVICE`, `FOREGROUND_SERVICE_DATA_SYNC`, `POST_NOTIFICATIONS` e o serviço `AnimeCaosDownloadService`. |
| Artefato final | `mobile/artifacts/AnimeCaosEditionMobile-3.1.0.apk` e cópia `AnimeCaosEditionMobile-3.1.0.apk` na raiz, 34.504.874 bytes, SHA-256 `DEFF20E5C47AF47C2B1E92717E0FB1F4021E219745C0BD148ABB9F531D8F7915`. Substitui o build 3.1.0 anterior sem downloads. |

Não foram executados nesta rodada: instalação/execução do APK 3.1.0 em aparelho físico ou emulador (sem dispositivo ADB e sem hipervisor nesta máquina), download real de episódio/temporada/todos, reprodução offline em modo avião, autoplay offline, notificação em primeiro plano, morte do processo no meio do download, temporadas grandes sob o limite de `dataSync` do Android 15/16, `connectedAndroidTest` e `go test -race` (sem WSL/CGO nesta máquina). O download offline e a reprodução sem internet permanecem cobertos apenas por testes de unidade/fixtures e compilação/lint até teste em aparelho; o relato do usuário cobre somente o 3.0.2 online.

## Port Android 3.1.0: catálogo online AniList — 25/12/2026

Validação feita em Windows 11 Pro 10.0.26300 x64 com Go 1.26.12, Node v24.24.0, Temurin JDK 21.0.13.1+2 e Android SDK API 36/Build Tools 36.1.0/NDK 29.0.14206865. O workspace não era um repositório Git nesta máquina; não houve commit nem branch. A máquina é a mesma da rodada 3.0.2; as ferramentas portáteis ficam em `%TEMP%\opencode\tools` e o SDK em `%TEMP%\opencode\android-sdk`.

| Comando/observação | Resultado |
|---|---|
| `mobile/frontend`: `tsc --noEmit` | Passou sem diagnósticos. |
| `mobile/frontend`: `vitest run` | Passou: 2 arquivos, 18 testes (13 de `App.test.tsx`, incluindo navegação do catálogo, filtros, "Carregar mais", busca, abertura de detalhes via `catalog.details` e erro/retry, + 5 de `bridge`). |
| `mobile/core`: `go vet ./...` | Passou. |
| `mobile/core`: `go test -count=1 ./...` | Passou nos quatro pacotes: `mobile`, `mobile/bridge`, `mobile/credentials`, `mobile/nativeactions`. `catalog_browse_test.go` cobre argumentos inválidos (página, ordenação, formato, status, ano, gênero, termo longo), mapeamento GraphQL (títulos, sinônimos, capa, banner, descrição sem HTML, nota, ano, formato, status traduzido, episódios), variáveis de filtro enviadas, cache de página e promoção de busca A–Z→`SEARCH_MATCH`, `hasNext` forçado a `false` na página 166 e erro de upstream como `catalog_unavailable` retryable. |
| Sondagem live AniList (Go direto em `graphql.anilist.co`, fora do app, com a mesma query de `catalog.browse`) | `one piece` p1 com `SEARCH_MATCH`: 30 itens, `first=ONE PIECE`, `lastPage=166`, `hasNext=true`, `total=5000`. `sort=TITLE_ROMAJI` com `search=one piece` retornou primeiro `HUNGRY DAYS: Aoharu ka yo.` (busca ignorada), motivo da promoção para `SEARCH_MATCH`. `sort=TITLE_ROMAJI` p166: 30 itens, `hasNext=true`; p167: HTTP 400 `Page depth exceeds maximum allowed for API requests (5000 entries)`. `format=TV, seasonYear=2020, POPULARITY_DESC`: 30 itens, `first=Jujutsu Kaisen`, `total=5000`; p11 retornou 0 itens, `total=300`, `hasNext=false`. `seasonYear=2026, TITLE_ROMAJI`: 30 itens, `total=5000`; `genres=[Action], TITLE_ROMAJI`: 30 itens, `first=.hack//G.U. Trilogy`, `total=5000`; `TV 2026, POPULARITY_DESC` (sondagem anterior): `first=Jujutsu Kaisen: Shimetsu Kaiyuu - Zenpen`; `Action, SCORE_DESC`: `first=Gintama: THE FINAL`. Páginas profundas de busca por texto (`one piece` p3/p10) retornaram 0 itens com `total` 60/270, por isso a UI encerra a paginação quando a página chega vazia. |
| `gomobile bind -target 'android/arm64,android/amd64' -androidapi 26 -javapkg com.animecaos.mobile.bindings -o '..\android\app\libs\animecaos.aar' .` | Passou; AAR com 20.717.022 bytes. |
| `gradlew :app:assembleRelease :app:testDebugUnitTest :app:lintRelease --no-daemon` (com `ANIMECAOS_KEYSTORE_PROPERTIES=%USERPROFILE%\.animecaos\android-release\keystore.properties`, via `subst X:` para o workspace) | Build inicial: `BUILD SUCCESSFUL in 2m 8s`; após a renomeação para Anime Caos Edition Mobile, nova execução do mesmo comando: `BUILD SUCCESSFUL in 1m 8s` (Vite gerou `index-BUUa7QFI.js` com o nome novo; AAR não mudou porque o Go não mudou). APK release final com 34.404.298 bytes. Testes unitários 5/5 (`LocalBridgePolicyTest` 2, `OAuthUrlPolicyTest` 1, `StartupReadinessTest` 2). Lint release: 0 erros e 17 avisos (`SetTextI18n` 8, `GradleDependency` 6, `AndroidGradlePluginVersion` 1, `UseKtx` 1, `DiscouragedApi` 1). |
| `mobile/frontend` após a renomeação: `tsc --noEmit`; `vitest run` | Passou: `tsc` exit 0; 2 arquivos, 18 testes. |
| `apksigner verify --verbose --print-certs mobile/artifacts/AnimeCaosEditionMobile-3.1.0.apk` | `Verifies`; esquema v2 `true`; 1 signer `CN=AnimeCaos Mobile, OU=Android, O=AnimeCaos, L=Sao Paulo, ST=SP, C=BR`; SHA-256 do certificado `1d1bf7057427174492552c7feb672aad0a7fe3175cb6bcdf2b564c82b890d73a` (mesmo keystore do 3.0.2). |
| `zipalign -c -P 16 -v 4` | `Verification successful`. |
| `aapt2 dump badging` | `com.animecaos.mobile`, versionCode `3`, versionName `3.1.0`, minSdk 26, targetSdk 36, código nativo `arm64-v8a`/`x86_64`, label `Anime Caos Edition Mobile` (`application-label-pt`/`pt-BR`/`pt-PT` iguais). |
| Artefato final | `mobile/artifacts/AnimeCaosEditionMobile-3.1.0.apk` e cópia `AnimeCaosEditionMobile-3.1.0.apk` na raiz, 34.404.298 bytes, SHA-256 `0931A189EBFECBE1636AA6AEEC79F7763457DDE2F795B9C07098052D7407283A`. O APK `AnimeCaos-3.1.0.apk` anterior (sem o novo nome) foi removido da raiz e de `mobile/artifacts/`. |

Não foram executados nesta rodada: instalação/execução do APK 3.1.0 em aparelho físico ou emulador, `connectedAndroidTest`, `go test -race` (sem WSL/CGO nesta máquina) e teste de atualização de 3.0.2 para 3.1.0. A execução em aparelho continua coberta apenas pelo relato do usuário sobre o 3.0.2. O catálogo é online e paginado; a disponibilidade de cada título nos provedores de vídeo não é verificada na listagem, só quando os detalhes/episódio são abertos.

## Port Android 3.0.2: player, mangás e interface — 25/12/2026

Validação feita em Windows 11 Pro 10.0.26300 x64 com Go 1.26.12, Node v24.24.0, Temurin JDK 21.0.13.1+2 e Android SDK API 36/Build Tools 36.1.0/NDK 29.0.14206865. O workspace não era um repositório Git nesta máquina; não houve commit nem branch.

| Comando/observação | Resultado |
|---|---|
| `mobile/frontend`: `tsc --noEmit` | Passou sem diagnósticos. |
| `mobile/frontend`: `vitest run` | Passou: 2 arquivos, 16 testes (11 de `App.test.tsx` e 5 de `bridge`). |
| `mobile/core`: `go vet ./...` | Passou. |
| `mobile/core`: `go test -count=1 ./...` | Passou nos quatro pacotes: `mobile`, `mobile/bridge`, `mobile/credentials`, `mobile/nativeactions`. `mobile` inclui `host_methods_test.go`: `Engine.Call` recusa `history.save`, `player.plan` e `manga.page`; `Engine.CallHost` aceita esses métodos e os regulares; progresso, conclusão e remoção de histórico; persistência de progresso de mangá; validação de `PublishEvent`. |
| Sondagem live (`ANIMECAOS_LIVE_PROBE=1`) | AnimeFire, Otakulogia e AnimesFHD devolveram stream validável; SushiAnimes respondeu 404; OnlineCC depende de navegador. `TestLiveProbe` agora é pulado sem a variável. |
| `gomobile bind -target 'android/arm64,android/amd64' -androidapi 26 -javapkg com.animecaos.mobile.bindings -o ..\android\app\libs\animecaos.aar .` | Passou; AAR com 20.695.983 bytes. |
| `gradlew :app:assembleDebug --no-daemon` | `BUILD SUCCESSFUL`; APK debug com 35.921.516 bytes (usado só para checagem de compilação). |
| `gradlew :app:assembleRelease --no-daemon` com `ANIMECAOS_KEYSTORE_PROPERTIES=%USERPROFILE%\.animecaos\android-release\keystore.properties` | `BUILD SUCCESSFUL`; APK release com 34.364.022 bytes. |
| `apksigner verify --verbose --print-certs mobile/artifacts/AnimeCaos-3.0.2.apk` | `Verifies`; esquema v2 `true`; 1 signer `CN=AnimeCaos Mobile, OU=Android, O=AnimeCaos, L=Sao Paulo, ST=SP, C=BR`; SHA-256 do certificado `1d1bf7057427174492552c7feb672aad0a7fe3175cb6bcdf2b564c82b890d73a`. |
| `zipalign -c -P 16 -v 4` | `Verification successful`. |
| `aapt2 dump badging` | `com.animecaos.mobile`, versionCode `2`, versionName `3.0.2`, minSdk 26, targetSdk 36, código nativo `arm64-v8a`/`x86_64`, label `AnimeCaos`. |
| Artefato final | `mobile/artifacts/AnimeCaos-3.0.2.apk`, 34.364.022 bytes, SHA-256 `1632C3B4A3D4D8A7D0ECD3FC890D7807A16BC4CDC4C75237CA5A6473956B41BE`. A chave release está fora do repositório em `%USERPROFILE%\.animecaos\android-release\`. |
| `gradlew :app:testDebugUnitTest :app:lintRelease --no-daemon` | Passou executado pela unidade temporária `X:` apontando para o workspace (`subst`), pois com o caminho contendo “ã” o worker JUnit não carrega as classes de teste (`ClassNotFoundException`). Testes: 5/5 (`LocalBridgePolicyTest` 2, `OAuthUrlPolicyTest` 1, `StartupReadinessTest` 2). Lint release: 0 erros e 17 avisos (`SetTextI18n` 8, `GradleDependency` 6, `AndroidGradlePluginVersion` 1, `UseKtx` 1, `DiscouragedApi` 1). |
| Emulador Android | Não executado: `adb devices` sem dispositivo; `HypervisorPresent=False`, WHPX/Hyper-V desativados e AEHD não está disponível no repositório SDK. O emulador API 34 (`emulator` 37.3.10 + imagem `android-34/default/x86_64`, AVD `480x854`, 2 GB) iniciou com `-accel off` e `ANDROID_I_WANT_MY_TCG=yes`, mas o QEMU ficou com ~0,5 s de CPU em 5 min e o dispositivo permaneceu `offline`. |
| Aparelho físico — relato do usuário (25/12/2026) | APK release `AnimeCaos-3.0.2.apk` instalado e aberto; Home, busca e detalhes carregaram; vídeo reproduziu no player; histórico/progresso salvou e apareceu em "Continuar assistindo"/Histórico; mangás funcionaram (capas, capítulos, leitura). Usuário relatou nenhum problema ou travamento. Modelo do aparelho e versão do Android não foram informados; não é um log desta sessão. |

Não foram executados nesta rodada: `connectedAndroidTest`, login real, teste de atualização instalando uma nova versão sobre este APK, `go test -race` (sem WSL/CGO nesta máquina) e build da receita nativa de mídia. A execução do release em aparelho foi validada por relato do usuário para instalação, abertura, Home/busca/detalhes, reprodução de vídeo, histórico/progresso e mangás; autoplay do próximo episódio, fallback manual entre fontes, troca de áudio/legenda e contas em aparelho não foram confirmados individualmente e continuam registrados como pendentes em [`CODE_REVIEW.md`](CODE_REVIEW.md).

## Contrato AniList compartilhado (issue #4) — 05/12/2026

A correção do login AniList em `internal/integrations/accounts.go` mudou o contrato usado pelo Engine: a URL não leva `redirect_uri` nem `state`, e a página do retorno local fornece o `state` da tentativa. `TestAniListLoginTraversesEngineHostCallbackKeystoreAndProfileFixtures` foi ajustado para esse contrato.

| Comando/observação | Resultado |
|---|---|
| `go test ./... -count=1` e `go vet ./...` em `mobile/core/` (Windows, Go 1.27.4) | Passaram nos quatro pacotes. |
| `go test -race -count=1 ./...` em `mobile/core/` no WSL Ubuntu (Go 1.26.8, CGO ativo) | Passou. |

Gradle, AAR, APK e login real não foram executados. Detalhes em [`docs/TESTING.md`](../../docs/TESTING.md) e na [especificação de login OAuth](../../docs/specs/oauth-account-login.md).

## Primeiro commit da área na branch `android-mobile` — 05/12/2026

Validação feita num worktree limpo da `android-mobile` (a `dev` mais `mobile/`), para confirmar que o que foi versionado compila contra o core da `dev`. Nenhum código mobile mudou nesta etapa.

| Comando | Resultado |
|---|---|
| `go test ./...` em `mobile/core` (Go 1.27.4, Windows amd64) | Falhou: `engine.go:20:2: no required module provides package github.com/henriqqw/animecaos/mobile/credentials`. A regra `credentials/` do `.gitignore` da raiz deixava `core/credentials/` (código do broker, sem segredos) fora do Git; o working tree antigo tinha os arquivos, um clone não teria. |
| O mesmo, depois de `core/.gitignore` reincluir `credentials/` | Passou: `mobile`, `mobile/bridge`, `mobile/credentials` e `mobile/nativeactions`. `go vet ./...` sem diagnósticos. `TEMP` e `TMP` apontaram para `.task-cache\gotmp`, porque um teste do desktop falha com `Access is denied` em `C:\Windows\TEMP` neste ambiente. |
| `go test -race ./...` em `mobile/core` (WSL Ubuntu, Go 1.26.8, GCC 15.2, `CGO_ENABLED=1`) | Passou nos quatro pacotes. |

Não foram executados nesta etapa: Vitest e `tsc` de `mobile/frontend` (sem mudança de código e sem Node no Windows deste ambiente), build do AAR, Gradle, lint e APK (build não solicitado).

## SPEC-012 — primeira pintura e recuperação da interface — 26/10/2026

| Comando/observação | Resultado |
|---|---|
| TDD instrumentado antes do overlay | `StartupRenderingTest` falhou porque não havia uma cobertura nativa da WebView. Após adicioná-la, a jornada para documento local ausente primeiro falhou: o handler só reconhecia a URL de entrada exata. A detecção passou a aceitar erros de documento da origem local e o retry volta sempre à entrada conhecida. |
| TDD do gate AndroidX | `:app:testDebugUnitTest` falhou inicialmente com `Unresolved reference StartupReadiness`; depois passou com dois testes de estado (splash retido até UI pronta e marcação idempotente). |
| `connectedDebugAndroidTest` com `StartupRenderingTest` | Uma repetição completa identificou uma asserção de timing: a Activity podia abrir já com React renderizado, tornando incorreto exigir que a cobertura ainda estivesse visível. O teste agora aceita cobertura visível ou a marca React já renderizada; não aceita WebView vazia sem cobertura. A jornada de erro/retry passou. |
| `mobile/scripts/build-debug.ps1` | Passou após corrigir a tentativa inicial de usar `windowLightNavigationBar` abaixo do API 27 e remover uma variante de tema que gerava referência implícita a `style/Theme`. Resultado final: Vitest 22/22, geração do AAR, `testDebugUnitTest`, `lintDebug` sem erros e `assembleDebug` concluídos. Aviso de SDK XML v4 permanece. |
| `gradlew.bat connectedDebugAndroidTest --no-daemon` com Temurin JDK 21 | Passou no AVD `AnimeCaos_API36` (Android 16/API 36): seis testes instrumentados, zero falhas, incluindo área segura, Keystore/bridge e os dois casos de startup/retry. |
| Instalação e início frio | `mobile/scripts/install-debug.ps1` instalou o APK. Depois de `adb shell am force-stop com.animecaos.mobile.debug` e `adb shell am start -n com.animecaos.mobile.debug/com.animecaos.mobile.MainActivity`, capturas aos 1 s e 2 s mostram a marca AnimeCaos em fundo escuro; aos 3 s a interface aparece com “Carregando títulos…”; aos 6 s há skeletons da descoberta, sem janela preta/cinza vazia. Capturas: 1 s (`artifacts/emulator-startup-1-api36.png`), 2 s (`artifacts/emulator-startup-2-api36.png`), 3 s (`artifacts/emulator-startup-3-api36.png`) e 6 s (`artifacts/emulator-startup-6-api36.png`). |
| APK instalado | `mobile/artifacts/AnimeCaos-debug.apk`, versionName `0.1.0-dev-debug`, package `com.animecaos.mobile.debug`, SHA-256 `31CD453E24F5B8A01396D088BA4B3A8124CA96476B1A3F414B740830B0A21B57`. Certificado debug; não é APK release assinado. `AndroidRuntime:E` não mostrou crash nessa sessão curta. |

O SplashScreen AndroidX permanece na inicialização até a primeira pintura React e a cobertura nativa continua até o callback visual da WebView. Uma falha do documento local ou timeout revela mensagem e retry. As capturas são do AVD, não do Moto g06. O AndroidX SplashScreen é utilizado com a dependência fixada em `core-splashscreen:1.2.0`; a regra segue a recomendação da [documentação oficial Android](https://developer.android.com/develop/ui/views/launch/splash-screen). A primeira tela útil ainda aguarda catálogo remoto e mostra estado de carregamento enquanto ele chega.

## SPEC-010 — área segura do Android — 25/10/2026

| Comando/observação | Resultado |
|---|---|
| Teste instrumentado antes da correção | Falhou como esperado: `WebView content overlaps the status bar`. Depois que a versão por padding passou, a captura visual ainda mostrou a barra de gesto sobre conteúdo; o teste foi fortalecido para verificar os limites geométricos reais da WebView e falhou em `WebView viewport starts behind the status bar`. |
| `gradlew :app:connectedDebugAndroidTest lintDebug assembleDebug --no-daemon` com JDK 21 | Passou no AVD `AnimeCaos_API36`, Android 16/API 36: quatro testes instrumentados, zero falhas, lint e assemble concluídos. O teste novo mede insets do sistema e posição/altura visíveis da WebView. |
| `gradlew :app:testDebugUnitTest --no-daemon` com JDK 21 | Passou após o build final da janela. |
| Instalação e inspeção visual | O APK atualizado foi instalado com `scripts/install-debug.ps1`. Capturas Home com insets (`artifacts/emulator-system-insets-api36.png`) e conteúdo rolado até as configurações (`artifacts/emulator-system-insets-bottom-api36.png`) mostram marca/abas abaixo da status bar e conteúdo acima da barra de gesto. AVD apenas; aparelho Moto g06 indisponível nesta execução. |
| Verificação do APK instalado | `aapt` confirmou package `com.animecaos.mobile.debug`, minSdk 26, targetSdk 36; `apksigner verify` confirmou assinatura v2 de desenvolvimento, fingerprint SHA-256 `254b17f279812ed7748e2b517c5cc234acc417d22eaf3d17506c3d5c7416be95`; `zipalign -c -P 16 4` passou. APK debug: 92.844.477 bytes, SHA-256 `6985E9A2CE73FCEB580086203771C7C4FA07B2DD9A995042177BEC521A87AD93`. Não é release. |
| `mobile/frontend`: `npm exec -- tsc --noEmit`; `npm test -- --run --reporter=dot` | Passou; 22 testes Vitest. |
| `mobile/core`: `go test ./...`; `go vet ./...`; raiz: `go test ./...` | Passaram. Esta alteração não muda bridge nem domínio Go. |

O host agora reduz o tamanho da WebView com margens do container calculadas de `systemBars` e `displayCutout`. Padding isolado não atendia ao critério visual; a validação foi alterada para comprovar limites medidos da view.

## Etapa 3 — auditoria inicial da receita de mídia — 25/10/2026

| Comando/observação | Resultado |
|---|---|
| `docker info --format '{{.ServerVersion}} {{.OSType}} {{.Architecture}}'` | Docker Desktop respondeu `29.8.2 linux x86_64`. O serviço não estava iniciado no início; abrir o Docker Desktop o tornou acessível. O cliente WSL ainda informa que integração Linux não está habilitada, então as chamadas de container são feitas pelo host Windows. |
| `docker run --rm hello-world` | Passou. A imagem foi obtida e executada; digest reportado `sha256:11a3eb1597e864c51b3f56733cb2e8a90bf0c284bfc05f9444d81c558bc848aa`. |
| `docker pull ubuntu:24.04`; `docker image inspect ubuntu:24.04` | Passaram; imagem candidata identificada por `sha256:68ee22004a9109b44973313b02ff7b1de250f1de0f5ecb628d73f579aaff33ac`. Ainda não contém a toolchain Android Linux. |
| Checkout de auditoria `mpv-android` | Checkout temporário fora do repositório foi fixado e conferido em `73a7c69e5f3d9a7e9b3a27e38ca5a8ed702cf866`. `depinfo.sh` usa FFmpeg `n9.0.2` e NDK r30, mas `ffmpeg.sh` habilita `--enable-gpl` e `--enable-version3`; `download-deps.sh` deixa branches de `dav1d`, `libass`, `libplacebo`, curl e mpv móveis. Não foi executado build nativo upstream. |
| Tags candidatos verificados com `git ls-remote` nos repositórios oficiais | MPV `v0.41.0` resolve para commit `41f6a645068483470267271e1d09966ca3b9f413`; FFmpeg `n9.0.2` resolve para commit `946fcce07b6dcd0331c8cc609192aeff5e1924f8`. Pins estão registrados como candidatos em SPEC-011, ainda não são lock final nem prova de compatibilidade. |
| `python mobile/native/scripts/validate_media_lock.py --lock mobile/native/media.lock.json` | Passou na validação estrutural do lock candidato: commits SHA, digest de imagem, pins de pacotes, SDK/NDK, ABIs, flags FFmpeg e muxers HLS. Isto valida declarações, não o resultado do build nem a licença do artefato. |
| `python mobile/native/scripts/fetch_media_sources.py --lock mobile/native/media.lock.json --destination "$env:TEMP\animecaos-native-sources"` | Passou para os 13 componentes e respectivos gitlinks. Uma primeira tentativa encontrou HTTP 503 no GitLab ao buscar libxml2; uma tentativa posterior passou sem trocar a fonte/pin. |
| `python -m unittest discover -s mobile/native/tests -p 'test_*.py' -v` | Passou: 19 testes (9 do lock, 2 do fetcher local, 2 do patcher, 4 do parser ELF e 2 do normalizador CRLF). REDs iniciais do fetcher, patcher, ELF e normalizador falharam antes da implementação. Fixtures não provam a completude binária da receita. |
| `docker build --platform linux/amd64 -f mobile/native/Dockerfile -t animecaos-media-build:ubuntu24.04-meson1.11.0 mobile/native` | `BUILD` passou. A imagem usa o digest Ubuntu do lock, versões apt fixadas e Meson 1.11.0 extraído de wheel verificado por SHA-256; transitivos apt ainda não foram validado em snapshot imutável. |
| Download `https://dl.google.com/android/repository/android-ndk-r29-linux.zip` | O arquivo de 783.549.481 bytes conferiu com SHA-1 `87e2bb7e9be5d6a1c6cdf5ec40dd4e0c6d07c30b` publicado no manifesto oficial de repositório SDK. Um verificador em `build_media.sh` repete a checagem antes de extrair. |
| `python mobile/native/scripts/apply_media_recipe.py` em cópia temporária do checkout upstream | Passou; diff confirma NDK r29, API 26, flags FFmpeg sem GPL/version3/nonfree e MPV com `-Dgpl=false`, Lua/libcurl desativados, libass/libplacebo habilitados. O patcher tem fixture que recusa drift antes de gravar qualquer arquivo. |
| `mobile/native/scripts/run_media_build.ps1 -PrepareOnly` | Passou: conferiu pacotes, commits/submódulos, preparou as fontes no armazenamento Linux do container, aplicou patch e extraiu NDK r29; `source.properties` confirmou `29.0.14206865`. Uma tentativa anterior que copiava no volume Windows foi interrompida por lentidão de I/O. |
| `docker run --rm -v "${PWD}:/repo:ro" animecaos-media-build:ubuntu24.04-locked -n /repo/mobile/native/scripts/build_media.sh`; parser PowerShell de `run_media_build.ps1` | Bash `-n` e análise sintática PowerShell passaram. |
| `python mobile/native/scripts/validate_native_outputs.py` com os textos ELF sintéticos da suíte | Parser aceita ARM64/x86_64 com todos os `PT_LOAD` alinhados em pelo menos 16 KB e rejeita arquitetura incorreta, segmento desalinhado e ELF sem `PT_LOAD`. Validação das bibliotecas compiladas ainda pendente. |
| Primeiro `mobile/native/scripts/run_media_build.ps1 -BuildCores 2` | Falhou ao executar `mbedtls.sh`: `/bin/bash: -\r: invalid option`. A cópia pelo Git no Windows preservou CRLF no shebang. A etapa não produziu bibliotecas. `normalize_scripts.py` foi acrescentado com teste red/green e é aplicado no staging Linux; build repetido ainda pendente. |
| Segundo `mobile/native/scripts/run_media_build.ps1 -BuildCores 2` | A normalização funcionou (`547` scripts corrigidos), mas o `make no_test` do upstream mbedTLS ainda constrói o binário de testes e falhou ao importar `jinja2`. O runner parou antes de produzir/instalar `.so`. A receita patchada agora compila apenas `make lib` e instala headers/bibliotecas sem ativar o alvo de testes; 19 testes Python continuam verdes. Repetição pendente. Log: `artifacts/native/build-20261025-213709.log`. |
| Terceiro `mobile/native/scripts/run_media_build.ps1 -BuildCores 2` | mbedTLS compilou as três bibliotecas estáticas e dav1d compilou `libdav1d.a`. FFmpeg `configure` falhou com mensagens `eval: <codec>\r =yes: not found`; arquivos C usados para derivar nomes de componentes ainda estavam CRLF. Nada foi copiado como output final. Log: `artifacts/native/build-20261025-213940.log`. O normalizador foi ampliado para `.c`, `.h` e arquivos de build texto; 19 testes passaram. Repetição pendente. |

O gate está aberto, não concluído. A lock está marcada `candidate-not-built`; não há bibliotecas de mídia no APK nem playback Android. Os erros de shebang/Jinja/CRLF em listas de codec foram superados. O FFmpeg configure confirmou a licença LGPLv3 após o ajuste de política; a compilação seguinte expôs CRLF no arquivo `VERSION`, que gerava um cabeçalho C inválido. Veja a repetição atual e a regressão do normalizador abaixo. Depois de compilar, ainda será necessário inspecionar dependências/licenças/ELF e integrar libmpv/FFmpeg antes de qualquer afirmação de playback.

## SPEC-011 — ajuste de licença e nova receita FFmpeg — 26/10/2026

| Comando/observação | Resultado |
|---|---|
| `mobile/artifacts/native/build-20261025-214346.log` e checkout FFmpeg `946fcce07b6dcd0331c8cc609192aeff5e1924f8` | Quarto build passou pelos fontes C normalizados, compilou mbedTLS/dav1d/libxml2 e chegou ao FFmpeg configure. Ele abortou dizendo que mbedTLS é version3 sem `--enable-version3`. No `configure` fixado, mbedTLS pertence a `EXTERNAL_LIBRARY_VERSION3_LIST`; com `--enable-version3` e GPL desativado, o bloco de licença seleciona `LGPL version 3 or later`. |
| Red test da nova política de lock | O fixture esperado com `--enable-version3`, GPL/nonfree desligados e licença LGPL-3.0-or-later foi rejeitado pela antiga regra que proibia version3. Após alterar validador e patcher para exigir o modo LGPL-3 declarado, o teste passou e continua recusando GPL/nonfree e metadado de licença inconsistente. |
| `python -m unittest discover -s mobile/native/tests -p 'test_*.py' -v` | Passou em 26/10/2026: 24 testes de lock, patch, fetch, normalização CRLF e parser ELF. São testes dos validadores/fixtures; não demonstram bibliotecas construídas. |
| `python mobile/native/scripts/validate_media_lock.py --lock mobile/native/media.lock.json` | Passou; lock declara `LGPL-3.0-or-later` para FFmpeg e mantém `--disable-gpl`, `--disable-nonfree`, `-Dgpl=false` no MPV. |
| `mobile/native/scripts/run_media_build.ps1 -PrepareOnly` | Passou após a mudança de licença: pins e submódulos confirmados, 8.959 arquivos texto normalizados, patch aplicado e fontes/NDK preparados no container em `/tmp/animecaos-native/run-20261026T173742Z`. |
| Quinto `mobile/native/scripts/run_media_build.ps1 -BuildCores 2` | FFmpeg configure concluiu e escreveu `License: LGPL version 3 or later`; build ARM64 parou em `libavutil/ffversion.h`: `VERSION` com CRLF separou a string `9.0.2` em duas linhas. Log `artifacts/native/build-20261026-144253.log`; nenhum `.so` final. |
| Red/green do normalizador VERSION/RELEASE | Teste novo falhou primeiro: esperava `b"9.0.2\n"`, recebeu `b"9.0.2\r\n"`. `normalize_scripts.py` passou a incluir os nomes de arquivo sem extensão; o teste específico e as três provas do normalizador passaram. |
| Sétimo build `mobile/native/scripts/run_media_build.ps1 -BuildCores 2` | FFmpeg configure passou com LGPLv3, mas Fontconfig falhou: Meson 1.3.2 no container abaixo do mínimo 1.11.0 indicado por Fontconfig 2.18.3. Log `artifacts/native/build-20261026-145603.log`. |
| Oitavo build `mobile/native/scripts/run_media_build.ps1 -BuildCores 2` | Meson 1.11.0 passou e FFmpeg/Fontconfig iniciaram; FriBidi rejeitou linha vazia de `ArabicShaping.txt` com CRLF. Log `artifacts/native/build-20261026-150415.log`. |
| Nono build `mobile/native/scripts/run_media_build.ps1 -BuildCores 2` | FriBidi avançou após a correção anterior; falhou no parser de `BidiMirroring.txt` com CRLF. FFmpeg, Fontconfig e outras dependências já tinham compilado em ARM64 naquele processo. Log `artifacts/native/build-20261026-151152.log`. |
| TDD e verificação isolada do autotools de libunibreak | O fixture do patcher falhou antes da inclusão do passo condicional `NOCONFIGURE=1 ./autogen.sh`; suíte depois passou. Cópia isolada normalizada do checkout Git executou aclocal/autoheader/autoconf/libtoolize/automake/autoreconf e gerou `configure`. Foram necessários `.txt`, `.am` e `bootstrap` selecionados na normalização. |
| `python -m unittest discover -s mobile/native/tests -p 'test_*.py' -v`; `python mobile/native/scripts/validate_media_lock.py --lock mobile/native/media.lock.json` | Passaram antes da nova tentativa: 24 testes e lock válido. |
| Décimo build `mobile/native/scripts/run_media_build.ps1 -BuildCores 2` | Passou pelo FFmpeg, FriBidi, HarfBuzz, FreeType e libunibreak em ARM64; libass configure falhou porque `PACKAGE_VERSION` ficou multilinha. O diagnóstico adicionado imprimiu `config.log`: variável `VERSION='0.17.4` com quebra de linha. Log `artifacts/native/build-20261026-153049.log`, staging `/tmp/animecaos-native/run-20261026T183059Z`; nenhuma saída final validada. |
| Red/green do normalizador `RELEASEVERSION` | O teste existente para metadados de versão falhou ao esperar `b"0.17.4\n"` e receber `b"0.17.4\r\n"`. `normalize_scripts.py` agora inclui o arquivo sem extensão; teste de normalização e suíte nativa passaram. |
| Nova suíte e lock | `python -m unittest discover -s mobile/native/tests -p 'test_*.py' -v` passou com 24 testes; `validate_media_lock.py` também passou. |
| Décimo primeiro build `mobile/native/scripts/run_media_build.ps1 -BuildCores 2` | Pronto para nova execução após normalizar `RELEASEVERSION`; resultado ainda pendente. |

O uso de `--enable-version3` nesta configuração atualiza FFmpeg para LGPL-3.0-or-later; não habilita componentes GPL ou nonfree. A licença combinada ainda precisa de auditoria das saídas reais após um build completo. A lock segue `candidate-not-built` e o gate de reprodução permanece aberto.

## SPEC-009 — Minha Lista e histórico — 25/10/2026

| Comando/observação | Resultado |
|---|---|
| Ciclo red/green de UI e bridge | Vitest inicialmente falhou sem abas/handlers; o teste de scroll falhou com destino inacessível após abrir detalhes. Depois dos handlers e do cancelamento da rolagem anterior, a suíte passou. A validação visual adicional no AVD levou a um espaço de scroll para manter o título abaixo das abas fixas. |
| `npm exec -- tsc --noEmit`; `npm test -- --run --reporter=dot` em `mobile/frontend/` | Passaram; 22 testes Vitest em dois arquivos. Cobrem carregamento das abas, estados vazios, add/remove de favorito, exclusão por chave e rolagem ao trocar de tela. |
| `go test ./...`; `go vet ./...` em `mobile/core/` | Passaram nos quatro pacotes (`mobile`, `bridge`, `credentials`, `nativeactions`). Testes verificam chave canônica, remoção de disponibilidade temporária, persistência após reabrir Engine e remoção de histórico. DTO mobile acrescenta a chave na resposta; modelo salvo continua `domain.History`. |
| `go test -race ./...` em `mobile/core/` via WSL Ubuntu 24.04 | Passou após as alterações do Engine e fixtures, com Go 1.26.0 e CGO/GCC. |
| `go test ./...` na raiz | Passou nos pacotes desktop após as alterações compartilhadas anteriores. A UI React da raiz não foi alterada nesta fatia. |
| `mobile/scripts/build-debug.ps1` | Passou: `npm ci`, Vitest 22/22, TypeScript/Vite, AAR, Gradle unit, lint e `assembleDebug`. Aviso do processador Android sobre SDK XML v4 continua aparecendo sem falha. APK `0.1.0-dev-debug`, 92.844.477 bytes, SHA-256 `946B642636BA1E65A879EAC332ABF20EFFF12AEB63DD3861175242C16CAC0F3F`. |
| `gradlew connectedDebugAndroidTest --no-daemon` com AVD API 36 | Passou: 3 testes instrumentados, zero falhas/erros. Testa host/Keystore já existente; não simula remoção do histórico mobile. |
| Verificação do artefato | `aapt` confirmou `com.animecaos.mobile.debug`, versionCode 1, minSdk 26, targetSdk 36; `apksigner verify` passou com certificado debug SHA-256 `254b17f279812ed7748e2b517c5cc234acc417d22eaf3d17506c3d5c7416be95`; `zipalign -c -P 16 4` passou. Não é APK release. |
| Instalação e jornada final | `scripts/install-debug.ps1` instalou exatamente o APK acima no `emulator-5554`, AVD `AnimeCaos_API36`, Android 16/API36 x86_64, WebView 133. O APK abriu. Um título live de descoberta foi adicionado à Minha Lista, apareceu como card, aberto em detalhe e removido; a lista voltou ao vazio. O Histórico mostrou estado vazio, sem criar progresso. Capturas: Home (`artifacts/emulator-home-final-api36.png`), Minha Lista (`artifacts/emulator-current-state.png`), Histórico (`artifacts/emulator-history-final-api36.png`). No DOM após navegação, document/client width 320 e `scrollX=0`. `adb logcat -d -s AndroidRuntime:E` não mostrou crash observado nessa abertura. |

O histórico só apresenta itens já gravados pelo desktop/serviço que os tenha criado. A nova interface não escreve posição e não oferece ação de retomar porque o player Android permanece pendente. Moto g06 não estava na lista ADB ao instalar e validar esse APK; as capturas são do AVD, não de aparelho físico.

## SPEC-009 — Minha Lista, histórico e navegação após detalhes — 25/10/2026

| Comando/observação | Resultado |
|---|---|
| `npm exec -- tsc --noEmit`; `npm test -- --run --reporter=dot` | TypeScript passou; Vitest 22/22. Uma prova red demonstrou que mudar o teste para exigir scroll da seção falha sem implementação; verificação CSS falhou sem `scroll-margin-top`. |
| `go test ./...`; `go vet ./...` em `mobile/core/` | Passaram em `mobile`, `bridge`, `credentials` e `nativeactions`; valida persistência da lista, identidade `provider:id`, expurgo de disponibilidade transitória, leitura/remoção do histórico. |
| `wsl.exe -d Ubuntu-24.04 -- bash -lc "cd /mnt/d/dev/AnimeCaos/mobile/core && /usr/local/go/bin/go test -race ./..."` | Passou após a implementação do DTO de histórico com chave de remoção. |
| `go test ./...` na raiz | Passou em todos os pacotes desktop; a lógica compartilhada não recebeu alteração nesta fatia. |
| `mobile/scripts/build-debug.ps1` | `BUILD SUCCESSFUL`: `npm ci`, Vitest 22/22, TS/Vite, AAR, unit, lint e APK debug. Hash `946B642636BA1E65A879EAC332ABF20EFFF12AEB63DD3861175242C16CAC0F3F`, 92.844.477 bytes. |
| `gradlew connectedDebugAndroidTest --no-daemon` | AVD API36: 3 testes instrumentados passaram. |
| Instalação, navegação e integridade do APK | `install-debug.ps1` concluiu `Success`. `aapt`: package `.debug`, version 0.1.0-dev-debug, minSdk26/targetSdk36; `apksigner`: 1 signatário, fingerprint Debug `254b17f279812ed7748e2b517c5cc234acc417d22eaf3d17506c3d5c7416be95`; `zipalign -c -P 16 4` passou. Em WebView 320×640, um favorito live foi adicionado, apareceu na Minha Lista e foi removido; Histórico vazio sem progresso simulado. Capturas em `artifacts/emulator-home-final-api36.png`, `artifacts/emulator-current-state.png` e `artifacts/emulator-history-final-api36.png`. Moto g06 não estava conectado no smoke final. |

O histórico mobile só mostra dados já persistidos e remove pela chave canônica; a sessão player Android ainda não registra posição e não oferece retomada. A captura visual da lista confirma cabeçalho/card visíveis abaixo da barra de abas. A validação não prova reprodução nem histórico live populado.

## Busca Android e correção do layout da Home — 24/10/2026

| Comando/observação | Resultado |
|---|---|
| `go test ./...` e `go vet ./...` na raiz | Passaram após a extração da orquestração para `internal/catalogsearch`; os serviços desktop passam a chamar a mesma implementação. |
| `go test ./...` e `go vet ./...` em `mobile/core/` | Passaram; fixtures cobrem query inválida, serviço GraphQL local, provedor injetado, paginação e aviso de preflight. |
| `npm exec -- tsc --noEmit`; `npm test -- --run --maxWorkers=1` em `mobile/frontend/` | TypeScript passou; 15/15 testes Vitest, incluindo paginação/cancelamento/stale response e guarda CSS responsiva. |
| AVD API 36, WebView DevTools Protocol | Confirmado defeito visual: viewport CSS 320×640; coluna `.mobile-shell` atingia 2.644 px por contribuição intrínseca dos 40 cards em colunas; `scrollX=710` e painel central fora da viewport. Imagens dos cards carregadas no DOM, mas isso não validava a geometria visível. |
| Red/green da regressão CSS | O teste falhou com as regras anteriores; passou após definir coluna `minmax(0, 1fr)`, `min-width: 0` no grid/painel e limitar a área rolável horizontal. |
| AAR | `scripts/build-aar.ps1` recompilou sem erros após adicionar o pacote de busca e dependências dos provedores. |
| `mobile/scripts/build-debug.ps1` | Passou em 24/10 após build final da fatia; `npm ci`, Vitest 15/15, AAR, TypeScript/Vite, Gradle unit/lint/assemble. APK debug: 92.691.645 bytes; SHA-256 `1A12DE5E33CB1DCC943786DBC7EA8CF3687095CCC99A72E8DA259387EF85596B`. |

`catalog.search` reaproveita as regras `internal/catalogsearch.Candidates`. O APK final foi instalado e aberto no AVD API 36. `aapt` confirmou pacote debug/minSdk 26/targetSdk 36; `apksigner verify` passou com certificado de desenvolvimento SHA-256 `254b17f279812ed7748e2b517c5cc234acc417d22eaf3d17506c3d5c7416be95`; `zipalign -c -P 16 -v 4` passou. Isso não é assinatura de release.

A captura layout corrigido (`artifacts/emulator-layout-fixed-final-api36.png`) mostra marca, painel, duas prateleiras e cards dentro da viewport. No WebView API 36 (screen CSS 320×640), a medição após remover também `min-width:320px` foi `innerWidth=320`, `clientWidth=320`, `scrollWidth=320`, `scrollX=0`; painel com 280 px entre margens laterais de 20 px. A captura anterior que motivou a correção tinha grid de 2.644 px e `scrollX=710`.

A captura busca live (`artifacts/emulator-search-final-api36.png`) foi feita após digitar “Naruto” na UI do APK final: 20 cards carregados na página 1, aviso de preflight mostrado uma vez e `scrollWidth=clientWidth=320`. A paginação para página 2 já foi acionada no app e retornou um card naquela execução; conteúdo e quantidade são variáveis conforme o serviço, não fixture. Não foi validada reprodução/episódio nem fonte de mídia. `adb logcat -d -s AndroidRuntime:E` não mostrou crash durante a jornada.

## Detalhes e contas em largura estreita — 24/10/2026

| Comando/observação | Resultado |
|---|---|
| `mobile/core`: `go test ./...`, `go vet ./...`, `go test -race ./...` via WSL Ubuntu 24.04 | Passaram; fixture cobre provider direto, card AniList resolvido para fonte de episódios, identidade AniList preservada e temporada retornada. TDD primeiro falhou para `catalog.details` ausente e depois para provider `anilist` ser indevidamente negado; ambos foram corrigidos. |
| `mobile/frontend`: `npm exec -- tsc --noEmit`, `npm test -- --run --maxWorkers=1` | Passaram sem diagnósticos e 18/18 testes; detalhes, temporada 0 sem rótulo numérico, seleção de episódio sem playback, retry/vazio, cancelamento/stale-response e guardas de layout. |
| `mobile/scripts/build-debug.ps1` | Passou: `npm ci`, 18 Vitest, AAR, Vite/TypeScript, Gradle unit/lint/assemble. APK final `0.1.0-dev-debug`, 92.811.453 bytes, SHA-256 `A275C29726E7EE26308992A784920B8366E6BBCCC06FDB31D588D87FFED66F04`. |
| `connectedDebugAndroidTest lintDebug --no-daemon` no AVD API36 | Passou: 3 testes instrumentados, zero falhas; lint passou. |
| Validação do APK final | `aapt` confirmou `com.animecaos.mobile.debug`, minSdk 26 e targetSdk 36; `apksigner verify` passou com o certificado Debug SHA-256 `254b17f279812ed7748e2b517c5cc234acc417d22eaf3d17506c3d5c7416be95`; `zipalign -c -P 16 -v 4` passou. Certificado continua de desenvolvimento. |
| Jornada final no AVD | Busca live “Naruto” → toque em card → `Detalhes de Naruto`; API retornou 220 episódios em quatro temporadas. Tocar episódio mostrou “A reprodução ainda não está integrada no Android”; Voltar retornou à busca. Durante detalhe e retorno, `scrollWidth=clientWidth=320`, `scrollX=0`. Screenshot: detalhes no AVD (`artifacts/emulator-details-final-api36.png`). Nenhum erro `AndroidRuntime` apareceu no logcat dessa jornada. |

Essa jornada exercitou um título e resposta live na API 36 x86_64. Não comprova resultados para todos os provedores, episódios, codecs ou aparelhos. A origem exata do resultado Naruto não foi apresentada pela interface e, portanto, não é atribuída aqui.

## Baseline desktop desta execução — 23/10/2026

| Comando | Resultado |
|---|---|
| `go test ./...` na raiz | Passou em todos os pacotes no Windows amd64. |
| `go test -race ./...` na raiz | Não executou: `CGO_ENABLED=0` no Go Windows; nenhum resultado de race atribuído. |
| `npm exec -- tsc --noEmit` em `frontend/` | Passou sem diagnósticos. |
| `npm test -- --run` em `frontend/` | Passou: 1 arquivo, 35 testes. |
| `go test ./...` em `mobile/core/` após bridge inicial | Passou nos pacotes `mobile` e `mobile/bridge`. Antes da implementação do dispatcher, o teste falhou comportamentalmente para resposta correlacionada, allowlist e validação; a saída foi registrada na sessão de execução. |
| `go vet ./...` em `mobile/core/` | Passou após o dispatcher/engine inicial. |

## Build e smoke no emulador — 23/10/2026

| Comando/observação | Resultado |
|---|---|
| `scripts/check-environment.ps1` | Passou; Go 1.26.5, Node 24.18.0, Temurin JDK 21.0.12, API 36, Build Tools 36.1.0 e NDK 29.0.14206865 encontrados. |
| `scripts/build-aar.ps1` | Passou; `gomobile bind` gerou `animecaos.aar` para `arm64-v8a` e `x86_64`; o AAR local tem ~4,19 MB e fica ignorado pelo Git. `javap` confirmou os métodos `start`, `call`, `cancel`, `close`. |
| `mobile/frontend`: `npm exec -- tsc --noEmit`, `npm test -- --run` | Passou nesta retomada: 9 testes em 2 arquivos; inclui bridge, carregamento, cinco preferências, gravação serial, respostas atrasadas e retry após erro. |
| `mobile/core`: `go test ./...`; `go vet ./...` | Passou. Testes cobrem `system.ready`, `system.health.checked`, sequência, timeout, `system.cancel`, preferências válidas/inválidas, cancelamento aguardando lock e persistência após reabrir o Engine. |
| WSL Ubuntu 24.04: `/usr/local/go/bin/go test -race ./...` na raiz | Passou em todos os pacotes com Go 1.26.0, GCC 13.3 e CGO no Linux. É distinto do teste Windows, que não suporta race com `CGO_ENABLED=0`. |
| WSL Ubuntu 24.04: `go test -race ./...` e `go vet ./...` em `mobile/core/` | Passaram nos pacotes mobile e bridge com Go 1.26.0/CGO. |
| Raiz: `go test ./internal/store -run TestOpenMobileDoesNotImportDesktopLegacyFiles` | Primeiro falhou porque `OpenMobile` ainda não existia; após a implementação passou. A fixture `config.json` permaneceu sem importação e sem alteração. |
| Raiz: `go test ./...` | Passou em todos os pacotes após a seleção de driver e a nova API `OpenMobile`. |
| `mobile/android/gradlew.bat testDebugUnitTest lintDebug assembleDebug --no-daemon` com Temurin JDK 21.0.12 | Passou após regenerar o AAR; testes Kotlin executaram e lint terminou sem erros. Sete sugestões de versão permanecem. A execução sem fixar JDK selecionou Temurin 25.0.4 e falhou no parser de versão Java do Kotlin DSL; os scripts do projeto selecionam JDK 21. |
| APK `mobile/artifacts/AnimeCaos-debug.apk` (smoke inicial de bridge) | Hash da primeira versão, substituída por build posterior: `8BF64EB47BD218A3430EF7D09ED2A94F0C81AD9270A93EAAD1F98B1FC34C10FD`. |
| `aapt dump badging` e `apksigner verify --verbose --print-certs` | Passaram. Package `com.animecaos.mobile.debug`, `minSdk 26`, `targetSdk 36`, ABI ARM64/x86_64 no pacote, assinatura Android Debug RSA-2048; SHA-256 do certificado `254b17f279812ed7748e2b517c5cc234acc417d22eaf3d17506c3d5c7416be95`. Isso não é certificado de release. |
| `zipalign -c -P 16 -v 4` no APK e `llvm-readelf -lW` nas libs extraídas | Passaram. Os segmentos `PT_LOAD` de ARM64 e x86_64 mostram alinhamento `0x4000` (16 KiB); isso valida os artefatos, mas o emulador testado usa páginas de 4 KiB e não substitui teste em dispositivo de 16 KiB. |
| Tamanho do APK debug na inspeção inicial | 76.956.028 bytes. O bundle copia os assets públicos desktop para reutilização futura; otimização/separação de assets ainda não foi feita. |
| Emulador API 36 | `sdk_gphone64_x86_64`, Android 16/API 36, ABI `x86_64`, WebView `com.google.android.webview` 133.0.6943.137; criado como `AnimeCaos_API36`. |
| `scripts/install-debug.ps1` | Passou; o package `.debug` instalou e abriu no emulador API 36. |
| Captura `mobile/artifacts/emulator-api36.png` | Mostra “Aplicativo conectado”, Go 1.26.5, contrato 1 e `Evento Go #2: system.health.checked`. Isso comprova ida/volta de uma chamada e do evento Go→Kotlin→WebView→React no emulador. |
| `adb shell run-as com.animecaos.mobile.debug ls -l files/mobile` | Mostrou `state.db` de 4.096 bytes, `state.db-wal` e `state.db-shm` no sandbox privado após inicialização do Engine Android; evidencia abertura do banco no runtime do emulador. |
| Jornada Android de tema | Toque em “Alternar tema para escuro” mudou a tela e exibiu `Evento Go #3: settings.updated`. Após `am force-stop` e início de novo processo, a tela carregou `Tema atual: dark`; o banco e a pasta `downloads/` continuaram no sandbox. Capturas: `emulator-theme-saved.png` e `emulator-api36.png`. |
| `adb logcat -d -s AndroidRuntime` | Nenhum crash Java visível na abertura observada. Isso não substitui testes de longa duração nem valida serviços externos. |

## Preferências mobile expandidas — 23/10/2026

| Comando/observação | Resultado |
|---|---|
| Red test da tela de preferências | Vitest inicialmente falhou porque a tela só tinha o controle de tema. Após a implementação, os testes passaram. |
| `npm exec -- tsc --noEmit` e `npm test -- --run` em `mobile/frontend/` | Passaram: 9 testes em 2 arquivos. Cobrem tema, escala, áudio, concorrência, autoplay, ordem serial, resposta atrasada e retry de falha. |
| `mobile/scripts/build-debug.ps1` | Passou em 23/10/2026: npm ci, Vitest, bundle Vite, build AAR, Gradle unit tests, lint e assemble debug. Gradle `BUILD SUCCESSFUL` em 28s; aviso de incompatibilidade entre versão XML do SDK e ferramentas de processamento permaneceu. |
| APK debug produzido | `mobile/artifacts/AnimeCaos-debug.apk`, SHA-256 `36E8DB19F2EADE0BB19650C68AFD5D5E602262307F74F5C8377BD027102B3E91`. Assinatura é de debug; não é pacote de release. |
| Instalação | A primeira tentativa ocorreu antes do boot completo do emulador e o serviço Package Manager não estava pronto. Após `sys.boot_completed=1`, `scripts/install-debug.ps1` instalou e abriu o mesmo APK sem erro. |
| AVD `AnimeCaos_API36` | `emulator-5554`, x86_64, Android 16/API 36, WebView 133.0.6943.137, resolução reportada `320x640`, densidade 160 dpi. Screenshot `artifacts/emulator-settings-api36.png` mostra health real do Go e a tela de preferências expandidas. Isso não é o Moto g06 físico. |
| Jornada de áudio no APK | Selecionado “Dublado” pela UI WebView, encerrado o processo e reaberto o app; `emulator-settings-reopened-api36.png` mostra “Dublado” selecionado após a leitura do SQLite. O controle visível e a persistência sobreviveram à morte do processo. |
| Aviso de capacidades pendentes | Captura `artifacts/emulator-settings-disclaimer-api36.png` mostra a UI após rolagem e informa que player e fila de downloads ainda não estão conectados; portanto, as preferências de áudio/autoplay/concorrência ainda não produzem efeitos nesses serviços. |
| Verificação final do pacote | `aapt dump badging` confirmou `com.animecaos.mobile.debug`, versionCode 1, minSdk 26 e targetSdk 36; `apksigner verify` passou com assinatura debug (fingerprint SHA-256 `254b17f279812ed7748e2b517c5cc234acc417d22eaf3d17506c3d5c7416be95`); `zipalign -c -P 16 -v 4` passou. APK tem 76.956.028 bytes. |
| `adb logcat -d -s AndroidRuntime` após o smoke | Não mostrou crash da aplicação nessa abertura curta. Não é teste de longa duração nem validação no Moto g06. |

A validação de aparelho físico continua pendente (nenhum dispositivo físico apareceu no ADB). O APK de debug desta rodada foi validado visualmente no emulador para carregamento, controles e persistência de áudio. O tema do sistema após alteração do modo Android, rotação, fluxo de player, catálogo e demais recursos ainda não foram exercitados nesta rodada.

## Cofre de credenciais Android — 23/10/2026

| Comando/observação | Resultado |
|---|---|
| `go test ./...` na raiz após separar o keyring desktop | Passou em todos os pacotes. Windows Credential Manager/Secret Service continuam no driver `!android`; Android agora compila `System` como unavailable e exige injeção do broker. |
| `go test ./...` e `go vet ./...` em `mobile/core/` | Passaram, incluindo `mobile/credentials` e o teste de integração do Engine com requests nativos simulados. |
| `wsl.exe -d Ubuntu-24.04 -- bash -lc 'cd /mnt/d/dev/AnimeCaos/mobile/core && /usr/local/go/bin/go test -race ./...'` | Passou nos pacotes `mobile`, `mobile/bridge` e `mobile/credentials` com Go 1.26.0/CGO no Ubuntu 24.04. |
| `wsl.exe -d Ubuntu-24.04 -- bash -lc 'cd /mnt/d/dev/AnimeCaos && /usr/local/go/bin/go test -race ./...'` | Passou em todos os pacotes, incluindo `internal/securestore` e `internal/integrations`, com Go 1.26.0/CGO no Ubuntu 24.04. |
| `scripts/build-aar.ps1` | Passou com o novo broker e métodos privados ao host `CompleteCredentialRequest`, `CredentialGet/Set/Delete`; `keyring.go` não foi compilado no alvo Android. |
| `gradlew connectedDebugAndroidTest lintDebug --no-daemon` com `emulator-5554` | Passou: 3 testes instrumentados, 0 failures/errors. Round-trip AES-GCM/Keystore, substituição/exclusão, ciphertext sem token legível, validação de limites e Go→AAR→Application→Keystore→AAR→Go. Listener nativo não recebeu `credentials.request`. Android lint também passou. |
| `gradlew testDebugUnitTest --no-daemon` | Passou. |
| APK debug final desta rodada | `mobile/artifacts/AnimeCaos-debug.apk`, SHA-256 `55F1458260869CB81683E63007960047F06FC647D294459DAE4A606D12C2FF3D`, 81.908.732 bytes. `aapt` confirmou package `.debug`, versionCode 1, minSdk 26 e targetSdk 36. `apksigner verify` e `zipalign -c -P 16 4` passaram. Continua assinado com a chave Android Debug (fingerprint já indicada acima), não é release. |
| Instalação do APK recém-gerado | `scripts/install-debug.ps1` concluiu `Success` e abriu `MainActivity` no AVD API 36. `logcat -s AndroidRuntime` não mostrou crash da aplicação nessa abertura curta. |

O teste de cofre usa valores de fixture e não autentica contas. Em 24/10, `integrations.Accounts` foi composto no AAR com o broker e os métodos iniciais de perfil/login/logout; Custom Tabs e retorno ao app passaram builds e testes por fixture. O fluxo de navegador externo não foi clicado no emulador, nenhuma conta real foi autenticada e a sincronização de episódios ainda não foi ligada a uma jornada mobile. O aparelho físico segue ausente.

O emulador comprova a fatia vertical do host/bridge, chamada Go de health, evento assíncrono e persistência de tema/áudio após reabrir o processo. A bridge TS envia cancelamento no `AbortSignal`, Vitest verifica o envelope e o core Go testa a interrupção por `system.cancel`; a jornada ponta a ponta do cancelamento no Android ainda falta. O Moto g06 físico não apareceu no ADB. Autosave/retry das preferências implementadas passou; demais configurações desktop, diagnóstico completo e limpeza de cache continuam pendentes.

## Contas/OAuth por fixture e smoke no AVD — 24/10/2026

| Comando/observação | Resultado |
|---|---|
| `go test ./...` na raiz e em `mobile/core/` | Passou em todos os pacotes após a composição `integrations.Accounts` e o broker de ações externas. |
| `go test -race ./...` na raiz e em `mobile/core/` via WSL Ubuntu 24.04 | Passou com Go 1.26.0, `CGO_ENABLED=1`, GCC 13.3. A primeira execução expôs uma corrida no teste de evento; o teste foi corrigido para sincronizar por canal e a repetição passou. |
| `npm exec -- tsc --noEmit` e `npm test -- --run --maxWorkers=1` em `mobile/frontend/` | TypeScript passou; Vitest passou 10 testes em 2 arquivos, incluindo status/ação de conta por fixture, estado MAL bloqueado, preferências, concorrência de gravação e retry. |
| `scripts/build-aar.ps1` | Passou, AAR regenerado para ARM64 e x86_64 depois de ligar contas e o broker Custom Tabs. |
| `gradlew testDebugUnitTest connectedDebugAndroidTest lintDebug assembleDebug --no-daemon` com Temurin JDK 21 e AVD `AnimeCaos_API36` | `BUILD SUCCESSFUL`; política de URL OAuth Kotlin passou, os 3 instrumentados passaram e lint terminou sem erro. O aviso de versão XML do SDK permaneceu. |
| Fixtures Go de `internal/integrations/accounts_test.go` | Discord preservou PKCE, validação `state`/`iss`, troca e perfil fixture; callback só inclui o deep link fixo depois de completar. Nenhum código/token vai na URI `animecaos://oauth/complete`. AniList/MAL/Discord não foram autenticados com contas pessoais. |
| Política de URL `ExternalOpener`/`OAuthUrlPolicyTest` | Passou para as rotas exatas de autorização HTTPS AniList/MAL/Discord e recusou HTTP, subdomínios, userinfo, fragmento, porta 9443 e path arbitrário. |
| Instalação e smoke do APK atual | `adb install -r` passou; `MainActivity` abriu. `cmd package resolve-activity` resolveu `animecaos://oauth/complete` para `com.animecaos.mobile.debug/.MainActivity`; `am start` entregou a URI à instância já aberta. `adb logcat -d -s AndroidRuntime:E` não mostrou crash. Isso valida o intent filter; não simula um login real no navegador. |
| Inspeção do APK atual | `aapt dump badging`: `com.animecaos.mobile.debug`, versionCode 1, minSdk 26, targetSdk 36. `apksigner verify` passou com fingerprint debug `254b17f279812ed7748e2b517c5cc234acc417d22eaf3d17506c3d5c7416be95`; `zipalign -c -P 16 -v 4` passou. APK: 91.140.381 bytes, SHA-256 `EE5B17F9312DECCD38DECEB0D39F06E0495A2941080C64B753737715C5379111`. Debug, não release. |
| Captura `artifacts/emulator-accounts-final-api36.png` | Tela rolada mostra status desligado e ações AniList/Discord; MAL mostra “Configuração pendente”. AVD x86_64/API 36, não é o Moto g06 físico. |

Pendências desta etapa: não foi iniciada sessão em Custom Tabs nem houve callback externo live; login real segue deliberadamente adiado. MAL novo login aguarda uma configuração segura do cliente fornecida pelo usuário. Rich Presence Android, renovação/sincronização em jornada de aparelho, validação física e o fluxo completo de cancelamento Android ainda não foram exercitados.

## Descoberta inicial e APK atualizado — 24/10/2026

| Comando/observação | Resultado |
|---|---|
| TDD do contrato de descoberta em `mobile/core` | `catalog.discover` primeiro falhou com `method_not_allowed`; depois de ligar `Engine` a `integrations.Metadata.Discover`, o teste GraphQL local passou e verificou IDs, título, capa, nota, ano, episódios e coleção vazia. |
| `go test ./...` na raiz e `mobile/core`; `go vet ./...` em ambos | Passaram em Windows amd64. |
| `/usr/local/go/bin/go test -race ./...` na raiz e em `mobile/core`, via WSL Ubuntu 24.04 | Passaram em todos os pacotes. |
| Red test da apresentação de nota | Vitest falhou quando o aceite esperava `8.3/10`, revelando que a UI exibia `83%` apesar do domínio normalizar notas AniList para escala 0–10. A renderização foi corrigida. |
| `mobile/frontend`: `npm exec -- tsc --noEmit`; `npm test -- --run --maxWorkers=1` | Passaram; 2 arquivos, 11 testes. Inclui descoberta, erro/retry e nota 8.3/10. |
| `scripts/build-aar.ps1` | Passou; AAR regenerado para ARM64 e x86_64 com o handler Go de descoberta. |
| `gradlew.bat testDebugUnitTest connectedDebugAndroidTest lintDebug assembleDebug --no-daemon` com JDK 21 e AVD API 36 | `BUILD SUCCESSFUL`; os 3 testes instrumentados, unit tests, lint e empacotamento passaram. Aviso de compatibilidade XML do SDK permanece. |
| APK final desta rodada | `artifacts/AnimeCaos-debug.apk`, 91.219.229 bytes, SHA-256 `B8044338B45CF293342BD2F06F8AE9855F8C1824887E8363123A810B7EC9D160`. Package `.debug`, versionCode 1, minSdk 26, targetSdk 36, ABIs ARM64/x86_64. Certificado debug SHA-256 `254b17f279812ed7748e2b517c5cc234acc417d22eaf3d17506c3d5c7416be95`; não é chave de release. `apksigner verify` e `zipalign -c -P 16 -v 4` passaram. |
| Instalação e execução | `scripts/install-debug.ps1` instalou com sucesso no AVD `AnimeCaos_API36` (Android 16/API 36, x86_64, WebView 133.0.6943.137). Processo continuou ativo e `adb logcat -s AndroidRuntime:E` não mostrou crash nessa sessão curta. |
| Resposta da Home no APK | Inspeção do DOM via Chrome DevTools Protocol mostrou as prateleiras “Em alta” e “Temporada atual”, com os títulos da AniList, notas na escala `x/10` e imagens carregadas. O SQLite guardou `discover:2026:FALL` com soft expiry em 24/10/2026 09:34 UTC e hard expiry em 31/10/2026 05:34 UTC, criado durante esta execução após a abertura do app. A interface não mostrou aviso de fallback. Não foi capturado status HTTP/HAR. |
| Captura visual após resposta | `artifacts/emulator-discovery-api36.png` ficou preta na área do WebView embora o DOM inspecionado contenha a página. A validação dos dados no runtime passou; a validação visual por framebuffer não passou e precisa de diagnóstico. |

Pendências de Home: busca contextual/global e paginação, toque em card, detalhes/temporadas/episódios, retomada/histórico, fallback AniList exercitado sob falha, acessibilidade e validação visual no Moto g06. A resposta desta seção confirma somente a descoberta inicial.

## Comandos planejados e a fixar em scripts

- `mobile/scripts/check-environment.ps1` / `.sh`: JDK, Go, Node, SDK, NDK e ABI.
- `mobile/scripts/test-core.ps1`: `go test ./...` e `go vet ./...` em `mobile/core`.
- `mobile/scripts/test-desktop-regression.ps1`: `go test ./...`, race quando CGO suportado, `tsc` e Vitest na raiz.
- `mobile/android/gradlew.bat testDebugUnitTest lintDebug assembleDebug`.
- Testes instrumentados em emulador API 26/API 36 e dispositivo físico; API 36 foi criada. API 26 e dispositivo físico ainda pendentes.
- Verificações nativas: `readelf -lW`/`llvm-readelf`, `zipalign -c -P 16`, `apksigner verify`, `apkanalyzer` e evidência de reprodução, conforme ferramentas instaladas.

## Registro de jornadas

Não existe ainda jornada de catálogo/mídia Android. Resultados novos devem registrar aparelho/API/ABI/WebView, comando, duração, estado da rede, mídia/provedor, observação de áudio/vídeo/seek, artefato e limitações. Captura de tela sozinha e evento “play solicitado” não confirmam reprodução.

## Registros vindos do TESTING da raiz

Até 05/12/2026 estas duas rodadas ficavam em `docs/TESTING.md` na raiz. Foram movidas sem alteração de resultado; os comandos citam a raiz do repositório como diretório de trabalho.

### Regressão Android de contas — 24/10/2026

O construtor compartilhado de `integrations.Accounts` passou a aceitar uma função de abertura do navegador e os testes fixture verificam retorno deep link fixo, sem alterar os grants desktop.

| Comando | Resultado |
|---|---|
| `go test ./...` no Windows amd64 | Passou em todos os pacotes Go após a alteração compartilhada. |
| `wsl.exe -d Ubuntu-24.04 -- bash -c "export PATH=/usr/local/go/bin:/usr/bin:/bin; export CGO_ENABLED=1; export CC=gcc; cd /mnt/d/dev/AnimeCaos; /usr/local/go/bin/go test -race ./..."` | Passou em todos os pacotes na raiz com Go 1.26.0/GCC 13.3. |
| `go test ./internal/integrations` e `go test ./...` em `mobile/core/` | Passaram. Fixture Discord verifica PKCE, callback, perfil e retorno ao Android; os testes do bridge cobrem os métodos de conta e o handoff nativo. |
| `mobile/core`: `go test -race ./...` via WSL | Passou após corrigir uma corrida na sincronização do teste do broker. |
| Testes da UI e Android | Vitest 10/10, TypeScript sem diagnósticos, testes unitários Gradle e instrumentados 3/3, lint e assemble passaram. Evidência detalhada, APK e limitações nas seções acima. |

Não foi realizado login live ou alteração de conta externa. A validação no aparelho foi no AVD API 36; o Moto g06 físico segue pendente.

### Busca Android e layout da Home — 24/10/2026

- `go test ./...` e `go vet ./...` na raiz passaram após extrair `internal/catalogsearch`; `go test -race ./...` via WSL Ubuntu 24.04 passou em todos os pacotes.
- `mobile/core`: `go test ./...`, `go vet ./...` e `go test -race ./...` via WSL passaram. `mobile/frontend`: `npm exec -- tsc --noEmit` e Vitest 15/15 passaram.
- `mobile/scripts/build-debug.ps1`: passou com AAR, Vite, `testDebugUnitTest`, Android Lint e `assembleDebug`; APK debug final validado com `aapt`, `apksigner verify` e `zipalign -c -P 16 -v 4`, instalado no AVD API 36.
- A consulta live Naruto mostrou 20 itens na primeira página e avançou para a página 2 no app; isso confirma consulta de catálogo, não disponibilidade de episódio. A captura e as medidas após a correção CSS estão nas seções acima.
- `catalog.details` live abriu Naruto com 220 episódios em quatro temporadas; tocar em episódio mostrou que playback não está integrado. `connectedDebugAndroidTest lintDebug --no-daemon` passou 3/3 na API 36 após a instalação do APK.
