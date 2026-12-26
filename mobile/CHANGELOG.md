# Changelog Android

## 25/12/2026 — downloads offline de episódios e temporadas (3.1.0)

- **Downloads offline no app:** o usuário pode baixar um episódio, a temporada selecionada ou todos os episódios de um anime pelos detalhes e assistir depois sem internet em **Biblioteca → Downloads**. Cada episódio mostra status/progresso e ações de baixar, cancelar, remover ou tentar novamente; a aba Downloads toca episódios concluídos com o áudio original do download ("Assistir offline") e repete `failed` no mesmo áudio. O autoplay offline avança para o próximo episódio concluído do mesmo anime e do mesmo áudio, sem consultar o catálogo online.
- **Backend Go (`mobile/core/downloads.go`):** registros no bucket SQLite `downloads` com chave `provider:episodeID` e estados `queued`, `starting`, `downloading`, `completed` e `failed`; áudio normalizado para `legendado`/`dublado` e erro limitado a 320 caracteres. `download.list`, `download.enqueue` (até 500 episódios por chamada, retry de `failed`, ignora `completed`/ativos) e `download.remove` ficam na allowlist compartilhada; `download.claim`, `download.update`, `download.sync` e `download.plan` são exclusivos de `CallHost` (recusados pela WebView). A fila mantém um download ativo por vez, preserva a ordem de temporada/episódio em empates de horário e emite `download.request`, `download.cancel` e `download.changed`.
- **Plano offline (`mobile/core/playback.go`):** `player.prepare` e `player.plan` preferem um download `completed` cujo áudio case com o pedido, sem consultar o catálogo online; o plano `player.open` leva `offline:true` e `downloadKey` sem `sources`, e o ack ao JS leva `offline`/`downloadKey` sem URLs. Se o áudio pedido não for o baixado, o Go tenta o caminho online. O próximo episódio do autoplay offline é o próximo episódio concluído do mesmo anime e áudio.
- **Host Kotlin:** `DownloadStore.kt` mantém singleton do processo com `SimpleCache` sem evicção em `filesDir/downloads/cache`, `DefaultDownloadIndex`, `DownloadManager` com `maxParallelDownloads(1)`, `minRetryCount(3)` e `resumeDownloads()`; `AnimeDownloaderFactory` reconstrói headers/User-Agent/timeouts a partir do JSON `{"headers":{...}}` guardado em `DownloadRequest.data` e escolhe `HlsDownloader.Factory` ou `ProgressiveDownloader`. `DownloadCoordinator.kt` escuta eventos do Go, roda `download.sync` no início do Engine (reconciliação com o índice nativo), chama `download.claim → download.plan`, prepara a mídia com `DownloadHelper.Factory` e envia ao `DownloadService`; o listener do `DownloadManager` atualiza o Go com throttle e dispara o próximo claim, e `pendingCancels` evita adicionar um pedido cancelado durante o preparo. `AnimeCaosDownloadService.kt` é um `DownloadService` Media3 em primeiro plano do tipo `dataSync` com notificação de progresso. O manifesto declara `FOREGROUND_SERVICE`, `FOREGROUND_SERVICE_DATA_SYNC` e `POST_NOTIFICATIONS` e o serviço `AnimeCaosDownloadService`.
- **Player offline (`PlayerActivity.kt`):** para plano `offline`, exige download nativo em `STATE_COMPLETED`, usa `CacheDataSource.Factory` somente leitura com upstream `OfflineOnlyDataSource` (sempre falha, sem cair na rede) e `DownloadHelper.createMediaSource`; cache ausente/incompleto mostra erro local com retry. `MainActivity.kt` passou a usar as strings de splash com o nome Anime Caos Edition Mobile.
- **Interface:** `types.ts` ganhou `DownloadStatus`, `DownloadItem` e `offline`/`downloadKey` no ack do player; `ui.tsx` ganhou o ícone `download`; `App.tsx` carrega `download.list` e recarrega em `download.changed`, enfileira em blocos de 100 episódios, adiciona "Baixar todos" e "Baixar temporada X" nos detalhes, ações por episódio e a aba Downloads na Biblioteca; `style.css` ganhou estilos das ações/status e a barra de abas da Biblioteca passou a rolar horizontalmente em telas estreitas quando necessário.
- **Build e artefato:** `versionCode 3`, `versionName 3.1.0` mantidos. AAR regenerado com 20.764.301 bytes; release `mobile/artifacts/AnimeCaosEditionMobile-3.1.0.apk` (cópia em `../AnimeCaosEditionMobile-3.1.0.apk`) com 34.504.874 bytes, SHA-256 `DEFF20E5C47AF47C2B1E92717E0FB1F4021E219745C0BD148ABB9F531D8F7915`, assinado em v2 com o mesmo certificado `CN=AnimeCaos Mobile` (SHA-256 `1d1bf7057427174492552c7feb672aad0a7fe3175cb6bcdf2b564c82b890d73a`).
- **Validação:** em `mobile/frontend`, `tsc --noEmit` sem diagnósticos e Vitest 22/22 (17 em `App.test.tsx`, incluindo baixar episódio/temporada/todos, lista Downloads, reprodução offline, uso do áudio baixado com Ajustes em outro áudio, evento de progresso/remoção e retry preservando áudio, + 5 em `bridge`); em `mobile/core`, `gofmt -l .` sem saída, `go vet ./...` e `go test -count=1 ./...` passaram nos quatro pacotes (`mobile 0.791s`, `bridge 0.032s`, `credentials 0.051s`, `nativeactions 0.031s`); `gomobile bind` gerou o AAR; `gradlew :app:assembleRelease :app:testDebugUnitTest :app:lintRelease --no-daemon` via `subst X:` terminou com `BUILD SUCCESSFUL in 1m 22s`, testes unitários Gradle 5/5 e `lintRelease` com 0 erros e 17 avisos; `apksigner` confirmou v2, `zipalign -c -P 16` confirmou alinhamento e `aapt2` confirmou package/versão/label `Anime Caos Edition Mobile`, código nativo `arm64-v8a`/`x86_64` e as permissões/serviço de download no manifesto.
- **Limites:** um download ativo por vez; a preferência de concorrência ainda não altera esse limite; o áudio é fixado pelas configurações no momento de enfileirar; sem SAF/diretório escolhido, cota, limpeza automática, pausa/retomada em massa, download de mangá/CBZ ou `system.clearCache` para downloads. O app não pede `POST_NOTIFICATIONS` em runtime (em Android 13+ a notificação pode ficar oculta sem impedir o serviço). Serviços `dataSync` têm limite de execução no Android 15/16, então temporadas grandes e restrições de segundo plano precisam ser exercitadas em aparelho. O download real e a reprodução offline/em modo avião não foram testados em aparelho físico ou emulador nesta máquina; o APK 3.1.0 com downloads ainda não foi instalado, e a validação em aparelho continua coberta apenas pelo relato do usuário sobre o 3.0.2.

