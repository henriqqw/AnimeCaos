# Revisão técnica — app Android

Riscos confirmados e achados corrigidos do app Android em `mobile/`. Até 05/12/2026 estas seções ficavam em `docs/CODE_REVIEW.md` na raiz; foram movidas sem alteração de conteúdo. A revisão do desktop e do core Go compartilhado continua em [`../../docs/CODE_REVIEW.md`](../../docs/CODE_REVIEW.md).

## Riscos ainda abertos

### [P1] Paridade de produto incompleta e fluxos não confirmados em aparelho (atualizado em 25/12/2026)

- **Evidência:** em relato do usuário de 25/12/2026, o APK release 3.0.2 foi instalado e aberto em aparelho físico; Home, busca e detalhes carregaram, vídeo reproduziu no player, histórico/progresso salvou em "Continuar assistindo"/Histórico e mangás funcionaram (capas, capítulos, leitura), sem problemas ou travamentos relatados. O modelo do aparelho e a versão do Android não foram informados, e o relato não é um log desta sessão. A rodada 3.1.0 adicionou a aba Catálogo online (AniList) e passou `tsc`, Vitest 18/18, `go vet`, `go test -count=1 ./...`, `testDebugUnitTest` 5/5, `lintRelease` (0 erros, 17 avisos), AAR, `assembleRelease` assinado, `apksigner`, `zipalign`, `aapt2` e sondagem direta da query na AniList; o APK 3.1.0 ainda não foi instalado nem exercitado em aparelho/emulador, e o emulador desta máquina ficou inoperante sem hipervisor.
- **Não confirmados individualmente em aparelho:** aba Catálogo do 3.1.0 (rolagem infinita, filtros, abertura de detalhes/player), login real (AniList/Discord/MAL), autoplay do próximo episódio, fallback entre fontes, troca de áudio/legenda e atualização de versão instalando por cima.
- **Paridade pendente de implementação:** downloads, arquivos locais, reprodução offline/CBZ, sincronização de assistido (limiar de 80% e remoto), Diagnose completo, resolver dinâmico (OnlineCC depende de navegador), MAL configurável e atualizador. Consulte [`FEATURE_PARITY.md`](FEATURE_PARITY.md).
- **Mitigação:** exercitar os fluxos não confirmados acima em aparelho e registrar em [`TESTING.md`](TESTING.md) com modelo/versão do Android e evidências, incluindo a instalação da 3.1.0; manter downloads/offline como pendentes até implementação.

### [P2] Chave release existe só nesta máquina — backup e teste de atualização pendentes (atualizado em 25/12/2026)

