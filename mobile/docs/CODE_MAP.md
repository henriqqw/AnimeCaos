# Mapa do código mobile

Mapa atualizado em 05/12/2026. Esta árvore só existe na branch `android-mobile`. Código Android específico fica nesta árvore; a UI de referência permanece em `frontend/src/` na raiz.

| Caminho | Responsabilidade | Estado |
|---|---|---|
| `ONESHOT_PROMPT.md` | Escopo aprovado e gates do desenvolvimento agentico | Documento de referência |
| `specs/001-android-host-and-bridge.md` | Requisitos e contratos do host/bridge | Implementado parcialmente, validações em `docs/TESTING.md` |
| `specs/002-private-store-and-engine-lifecycle.md` | Requisitos do SQLite mobile, isolamento de migração e lifecycle do Engine | Implementado parcialmente, evidência em `docs/TESTING.md` |
| `specs/003-mobile-settings.md` | Contrato e aceitação das preferências móveis | Troca de tema validada no emulador |
| `specs/004-android-keystore-credentials.md` | Requisitos do cofre criptográfico Android e protocolo Go/host | Broker e cofre passaram testes Go e instrumentados; serviços de contas agora consomem o broker |
| `specs/005-mobile-oauth-and-accounts.md` | Requisitos bridge, Custom Tabs, callbacks/deep link e limitações OAuth | Fixtures e chamadas Go conectadas; contas reais adiadas |
| `specs/006-android-discovery.md` | Requisitos e limite da descoberta inicial de anime | Go e UI cobertos por fixtures; consulta live e APK atualizado pendentes |
| `specs/007-android-catalog-search.md` | Contrato de pesquisa global, paginação, cancelamento e erros | Implementado sobre a orquestração compartilhada; testes Go/TS, live Android pendente |
| `specs/008-android-catalog-details.md` | Contrato de detalhes, episódios, temporadas e estados mobile | Go/React implementados; live Naruto e tela no AVD API36 exercitadas |
| `specs/009-mobile-library-and-history.md` | Contrato para Minha Lista, histórico, favorito e limites sem player | Go/React e fixtures conectados; APK exercitado no AVD |
| `specs/010-android-system-bar-layout.md` | Requisitos de área segura para barras e recortes Android | Verificado por teste instrumentado e screenshot AVD API 36 |
| `specs/012-android-startup-rendering.md` | Cobertura da WebView até a primeira pintura React e recuperação por retry | Teste instrumentado red/green no AVD API 36; validação visual da inicialização fria registrada em `docs/TESTING.md` |
| `specs/011-android-native-media-build.md` | Requisitos e plano de build de libmpv/FFmpeg, licença, pinning e playback | Inventário/auditoria iniciados; bibliotecas e reprodução pendentes |
| `native/media.lock.json`, `native/scripts/validate_media_lock.py`, `native/tests/test_validate_media_lock.py` | Lock candidato de fontes/toolchain e validador de pins, Meson >=1.11, ABIs, GPL/nonfree desativados e modo LGPL-3 explícito exigido pelo mbedTLS 3, checksums e muxers HLS | Lock e testes passam; status continua `candidate-not-built`, testes com fixture não provam build |
| `native/scripts/fetch_media_sources.py`, `native/tests/test_fetch_media_sources.py` | Busca repositórios no commit SHA da lock, valida HEAD/submódulos e preserva checkout existente em caso de divergência | 2 testes com repositório Git local; os 13 commits de fonte foram buscados e verificados |
| `native/Dockerfile`, `native/scripts/meson`, `native/scripts/apply_media_recipe.py`, `native/tests/test_apply_media_recipe.py` | Container Linux com Meson fixado por wheel e patch transacional da receita upstream para NDK 29/API 26, FFmpeg LGPL-3 sem GPL/nonfree, MPV sem GPL/Lua/curl e mbedTLS só com bibliotecas; gera `configure` do libunibreak quando ausente | Imagem e geração isolada de configure passaram; compilação ARM64/x86_64 continua em andamento |
| `native/scripts/normalize_scripts.py`, `native/tests/test_normalize_scripts.py` | Normaliza CRLF em scripts, C/C++, Makefile.am, metadados VERSION/RELEASE/RELEASEVERSION e quatro tabelas Unicode do FriBidi no staging; preserva binários e arquivos não selecionados | 4 testes passaram; casos CRLF que quebraram FFmpeg/FriBidi/libass têm fixtures red/green |
| `native/scripts/build_media.sh`, `native/scripts/run_media_build.ps1` | Verifica lock, versões dos pacotes, commits/submódulos e hash/tamanho do NDK; em falha imprime trechos de `config.log`; orquestra preparação/build ARM64 e x86_64 em container | Log `artifacts/native/build-20261026-153049.log` documenta falha de versão no libass; nova tentativa pendente |
| `native/scripts/validate_native_outputs.py`, `native/tests/test_validate_native_outputs.py` | Valida classe ELF64, machine por ABI e alinhamento mínimo 16 KB de cada segmento PT_LOAD | 4 testes sintéticos passaram; validação das bibliotecas reais pendente do build |
| `specs/011-android-native-media-build.md` | Requisitos e plano de build de libmpv/FFmpeg, licença, pinning e playback | Inventário/auditoria iniciados; bibliotecas e reprodução pendentes |
| `../internal/catalogsearch/search.go` | Orquestração compartilhada de candidatos de busca para desktop e Android | Root tests passaram; mantém providers, regra de identidade e paginação já usadas pelo desktop |
| `core/go.mod` | Módulo Go no namespace mobile, dependência local raiz e ferramenta gomobile fixada | Implementado |
| `native/DEPENDENCIES.md`, `native/licenses/` | Versão, origem, seleção de driver e licença SQLite do AAR | Inventário inicial; revisão completa para release pendente |
| `core/engine.go` | API Go vinculável: store, chamadas JSON, cancelamento, eventos, contas, descoberta, pesquisa, detalhes, biblioteca e histórico | `library.get/favorite` e `history.get/remove` usam o mesmo SQLite privado; respostas de histórico carregam a chave canônica; fixture/reabertura testados. Sem geração de progresso por ausência do player Android. |
| `core/settings.go` | Leitura/gravação validada de preferências móveis, path privado e evento atualizado | Implementado/testado; contrato compartilhado de preferências, sem equivalência para funções desktop |
| `core/bridge/dispatcher.go` | Validação de envelope, allowlist, limite e resposta estruturada | Implementado/testes host |
| `core/credentials/broker.go` | `securestore.Store` Go que correlaciona Get/Set/Delete com respostas nativas | Testes Go e race; teste instrumentado completou round-trip pelo AAR e Keystore |
| `core/.gitignore` | Reinclui `core/credentials/`, que a regra `credentials/` do `.gitignore` da raiz deixava fora do Git | Desde 05/12/2026 |
| `core/nativeactions/external.go` | Handoff correlacionado e allowlist de URLs para o host Android | Testes Go cobrem origem, porta, resposta e falhas |
| `core/*_test.go`, `core/bridge/*_test.go` | Testes de engine/bridge e cancelamento | Implementado/testes host |
| `../../internal/store/store.go`, `driver_android.go`, `driver_desktop.go` (raiz) | Store compartilhado e seleção SQLite por alvo; `OpenMobile` evita importar legado | Teste de isolamento, teste desktop e AAR Android passaram; preferências estão ligadas, catálogo e demais domínios pendentes |
| `scripts/build-aar.ps1` | Instala gomobile na versão fixada e gera AAR ARM64/x86_64 | Script presente; AAR gerado localmente, ignorado pelo Git |
| `scripts/check-environment.ps1` | Valida Go/Node/JDK/SDK/Build Tools/NDK | Implementado e executado |
| `scripts/build-debug.ps1` | npm, testes, AAR, Gradle, APK debug e hash | Executado; APK instalado e exercitado no emulador |
| `scripts/install-debug.ps1` | Instala/abre apenas quando exatamente um alvo ADB estiver online | Implementado; validado no emulador API 36 |
| `frontend/src/bridge.ts` | Cliente assíncrono, correlação, limite de concorrência e eventos nativos em sequência | Implementado/testes Vitest |
| `frontend/src/App.tsx`, `main.tsx`, `style.css` | Descoberta, pesquisa/paginação, detalhes, episódios, Minha Lista, histórico, health, preferências e contas | Navegação tátil; adicionar/remover favorito, leitura/remoção de histórico, estado vazio sem progresso inventado; build/AVD desta fatia pendentes |
| `frontend/src/App.test.tsx`, `core/engine_test.go` | Testes DOM/Engine de descoberta, pesquisa, detalhes, biblioteca, histórico, contas, preferências, serialização, erros e cancelamento | 22 testes Vitest; fixtures Go cobrem persistência, chave canônica e exclusão. Corrida/stale-response de busca/detalhe e navegação/scroll cobertos. APK exercitado no AVD API36; mídia pendente. |
| `frontend/vite.config.ts`, `index.html`, `package*.json` | Bundle React, CSP e lockfile mobile | Implementado; assets gerados sob `android/app/build/` |
| `android/settings.gradle.kts`, `build.gradle.kts`, `gradle/*` | Plugins, dependências e wrapper Gradle 8.13 | Implementado |
| `android/app/build.gradle.kts` | SDK 36/min 26, AGP/Kotlin, AAR, bundle React, AndroidX SplashScreen 1.2.0 e testes | Implementado; build debug/test/lint passaram |
| `android/app/src/main/AndroidManifest.xml` | Activity/label, internet, cleartext desligado e callback scheme reservado | Deep link fixo compilado; callback de autenticação real pendente |
| `android/app/src/main/kotlin/.../AnimeCaosApplication.kt` | Inicializa engine AAR, cofre e eventos Go; Custom Tabs consome handoff OAuth isolado | Build/lint/instrumentação no AVD API 36; fluxo real de navegador não testado |
| `android/app/src/main/kotlin/.../AndroidCredentialVault.kt` | Criptografa valores AES-GCM com chave Android Keystore e `AtomicFile` sob `noBackupFilesDir` | 3 testes instrumentados passaram no AVD API 36, inclusive round-trip AAR/Keystore; usado pela composição de contas |
| `android/app/src/main/kotlin/.../OAuthUrlPolicy.kt`, `OAuthUrlPolicyTest.kt` | Política Android espelhada de origem/rota de autorização permitida | Teste unitário Gradle passou; nenhuma URL arbitrária sai para Custom Tabs |
| `android/app/src/main/kotlin/.../MainActivity.kt` | WebViewAssetLoader, bridge restrito, execução I/O, eventos locais, insets de system bars/display cutout, SplashScreen e cobertura da primeira pintura | Insets, gate de renderização e documento local com retry testados no AVD API 36 |
| `android/app/src/main/kotlin/.../StartupReadiness.kt`, `android/app/src/test/.../StartupReadinessTest.kt` | Estado do gate que mantém SplashScreen até a interface ficar pronta | Dois testes unitários passaram |
| `android/app/src/main/res/values/colors.xml`, `styles.xml` | Fundo/acento e temas Starting/Activity da marca mobile | Splash AndroidX aparece nos smokes frios API 36 |
| `android/app/src/main/kotlin/.../LocalBridgePolicy.kt` | Regra de origem HTTPS principal e tamanho UTF-8 | Implementado/testado no Gradle |
| `android/app/src/test/.../LocalBridgePolicyTest.kt` | Teste unitário da política de origem e payload | Implementado; Gradle passou |
| `android/app/src/androidTest/.../AndroidCredentialVaultTest.kt` | Round-trip, criptografia, limites e isolamento de evento para host Go/AAR | 3/3 passaram no emulador API 36 em 23/10/2026 |
| `android/app/src/androidTest/.../SystemBarInsetsTest.kt` | Confere padding seguro da WebView contra insets reais da janela | Passou no emulador API 36; falhava antes da correção |
| `android/app/src/androidTest/.../StartupRenderingTest.kt` | Confere cobertura durante a inicialização, desaparecimento após primeira pintura React e presença da marca na WebView | Red falhou sem cobertura; green passou no emulador API 36 |
| `AGENTS.md`, `CLAUDE.md` | Regras de branch e de trabalho para agentes nesta área; `CLAUDE.md` importa `AGENTS.md` | Atualizado em 05/12/2026 |
| `docs/CODE_REVIEW.md` | Riscos abertos e achados corrigidos do app Android, movidos da revisão da raiz | Atualizado em 05/12/2026 |
| `docs/EXECUTION_STATE.md` | Próxima ação e estado verificável após interrupção | Atualizar por marco |
| `docs/FEATURE_PARITY.md` | Inventário de APIs, telas e equivalentes Android | Atualizado; paridade funcional majoritariamente pendente |
| `docs/TESTING.md` | Histórico datado de comandos e evidências | Atualizar em cada execução |

Arquivos AAR, APK, `node_modules` e saídas Gradle são locais e ignorados pelo Git. O AAR é reproduzido pelo script, não é uma dependência comitada.