## 25/12/2026 — catálogo online AniList no app (3.1.0)

- **Catálogo online:** nova aba **Catálogo** entre Início e Busca navega o índice de animes da AniList (`type: ANIME`, `isAdult: false`) com busca por título, ordenação (A–Z, Relevância, Populares, Melhor nota, Recentes, Em alta), filtros de formato (TV, TV curta, Filme, OVA, ONA, Especial, Música), status, ano e gênero, grade de pôsteres, rolagem infinita (`IntersectionObserver`) e botão "Carregar mais títulos". Cada card abre os detalhes existentes; a disponibilidade nos provedores de vídeo continua sendo resolvida sob demanda por `catalog.details`/`player.prepare` quando o título ou episódio é aberto.
- **Contrato Go `catalog.browse`:** `mobile/core/catalog_browse.go` consulta `Page(page, perPage, pageInfo)` no GraphQL da AniList por `integrations.Metadata.Query` (mesmo cliente/gate do core), com 30 itens por página, cache SQLite privado de 30 min (stale de 7 dias), timeout de 35 s e erros `invalid_arguments`/`cancelled`/`catalog_timeout`/`catalog_unavailable`. O método entra na allowlist compartilhada (dispatcher `Call` da WebView e `CallHost`). Filtros e ordenação são validados por allowlist; `genre_in` recebe um gênero por vez. Sem `query`, "Relevância" cai para A–Z; com `query`, A–Z é promovido a `SEARCH_MATCH`, porque em sondagem live a AniList ignorou o texto de busca ao ordenar por `TITLE_ROMAJI` (para "one piece" retornou títulos sem relação, como `HUNGRY DAYS: Aoharu ka yo.`).
- **Limite da AniList (5.000 títulos por consulta):** a sondagem live mostrou que a AniList rejeita a página 167 com 30 itens (`Page depth exceeds maximum allowed for API requests (5000 entries)`) e ainda sinaliza `hasNextPage=true` na página 166. O Go limita a página a 166 (4.980 entradas), encerra `hasNext` na última página e em página sem itens, e a UI explica o limite orientando a filtrar por ano, formato ou gênero. "Todos os animes do mundo" não é uma lista fechada nem offline: é um catálogo online paginado e filtrado; disponibilidade, áudio e legenda só são verificados no provedor ao abrir o título ou episódio.
- **Interface:** `types.ts` ganhou `Tab` `"catalog"`, `CatalogPage` e `IconName` `"grid"`; `App.tsx` passou a ter seis abas (Início, Catálogo, Busca, Mangás, Biblioteca, Ajustes) e o texto de Ajustes mostra 3.1.0; `CatalogView.tsx` é autocontido (`active`, `onSelect`), cancela requisições antigas por `AbortController`, descarta respostas fora de ordem e cobre loading/erro/retry/vazio. `.tab-bar`/`.tab-button` foram ajustados para seis botões em telas estreitas e ganharam estilos de filtros/selects.
- **Versão e build:** `versionCode 3`, `versionName 3.1.0`. AAR regenerado com 20.717.022 bytes; release `mobile/artifacts/AnimeCaosEditionMobile-3.1.0.apk` (cópia em `../AnimeCaosEditionMobile-3.1.0.apk`) com 34.404.298 bytes, SHA-256 `0931A189EBFECBE1636AA6AEEC79F7763457DDE2F795B9C07098052D7407283A`, assinado em v2 com o mesmo certificado `CN=AnimeCaos Mobile` (SHA-256 `1d1bf7057427174492552c7feb672aad0a7fe3175cb6bcdf2b564c82b890d73a`).
- **Nome Anime Caos Edition Mobile:** o app foi renomeado de AnimeCaos para **Anime Caos Edition Mobile** no label do `AndroidManifest.xml`, no `<title>` do HTML, na marca `.brand-mark` do topo (com selo "Edition Mobile"), nas mensagens de inicialização e em Ajustes. O `applicationId` (`com.animecaos.mobile`), o scheme OAuth (`animecaos://`), o nome do certificado e o pacote Go ficaram inalterados para preservar atualização e integrações. O release foi reconstruído e revalidado (`tsc --noEmit`, Vitest 18/18, `assembleRelease`, `testDebugUnitTest` 5/5, `lintRelease` 0 erros/17 avisos, `apksigner`, `zipalign`, `aapt2` com label `Anime Caos Edition Mobile`). Os APKs antigos (3.0.2, o debug remanescente e `AnimeCaos-3.1.0.apk`) foram removidos; ficam apenas `AnimeCaosEditionMobile-3.1.0.apk` na raiz e em `mobile/artifacts/`, além da saída release atual em `mobile/android/app/build/outputs/apk/release/`.
- **Validação:** em `mobile/frontend`, `tsc --noEmit` sem diagnósticos e Vitest 18/18 (13 em `App.test.tsx`, incluindo navegação/filtros/paginação/detalhes e erro/retry do catálogo, + 5 em `bridge`); em `mobile/core`, `go vet ./...` e `go test -count=1 ./...` passaram nos quatro pacotes (inclui `catalog_browse_test.go`: argumentos inválidos, mapeamento GraphQL, variáveis de filtro, cache, promoção de ordenação, limite de página e erro de upstream); `assembleRelease`, `testDebugUnitTest` 5/5 e `lintRelease` (0 erros, 17 avisos) passaram com JDK 21 e `subst X:`; `apksigner verify`, `zipalign -c -P 16` e `aapt2 dump badging` confirmaram assinatura v2, alinhamento, `versionCode 3`/`3.1.0` e label `Anime Caos Edition Mobile`. Sondagem direta no GraphQL da AniList (fora do app) com a mesma query confirmou paginação, filtros (`format`, `seasonYear`, `genres`, `status`) e o limite de 5.000 entradas. O APK 3.1.0 ainda não foi instalado nem validado em aparelho/emulador; o relato do usuário cobre o 3.0.2.