- **Evidência:** os APKs release 3.0.2 e 3.1.0 são assinados em v2 com o mesmo certificado próprio `CN=AnimeCaos Mobile, OU=Android, O=AnimeCaos, L=Sao Paulo, ST=SP, C=BR` (SHA-256 `1d1bf7057427174492552c7feb672aad0a7fe3175cb6bcdf2b564c82b890d73a`); a renomeação para Anime Caos Edition Mobile manteve o mesmo certificado e `applicationId`. O keystore e o `keystore.properties` estão fora do repositório, em `C:\Users\SnyX\.animecaos\android-release\`. A instalação em aparelho físico funcionou (relato do usuário, 25/12/2026), mas a atualização de 3.0.2 para 3.1.0 (ou qualquer versão seguinte) ainda não foi testada. Os APKs debug de outubro usavam certificado Android Debug e não servem de base de atualização.
- **Impacto:** perder o keystore ou a senha impede atualizar o app instalado com a mesma assinatura.
- **Ação:** guardar cópia segura do keystore e da senha; na próxima instalação em aparelho, instalar a 3.1.0 sobre a 3.0.2 mantendo o mesmo certificado e registrar o resultado em [`TESTING.md`](TESTING.md). `mobile/android/.gitignore` ignora `keystore.properties`, `*.jks` e `*.keystore` locais.

### [P3] Catálogo online limitado pela AniList e sem disponibilidade pré-verificada para "todos os animes" (25/12/2026)

- **Evidência:** a AniList limita cada consulta a 5.000 entradas (`total` máximo observado 5000 e HTTP 400 `Page depth exceeds maximum allowed for API requests (5000 entries)` na página 167 com 30 itens, mesmo com `hasNextPage=true` na 166). Em sondagem live, busca por texto (`one piece`) nas páginas 3 e 10 retornou 0 itens com `total` 60 e 270, e o filtro `TV`+`seasonYear=2020` na página 11 retornou 0 itens com `total` 300. O índice só lista `type: ANIME` e `isAdult:false`; a existência do título nos provedores de vídeo (AnimeFire, Otakulogia, AnimesFHD, SushiAnimes, OnlineCC), áudio e legenda só é resolvida por `catalog.details`/`player.plan` ao abrir o título/episódio.
- **Impacto:** a aba Catálogo não é uma lista completa e offline de todos os animes; títulos fora das primeiras 5.000 entradas de uma consulta só aparecem com filtros mais específicos (ano, formato, gênero, busca), e um título listado pode não ter fonte disponível.
- **Mitigação:** o Go encerra a paginação na página 166 e em página vazia; a UI explica o limite de 5.000 e orienta filtrar; a disponibilidade continua sob demanda com erro/retry nos detalhes. O usuário foi informado de que o catálogo é online.

### [P3] Estado de outubro preservado como histórico (24/10/2026)

- **Evidência histórica:** até 24/10/2026 o APK debug continha host Kotlin, WebView local, core Go, SQLite privado, health, preferências parciais, cofre Keystore ligado a `integrations.Accounts`, ações OAuth com fixture, descoberta/busca e detalhes/episódios validados no AVD API 36, sem player, mangás ou downloads. O smoke de outubro cobriu 320×640 no AVD, não aparelho físico (Moto g06 ausente no ADB).

## Achados corrigidos

### [P2] Métodos host-only alcançáveis pelo bridge da WebView — corrigido (25/12/2026)

- **Evidência:** `history.save`, `player.plan` e `manga.page` estavam registrados no mesmo dispatcher de `Engine.Call`, usado pelo bridge JS da WebView; o JS podia chamá-los e receber URLs/headers assinados de stream/página ou gravar histórico arbitrário, contrariando a regra de que URLs assinadas ficam só no host.
- **Correção:** `Engine` passou a ter dois dispatchers (`Call` com 64 KB para a WebView e `CallHost` com 256 KB para código Kotlin confiável). Os três métodos existem só no dispatcher do host; `AnimeCaosApplication.callEngineRaw` passou a usar `callHost`, enquanto `MainActivity` mantém `engine.call`. `manga.pages` continua no bridge com URLs opacas da própria origem.
- **Validação:** `mobile/core/host_methods_test.go` confirma `method_not_allowed` via `Call` e `invalid_arguments` via `CallHost` para os três métodos, além de `history.save/get/remove`, progresso de mangá e `PublishEvent`. AAR e APK release 3.0.2 foram regenerados; runtime em aparelho confirmado por relato do usuário em 25/12/2026 (abertura, Home/busca/detalhes, reprodução, histórico/progresso e mangás).

### [P2] Grid da Home excedia a viewport do Android — corrigido e validado no AVD

- **Evidência:** inspeção da captura do usuário e do DOM WebView em API 36 encontrou coluna de 2.644 px, `scrollX=710` e cards fora da área visível. Em inspeções posteriores, o texto do botão MAL na linha de conta também aumentou o scrollWidth para 351 px.
- **Correção:** grid principal com trilha shrinkable, largura mínima flexível no root, trilhos horizontais confinados e contas empilhadas em largura estreita.
- **Validação:** teste responsivo, build e instalação do APK; Home, busca e detalhes live mediram `innerWidth=clientWidth=scrollWidth=320`, `scrollX=0`. Detalhes Naruto abriu 220 episódios em quatro temporadas. Evidências em [`TESTING.md`](TESTING.md).

  - **Verificação de navegação Android (25/10):** a troca de aba partindo dos detalhes também foi exercitada após uma tentativa inicial preservar scroll vertical incorreto. O APK atual mostra “Animes salvos” e card abaixo da barra fixa; a captura do Histórico mostra título e estado vazio. Vitest cobre a rolagem ao trocar a seção. A medição do DOM usada como evidência registra largura 320 e `scrollX=0`; a geometria final deve continuar incluída nas jornadas futuras.

### [P2] Conteúdo WebView ficava sob as barras do sistema — corrigido e validado no AVD

- **Evidência:** captura enviada pelo usuário mostrou conteúdo da interface junto às barras do sistema. No AVD API 36, `SystemBarInsetsTest` inicialmente falhou porque a WebView ocupava todo o decor. Uma primeira tentativa aplicou padding, mas a captura seguinte ainda mostrou a barra de gesto sobre o conteúdo; o teste geométrico continuou falhando.
- **Causa:** targetSdk 36 executa edge-to-edge; aplicar padding ao WebView não reduziu a altura da área nativa que desenha a página.
- **Correção:** um `FrameLayout` consome atualizações de `systemBars` e `displayCutout` e ajusta as margens do próprio WebView. O teste verifica as coordenadas reais da view em relação aos insets.
- **Validação/limite:** após a mudança, os quatro testes instrumentados, Android lint e assemble passaram. Capturas de conteúdo inicial e rolado mostram a página fora das barras em Android 16/API36 x86_64. Moto g06, rotação e recortes físicos não foram validados.
