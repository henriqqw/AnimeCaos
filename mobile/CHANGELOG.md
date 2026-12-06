# Changelog Android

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