## 25/12/2026 — app Android funcional: player nativo, mangás e nova interface

- **Player nativo:** `PlayerActivity` em Kotlin usa ExoPlayer/Media3 1.11.2 com `PlayerView`, HLS master para ABR, headers por fonte, fallback automático entre fontes, retomada pelo histórico, gravação de progresso a cada 10 s e em `onPause`/`onStop`/`onDestroy`, conclusão do episódio e autoplay do próximo. O player roda em paisagem imersiva e recebe o plano por memória do host, nunca por `Intent` ou pelo JS.
- **Contrato Go do player:** novos métodos `player.prepare`, `player.plan`, `history.save` e `system.clearCache`; `history.get` passou a devolver `duration`, `completed` e `progress` guardados em `history_meta`. `player.prepare` emite `player.open` ao host e devolve ao JS apenas um ack sem URLs. `player.plan`, `history.save` e `manga.page` ficam num dispatcher exclusivo do host (`Engine.CallHost`); o bridge da WebView (`Engine.Call`) os recusa com `method_not_allowed`. `Engine.PublishEvent` enfileira eventos do host (`history.changed`, `player.closed`, `player.state`) na mesma sequência do Go.
- **Fontes:** o catálogo mobile inclui AnimeFire, Otakulogia, AnimesFHD, SushiAnimes e OnlineCC; quando a fonte primária falha ou não oferece o áudio preferido, o planejador consulta `Catalog.ResolveCandidates` e ordena as fontes por áudio e altura. Sondagem live em 25/12/2026: AnimeFire (HLS), Otakulogia (MP4) e AnimesFHD (HLS/MP4) entregaram stream válido; SushiAnimes respondeu 404 e OnlineCC depende de navegador (sem equivalente Android).
- **Mangás:** métodos `manga.discover/search/category/chapters/pages/page/progress.get/progress.save` sobre o serviço MangaDex compartilhado. O host serve páginas pelo proxy `/manga/<chapterId>/<índice>` e capas de `uploads.mangadex.org` por `/mangacover/<url em base64url>` no `WebViewAssetLoader`, com o User-Agent exigido pela borda; URLs assinadas e headers ficam só no host. A UI ganhou leitura vertical com retomada de página, salvamento do progresso, navegação entre capítulos e "Continuar lendo".
- **Interface:** `App.tsx`/`style.css` reescritos para telas de celular, com navegação inferior (Início, Busca, Mangás, Biblioteca, Ajustes), destaque, prateleiras, "Continuar assistindo", busca paginada, detalhes com temporadas e episódios carregados em blocos de 60, Minha Lista, Histórico com remover/continuar, progresso de mangás, ajustes de tema/escala/áudio/autoplay, contas e limpeza de cache. Tema claro/escuro e escala usam CSS zoom; a marca `.brand-mark` continua sempre presente para o gate de renderização do host.
- **Build:** `versionName` passou a `3.0.2` (versionCode 2), alinhado ao pacote desktop de origem. `build.gradle.kts` aceita assinatura release por `ANIMECAOS_KEYSTORE_PROPERTIES` (ou `keystore.properties` local, ignorado pelo novo `android/.gitignore`); sem isso o release fica sem assinatura. `usesCleartextTraffic` passou a `true` para fontes HTTP. O APK release final é `mobile/artifacts/AnimeCaos-3.0.2.apk`, 34.364.022 bytes, SHA-256 `1632C3B4A3D4D8A7D0ECD3FC890D7807A16BC4CDC4C75237CA5A6473956B41BE`, assinado em v2 com certificado `CN=AnimeCaos Mobile` (SHA-256 `1d1bf7057427174492552c7feb672aad0a7fe3175cb6bcdf2b564c82b890d73a`). A chave fica fora do repositório em `C:\Users\SnyX\.animecaos\android-release\`.
- **Validação:** `tsc --noEmit` sem diagnósticos e Vitest 16/16 (2 arquivos); `go vet ./...` e `go test ./...` passaram em `mobile/core` (inclui novos testes de métodos exclusivos do host, `history.save`, progresso de mangá e `PublishEvent`); AAR ARM64/x86_64 recompilado; `assembleRelease` concluiu; `apksigner verify`, `zipalign -c -P 16` e `aapt2 dump badging` conferiram assinatura, alinhamento e metadados; `testDebugUnitTest` 5/5 e `lintRelease` com 0 erros e 17 avisos. Em relato do usuário de 25/12/2026, o APK foi instalado e usado em aparelho físico: abertura, Home/busca/detalhes, reprodução de vídeo, histórico/progresso em "Continuar assistindo"/Histórico e mangás funcionaram sem problemas ou travamentos relatados (modelo do aparelho e versão do Android não informados).
- **Limite:** nesta máquina não foi possível executar o APK em emulador: não há dispositivo ADB, o host não tem hipervisor habilitado (`HypervisorPresent=False`, WHPX desativado, AEHD indisponível) e o emulador API 34 em TCG ficou parado sem consumir CPU. Login real, autoplay do próximo episódio, fallback entre fontes, troca de áudio/legenda e atualização de versão em aparelho não foram confirmados individualmente; o teste `TestLiveProbe` só roda com `ANIMECAOS_LIVE_PROBE=1`.

## 05/12/2026 — contrato AniList compartilhado

- O login AniList do core compartilhado deixou de enviar `redirect_uri` e `state`, que o AniList recusa com `unsupported_grant_type` (issue #4 do desktop). A página do retorno local fornece o `state` da tentativa.
- O core compartilhado passou a usar o app Discord `1578955469748183052`; o login Discord Android depende da mesma configuração do Developer Portal. Login real no Android não foi testado.
- O teste do Engine segue o novo contrato; `go test`, `go vet` e `go test -race` do `mobile/core` passaram. Gradle, AAR e APK não foram regenerados.
- Detalhes em [`docs/TESTING.md`](docs/TESTING.md).

## 05/12/2026 — branch `android-mobile` e primeiro commit da área

- O código desta pasta, que até então só existia no working tree da `codex/android-mobile`, foi commitado na branch `android-mobile` (`dev` + `mobile/`). As adaptações do core Go para Android (`internal/store`, `internal/securestore`, `internal/integrations`) entraram na `dev`, de onde chegam aqui por merge.
- As entradas Android do changelog da raiz, as seções de riscos e achados de `docs/CODE_REVIEW.md` e duas rodadas de `docs/TESTING.md` foram movidas para este changelog, para [`docs/CODE_REVIEW.md`](docs/CODE_REVIEW.md) e para [`docs/TESTING.md`](docs/TESTING.md). A tabela-resumo por área foi para [`docs/FEATURE_PARITY.md`](docs/FEATURE_PARITY.md).
- `AGENTS.md` e o novo `CLAUDE.md` desta pasta explicam a regra da branch: commits só em `mobile/`, core pela `dev`.
- Scripts executáveis (`android/gradlew`, `native/scripts/*.sh`, `meson` e os `.py` com shebang) foram versionados com permissão de execução. Nenhum código mobile mudou nesta etapa.
- A regra `credentials/` do `.gitignore` da raiz deixava fora do Git o pacote `core/credentials/` (broker Go do cofre, sem segredos), e `mobile/core` não compilaria num clone. `core/.gitignore` reinclui a pasta; os testes Go de `mobile/core` passaram depois disso (ver [`docs/TESTING.md`](docs/TESTING.md)).

## 26/10/2026 — diagnóstico e normalização da receita nativa

- A imagem de mídia usa Meson 1.11.0 fixado por wheel PyPI e SHA-256, requerido pelo Fontconfig pinado.
- O staging normaliza arquivos Unicode e metadados Autotools que falharam em builds reais; o checkout Git do libunibreak agora gera `configure` por `autogen.sh`.
- Falhas de configure imprimem o trecho do `config.log`. O diagnóstico encontrou `RELEASEVERSION` CRLF no libass; o teste foi ampliado e a nova tentativa está pendente.
- 24 testes Python da receita passaram. Ainda não há bibliotecas de mídia finais nem playback Android.
- Detalhes e logs em [`docs/TESTING.md`](docs/TESTING.md) e [`docs/EXECUTION_STATE.md`](docs/EXECUTION_STATE.md).

## 26/10/2026 — inicialização sem janela vazia

- O host Android mantém o SplashScreen oficial até a primeira pintura React. A WebView fica coberta durante o handshake visual e erros no documento local oferecem retry.
- `StartupRenderingTest` cobre primeira pintura e recuperação depois de uma página local ausente; `StartupReadinessTest` cobre o gate do splash.
- No AVD Android 16/API 36, capturas frias mostram a marca durante os primeiros dois segundos e a interface carregando a partir do terceiro. APK debug SHA-256 `31CD453E24F5B8A01396D088BA4B3A8124CA96476B1A3F414B740830B0A21B57`; sem assinatura release.
- Evidências e limitações: [`docs/TESTING.md`](docs/TESTING.md).

## 25/10/2026 — área segura das barras do sistema

- A WebView foi dimensionada pelos insets Android para não ficar sob as barras de status/gesto ou recortes.
- Evidência do AVD e limite de aparelho físico em [`docs/TESTING.md`](docs/TESTING.md).

## Registros anteriores do changelog da raiz

Até 05/12/2026 estas entradas ficavam em `CHANGELOG.md` na raiz, levadas para lá pelo commit `b2f1d6a`. Foram movidas para cá sem alteração; algumas repetem, com mais detalhe, entradas acima.

### Android: toolchain e diagnósticos do build de mídia (26/10/2026)

- Meson 1.11.0 agora é fixado como wheel por SHA-256 porque Fontconfig 2.18.3 o exige. A normalização do staging cobre CRLF de metadados FFmpeg/libass, tabelas Unicode e arquivos Autotools; libunibreak gera `configure` no checkout Git.
- O runner preserva detalhes `config.log` em falhas. Um build real chegou ao libass e identificou `RELEASEVERSION` com CRLF; teste red/green adicionado, novo build ainda pendente.
- A suíte de ferramentas nativas passou 24 testes; nenhuma biblioteca final ou reprodução Android foi validada.
- Evidências em `mobile/docs/TESTING.md`, estado em `mobile/docs/EXECUTION_STATE.md` e especificação em `mobile/specs/011-android-native-media-build.md`.

### Android: inicialização sem quadro vazio (26/10/2026)

- O SplashScreen AndroidX fica visível até a primeira pintura React; a WebView recebe uma cobertura durante o primeiro quadro e oferece retry se a página local falhar. O teste instrumentado também cobre navegação para documento local inexistente e recuperação.
- Build debug, lint, testes unitários e seis testes instrumentados passaram no AVD API 36. Capturas frias mostram a marca nos primeiros dois segundos e a interface iniciando no terceiro. APK debug, não release: SHA-256 `31CD453E24F5B8A01396D088BA4B3A8124CA96476B1A3F414B740830B0A21B57`.
- `mobile/specs/012-android-startup-rendering.md` e `mobile/CHANGELOG.md` registram os requisitos e evidências.

### Android: licença explícita da receita de mídia (26/10/2026)

- A fonte FFmpeg fixada inclui mbedTLS na lista `EXTERNAL_LIBRARY_VERSION3_LIST`; sem `--enable-version3`, o configure aborta. A receita agora registra LGPL-3.0-or-later, mantém `--disable-gpl`/`--disable-nonfree` e valida licença/flags em conjunto.
- `mobile/native/media.lock.json` e SPEC-011 documentam o motivo. A compilação real ainda não produziu as bibliotecas finais; o gate continua aberto.

### Android: especificação inicial do build de mídia (25/10/2026)

- `mobile/specs/011-android-native-media-build.md` registra requisitos de pins, licenças, FFmpeg/libmpv para ARM64/x86_64 e validação real de playback.
- Docker no host foi habilitado e testado com container. A auditoria do build upstream mpv-android encontrou GPL/version3 ativos no FFmpeg e dependências em branches móveis, por isso essa configuração não foi copiada.
- `mobile/native/media.lock.json` registra commits candidatos, container/pacotes e toolchain Android; seu status continua `candidate-not-built`. Os 13 commits e submódulos foram buscados/verificados; libxml2 teve um HTTP 503 transitório e passou na tentativa seguinte. O NDK Linux r29 baixado correspondeu ao tamanho e SHA-1 do manifesto oficial.
- O container Docker foi construído. Validador, fetcher, patcher, verificador ELF e normalizador passaram 19 testes Python com fixtures. No terceiro ensaio, mbedTLS e dav1d compilaram; FFmpeg configure parou ao ler nomes C com CRLF. A normalização foi ampliada via TDD e ainda precisa ser validada no próximo build. Ver estado e evidências em `mobile/docs/TESTING.md` e `mobile/docs/EXECUTION_STATE.md`.

### Android: conteúdo respeita as barras do sistema (25/10/2026)

- A WebView agora recebe o padding calculado dos insets de status bar, navigation bar e recortes de tela; o conteúdo deixa de ficar por baixo da barra superior em target SDK 36.
- `SystemBarInsetsTest` reproduziu o defeito antes da correção e passou depois. Quatro testes instrumentados e Android lint passaram no AVD API 36; o APK debug foi instalado e a captura mostra a marca e as abas abaixo da status bar.
- APK de desenvolvimento, não release: SHA-256 `E4122BDEA7DFC66CB7BD7531057A689C75F85B6609E113B590E0AF5A105A958D`. Ver limitações e captura em `mobile/docs/TESTING.md`.
- Especificação: `mobile/specs/010-android-system-bar-layout.md`.

### Android: Minha Lista e histórico sem progresso simulado (25/10/2026)

- A bridge Go agora lê e atualiza Minha Lista no SQLite mobile com chave canônica `provider:id`; disponibilidade temporária não é persistida. A alteração sobrevive à reabertura do Engine.
- A interface ganhou navegação por toque entre descoberta, Minha Lista e histórico. Favoritos podem ser adicionados/removidos nos detalhes; o histórico mostra somente posição já persistida e permite remover um item.
- Enquanto player Android não registra progresso, histórico vazio é explícito e não há ação de retomar; o ponto salvo usa rótulo que não declara tempo assistido. Go core e frontend passaram fixtures (22 testes Vitest). O APK debug instalou no AVD API 36; um favorito live foi adicionado, conferido na Minha Lista e removido. A captura confirma a seção visível abaixo das abas fixas; build e smoke passaram, mas não incluem reprodução nem validação física.
- APK debug local: SHA-256 `946B642636BA1E65A879EAC332ABF20EFFF12AEB63DD3861175242C16CAC0F3F`, assinatura debug. Evidências em `mobile/docs/TESTING.md`.
- Especificação: `mobile/specs/009-mobile-library-and-history.md`.

### Android: Minha Lista e histórico sem progresso simulado (24/10/2026)

- Primeira implementação dos handlers SQLite e navegação por toque descrita acima. Nesta data apenas os testes de fixture estavam registrados; a validação do APK foi concluída em 25/10.
- Especificação: `mobile/specs/009-mobile-library-and-history.md`.

### Android: primeira navegação de detalhes e episódios (24/10/2026)

- Cards da descoberta e da busca agora abrem detalhes pelo método Go `catalog.details`, reutilizando `providers.Catalog.Details` e seu cache/seleção de variantes. Temporadas mantêm o número informado; a temporada não classificada aparece sem número.
- A tela tem loading, erro/retry, estado vazio, botão de retorno e seleção de episódio sem iniciar ou simular reprodução. Cancelamento de detalhe substituído e descarte de resposta antiga têm teste. Outro ajuste empilha as linhas de contas para eliminar overflow horizontal em telas estreitas.
- Contrato em `mobile/specs/008-android-catalog-details.md`. APK instalado no AVD API 36 abriu Naruto live com 220 episódios em quatro temporadas; viewport e documento permaneceram em 320 px. Não houve teste de reprodução.

### Android: pesquisa inicial e correção de overflow visual (24/10/2026)

- A pesquisa mobile agora chama a mesma orquestração Go de catálogo usada no desktop, com os quatro provedores, paginação, cancelamento, descarte de respostas antigas, mensagens de erro/retry e aviso de que reprodução não foi validada.
- A captura enviada pelo usuário confirmou cards cortados. A inspeção WebView identificou uma coluna principal de 2.644 px causada pela contribuição intrínseca das prateleiras, além de overflow residual pela largura mínima fixa. Grid, root e contêineres foram corrigidos; teste responsivo passou e o APK final no AVD API 36 confirmou `scrollWidth=clientWidth=320` e `scrollX=0`.
- A busca live “Naruto” no APK final retornou 20 cards na primeira página; a página 2 também foi carregada. O aviso de preflight aparece uma vez. Não é uma validação de episódio ou reprodução.
- Contratos em `mobile/specs/007-android-catalog-search.md`; consulta live Android, E1/preflight e outros fluxos de paridade seguem pendentes.

### Android: descoberta inicial conectada ao catálogo Go (24/10/2026)

- A Home Android agora chama `integrations.Metadata.Discover`, preservando as regras compartilhadas de AniList, fallback do catálogo público MAL e cache. A interface exibe prateleiras de descoberta, estados vazios, erro com retry e aviso de fallback.
- Testes Go usam resposta GraphQL fixture e verificam o mapeamento; TypeScript e 11 testes Vitest passaram. O APK debug foi instalado no AVD API 36 e o DOM exibiu dados atuais da AniList; a captura de framebuffer depois do carregamento ficou preta. Busca, detalhes, histórico e ação dos cards continuam ausentes.
- Contrato e limites registrados em `mobile/specs/006-android-discovery.md`.

### Android: primeiras ações de contas e OAuth (24/10/2026)

- O core Android agora compõe `integrations.Accounts` com o broker Keystore e expõe perfil, conexão e desconexão pelo bridge tipado. React mostra estado de AniList, MyAnimeList e Discord; AniList/Discord iniciam a autorização em Custom Tabs.
- O host aceita apenas origens HTTPS exatas dos provedores, correlaciona o resultado nativo e consome o evento antes da WebView. O callback loopback existente retorna ao app por `animecaos://oauth/complete` sem colocar código ou token no deep link.
- MyAnimeList continua indisponível para novo login até o usuário configurar o cliente OAuth; nenhum Client Secret é embutido. Testes usam fixtures e não autenticam contas reais. Rich Presence Android, login real e validação no Moto g06 continuam pendentes.
- Spec, matriz de paridade e evidências estão em `mobile/specs/005-mobile-oauth-and-accounts.md` e `mobile/docs/`.

### Início da área do projeto Android (23/10/2026)

- Definida a arquitetura Kotlin + AAR Go (`gomobile bind`) + React/TypeScript e registrado o plano completo, as especificações iniciais e a matriz de paridade em `mobile/`.
- Criado o core Go mobile com bridge JSON versionado, allowlist de método, limite de payload, resposta correlacionada, cancelamento e testes.
- Separada a abertura `store.OpenMobile`, que não importa arquivos legados; driver Android selecionado por build tag com `mattn/go-sqlite3`, mantendo `modernc.org/sqlite` no desktop. O AAR abriu o banco privado no emulador API 36.
- Criado o host Android inicial com Gradle 8.13, SDK/target 36, minSdk 26, WebViewAssetLoader, CSP e WebMessageListener restrito ao frame/origem local.
- O APK debug foi compilado/assinado, instalado no emulador API 36 e mostrou a resposta real do core Go e o evento assíncrono `system.health.checked` do Go até React. Essa fatia vertical não representa paridade; aparelho físico, cancelamento pela UI e integrações de produto seguem pendentes.
- O core Android abre a persistência SQLite privada sem importar dados legados e implementa `settings.get/save` com validação. A tela inicial de diagnóstico já grava o tema; o emulador preservou `dark` após o processo ser encerrado e iniciado novamente. As demais configurações e fluxos seguem pendentes.
- A tela Android agora expõe tema, escala, áudio preferido, quantidade de downloads simultâneos e autoplay. Autosave é serializado, erros oferecem retry e o tema `system` observa a preferência de cor do WebView. A própria tela avisa que áudio/autoplay/concorrência ainda não são consumidos porque player e fila mobile não foram integrados. Vitest 9/9 passou; APK debug novo foi instalado no emulador API 36, e a preferência “Dublado” sobreviveu a encerramento e reabertura do processo. Catálogo e demais fluxos continuam pendentes.
- Foi adicionado o broker Go de credenciais e o cofre Android AES-GCM com chave Android Keystore em armazenamento privado sem backup. O keyring desktop agora é excluído do build `android`; requests nativos são consumidos pelo host e filtrados antes dos listeners da WebView. Testes Go/race e instrumentação no AVD API 36 (3/3) passaram. O cofre ainda não foi integrado aos fluxos OAuth AniList/MAL/Discord.
- Resultados, hash, assinatura debug, ambiente e limitações estão em `mobile/docs/TESTING.md` e `mobile/docs/EXECUTION_STATE.md`.
