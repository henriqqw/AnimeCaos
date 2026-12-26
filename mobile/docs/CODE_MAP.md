# Mapa do código mobile

Os caminhos partem de `mobile/`. Esta árvore só existe na branch `android-mobile`.

## Core Go (`core/`)

| Caminho | Responsabilidade |
|---|---|
| `engine.go` | API vinculada pelo gomobile: início, chamadas, eventos, contas, descoberta, busca, detalhes, lista e histórico |
| `bridge/dispatcher.go` | Valida o envelope, os nomes de método e os limites de tamanho |
| `playback.go` | `player.prepare`, `player.plan`, `player.skips`, `history.save`; conferência e ordem das fontes |
| `downloads.go` | Fila de episódios e os métodos que o host usa |
| `manga_mobile.go`, `manga_downloads.go` | Mangás, progresso e capítulos em CBZ |
| `catalog_browse.go` | Catálogo da AniList com filtros e cache |
| `backup_mobile.go` | Exportar, restaurar, desfazer |
| `system.go` | Uso do armazenamento, limpeza de cache, atualização e links |
| `settings.go` | Preferências e seus limites |
| `background.go` | Trabalho em segundo plano que termina com o Engine; `BackgroundWork` diz ao host o que ainda precisa de rede |
| `errors.go` | Texto dos erros para a tela |
| `credentials/`, `nativeactions/` | Pedidos ao cofre e ao navegador do Android |
| `live_probe_test.go` | Sondagem de rede real, só com `ANIMECAOS_LIVE_PROBE=1` |

## Host Kotlin (`android/app/src/main/kotlin/com/animecaos/mobile/`)

| Arquivo | Responsabilidade |
|---|---|
| `AnimeCaosApplication.kt` | Inicia o core, o cofre e os downloads; distribui eventos e chamadas |
| `MainActivity.kt` | WebView, bridge, insets, tema das barras e permissão de notificação |
| `LocalBridgePolicy.kt`, `ExternalUrlPolicy.kt` | Origem aceita no bridge e endereços que podem abrir fora do app |
| `StartupOverlay.kt`, `StartupReadiness.kt` | Logo na abertura até a interface desenhar |
| `BackupDocuments.kt` | Seletor do Android para salvar e abrir o backup |
| `MangaAssetHandler.kt` | Entrega páginas (da rede ou do CBZ) e capas à WebView |
| `PlayerActivity.kt` | Reprodução, troca de episódio e fonte, janela flutuante, progresso |
| `PlayerScreen.kt` | Controles, toque duplo, botão de pular, erro |
| `PlaybackPlan.kt`, `PlayerSources.kt` | Leitura do plano e fontes do Media3 |
| `BackgroundWork.kt` | Serviço em primeiro plano enquanto há login, capítulos, episódios em preparação ou envio às contas |
| `DownloadCoordinator.kt`, `DownloadStore.kt`, `AnimeCaosDownloadService.kt`, `DownloadHeaders.kt` | Fila, cache, serviço e cabeçalhos dos downloads |
| `AndroidCredentialVault.kt` | Credenciais cifradas com o Keystore |

Testes unitários em `src/test`; testes que precisam de um Android em `src/androidTest`.

## Interface (`frontend/src/`)

| Caminho | Responsabilidade |
|---|---|
| `App.tsx` | Barra, abas, pilha de telas, tema e avisos |
| `bridge.ts` | Chamadas ao core, cancelamento e eventos em ordem |
| `lib/useAppData.ts`, `lib/app.ts` | Dados e ações do usuário; `useApp()` |
| `lib/useNavigation.ts` | Pilha de telas sobre o histórico do navegador |
| `lib/useRequest.ts` | Pedido em que só vale a última resposta |
| `lib/format.ts`, `lib/preferences.ts`, `lib/errors.ts` | Textos e números, preferências locais, mensagens de erro |
| `components/` | Ícones, mascotes, pôsteres, cards, esqueletos, destaque e splash |
| `views/` | Início, catálogo, busca, anime, mangás, mangá, leitor, biblioteca e ajustes |
| `style.css` | Cores e componentes da marca |
| `App.test.tsx`, `bridge.test.ts` | Testes da interface e do bridge |

## Scripts, licenças e receita sem uso

| Caminho | Responsabilidade |
|---|---|
| `scripts/*.ps1` | Ambiente, AAR, build e instalação de debug |
| `native/DEPENDENCIES.md`, `native/licenses/` | Licenças do que vai no AAR |
| `native/media.lock.json`, `native/scripts/validate_media_lock.py`, `native/tests/test_validate_media_lock.py` | Lock candidato de fontes/toolchain e validador de pins, Meson >=1.11, ABIs, GPL/nonfree desativados e modo LGPL-3 explícito exigido pelo mbedTLS 3, checksums e muxers HLS |
| `native/scripts/fetch_media_sources.py`, `native/tests/test_fetch_media_sources.py` | Busca repositórios no commit SHA da lock, valida HEAD/submódulos e preserva checkout existente em caso de divergência |
| `native/Dockerfile`, `native/scripts/meson`, `native/scripts/apply_media_recipe.py`, `native/tests/test_apply_media_recipe.py` | Container Linux com Meson fixado por wheel e patch transacional da receita upstream para NDK 29/API 26, FFmpeg LGPL-3 sem GPL/nonfree, MPV sem GPL/Lua/curl e mbedTLS só com bibliotecas; gera `configure` do libunibreak quando ausente |
| `native/scripts/normalize_scripts.py`, `native/tests/test_normalize_scripts.py` | Normaliza CRLF em scripts, C/C++, Makefile.am, metadados VERSION/RELEASE/RELEASEVERSION e quatro tabelas Unicode do FriBidi no staging; preserva binários e arquivos não selecionados |
| `native/scripts/build_media.sh`, `native/scripts/run_media_build.ps1` | Verifica lock, versões dos pacotes, commits/submódulos e hash/tamanho do NDK; em falha imprime trechos de `config.log`; orquestra preparação/build ARM64 e x86_64 em container |
| `native/scripts/validate_native_outputs.py`, `native/tests/test_validate_native_outputs.py` | Valida classe ELF64, machine por ABI e alinhamento mínimo 16 KB de cada segmento PT_LOAD |
