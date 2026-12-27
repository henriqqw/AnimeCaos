# Testes e validação

## Projeto Android

O app Android é desenvolvido na branch `android-mobile`, na pasta `mobile/`. Os comandos, hashes de APK e evidências de emulador ficam em `mobile/docs/TESTING.md` nessa branch. Os testes desta página cobrem o desktop e o core Go compartilhado.

## AnimesFHD em animesfhd.org — 27/12/2026

PR #69 juntada à `dev` localmente, com fontes reais e uma execução por endereço.

| Verificação | Resultado |
|---|---|
| Busca, ficha e fontes do primeiro episódio de Horimiya, Kusuriya no Hitorigoto e Naruto | `animesfhd.net` e `animesfhd.org` deram os mesmos IDs e as mesmas quantidades de episódios e de fontes; `media.Validate` aceitou as 11 fontes de cada um |
| `go test -run AnimesFHD ./internal/providers` (Windows) | Passou; `TestLiveAnimesFHD` não rodou |
| Duas fontes de Horimiya e duas de Naruto, episódio 1, por `animesfhd.org`, no MPV 0.41.0 sem janela | As quatro tocaram |

## Conexão local bloqueada — 26/12/2026

O bloqueio foi simulado com o gateway encerrado, e as fontes eram reais.

| Verificação | Resultado |
|---|---|
| Seis fontes de Horimiya e seis de Kusuriya no Hitorigoto, episódio 1, no MPV 0.41.0 sem janela | As 12 tocaram (uma HLS e cinco arquivos por anime) |
| Download HLS de Kusuriya no Hitorigoto, episódio 1 | Concluído em 2 min 2 s |
| `ANIMECAOS_DOWNLOAD_TEST=1 go test -run TestHLSDownloadThroughGatewayFinishes ./internal/downloads` | Passou com o gateway e sem ele, com a playlist em blocos e segmentos `.jpg`, no Windows (FFmpeg 9.0.2) e no Ubuntu do WSL com o FFmpeg 6.1.1 do AppImage v3.4.1 |
| MPV 0.37.0 do mesmo AppImage, com as opções da leitura direta e um servidor que exige os cabeçalhos | Tocou 3 s e saiu com código 0 |
| Workflow de release da tag `v3.4.2` (`52010314465`) | Falhou no pacote Linux: o FFmpeg 6.1.1 não tem `allowed_segment_extensions`. Nada foi publicado; a correção está na v3.4.3 |
| `go vet ./internal/...` e `go test ./internal/...` (Windows) | Sem diagnósticos; todos os pacotes passaram |

## Fontes lentas ou com falha — 26/12/2026

Horimiya, episódio 7, com fontes reais, MPV 0.41.0 sem janela e a conexão limitada por um proxy local. O tempo conta desde o clique, com até 85 s de espera e uma execução por caso.

| Conexão | Antes | Depois |
|---|---|---|
| 2 Mbps | Tocou em 28,3 s, na segunda fonte | Tocou em 21,8 s, na primeira |
| 1 Mbps | Não tocou; abriu oito fontes | Tocou em 33,5 s, na primeira |

| Comando | Resultado |
|---|---|
| `go vet ./internal/...` e `go test ./internal/...` (Windows) | Sem diagnósticos; todos os pacotes passaram. |
| `ANIMECAOS_DOWNLOAD_TEST=1 go test -run TestHLSDownloadThroughGatewayFinishes ./internal/downloads` | Passou, com o FFmpeg 9.0.2 do pacote. |

## Revisão do core e da interface desktop — 26/12/2026

Revisão do código compartilhado antes da v3.4.0: resolução de episódios em paralelo, pacotes `internal/tracking` e `internal/backup` extraídos de `internal/app`, código sem uso removido e as correções registradas em [CODE_REVIEW.md](CODE_REVIEW.md).

| Comando | Resultado |
|---|---|
| `go vet ./...` e `go test ./...` (Windows) | Sem diagnósticos; todos os pacotes passaram. |
| `staticcheck ./...` (Windows) | Só avisos de estilo (ST1005, S1021) e `securestore.unavailable`, usado na compilação Android. |
| `npm exec -- tsc --noEmit --noUnusedLocals` e `npm test -- --run` | Sem diagnósticos; 74 de 74 testes. |

## Preparação da v3.3.0 — 15/12/2026

A versão reúne as PRs #29, #47, #48, #49, #50, #51 e #52. `wails.json`, `internal/update.Version`, `frontend/package.json`, `frontend/package-lock.json` e `AppVersion` em `deploy/go/windows.iss` passaram para 3.3.0; as notas estão em `docs/release-notes/v3.3.0.md`, e a entrada do diálogo de novidades, em `frontend/src/whatsNew.ts`.

| Comando | Resultado |
|---|---|
| `go test . -run 'TestVersionDefaultsMatchWailsJSON\|TestWhatsNewCoversTheCurrentVersion' -count=1 -v` (Windows, Go 1.27.4) | Os dois passaram. |
| `go test ./... -count=1` (Windows) | Todos os pacotes passaram. |
| `gofmt -l`, `go vet ./...` e `CGO_ENABLED=1 go test -race -count=1 ./...` (WSL Ubuntu, Go 1.26.8) | Sem diagnósticos; todos os pacotes passaram. |
| `npm exec -- tsc --noEmit` e `npm test -- --run` (cópia Linux, Node 26.13.1) | Na primeira rodada, `whatsNew.test.ts` recusou um destaque de 119 caracteres (o limite é 110). Depois de encurtá-lo: sem diagnósticos; 74 de 74 testes. |

O workflow de release mudou desde a v3.2.0 com o DES-16 (`git diff v3.2.0 -- .github deploy cmd/package`: `release.yml`, `cmd/package`, o bootstrapper do WebView2, `windows.iss` e os dois scripts de verificação), então a publicação passa antes por um ensaio com a tag `v3.3.0-rc1`.

### Publicação

A tag `v3.3.0-rc1`, no commit `d9da531` da `main` (merge da PR #54), rodou o [workflow `49473858332`](https://github.com/henriqqw/AnimeCaos/actions/runs/49473858332); os cinco jobs passaram, inclusive o smoke do instalador com o WebView2 do sistema, a atualização, a desinstalação e o AppImage. A tag `v3.3.0`, no mesmo commit, rodou o [workflow `49475584156`](https://github.com/henriqqw/AnimeCaos/actions/runs/49475584156), também com os cinco jobs aprovados.

| Conferência da release publicada | Resultado |
|---|---|
| `gh release view v3.3.0-rc1` | Pré-release, não é rascunho; seis arquivos. |
| `gh release view v3.3.0` | Não é rascunho nem pré-release. Seis arquivos: ZIP, instalador, AppImage, `SHA256SUMS`, `SHA256SUMS.sigstore.json` e `WINDOWS-AUTHENTICODE-STATUS.txt`. |
| `GET /repos/henriqqw/AnimeCaos/releases/latest` | `v3.3.0`. |
| `git ls-remote` da tag e da `main` | As duas em `d9da531`. |
| `SHA256SUMS` baixado da release, comparado aos digests da API | Os três pacotes conferem. |
| Notas | Começam por "O que mudou desde a v3.2.0". |

Tamanho dos pacotes, em MB de 1.048.576 bytes:

| Pacote | v3.2.0 | v3.3.0 | Diferença |
|---|---:|---:|---:|
| ZIP do Windows | 584,1 MB | 278,2 MB | −305,9 MB |
| Instalador | 415,8 MB | 199,4 MB | −216,4 MB |
| AppImage | 273,0 MB | 273,1 MB | +0,1 MB |

Não verificado: a instalação numa máquina sem WebView2 e a atualização real de uma instalação v3.2.0 para a v3.3.0 fora do runner.

## Falhas do atualizador — 15/12/2026

Mudança na branch `fix/atualizador-falhas`; regras na seção Atualizador de [architecture/INTEGRATIONS.md](architecture/INTEGRATIONS.md). Go no Windows com `TEMP`, `TMP` e `GOTMPDIR` numa pasta do disco D: e um `frontend/dist/index.html` provisório para o `embed` da raiz. A validação Linux rodou no WSL Ubuntu sobre um `git archive` do commit `95dc5d8b`, com quebras de linha LF.

| Comando | Resultado |
|---|---|
| `go test ./internal/update -run 'TestUpdateHelperRestoresThePreviousVersionAfterRepeatedFailures\|TestUpdateHelperRollsBackWhenUpdatedAppCannotStart' -count=1 -v` com o helper da `dev`, igual ao da v3.2.0 (Windows, Go 1.27.4) | O teste novo falhou: "tentativa 2 deixou instalada a versão que não abre: \"new-app\"". O teste antigo, com uma falha só, passou. |
| Os mesmos testes depois da correção | Passaram; as três tentativas deixaram `installed.failed-<data>`, `-2` e `-3`. |
| Mutação: `updateFailure` devolvendo "sem pausa", com `go test ./internal/app -run 'Attempt\|FailedUpdate\|ClearUpdateFailure\|AnotherVersion\|InstalledVersion' -count=1` | Falharam `TestFailedUpdateIsAnnouncedWithItsErrorInsteadOfInstalled` e `TestUnfinishedAttemptPausesTheVersionWithoutAnErrorAtFirst`. |
| `gofmt -l` nos `.go` da cópia LF (WSL) | A primeira rodada apontou `internal/update/update.go` e `internal/app/service.go`; depois do `gofmt -w`, sem diagnósticos. |
| `go vet ./...` e `go test ./... -count=1` (Windows, Go 1.27.4), no código do commit `f2911238` | Sem diagnósticos; todos os pacotes passaram. |
| `go test ./internal/update -count=1` (Windows) no commit `95dc5d8b`, que acrescentou o caso da versão nova que não pode ser afastada | Passou. |
| `go vet ./...` e `CGO_ENABLED=1 go test -race -count=1 ./...` (WSL Ubuntu, Go 1.26.8) | Sem diagnósticos; todos os pacotes passaram. |
| `npm exec -- tsc --noEmit` e `npm test -- --run` (cópia Linux, Node 26.13.1) | Sem diagnósticos; 74 de 74 testes. |

Não verificado: a atualização com um pacote real que falha (os testes simulam a troca em pastas temporárias), a caixa de erro do Windows na tela (os testes trocam `ShowError` por um registro), a nova tentativa de renomeação com um antivírus real segurando arquivos, os dois smokes da release com as alterações (o do Windows só passou pelo parser do PowerShell) e o caminho do AppImage numa máquina Linux. O app não foi compilado.

## Importar a lista do AniList e do MyAnimeList — 14/12/2026

Mudança na PR #51; regras em [specs/list-import.md](specs/list-import.md). Go no Windows com `TEMP`, `TMP` e `GOTMPDIR` numa pasta do disco D: e um `frontend/dist/index.html` provisório para o `embed` da raiz. As consultas públicas ao AniList rodaram com Python no Windows, sem token de conta; a referência do MyAnimeList foi baixada com `curl` no WSL Ubuntu.

| Comando | Resultado |
|---|---|
| `probe_anilist.py` (Python `urllib`, User-Agent `dev-probe/1.0`, sem token): introspecção de `Query.MediaListCollection`, `Page.media`, `MediaListCollection`, `MediaListGroup`, `MediaList` e `MediaListStatus`; `Page(perPage: 50){media(idMal_in: [1, 20, 21, 5114, 16498, 999999999], type: ANIME)}` | `MediaListCollection` aceita `userId`, `status_in`, `chunk` e `perChunk` e devolve `hasNextChunk` e `lists{entries}`; `Page.media` aceita `idMal_in`. A busca por MAL ID devolveu 5 obras, sem o ID inexistente, e One Piece com `episodes: null`. Com `X-RateLimit-Limit` 30, a consulta `Page` gastou 1 ponto e uma introspecção com 4 campos de raiz gastou 4. |
| `probe_anilist_args.py`: descrições dos argumentos no esquema | `perChunk` "max 500", `status_in` "max 10,000 items", `perPage` "max 50". |
| Referência da API v2 do MyAnimeList, baixada com `curl` no WSL e lida no HTML | `GET /users/{user_name}/animelist` aceita `status`, `limit` até 1000 e `offset` e responde `data[].node` com `paging.next`; o parâmetro `nsfw` vale para as rotas que omitem conteúdo nsfw. |
| Duas mutações, cada uma com o teste que deveria pegá-la: sem a comparação pelo MAL ID em `ImportList` e sem o controle de repetidos em `AnimeList.add` | As duas falharam: 2 animes novos no lugar de 1; Frieren duas vezes. |
| `gofmt -l` nos 5 arquivos Go alterados ou novos, sem o CR do checkout Windows, e `go vet ./...` (Windows, Go 1.27.4) | Sem diagnósticos. |
| `go test ./... -count=1` (Windows, Go 1.27.4) | Todos os pacotes passaram. |
| `CGO_ENABLED=1 go test -race -count=1 ./...` (WSL Ubuntu, Go 1.26.8) | Todos os pacotes passaram. |
| `npm exec -- tsc --noEmit` e `npm test -- --run` (cópia Linux, Node 26.13.1) | Sem diagnósticos; 73 de 73 testes. |

Não verificado: a importação com uma conta real do AniList ou do MyAnimeList (a rota de lista do MyAnimeList não foi chamada com token), a tela de detalhes abrindo os itens importados numa sessão real do app e o caminho no Android. O app não foi compilado.

## Progresso de mangá no AniList e no MyAnimeList — 14/12/2026

Mudança na PR #50; regras em [specs/manga-sync.md](specs/manga-sync.md). Go no Windows com `TEMP`, `TMP` e `GOTMPDIR` numa pasta do disco D: e um `frontend/dist/index.html` provisório para o `embed` da raiz. As consultas às APIs públicas rodaram no WSL Ubuntu, sem token de conta.

| Comando | Resultado |
|---|---|
| `manga_probe.py` (Python `urllib`, User-Agent `dev-probe/1.0`): as três prateleiras da descoberta no MangaDex (`/manga` com `order[followedCount]`, `order[latestUploadedChapter]` e `status[]=ongoing`, 20 obras cada), `GET /manga/{id}` e `/manga/{id}/aggregate?translatedLanguage[]=pt-br` de três obras | 47 obras diferentes: 44 com `links.al`, 43 com `links.mal`, 42 com os dois e 2 sem nenhum; todos os IDs eram números. `GET /manga/{id}` traz `links`; uma obra sem link para AniList ou MyAnimeList veio com `{}` ou só com outros sites. Kage no Jitsuryokusha ni Naritakute! tinha 15 números de capítulo com fração entre 72. |
| `anilist_batches.py`: os 44 IDs do AniList em duas consultas GraphQL (`Media(id){type format status chapters}`), com 65 s entre elas | 44 de 44 com `type` e `format` `MANGA`; `chapters` conhecido em 12, todas `FINISHED`; as `RELEASING` vieram com `chapters: null`. A primeira tentativa, com os 44 IDs numa consulta só, recebeu 400: "Query costs 44; the rate limit allows at most 30 per 1 minute(s)". |
| AniList sem token: `Media(id: 21, type: MANGA)` e `Media(id: 30013, type: MANGA)` | 404 "Not Found." para o ID do anime de One Piece; 200 com `RELEASING` e `chapters: null` para o mangá. |
| Referência da API v2 do MyAnimeList, baixada com `curl` no WSL e lida no HTML | O PATCH de `/manga/{id}/my_list_status` aceita `status` (`reading`, `completed`, `on_hold`, `dropped`, `plan_to_read`) e `num_chapters_read`; `num_chapters` é 0 quando o total não é conhecido. |
| Duas mutações, cada uma com o teste que deveria pegá-la: sincronizar a cada gravação da última página e gravar o capítulo no lugar do total | As duas falharam: três consultas ao MangaDex e três leituras e gravações em cada lista; `progress=141` no lugar de 139. |
| `gofmt -l` nos 10 arquivos Go alterados ou novos, sem o CR do checkout Windows, e `go vet ./...` (Windows, Go 1.27.4) | Sem diagnósticos. |
| `go test ./... -count=1` (Windows, Go 1.27.4) | Todos os pacotes passaram. |
| `CGO_ENABLED=1 go test -race -count=1 ./...` (WSL Ubuntu, Go 1.26.8) | Todos os pacotes passaram. |
| `npm exec -- tsc --noEmit` e `npm test -- --run` (cópia Linux, Node 26.13.1) | Sem diagnósticos; 71 de 71 testes. |

Não verificado: a sincronização com uma conta real do AniList ou do MyAnimeList, o leitor numa sessão real do app e o caminho do leitor no Android. O app não foi compilado.

## Pular abertura e encerramento — 14/12/2026

Mudança na PR #49; regras em [specs/skip-intro.md](specs/skip-intro.md). Go no Windows com `TEMP`, `TMP` e `GOTMPDIR` numa pasta do disco D: e um `frontend/dist/index.html` provisório para o `embed` da raiz. As consultas ao AniSkip e os scripts do MPV rodaram no WSL Ubuntu.

| Comando | Resultado |
|---|---|
| Consultas a `https://api.aniskip.com/v2/skip-times/{MAL}/{episódio}` com Python (`urllib`), User-Agent `dev-probe/1.0`: Frieren (MAL 52991) ep. 1 com `episodeLength` 0, 1420, 1440, 1469,9, 1470, 1500, 1510, 1559,9 e 1600; eps. 2, 5 e 10; ep. 0, ep. 1.5 e sem `episodeLength`; Kusuriya no Hitorigoto 3ª temporada (MAL 61987) ep. 1 | 200 com um tempo por tipo e o `episodeLength` de cada um; 404 para 1600 s e para os eps. 0 e 1.5; 400 sem `episodeLength`. Com 1440 s, o encerramento veio de um arquivo de 1426,06 s. |
| `mpv_probe.py` (mpv 0.41.0, `--no-config --vo=null --ao=null`): `keybind TAB "script-message animecaos-skip"`, `keypress TAB`, `osd-overlay` e `seek` | Tab sem função padrão; `keybind` respondeu `success`, e `keypress TAB` gerou `{"event":"client-message","args":["animecaos-skip"]}`. |
| `mpv_end_probe.py` (mpv 0.41.0): `seek` para 60,0 s e para 59,5 s num arquivo de 60 s | `end-file` com `reason` `eof` nos dois casos. |
| Quatro mutações, cada uma com o teste que deveria pegá-la: sem a checagem de sessão em `sendTo`, sem a margem de 3 s em `fitting`, sem `!skipped[i]` em `followSkips` e sem a checagem de sessão em `lookupSkips` | As quatro falharam: "a command for another episode reached the player"; o encerramento marcado num arquivo de 1426,06 s ficou para um de 1420 s; dois saltos para a mesma abertura; "bound for s1; want s2". |
| `ANIMECAOS_PLAYER_TEST=1 go test ./internal/player -run '^TestMPVIntegration$' -count=1 -v`, no WSL (mpv 0.41.0, Go 1.26.8) e no Windows com `D:\AnimeCaos\bin` no `PATH` (mpv 0.41.0, Go 1.27.4) | Passou nos dois, em 15,54 s e 15,88 s. |
| Teste temporário, fora da PR (Windows, Go 1.27.4): pesquisa, detalhes e resolução pelo `Service`, duração com o FFprobe de `D:\AnimeCaos\bin` pelo gateway e consulta real ao AniSkip, para os eps. 1 e 2 de oito títulos | 27 arquivos de 7 animes em 407,8 s; resultado em [specs/skip-intro.md](specs/skip-intro.md#cobertura-medida). |
| O mesmo teste, com o FFmpeg de `D:\AnimeCaos\bin` tirando quadros dos arquivos da AnimeFire em volta de três trechos (Frieren, Chainsaw Man e Kaiju No. 8, ep. 1) | Frieren com a abertura cerca de 3 s atrasada; Chainsaw Man e Kaiju No. 8 com trechos sobre cenas do episódio ([CODE_REVIEW.md](CODE_REVIEW.md)). |
| `gofmt -l` nos 13 arquivos Go alterados, sem o CR do checkout Windows, e `go vet ./...` (Windows, Go 1.27.4) | Sem diagnósticos. |
| `go test ./... -count=1` (Windows, Go 1.27.4) | Todos os pacotes passaram. |
| `CGO_ENABLED=1 go test -race -count=1 ./...` (WSL Ubuntu, Go 1.26.8) | Todos os pacotes passaram. |
| `npm exec -- tsc --noEmit` e `npm test -- --run` (cópia Linux, Node 26.13.1) | Sem diagnósticos; 71 de 71 testes, antes e depois da mudança na dica da opção. |

Não verificado: o aviso numa sessão real do MPV com janela, o MPV 0.37 do AppImage (o workflow de release roda `TestMPVIntegration` com ele) e o caminho do player no Android. O app não foi compilado.

## Registro de episódios e capítulos — 14/12/2026

Mudança na PR #48; regras em [specs/activity-log.md](specs/activity-log.md). Go no Windows com `TEMP`, `TMP` e `GOTMPDIR` numa pasta do disco D: e um `frontend/dist/index.html` provisório para o `embed` da raiz.

| Comando | Resultado |
|---|---|
| Primeira execução dos testes novos: `go test ./internal/app/ ./internal/store/ -run 'Activity\|PutIfAbsent\|LastPage\|OfflineEpisode\|WatchedEpisode\|Backup\|Restore\|Undo' -count=1 -v` (Windows, Go 1.27.4) | Falhou `TestWatchedEpisodeEntersTheLogOncePerDay`: o teste recebeu seis "Sincronização: credencial da conta indisponível: … sql: database is closed". O serviço do teste lia as contas do cofre do Windows, e os episódios tinham os IDs reais de Frieren. Nenhuma requisição saiu ([CODE_REVIEW.md](CODE_REVIEW.md)). |
| Os mesmos testes com o cofre vazio e, depois, com o `TestMain` | Passaram. |
| `TestActivityLogKeepsOneEntryPerEpisodePerDay` com `Put` no lugar de `PutIfAbsent` em `tracking.RecordActivity` | Falhou: o item de 14/12 ficou com o horário da segunda gravação. |
| `TestOfflineEpisodeEntersTheLogUnderItsAnime` sem a exclusão de `provider` `local` em `watchedEntry` | Falhou: o arquivo local entrou no registro, com o caminho na chave. |
| `go vet ./...` e `gofmt -l` nos arquivos Go alterados, sem o CR do checkout Windows | Sem diagnósticos, depois de dois ajustes de formatação. |
| `go test ./... -count=1` (Windows, Go 1.27.4) | Todos os pacotes passaram. |
| `CGO_ENABLED=1 go test -race -count=1 ./...` (WSL Ubuntu, Go 1.26.8) | Todos os pacotes passaram, antes e depois do `TestMain`. |
| `npm exec -- tsc --noEmit` e `npm test -- --run` (cópia Linux, Node 26.13.1) | Sem diagnósticos; 70 de 70 testes. Uma execução, em paralelo com `go vet` e `go test` no Windows, falhou 1 de 70; a saída estava filtrada para o resumo, e o teste não foi identificado. As seis execuções seguintes passaram 70 de 70: três seguidas, duas com o cache do Vitest apagado e uma de novo em paralelo com `go test`. |

Não verificado: o registro numa sessão real do MPV e do leitor e o caminho do player no Android. O app não foi compilado.

## Backup e restauração — 14/12/2026

Mudança na PR #47; regras em [specs/backup.md](specs/backup.md). Go no Windows com `TEMP`, `TMP` e `GOTMPDIR` numa pasta do disco D: e um `frontend/dist/index.html` provisório para o `embed` da raiz.

| Comando | Resultado |
|---|---|
| `go test ./internal/app/ -run TestRestoreComparesHistoryByProgress -count=1` com `Merge(records, nil, …)` no lugar de `newerRecord` (Windows, Go 1.27.4) | Falhou: `history count = {Added:0 Updated:0 Kept:2}`. Sem a regra do progresso, a linha regravada por uma capa recuperada segura o episódio mais antigo. |
| O mesmo teste com `newerRecord` | Passou. |
| Vitest "restaura, aplica as preferências sem salvar as antigas por cima e permite desfazer" sem as linhas que descartam o salvamento pendente em `applyRestoredData` (cópia Linux, Node 26.13.1) | Falhou: `SaveSettings` foi chamado uma vez, com as preferências de antes da restauração. |
| `go vet . ./internal/app/ ./internal/store/ ./internal/domain/` e `gofmt -d` nos arquivos Go alterados, sem o CR do checkout Windows | Sem diagnósticos depois de uma linha em branco acrescentada em `main.go`. |
| `go test ./... -count=1` (Windows, Go 1.27.4) | Todos os pacotes passaram; os 10 testes novos de `internal/app` e os 5 de `internal/store` estão entre eles. |
| `CGO_ENABLED=1 go test -race -count=1 ./...` (WSL Ubuntu, Go 1.26.8) | Todos os pacotes passaram, inclusive o teste do registro para desfazer que não pode ser salvo, que no Linux depende do erro de `rename` sobre uma pasta. |
| `npm exec -- tsc --noEmit` e `npm test -- --run` (cópia Linux, Node 26.13.1) | Sem diagnósticos; 70 de 70 testes (2 arquivos), 3 deles novos. |
| Interface real com backend simulado no navegador (Vite 6.4.4 no WSL, `mock.html`) | Configurações › Backup entre Integrações e Manutenção. Exportar mostra o caminho e as contagens; restaurar troca o tema para escuro e o áudio para dublado, recarrega a Minha Lista sem chamar `SaveSettings` e mostra "Desfazer restauração" com a data; desfazer volta tema e áudio e esconde o botão; o erro do backend aparece com `role="alert"`; em 375 px os botões empilham. |

Não verificado: os diálogos nativos de salvar e abrir no Windows e no Linux e um backup real levado entre duas instalações com dados de uso. O app não foi compilado nem empacotado.

## Preparação da v3.2.0 — 07/12/2026

A versão reúne as PRs #40, #42 e #43. `wails.json`, `internal/update.Version`, `frontend/package.json`, `frontend/package-lock.json` e `AppVersion` em `deploy/go/windows.iss` passaram para 3.2.0; as notas estão em `docs/release-notes/v3.2.0.md`, e a entrada do diálogo de novidades, em `frontend/src/whatsNew.ts`.

| Comando | Resultado |
|---|---|
| `go test . -run 'TestVersionDefaultsMatchWailsJSON\|TestWhatsNewCoversTheCurrentVersion' -count=1 -v` (Windows) | Os dois passaram. |
| `go test ./... -count=1` (Windows) | Todos os pacotes passaram. |
| `npm exec -- tsc --noEmit` e `npm test -- --run` (cópia Linux, Node 26) | Sem diagnósticos; 67 de 67 testes. |

O workflow de release não mudou desde a v3.1.1 (`git diff v3.1.1 -- .github deploy scripts cmd/package` vazio), então a publicação saiu sem ensaio `-rc`, como prevê o `CONTRIBUTING.md`.

### Publicação

A tag `v3.2.0`, no commit `3fdaa7b` da `main` (merge da PR #45), rodou o [workflow `47867387378`](https://github.com/henriqqw/AnimeCaos/actions/runs/47867387378); os cinco jobs passaram, inclusive as verificações do `state.db` no instalador do Windows e no AppImage.

| Conferência da release publicada | Resultado |
|---|---|
| `gh release view v3.2.0` | Não é rascunho nem pré-release. Seis arquivos: ZIP, instalador, AppImage, `SHA256SUMS`, `SHA256SUMS.sigstore.json` e `WINDOWS-AUTHENTICODE-STATUS.txt`. |
| `gh release list` e `GET /repos/henriqqw/AnimeCaos/releases/latest` | `v3.2.0` é a Latest. |
| `git ls-remote` da tag | `v3.2.0` aponta para `3fdaa7b`, a ponta da `main`. |
| `SHA256SUMS` baixado da release, comparado aos digests da API | Os três pacotes conferem. |
| Notas | Começam por "O que mudou desde a v3.1.1". A lista gerada cobre `v3.1.1...v3.2.0`, com 7 PRs (#39, #40, #41, #42, #43, #44, #45). |

Tamanho dos pacotes, em MB de 1.048.576 bytes, como a página da release mostra:

| Pacote | v3.1.1 | v3.2.0 | Diferença |
|---|---:|---:|---:|
| ZIP do Windows | 584,1 MB | 584,1 MB | +0,0 MB |
| Instalador | 415,7 MB | 415,8 MB | +0,0 MB |
| AppImage | 273,0 MB | 273,0 MB | +0,0 MB |

## Diálogo "O que há de novo" — 07/12/2026

Mudança na PR #43.

| Comando | Resultado |
|---|---|
| `go test ./internal/store ./internal/app -run 'TestHasUserData\|TestWhatsNew\|TestMarkWhatsNewSeen\|TestSecondLaunch'` com stubs (Windows, Go 1.27.4) | Falharam os 2 testes de `HasUserData` e 5 dos 6 de novidades (instalação nova sem gravar, nada a mostrar depois de atualizar, ensaio que não grava a versão final, `MarkWhatsNewSeen` sem gravar). `TestSecondLaunchOfTheSameVersionWritesNothing` passou: a segunda abertura já não gravava nada, e ele precisa continuar assim. |
| `go test . -run TestWhatsNewCoversTheCurrentVersion` antes do conteúdo | Falhou: `frontend/src/whatsNew.ts` não existia. |
| Os mesmos testes com a mudança | Passaram. |
| Vitest do bloco "novidades da versão" com `App.tsx` e `api.ts` da `dev` (cópia Linux, Node 26) | 5 de 8 falharam (diálogo não abre, sem botão da versão, Esc, atalhos e notas). Passaram os 2 que verificam ausência do diálogo e o que monta o componente direto. |
| `npm exec -- tsc --noEmit` e `npm test -- --run` com a mudança | Sem diagnósticos; 67 de 67 testes (2 arquivos). O CSS não entra nos testes. |
| `go vet ./...`, `gofmt` e `go test ./... -count=1` (Windows) | Sem diagnósticos; todos os pacotes passaram. |
| `go test -race ./...` e os testes de novidades com `-race -count=20` (WSL Ubuntu, Go 1.26.8) | Todos passaram. |
| Interface real com backend simulado no navegador (Vite no WSL) | Tema escuro em 1280 × 800 cabe sem rolagem; tema claro e escala 1,5 em 800 × 560 rolam só o corpo, com cabeçalho e "Continuar" visíveis. |

## Rich Presence no app e no leitor de mangá — 07/12/2026

Mudança na PR #42. O Discord foi simulado pelo IPC (`net.Pipe`), como nos testes que já existiam.

| Comando | Resultado |
|---|---|
| `go test ./internal/integrations -run 'TestDiscord…'` com stubs no comportamento anterior (Windows, Go 1.27.4) | Os 8 testes novos falharam: seção e mangá sem atividade, frases das rotas ausentes, `discordReadingState` vazio, leitura fora do leitor sem a seção, presença de anime sem o botão do site, segunda atualização nunca enviada e erro do Discord não guardado. |
| O mesmo pacote com a mudança | Os 16 testes do Discord passaram; os três que já existiam e trocam estados em sequência rápida passaram a usar intervalo de 1 ms. |
| `go test ./internal/app -run TestReadingPresenceFollowsTheReader` | Passou. |
| Vitest do bloco "presença no Discord" com `App.tsx`, `api.ts` e `types.ts` da `dev` (cópia Linux, Node 26) | Os 2 testes falharam: `SetSection` e `SetReading` nunca foram chamados. |
| `npm exec -- tsc --noEmit` e `npm test -- --run` com a mudança | Sem diagnósticos; 56 de 56 testes. |
| `go vet ./...`, `gofmt` dos arquivos alterados e `go test ./... -count=1` (Windows) | Sem diagnósticos; todos os pacotes passaram. |
| `go test -race ./...` e os testes do Discord com `-race -count=20` (WSL Ubuntu, Go 1.26.8) | Todos passaram. |

Ainda não conferido no Discord real: a seção, a leitura com a capa do MangaDex e o botão do site, que só outra conta enxerga.

## Corrida entre o fim do download e "Tentar de novo" — 07/12/2026

O CI do merge da v3.1.1 na `main` ([run 47809157988](https://github.com/henriqqw/AnimeCaos/actions/runs/47809157988)) falhou no job `Test (windows-latest)`: `TestRetryRequeuesTheSameItem` recebeu "o download anterior ainda está terminando; tente de novo em instantes". O job Linux do mesmo run e os dois workflows de release do mesmo commit passaram. O worker publicava o estado final antes de liberar o slot, e o teste, ao ver "failed", chamou `Retry` nesse intervalo. Correção na PR #40.

| Comando | Resultado |
|---|---|
| `go test ./internal/downloads -run '^TestRetryRequeuesTheSameItem$' -count=300` (Windows, Go 1.27.4, antes da correção) | 300 de 300 passaram: a corrida não aparece nesta máquina. |
| `TestRetryWorksAsSoonAsTheFailureIsPublished` e `TestRemoveWorksAsSoonAsTheDownloadIsDone` com `-count=30` (Windows, antes da correção) | Falharam nas 60 execuções, com "o download anterior ainda está terminando" e "o download ainda está em andamento". Os dois testes agem dentro do próprio evento do estado final, o caso mais apertado da corrida. |
| Os mesmos testes com `-count=50`, depois da correção | Passaram. |
| `go vet ./internal/downloads`, `gofmt` dos arquivos alterados e `go test ./... -count=1` (Windows) | Sem diagnósticos; todos os pacotes passaram. |
| `go test -race ./...` e os testes de estado da fila com `-race -count=30` (WSL Ubuntu, Go 1.26.8) | Todos passaram. |

## Preparação da v3.1.1 — 07/12/2026

A versão reúne as PRs #33 a #36. `wails.json`, `internal/update.Version`, `frontend/package.json`, `frontend/package-lock.json` e `AppVersion` em `deploy/go/windows.iss` passaram para 3.1.1; as notas estão em `docs/release-notes/v3.1.1.md`.

| Comando | Resultado |
|---|---|
| `go test . -run TestVersionDefaultsMatchWailsJSON -count=1 -v` (Windows) | Passou. |
| `go test ./... -count=1` (Windows) | Todos os pacotes passaram. |

O workflow de release mudou nesta versão (teste de download com o FFmpeg empacotado, PR #34, e prazo do teste de fumaça do Firefox, PR #33), então a publicação passou antes por um ensaio `v3.1.1-rc1`.

### Ensaio `v3.1.1-rc1` e publicação

A tag `v3.1.1-rc1`, no commit `f8ec6ba` da `main` (merge da PR #38), rodou o [workflow `47809194801`](https://github.com/henriqqw/AnimeCaos/actions/runs/47809194801); a `v3.1.1`, no mesmo commit, o [workflow `47811827547`](https://github.com/henriqqw/AnimeCaos/actions/runs/47811827547). No ensaio, o teste de download passou no Windows (FFmpeg 9.0.2) em 0,89 s e no Linux (FFmpeg 6.1.1) em 0,70 s; na publicação, em 0,94 s e 0,59 s. O teste de fumaça do Firefox levou 10,4 s e 6,4 s no Windows e 2,7 s e 2,4 s no Linux, com um minuto de prazo, e os cinco jobs passaram na primeira tentativa nas duas execuções.

| Conferência da release publicada | Resultado |
|---|---|
| `gh release view v3.1.1` | Não é rascunho nem pré-release. Seis arquivos: ZIP, instalador, AppImage, `SHA256SUMS`, `SHA256SUMS.sigstore.json` e `WINDOWS-AUTHENTICODE-STATUS.txt`. |
| `gh release list` e `GET /repos/henriqqw/AnimeCaos/releases/latest` | `v3.1.1` é a Latest. |
| `git ls-remote` das tags | `v3.1.1` e `v3.1.1-rc1` apontam para `f8ec6ba`, a ponta da `main`. |
| `SHA256SUMS` baixado da release, comparado aos digests da API | Os três pacotes conferem. |
| Notas | Começam por "O que mudou desde a v3.1.0". A lista gerada cobre `v3.1.0...v3.1.1`, com 8 PRs (#30, #31, #33, #34, #35, #36, #37, #38). |

Tamanho dos pacotes, em MB de 1.048.576 bytes, como a página da release mostra:

| Pacote | v3.1.0 | v3.1.1 | Diferença |
|---|---:|---:|---:|
| ZIP do Windows | 584,1 MB | 584,1 MB | +0,0 MB |
| Instalador | 415,8 MB | 415,7 MB | −0,0 MB |
| AppImage | 273,0 MB | 273,0 MB | +0,0 MB |

## App compilado com as PRs #35 e #36 — 07/12/2026

Executável gerado com as tags da release (`go build -trimpath -tags desktop,production`, frontend compilado numa cópia Linux), com as duas branches aplicadas, os binários de mídia da instalação (`D:\AnimeCaos\bin`, FFmpeg 9.0.2) e dados isolados por `ANIMECAOS_DATA_DIR`. A pasta de downloads foi trocada para o D: nas Configurações. A janela foi controlada com permissão do usuário.

| Verificação | Resultado |
|---|---|
| Busca "Tempal", página do anime e download em lote dos episódios 1 a 3 | A gaveta abriu com os três itens no topo e capas reais: dois "Preparando" (limite de 2 simultâneos) e um "Na fila". |
| Progresso | "Baixando · 5.0 MB/s · Restam 1 min 3 s" e "7.4 MB/s · Restam 9 s" no HLS, sem o múltiplo `23x` nem segundos crus. |
| Cancelar o episódio 1 a 35% | "Cancelado", sem mensagem de erro, com "Tentar de novo", "Abrir anime" e "Remover da lista"; o episódio 3 assumiu a vaga. |
| "Tentar de novo" no episódio 1 | O mesmo registro voltou ao topo em "Preparando" e concluiu. |
| Fim dos três downloads | "Concluído 100%" nos três; arquivos de 288,9, 271,1 e 234,4 MB com 1420 s cada (FFprobe) e nenhum temporário na pasta. |
| Tela Downloads | Abre do topo; a lista offline mostra os três episódios com capa, tamanho e ações. |
| Reprodução de um episódio baixado | O MPV tocou até o fim. Reprodução local não sincroniza com AniList nem MyAnimeList (`syncWatched` só roda fora de `p.Local`), e as contas reais do usuário, que o cofre do sistema expõe também a uma pasta de dados isolada, não receberam progresso. |

## Rich Presence com a capa do anime — 06/12/2026

Pedido: a presença no Discord como a dos apps de música, com a capa como imagem principal e o logo do app no círculo menor. Mudança na PR #36.

| Comando ou verificação | Resultado |
|---|---|
| `go test ./internal/integrations/ -run Discord` com um stub no comportamento anterior (sempre o `logo`) | Falharam `TestDiscordAssetsShowTheCoverWithTheAppLogo` e `TestDiscordPresenceSendsTheAnimeCover`: `large_image` era `logo` mesmo com capa https. |
| O mesmo comando com a mudança | Todos passaram, inclusive os testes de pausa, relógio e reconexão que já existiam. |
| `go vet ./internal/...` e `go test ./internal/...` (Windows) | Sem diagnósticos; todos os pacotes passaram. |
| App compilado tocando um episódio baixado, com o Rich Presence ligado; print do perfil enviado pelo usuário (Discord no celular) | "Jogando AnimeCaos", "Overgeared", "T1 · Ep. 2 · O Primeiro Passo de Um Ferreiro" e o relógio, com a capa como imagem grande; sem o logo no círculo pequeno. |
| `GET https://discord.com/api/v10/oauth2/applications/1578955469748183052/assets` | `[]`: o app não tem nenhuma arte enviada, então a chave `logo` não existe. |
| `TestDiscordLogoPointsToTheRepositoryIcon` com `discordLogo` ainda igual a `logo` | Falhou: o valor não é um arquivo do repositório. |
| O mesmo teste com a URL de `public/icon.png` (PNG 640 × 640; a URL respondeu 200 com `image/png`) | Passou, junto com os demais testes do Discord. |
| App recompilado tocando outro episódio baixado | O usuário confirmou no perfil a capa como imagem grande e o logo do AnimeCaos no círculo pequeno. |

## Revisão dos downloads — 06/12/2026

Plano, requisitos e evidência em [specs/downloads.md](specs/downloads.md). Correções na PR #35.

| Comando ou verificação | Resultado |
|---|---|
| Seis episódios reais pela fila do app (`Service.Enqueue`, dados e downloads isolados, 3 simultâneos, FFmpeg 9.0.2 de `D:\AnimeCaos\bin`, teste local descartável com a tag `repro`) | 5 concluídos em 4 min 25 s: Tempal ep. 3 a 5 (HLS AV1 1080p, 222 a 253 MB, 1420 s), Frieren ep. 1 (MP4 H.264 1080p, 340 MB, 1560 s) e ep. 3 (HLS H.264 720p, 290 MB, 1470 s). O ep. 2, cancelado aos 15,4%, ficou sem erro e sem arquivo parcial. No máximo 3 ativos; pedido repetido devolveu o mesmo item. O MP4 mostrou `+Inf MB/s` no primeiro progresso, e o HLS, a velocidade como `23x`. |
| Serviço fechado aos 21,6% de um episódio real e aberto de novo, com a correção | Os dois episódios pedidos ficaram `interrupted`, sem erro, e nenhum arquivo parcial ficou na pasta. |
| `go test ./internal/downloads/` com stubs no comportamento anterior | Falharam `TestCloseMarksRunningDownloadsInterrupted` (item `cancelled` com `context canceled`, item da fila ainda `queued`), `TestRestartRemovesPartialFilesOfInterruptedDownloads`, `TestRetryRequeuesTheSameItem`, `TestRetryReturnsTheItemAlreadyInProgress`, `TestRemoveDeletesOnlyFinishedItems`, `TestTransferRateWaitsForTheFirstSecond` (`+Inf`), `TestFormatETA` (`130s`) e `TestHLSProgressReportsMegabytesPerSecond`. `TestEnqueueReturnsTheItemAlreadyInProgress` passou: cobre um comportamento que já existia. |
| O mesmo pacote com a correção | Todos passaram. |
| Vitest do bloco "fila de downloads" antes da implementação | Os 7 testes falharam: ordem do mais antigo, `100%` arredondado, texto cru do FFmpeg, sem "Tentar de novo", sem "Remover da lista", sem tooltip e sem volta ao topo. |
| O mesmo bloco depois | Os 7 passaram. |
| Frontend real no navegador com backend simulado, na área útil da janela mínima (784 × 521) | Antes: "100%" ao lado de "Falhou", log cru do FFmpeg, item recém-pedido fora da vista e tela Downloads aberta no meio da lista. Depois: ativos no topo, "99%", frase curta com "Detalhes", "Tentar de novo" levando o item ao topo e "Limpar finalizados" deixando só os ativos; a tela Downloads abre do topo e sem rolagem horizontal. |
| `go vet ./...` e `go test ./...` (Windows); `ANIMECAOS_DOWNLOAD_TEST=1` com o FFmpeg 9.0.2 | Sem diagnósticos; todos os pacotes passaram. |
| `go test -race ./...` e o teste de download com `-race` (WSL Ubuntu, Go 1.26.8, FFmpeg 8.0.1) | Todos passaram. |
| `npm exec -- tsc --noEmit` e `npm test -- --run` (cópia Linux do frontend, Node 26) | Sem diagnósticos; 54 de 54 testes. |

A interface no app compilado, com capas e downloads reais, foi conferida em 07/12/2026 (seção "App compilado com as PRs #35 e #36").

## Downloads HLS que falhavam no fim com "I/O error" — 06/12/2026

Relato: na versão instalada no Windows, os downloads dos episódios 1 a 3 de "Tempal: Item no Chikara" paravam em 99% e falhavam com `FFmpeg: [in#0/hls @ …] Error during demuxing: I/O error … (exit status 0xfffffffb)`. Pela AnimesFHD e pela Otakulogia, o episódio 1 resolveu para a mesma fonte: HLS fMP4 da CDN do AnimeFire, com segmentos de extensão `.jpg`, vídeo AV1 1080p, áudio AAC e playlist VOD de 237 segmentos com `#EXT-X-ENDLIST`. Correção na PR #34.

| Comando ou verificação | Resultado |
|---|---|
| FFmpeg 9.0.2 de `D:\AnimeCaos\bin` com os argumentos da fila e `-loglevel verbose`, lendo o episódio 1 pelo gateway (teste local descartável) | Saiu com `exit status 0xfffffffb` logo depois do último segmento, sem aviso antes. O arquivo ficou com 1420,1 s, a duração da playlist, e 288.944.393 bytes; os últimos 15 s decodificaram sem erro. |
| A mesma leitura com `-loglevel debug` | A requisição da playlist terminou em `Last chunk received, closing conn`; o erro só apareceu no fim. |
| Init e três últimos segmentos salvos em disco, lidos do arquivo, por HTTP com `Content-Length` e pelo gateway com a playlist curta (menos de 2 KB) | O FFmpeg terminou sem erro nos três casos. |
| A mesma playlist servida em blocos (`Transfer-Encoding: chunked`) | Falhou com o mesmo `I/O error`. |
| Uma versão da playlist com 10,5 KB, servida direto com `Content-Length` e pelo gateway | Direto, passou. Pelo gateway, que a enviou em blocos, falhou com o mesmo `I/O error`. |
| `go test ./internal/media/ -run TestGatewayDeclaresTheLengthOfRewrittenPlaylists` antes da correção | Falhou: playlist de 21.280 bytes enviada com `Content-Length -1` e `Transfer-Encoding [chunked]`. |
| O mesmo teste depois da correção | Passou. |
| `ANIMECAOS_DOWNLOAD_TEST=1 go test ./internal/downloads/ -run TestHLSDownloadThroughGatewayFinishes -count=1 -v`, com `D:\AnimeCaos\bin` no PATH (FFmpeg 9.0.2), antes da correção | Falhou com a mensagem dos usuários. |
| O mesmo teste depois da correção | Passou em 0,9 s; o arquivo baixado tem os 40 s da fixture. |
| O mesmo teste no WSL Ubuntu 26.04, com o FFmpeg 8.0.1 do sistema | Passou antes e depois da correção. |
| Episódio 2 real pela fila do app (`Service.Enqueue`, com dados e downloads isolados), com o gateway antigo | `failed` aos 44 s, com a mensagem dos usuários; a pasta de downloads ficou vazia. |
| O mesmo episódio com a correção | `done` aos 44 s: `Tempal_ Item no Chikara - S01E2-legendado.mkv`, com 271.066.774 bytes. |
| `go vet ./...` e `go test ./...` (Windows) | Sem diagnósticos; todos os pacotes passaram. |
| `go test -race ./...` e o teste de download com `-race` (WSL Ubuntu, Go 1.26.8, `CGO_ENABLED=1`, FFmpeg 8.0.1) | Todos passaram. |

A diferença entre versões está em `libavformat/http.c`: no 9.0.2, `http_read_stream` devolve `AVERROR(EIO)` quando a conexão já fechou e o tamanho é desconhecido, como numa resposta em blocos; no 6.1.1 e no 8.0.1, devolve `AVERROR_EOF`. O AppImage usa o FFmpeg 6.1.1 do Ubuntu 24.04; esse caso foi conferido pela leitura do código, sem teste com o pacote.

O passo novo do workflow de release passou na `v3.1.1-rc1` e na `v3.1.1` (seção "Preparação da v3.1.1"). Não verificado: o efeito da mudança no MPV, que também lê as playlists pelo gateway.

## Prazo do teste de fumaça do Firefox empacotado — 06/12/2026

Na primeira tentativa da `v3.1.0-rc2` e da `v3.1.0`, o job Windows parou em `TestBundledFirefoxDynamicPlayerFixture` com `context deadline exceeded` (seção "Ensaios `v3.1.0-rc1` e `v3.1.0-rc2` e publicação"). A sessão Selenium aplicava 12 s por conta própria, e os 18 s que o teste dava nunca chegavam a valer. Correção na PR #33.

| Comando ou verificação | Resultado |
|---|---|
| `go test ./internal/providers/ -run TestSeleniumSessionKeepsTheCallerDeadline` antes da correção | Falhou: prazo da sessão em 12 s, contra 1 h dado por quem chamou. |
| O mesmo teste depois da correção | Passou. |
| `TestRenderedPlayerURLsStopsTheBrowserAtTheAppBudget`, com o prazo do app reduzido a 500 ms | Passou em 0,7 s. Com o prazo retirado de `renderedPlayerURLs` de propósito, falhou: o navegador ficou 10,2 s, até o prazo de quem chamou. |
| `ANIMECAOS_BROWSER_TEST=1`, com o Firefox 157.0.1 e o GeckoDriver 0.37.1 de `D:\AnimeCaos\bin`: `go test ./internal/providers -run '^TestBundledFirefoxDynamicPlayerFixture$' -count=1 -v` (Windows) | Passou duas vezes, em 3,9 s e 3,5 s; o log mostra o tempo ao lado dos 12 s do app. |
| `go vet ./...` e `go test ./...` (Windows) | Sem diagnósticos; todos os pacotes passaram. |
| `go test -race ./...` (WSL Ubuntu, Go 1.26.8, `CGO_ENABLED=1`) | Todos os pacotes passaram. |

No runner Windows, o teste de fumaça passou na `v3.1.1-rc1` (10,4 s) e na `v3.1.1` (6,4 s), sem repetição de job (seção "Preparação da v3.1.1").

## WebView2 Evergreen no Windows (DES-16) — 06/12/2026

Sobre a branch `build/webview2-evergreen`, feita a partir da `dev` `70ad9986` e rebaseada sobre a `cb889cd5`. `go vet`, `go test ./...` e `go test -race ./...` foram repetidos depois do rebase; no WSL, os pacotes sem mudança vieram do cache de testes. Os comandos Go do Windows rodaram com `GOCACHE`, `GOTMPDIR`, `TEMP` e `TMP` no D:, porque o C: estava sem espaço, e com um `frontend/dist` provisório (só `index.html`), já que o Node não está instalado no Windows.

| Comando ou verificação | Resultado |
|---|---|
| `go test -run 'WebView\|OlderRuntime\|ProfileRemoval' ./internal/platform/` (Windows) | Passou. `TestWebViewOptionsIgnoreAFixedRuntimeNextToTheExecutable` falhou contra o `WebViewOptions` anterior, que devolvia `WebviewBrowserPath` para o `bin/webview2` criado ao lado do binário de teste. `TestKeepsWebViewProfileWhileAFileInItIsOpen` mostrou que o Windows recusa renomear o perfil com um arquivo aberto, e o perfil fica intacto. Os testes de descarte do perfil, comparação de versões e mensagens exercitam funções novas. |
| `go test -run TestRemoveUpdateLeftovers ./internal/app/` | Passou. Contra o `maintenance.go` anterior, `TestRemoveUpdateLeftoversDeletesTheWebView2RuntimeOfOlderPackages` falhou com o runtime da versão antiga mantido. |
| `go test ./cmd/package/` e `go test -run 'TestPrepareInstallDirectory\|TestWaitForInstall\|TestStopBundled' ./internal/update/` | Passaram. Os testes do `cmd/package` exercitam funções novas (`wailsBuildArgs`, `forbiddenInDistribution`); o helper numa instalação sem `bin/webview2` voltou em 0,07 s. |
| `go vet ./...` e `go test ./...` (Windows, Go 1.27.4) | Sem diagnósticos; todos os pacotes passaram. |
| `go vet ./...` e `go test -race ./...` (WSL Ubuntu, Go 1.26.8, `CGO_ENABLED=1`) | Sem diagnósticos; todos os pacotes passaram. |
| `gofmt -l` sobre os arquivos Go alterados, sem CR | Nenhum arquivo fora do padrão. |
| Parser do Windows PowerShell 5.1 em `download-webview2-bootstrapper.ps1` e `verify-windows-install.ps1`; `release.yml` lido pelo PyYAML no WSL | Sem erros. |
| Checagens do script do bootstrapper aplicadas, sem download, ao `MicrosoftEdgeWebview2Setup.exe` que o Wails 2.16 embute | Assinatura `Valid` de `CN=Microsoft Corporation` e produto "Microsoft Edge Update" aceitos; um arquivo sem assinatura foi recusado. |
| Consultas do smoke Windows nesta máquina, só leitura | As chaves documentadas pela Microsoft acharam o runtime 158.0.4370.61 em `HKLM\SOFTWARE\WOW6432Node\...`. A chave sem `WOW6432Node`, que o script antigo consultava, não tem o valor, por isso o "WebView2 Runtime já presente antes do teste: False" dos runners não dizia se eles têm o runtime. O filtro por `ParentProcessId` achou o processo WebView2 filho do AnimeCaos instalado nesta máquina, que ainda usa o runtime empacotado, e o filtro por `--webview-exe-name=AnimeCaos.exe` achou os cinco processos dele. |

Não verificado: a compilação do `windows.iss` (não há Inno Setup nesta máquina), o download do bootstrapper no workflow, o smoke do instalador com o WebView2 do sistema, o bootstrapper do setup e o diálogo do Wails numa máquina sem o runtime, o caso sem internet, um perfil da 155 aberto por um Evergreen mais antigo numa instalação real (só os testes com arquivos) e o tamanho dos pacotes. O app não foi compilado nem aberto: o `AGENTS.md` não permite build sem pedido explícito. Tudo isso depende do ensaio com tag `-rc` e de uma VM Windows sem WebView2.

## Catálogo de mangás e o desafio anti-bot do MangaDex — 06/12/2026

Relato: na v3.0.6 instalada, a tela de Mangás mostrava "Não foi possível carregar o catálogo de descoberta". Correção na PR #27.

| Comando ou verificação | Resultado |
|---|---|
| `curl` no WSL Ubuntu contra `api.mangadex.org/manga/tag`, `/manga` com os parâmetros da descoberta e uma capa em `uploads.mangadex.org`, com o User-Agent do app (`Mozilla/5.0 AnimeCaos/3.0`) | HTTP 302 para `https://mangadex.org/edge/challenge`, com o corpo "Redirecting to bot challenge page... (if this isn't a browser, don't send a browser UA)". O User-Agent do Edge recebeu a mesma resposta. |
| Mesmas consultas com `AnimeCaos (+https://github.com/henriqqw/AnimeCaos)`, `curl/8.5.0` e `Go-http-client/2.0` | HTTP 200. Sem User-Agent, a API respondeu 400 ("You must set an appropriate User-Agent header"). |
| Página de capítulo num nó `*.mangadex.network` | HTTP 200 com todos os User-Agents acima. |
| `ANIMECAOS_LIVE=1 go test ./internal/manga/ -run TestLiveMangaDex` (Windows) antes da correção | Falhou na busca: `formato inesperado da fonte: invalid character '<' looking for beginning of value`. |
| `go test ./internal/manga/ ./internal/app/ -run BehindMangaDexBotChallenge` antes da correção | `TestDiscoverWorksBehindMangaDexBotChallenge`, `TestChapterDownloadWorksBehindMangaDexBotChallenge` e `TestMangaReaderPagesWorkBehindMangaDexBotChallenge` falharam com a mesma mensagem. |
| O mesmo comando depois da correção | Os três passaram. |
| `TestLiveMangaDex` depois da correção, agora começando pela descoberta | Passou: descoberta com categorias e sem aviso, busca "One Piece", 62 capítulos e 53 páginas num CBZ legível. |
| `go vet ./...` e `go test ./...` (Windows) | Sem diagnósticos; todos os pacotes passaram. |
| `go test -race ./...` (WSL Ubuntu, Go 1.26.8, `CGO_ENABLED=1`) | Todos os pacotes passaram. |

A API do MangaDex só negocia TLS 1.3 (`curl --tls-max 1.2` falha no WSL). O `curl` do Git Bash usa o Schannel do Windows 10, que não tem TLS 1.3, e falha no handshake com `SEC_E_UNSUPPORTED_FUNCTION`; o app usa o TLS do Go e não é afetado.

Não verificado: a tela de Mangás numa janela do app com a correção, porque o pacote só sai do workflow de release.

## Verificação da release v3.1.0 — 06/12/2026

Sobre a branch `release/v3.1.0`: a `dev` com as PRs #16 e #18 a #23 e a versão 3.1.0.

| Comando ou verificação | Resultado |
|---|---|
| `go vet ./...` e `go test ./...` (Windows) | Todos os pacotes passaram. A troca da versão quebrou `TestDownloadChecksReleaseChecksumBeforePublishing`, que usava a v3.1.0 como "versão mais nova"; o teste passou a usar 99.0.0, que continua mais nova a cada release. |
| `go test -race ./...` (WSL Ubuntu, Go 1.26.8, `CGO_ENABLED=1`) | Todos os pacotes passaram. |
| Frontend numa cópia Linux: `npm ci`, `npm exec -- tsc --noEmit`, `npm test -- --run`, `npm run build` | `tsc` sem diagnósticos; Vitest 47/47; `frontend/dist` com 3,2 MB. |
| `go vet ./...` e `go test ./...` em `mobile/core` depois de um merge de teste da `dev` na `android-mobile` | Sem conflito e sem arquivo de `mobile/` alterado pelo merge; os quatro pacotes passaram. |
| Seleção das notas do workflow simulada contra as tags reais | `v3.1.0-rc1` e `v3.1.0` usam `docs/release-notes/v3.1.0.md`, e a lista gerada parte da `v3.0.6`. |

Medições com o método descrito em `docs/specs/performance.md`:

| Medição | `dev` `c653fb28` (código da v3.0.6) | v3.1.0 |
|---|---:|---:|
| Executável Linux, com os flags do release | 79,0 MB | 21,0 MB |
| `frontend/dist` | 62 MB | 3,2 MB |
| Linux ocioso na Home (WSLg, WebKitGTK 2.52.6 sem GPU, 2 × 60 s) | CPU 1,5% de um núcleo, RSS 478 MB | CPU 1,2%, RSS 469 MB |
| Estados do player publicados em 10 s de reprodução (teste) | 243 | até 13 |
| Restos de atualização numa máquina com a v3.0.6 instalada | 2,6 GB, sem limpeza | apagados dois minutos depois de abrir (simulação sobre os arquivos reais) |

O ganho em ocioso é pequeno porque a Home parada não exercita os pontos corrigidos; reprodução, busca, disco e tamanho são onde as mudanças agem.

Não verificado: a CPU numa reprodução real, a aparência das regras de CSS do Linux numa janela real e os logins com contas reais. O tamanho dos pacotes, que só o workflow de release gera, está na subseção abaixo.

### Ensaios `v3.1.0-rc1` e `v3.1.0-rc2` e publicação

A tag `v3.1.0-rc1`, no commit `e73e6bb` da `main` (merge da PR #25), ensaiou o workflow com a consulta autenticada da PR #13. O [workflow `47617385753`](https://github.com/henriqqw/AnimeCaos/actions/runs/47617385753) passou nos cinco jobs. Nos dois jobs de pacote, o passo "Download and verify Firefox and GeckoDriver runtimes" rodou com `GITHUB_TOKEN: ***` no ambiente e conferiu o digest do GeckoDriver. A pré-release saiu com as notas de `docs/release-notes/v3.1.0.md` e a lista gerada a partir da `v3.0.6`, e a Latest continuou na `v3.0.6`.

Durante esse ensaio, a tela de Mangás da v3.0.6 instalada deixou de carregar o catálogo. A correção (PR #27, na seção "Catálogo de mangás e o desafio anti-bot do MangaDex") chegou à `main` pela PR #28, e a tag final passou a precisar de um ensaio no novo commit. A `v3.1.0-rc2`, no commit `7f81694`, disparou o [workflow `47619420820`](https://github.com/henriqqw/AnimeCaos/actions/runs/47619420820). Na primeira tentativa, o job Windows parou em `TestBundledFirefoxDynamicPlayerFixture`: o Firefox empacotado não abriu a sessão Selenium dentro dos 12 s de `renderedPlayerTimeout` (`context deadline exceeded`, 14,4 s no total). O mesmo teste tinha levado 6,1 s, 7,8 s e 8,3 s nas três execuções de release anteriores, e `internal/providers`, `deploy/` e `.github/` não mudaram entre os dois ensaios. `gh run rerun 47619420820 --failed` repetiu o job Windows, em que o teste levou 6,7 s, e a publicação da pré-release. A tag `v3.1.0`, no mesmo commit, disparou o [workflow `47621661271`](https://github.com/henriqqw/AnimeCaos/actions/runs/47621661271). Na primeira tentativa, o job Windows falhou no mesmo teste, desta vez na navegação até a página local depois de a sessão abrir (`context deadline exceeded`, 14,1 s no total). A repetição com `gh run rerun 47621661271 --failed` passou, com o teste em 6,2 s, e publicou a release às 07:38 UTC.

| Conferência da release publicada | Resultado |
|---|---|
| `gh release view v3.1.0` | Não é rascunho nem pré-release. Seis arquivos: ZIP, instalador, AppImage, `SHA256SUMS`, `SHA256SUMS.sigstore.json` e `WINDOWS-AUTHENTICODE-STATUS.txt`. |
| `gh release list` e `GET /repos/henriqqw/AnimeCaos/releases/latest` | `v3.1.0` é a Latest. |
| `git ls-remote` das tags | `v3.1.0` e `v3.1.0-rc2` apontam para `7f81694`, a ponta da `main`; a `v3.1.0-rc1`, para `e73e6bb`. |
| `SHA256SUMS` baixado da release, comparado aos digests da API | Os três pacotes conferem, na `v3.1.0` e nos dois ensaios. |
| Notas | Começam por "O que mudou desde a v3.0.6". A lista gerada cobre `v3.0.6...v3.1.0`, com 13 PRs (#13, #14, #16, #18, #19, #20, #21, #22, #23, #24, #25, #27, #28). |

Tamanho dos pacotes, em MB de 1.048.576 bytes, como a página da release mostra:

| Pacote | v3.0.6 | v3.1.0 | Diferença |
|---|---:|---:|---:|
| ZIP do Windows | 639,0 MB | 584,1 MB | −54,9 MB |
| Instalador | 467,1 MB | 415,8 MB | −51,3 MB |
| AppImage | 327,1 MB | 273,0 MB | −54,1 MB |

## Interface leve no Linux, imagens e progresso — 06/12/2026

| Comando ou verificação | Resultado |
|---|---|
| Vitest "não pede de novo as mesmas imagens ao voltar para a Home" | Passou com um pedido por capa. Contra o código anterior, falhou com quatro pedidos da mesma capa (card e destaque, na ida e na volta). |
| Vitest "troca o skeleton da Home pelo conteúdo vazio quando os destaques falham" e "encerra o carregamento do histórico quando a leitura falha" | Passaram; contra o código anterior, o skeleton e o indicador continuaram na tela. |
| Vitest "marca a plataforma para o CSS desligar efeitos caros no Linux" e `TestInitialReportsThePlatform` | Passaram; antes, `data-platform` não existia. |
| `TestDirectProgressPublishesOncePerPercent` e `TestHLSProgressPublishesOncePerPercentWithTheLatestSpeed` | Passaram: 101 publicações para 1 MiB lido em blocos de 1.000 bytes e no máximo 101 atualizações para os 2.881 blocos do ffmpeg de um episódio de 24 minutos. Exercitam funções novas. |
| Frontend numa cópia Linux: `npm exec -- tsc --noEmit` e `npm test -- --run` | `tsc` sem diagnósticos; Vitest 47/47. |
| `go vet ./...` e `go test ./...` (Windows); `go test -race ./...` (WSL Ubuntu, `CGO_ENABLED=1`) | Todos os pacotes passaram. |

Não verificado: a aparência das regras de CSS do Linux numa janela real.

## Eventos do player e renderização — 06/12/2026

| Comando ou verificação | Resultado |
|---|---|
| `TestPlayerPublishesPositionOncePerSecondAndEveryOtherChange` (10 s de `time-pos` a 24 quadros por segundo, pausa, resposta de comando e fim do arquivo) | Passou com no máximo 13 publicações, terminando na pausa e no fim do arquivo. Contra o código anterior, falhou com 243 publicações. |
| Vitest "atualiza só a barra do player quando muda a posição do vídeo" | Passou sem nenhuma medição de layout em 30 eventos de posição, com a barra mostrando `0:30`. Contra o código anterior, falhou com 60 leituras de `scrollWidth`. |
| Vitest "não mede de novo as prateleiras a cada tecla na busca do cabeçalho" | Passou; contra o código anterior falhou com 12 leituras de `scrollWidth` em 4 teclas. |
| Frontend numa cópia Linux: `npm exec -- tsc --noEmit` e `npm test -- --run` | `tsc` sem diagnósticos; Vitest 43/43. |
| `go vet ./...` e `go test ./...` (Windows); `go test -race ./...` (WSL Ubuntu, `CGO_ENABLED=1`) | Todos os pacotes passaram. |

Não verificado: a CPU de uma reprodução real depois da mudança.

## Navegador headless, MPV e trabalho descartado — 06/12/2026

| Comando ou verificação | Resultado |
|---|---|
| `go test -run 'TestSeleniumDeadlineStopsTheWholeBrowserTree\|TestBrowserSessionsRunOneAtATime' ./internal/providers/` no Windows e no WSL Ubuntu | Passou nos dois em cerca de 1,7 s. Contra o código anterior, falhou nos dois com `browser process ... survived the session deadline` depois de esperar 5 s pelo filho. |
| `TestPlayDoesNotResolveTheNextEpisodeInTheBackground` | Passou; contra o código anterior falhou com o episódio seguinte resolvido uma vez depois do Play. |
| `TestSearchAvailabilityFillsTheDetailsCache` | Passou; contra o código anterior falhou com 1 leitura da lista na checagem e 2 depois de abrir os detalhes. |
| `TestMPVArgsBoundTheCacheAndPreferSafeHardwareDecoding` | Passou; exercita a função `mpvArgs`, nova. |
| `go test ./internal/app/` com a primeira versão da mudança | Falhou com panic em `Catalog.Details`: com `Variants`, ele escolhe a melhor variante e poderia devolver episódios de outra fonte. A checagem passou a pedir só a fonte verificada, e os testes de disponibilidade com variantes passaram. |
| `go build ./...`, `go vet ./...` e `go test ./...` (Windows) | Sem diagnósticos; todos os pacotes passaram. |
| `go test -race ./...` (WSL Ubuntu, Go 1.26.8, `CGO_ENABLED=1`) | Todos os pacotes passaram. |

## Restos de atualização e cache de imagens — 06/12/2026

| Comando ou verificação | Resultado |
|---|---|
| `go test -run 'TestDownloadReportsProgressOncePerPercent\|TestUpdateHelper' ./internal/update/` | Passou. Contra o código anterior, o teste de progresso falhou com 1.280 chamadas para 1 MB entregue em leituras de 1.000 bytes; os dois testes do AppImage passaram antes e depois, como caracterização da troca por streaming. |
| `go test -run 'TestRemoveUpdateLeftovers\|TestPruneImageCache\|TestImageCacheHitRefreshesUseTime' ./internal/app/` | Passou. Com a manutenção já escrita e sem a marcação de uso, `TestImageCacheHitRefreshesUseTime` falhou com a data do arquivo parada em uma semana atrás. Os testes da varredura e da poda exercitam funções novas. |
| `go build ./...`, `go vet ./...` e `go test ./...` (Windows) | Sem diagnósticos; todos os pacotes passaram. |
| `go test -race ./...` (WSL Ubuntu, Go 1.26.8, `CGO_ENABLED=1`) | Todos os pacotes passaram. |
| `updateLeftovers` sobre os arquivos reais desta máquina, com a versão 3.0.6 e sem apagar nada (teste temporário, não versionado) | Listou `D:\AnimeCaos.previous-20261206-014122`, o ZIP da 3.0.6 e as seis cópias do helper de outubro. Preservou `D:\AnimeCaos`, `D:\AnimeCaos-3.0.5-windows-setup.exe`, `D:\AnimeCaosDesktop`, `updater-error.log` e a cópia do helper criada havia menos de uma hora. |

## Assets da interface — 06/12/2026

| Comando ou verificação | Resultado |
|---|---|
| `go test -run 'TestFrontendPublicShipsOnlyReferencedLightAssets\|TestVersionDefaultsMatchWailsJSON' .` | Passou. O mesmo teste contra os assets da `dev` anterior falhou com 36 arquivos sem referência, dezenas de arquivos acima do orçamento e 62.257 KiB no total. |
| `go vet ./...` e `go test ./...` (Windows) | Sem diagnósticos; todos os pacotes passaram. |
| `go test -race ./...` (WSL Ubuntu, Go 1.26.8, `CGO_ENABLED=1`) | Todos os pacotes passaram. |
| Frontend numa cópia Linux: `npm ci`, `npm exec -- tsc --noEmit`, `npm test -- --run`, `npm run build` | `tsc` sem diagnósticos; Vitest 41/41; `frontend/dist` com 3,2 MB (antes 62 MB). |
| `go build -trimpath -tags desktop,production,webkit2_41 -ldflags "-s -w"` no WSL | Executável de 21,0 MB (antes 79,0 MB, mesma linha de comando sobre a `dev` `c653fb28`). |
| App aberto na Home por 30 s e amostrado por 2 × 60 s no WSLg (WebKitGTK 2.52.6, renderização por software) | RSS total 472 MB (antes 478 MB); `WebKitWebProcess` 220 MB (antes 226 MB). |
| Canal alfa conferido com Pillow nos mestres e derivados | Transparência preservada no lettering e nas reações; o ícone é opaco no mestre e no derivado. |
| Quadro 240 do vídeo novo comparado ao original, no tamanho exibido | Sem diferença visível de traço, cor ou borda. |

## Atualização ao reabrir o app — 06/12/2026

Com a janela fechada pelo X, o AnimeCaos fica na bandeja do Windows, e abrir pelo atalho só mostra a janela da instância que já roda. Nesta máquina, a v3.0.5 aberta em 04/12 continuava em execução depois da publicação da v3.0.6 e não procurou a versão nova, porque a checagem só acontecia no `OnStartup`.

| Comando | Resultado |
|---|---|
| `go build ./...` e `go vet ./...` (Go 1.27.4, Windows) | Sem erros. |
| `go test ./...` (Windows, `TEMP` em `.task-cache\gotmp`) | Todos os pacotes passaram. |
| `go test -race ./...` (WSL Ubuntu, Go 1.26.8, `CGO_ENABLED=1`, numa exportação com LF) | Todos os pacotes passaram. |
| `gofmt -l` sobre os blobs dos arquivos Go alterados | Nenhum arquivo fora do padrão. |
| Frontend numa cópia Linux: `npm ci`, `npm exec -- tsc --noEmit`, `npm test -- --run` | `tsc` sem diagnósticos; Vitest 41/41. |

Contra o código anterior, `TestUpdateIsOnlyAnnouncedWhileThePlayerIsOpen` e `TestTrayReopeningOnlyAnnouncesTheUpdate` falharam com `State:failed`: o atualizador antigo tentava baixar o pacote com o player aberto e na reabertura pela bandeja. Os dois testes do aviso no frontend falharam contra o `App.tsx` anterior, que não mostrava aviso. `TestReopenAutoUpdateWaitsAnHourAfterACheckWithoutUpdate`, `TestInitialOffersRestartOnlyOnWindows` e `TestQueueActiveReportsOnlyUnfinishedDownloads` exercitam funções novas e não têm versão anterior para comparar.

Não verificado: a reabertura pelo atalho e pela bandeja num build instalado do Windows, e o botão “Reiniciar e atualizar” reiniciando o app de verdade. O botão usa o mesmo reinício da opção “Reiniciar” da bandeja, que o smoke de instalação do Windows exercita.

## Verificação da release v3.0.6 — 06/12/2026

Antes da tag, o candidato (a `dev` com a PR #9) passou por três revisões de código paralelas (AnimesFHD; contas, cofre e store; AppImage, splash e pipeline de release) e pela bateria abaixo, repetida depois das correções sobre o commit da branch `release/v3.0.6`.

| Comando | Resultado |
|---|---|
| `go build ./...`, `go vet ./...` e `go test ./...` (Go 1.27.4, Windows, `TEMP` em `.task-cache\gotmp`) | Todos os pacotes passaram. |
| `go test -race ./...` (WSL Ubuntu, Go 1.26.8, `CGO_ENABLED=1`) | Todos os pacotes passaram. |
| `GOOS=linux CGO_ENABLED=0 go vet ./internal/... ./cmd/...` e `GOOS=android GOARCH=arm64 CGO_ENABLED=0 go vet` em `store`, `securestore` e `integrations` | Sem diagnósticos. |
| `gofmt -l` sobre os blobs do commit | Nenhum arquivo fora do padrão. No checkout do Windows o `gofmt` acusa todos os arquivos por causa do CRLF, por isso a conferência lê o conteúdo do git. |
| `go mod tidy -diff` numa exportação com LF (`git -c core.autocrlf=false archive`) | Sem diferenças. |
| Frontend numa cópia Linux: `npm ci`, `npm exec -- tsc --noEmit`, `npm test -- --run`, `npm run build` | `tsc` sem diagnósticos; Vitest 39/39; build concluído. |
| `bash -n` nos scripts de deploy, parser do PowerShell nos `.ps1` e YAML dos workflows | Sem erros; o script de publicação extraído do `release.yml` também passou no `bash -n`. |
| `go test ./...` em `mobile/core` depois de um merge de teste da release na `android-mobile` | Os quatro pacotes passaram, e o merge não teve conflito. |

Cada teste novo foi rodado contra o código anterior à correção e falhou: `TestAnimesFHDDropsRemovedSecondaryVersion`, `TestAnimesFHDVersionWithoutSeasonKeepsPageSeason`, `TestAnimesFHDResolveIgnoresAudioFromAnotherSeason`, `TestAnimesFHDSkipsSourceWhenSubtitleCheckFails`, `TestDiscordFailedExchangePageDoesNotClaimSuccess`, `TestLoginCallbackRejectsForeignHost`, `TestLoginRemovesCredentialWhenProfileFails`, `TestMALLoginContinuesWhenObsoleteSecretCannotBeRemoved`, `TestLoginWithoutBrowserOpenerFails` (panic), `TestVersionDefaultsMatchWailsJSON` e o teste de splash "libera a interface quando o vídeo do mascote nunca responde". Os testes de recusa (`TestAniListLoginEndsPromptlyWhenUserDenies` e `TestMALLoginEndsPromptlyWhenUserDenies`) não passaram por essa prova: sem a correção, eles esperariam o timeout de dois minutos.

A seleção das notas no workflow foi simulada contra as tags reais: `v3.0.6-rc5` e `v3.0.6` usam `docs/release-notes/v3.0.6.md`, e a lista gerada parte da `v3.0.5`.

### Ensaio `v3.0.6-rc5` e publicação

A tag `v3.0.6-rc5`, no commit `8ec881d` da `main` (merge da PR #11), ensaiou o workflow alterado. O [workflow `47604363331`](https://github.com/henriqqw/AnimeCaos/actions/runs/47604363331) passou nos cinco jobs: testes de release no Windows e no Ubuntu, pacote Windows com instalação, atualização e desinstalação, AppImage com o smoke de atualização, e publicação. A pré-release saiu com as notas de `docs/release-notes/v3.0.6.md`, a lista gerada a partir da `v3.0.5` e os avisos fixos em português, e a Latest continuou na `v3.0.6-rc4`.

A tag `v3.0.6`, no mesmo commit, disparou o [workflow `47605523915`](https://github.com/henriqqw/AnimeCaos/actions/runs/47605523915). Na primeira tentativa, os testes e o pacote Windows passaram, mas o job Linux recebeu HTTP 403 da API do GitHub ao conferir o digest do GeckoDriver (cota anônima por IP, registrada no [CODE_REVIEW](CODE_REVIEW.md)), e a publicação não rodou. `gh run rerun 47605523915 --failed` repetiu o job Linux e a publicação; a segunda tentativa passou e publicou a release às 04:17 UTC com o pacote Windows da primeira.

| Conferência da release publicada | Resultado |
|---|---|
| `gh release view v3.0.6` | Não é rascunho nem pré-release. Seis arquivos: ZIP, instalador, AppImage, `SHA256SUMS`, `SHA256SUMS.sigstore.json` e `WINDOWS-AUTHENTICODE-STATUS.txt`. |
| `gh release list` e `GET /repos/henriqqw/AnimeCaos/releases/latest` | `v3.0.6` é a Latest. |
| `git ls-remote` das tags | `v3.0.6` e `v3.0.6-rc5` apontam para `8ec881d`, a ponta da `main`. |
| `SHA256SUMS` baixado da release, comparado aos digests da API | Os três pacotes conferem. |
| Notas | Começam por "O que mudou desde a v3.0.5". A lista gerada cobre `v3.0.5...v3.0.6`, com sete PRs (#3, #5, #6 e #8 a #11) e animesfhd como novo contribuidor; os avisos fixos estão em português, sem as seções antigas. |

A correção dessa consulta na `dev` foi testada no trecho que consulta a API:

| Script | Sem token | `GITHUB_TOKEN=invalido` |
|---|---|---|
| `download-browser-runtime-linux.sh`, no WSL Ubuntu, com `jq` trocado por um equivalente em Python porque o WSL não tem `jq` | Digest fixado conferido, saída 0 | HTTP 401 e saída diferente de 0 |
| `download-browser-runtime.ps1`, no Windows PowerShell 5.1 | Digest fixado conferido | HTTP 401 |

`bash -n` no script Linux, o parser do PowerShell no `.ps1` e a leitura do `release.yml` com PyYAML também passaram; o YAML mostra `GITHUB_TOKEN: ${{ github.token }}` nos dois passos.

Não verificado: login com contas reais, a página de escolha de issue renderizada (exige login no GitHub) e a consulta com o token do job, que só roda no workflow de release.

## MyAnimeList com cliente público — 05/12/2026

`MALClientID` passou a apontar para um cliente MAL do tipo `other`, que dispensa Client Secret. Os requisitos MAL-1 a MAL-3 estão na [especificação de login OAuth](specs/oauth-account-login.md). Os testes foram escritos antes do código, no worktree da branch `fix/mal-cliente-publico`, saída da `dev` em `4132ceb`.

**Ambiente:** Windows 10 com Go 1.27.4 (`CGO_ENABLED=0`); WSL Ubuntu com Go 1.26.8 e `CGO_ENABLED=1` para o race detector.

| Comando/observação | Resultado |
|---|---|
| `go test ./internal/integrations/ -run 'TestMAL\|TestLegacyAccount' -count=1 -v`, antes da mudança | Quatro testes falharam pelo motivo esperado: a troca enviava `Authorization: Basic` com o segredo antigo; a renovação enviava `Basic client-id:`; o login era barrado pelo bloqueio provisório; o segredo antigo continuava no cofre. O teste de migração do token passou. |
| `go test ./internal/integrations/ -run 'TestMAL\|TestLegacyAccount\|TestSync' -count=1 -v`, depois da mudança | Todos passaram. |
| `gofmt -l` no conteúdo dos dois arquivos Go alterados, normalizado para LF | Sem saída. |
| `go vet ./...` e `go test ./... -count=1` no worktree, com `TEMP`/`TMP` em `%LOCALAPPDATA%\Temp` e um `frontend/dist/index.html` vazio só para o `go:embed` (removido depois) | Passaram em todos os pacotes. |
| `go test -race -count=1 ./internal/integrations/` no WSL Ubuntu | Passou. |
| Cliente MAL novo, sem conta | A autorização redirecionou para o login (HTTP 303). A troca com código falso, sem `client_secret` e sem `Authorization`, devolveu `invalid_request` ("Cannot decrypt the authorization code"). `GET /v2/anime/ranking` com o `X-MAL-CLIENT-ID` do cliente novo respondeu HTTP 200. |
| API pública do app Discord `1578955469748183052` | `/applications/{id}/rpc` trouxe nome `AnimeCaos`, ícone e descrição; `/oauth2/applications/{id}/assets` devolveu lista vazia, sem a arte `logo`. |

Não executados: TypeScript e Vitest (a interface não mudou), build, empacotamento e login com conta real.

## Core compartilhado com build Android — 05/12/2026

Validação da separação por plataforma em `internal/store`, `internal/securestore` e `internal/integrations`, feita num worktree limpo da `dev` com `frontend/dist` copiado da build local (o pacote `main` incorpora essa pasta).

| Comando | Resultado |
|---|---|
| `go test ./...` (Go 1.27.4, Windows amd64, `TEMP=C:\Windows\TEMP`) | Todos os pacotes passaram, exceto `TestHistoryMergesDownloadedPlaybackAndResumesOffline` (`internal/app`), com `Access is denied` na linha 88. O mesmo teste falha igual na `main`, sem estas mudanças. |
| `go test ./...` com `TEMP` e `TMP` em `.task-cache\gotmp` | Passou em todos os pacotes, inclusive `internal/app`. A falha anterior vem do diretório temporário do Windows neste ambiente, não do código. |
| `go vet ./...` | Sem diagnósticos. |
| `GOOS=android GOARCH=arm64 CGO_ENABLED=0 go vet` e `go build` em `./internal/store/ ./internal/securestore/ ./internal/integrations/` | Passaram e compilam os arquivos `*_android.go`. Sem CGO, `mattn/go-sqlite3` usa o stub que não contém SQLite: isso confere tipos e build tags, não o driver nativo. |
| `go test -race ./...` (WSL Ubuntu, Go 1.26.8, GCC 15.2, `CGO_ENABLED=1`) | Passou em todos os pacotes. |

A interface não mudou nesta etapa, então `tsc` e Vitest não foram executados. O build Android real (AAR com NDK) e o app ficam na branch `android-mobile`.

## Login de contas externas (issue #4) — 05/12/2026

Correção do login AniList e bloqueio do MAL sem Client Secret, conforme a [especificação de login OAuth](specs/oauth-account-login.md). Os testes foram escritos antes do código.

**Ambiente:** Windows 10 com Go 1.27.4 (`CGO_ENABLED=0`, binário em `%USERPROFILE%\go\bin`); WSL Ubuntu com Go 1.26.8 e `CGO_ENABLED=1` para o race detector. A fase vermelha rodou no checkout antigo, cujos `accounts.go` e `accounts_test.go` eram idênticos aos da `dev` em `c9429fd`; a validação final rodou no worktree da branch `fix/oauth-issue-4`, saída da `dev`.

| Comando/observação | Resultado |
|---|---|
| `go test ./internal/integrations/ -run 'TestAniListLogin\|TestMALLogin' -count=1 -v`, antes da correção | Três testes falharam pelo motivo esperado: a URL tinha `redirect_uri` e `state`; a página de retorno não tinha `frame-ancestors` nem `state`; o login MAL abriu o navegador sem segredo. `TestMALLoginWithLegacyClientSecretOpensAuthorization` já passava e protege o caminho com segredo legado. |
| `go test ./internal/integrations/ -run 'TestAniListLogin\|TestMALLogin\|TestDiscordLogin\|TestOAuthReturnToApp' -count=1 -v`, no worktree | Os sete testes passaram. O teste MAL sem segredo caiu de 0,51 s (timeout do contexto) para 0,01 s. |
| `gofmt -l` no conteúdo dos dois arquivos Go alterados, normalizado para LF | Sem saída. No worktree, `gofmt -l` direto acusa também arquivos não alterados, porque `core.autocrlf=true` grava CRLF no checkout. |
| `go vet ./...` no worktree | Passou. O `main.go` embute `frontend/dist`, que o CI gera com `npm run build`; como build não foi executado, um `frontend/dist/index.html` vazio foi criado só para essa checagem e para o teste abaixo, e depois removido. |
| `go test ./... -count=1` no worktree, com `TEMP`/`TMP` em `%LOCALAPPDATA%\Temp` | Todos os pacotes passaram. Com o `TEMP` padrão desta sessão (`C:\Windows\TEMP`), `TestHistoryMergesDownloadedPlaybackAndResumesOffline` falha no checkout antigo porque `filepath.EvalSymlinks` responde "Access is denied"; o teste não usa contas. |
| `go test -race -count=1 ./internal/integrations/` no worktree, pelo WSL Ubuntu | Passou. |
| Sondagem HTTP dos provedores | `POST` vazio em `https://anilist.co/api/v2/oauth/token` devolveu o JSON do print da issue; o MAL devolveu o mesmo erro com a dica "Check the `grant_type` parameter". A troca MAL com código falso devolveu `invalid_client` com e sem cabeçalho Basic. Nenhuma conta foi usada. |
| `DiscordClientID` trocado para o app novo `1578955469748183052` | Os testes usam a constante e passaram sem alteração. |
| Configurações dos provedores informadas pelo mantenedor | Cliente AniList `39400`: Redirect URL `http://localhost:9742`, igual ao exigido. Cliente MAL: App Type `web` e Redirect `http://localhost:9743/`. Nenhum segredo foi copiado para o repositório. |

O teste do core Android que segue o novo contrato (`TestAniListLoginTraversesEngineHostCallbackKeystoreAndProfileFixtures`) não existe na `dev`; ele entra na `android-mobile` junto com a sincronização desta mudança, e passou no checkout antigo (`go test`, `go vet` e `-race` em `mobile/core/`).

Não executados: TypeScript e Vitest (a interface não mudou), build, empacotamento e login com conta real. A configuração do app Discord novo ainda não foi verificada.

## Tela preta do AppImage Linux — 05/12/2026

As alterações do v3.0.6-rc3 no hook (`GDK_BACKEND`, `WEBKIT_DISABLE_COMPOSITING_MODE`, `cd`) não resolveram o problema: o usuário continuou com a janela preta. A causa foi reproduzida e isolada antes da nova correção.

**Ambiente:** WSL Ubuntu 26.04 (WebKitGTK 2.52.6, GStreamer 1.28.2 base/good), Xvfb sem gerenciador de janelas, `dbus-run-session`. O AppImage publicado `AnimeCaos-3.0.6-rc3-x86_64.AppImage` foi extraído com `--appimage-extract` e iniciado por `APPDIR=<extraído> dbus-run-session -- <extraído>/AppRun`, dentro de `bwrap --dev-bind / /`. Para simular sistemas sem plugins ou sem WebKit, `bwrap --tmpfs` escondeu `/usr/lib/x86_64-linux-gnu/gstreamer-1.0` ou `/usr/lib/x86_64-linux-gnu/webkit2gtk-4.1`. As capturas vieram do framebuffer (`Xvfb -fbdir`) e o executável de cada processo WebKit, de `readlink /proc/<pid>/exe`, aos 8, 20 e 40 s. `HOME`, `XDG_*` e `GST_REGISTRY` apontaram para `/tmp`.

| Execução (rc3) | Resultado |
|---|---|
| Sistema com WebKitGTK e plugins GStreamer | Janela vazia; `WebKitWebProcess` encerrado antes de 8 s; log igual ao do usuário; kernel: `fatal signal 6` |
| Plugins GStreamer do sistema ocultos | Igual à execução anterior |
| WebKit do sistema oculto | O app encerra: `Failed to spawn child process “/usr/lib/x86_64-linux-gnu/webkit2gtk-4.1/WebKitNetworkProcess”`, `SIGTRAP` |
| MiniBrowser do AppImage, página simples | Página renderizada; processo ativo; executáveis do sistema (`/usr/lib/x86_64-linux-gnu/...`) |
| MiniBrowser do AppImage, página só com `avatar_loop.webm` | Processo encerrado com o mesmo log do usuário |
| MiniBrowser do AppImage, `canPlayType` WebM/VP9/VP8/H.264 | Todos `""`; processo ativo |
| `GST_DEBUG=GST_REGISTRY:5` | `found libgstreamer-1.0 library at …/usr/lib`; varredura só de `…/usr/lib/gstreamer-1.0`; 0 plugins |
| `strings` em `usr/lib/libwebkit2gtk-4.1.so.0` | Ainda contém `/usr/lib/x86_64-linux-gnu/webkit2gtk-4.1`: o patch do build não foi aplicado |

O frontend foi testado numa cópia Linux em `/tmp` (o Windows deste ambiente não tem Node), com `npm ci` próprio, sem alterar o `node_modules` do repositório:

| Comando | Resultado |
|---|---|
| `npx vitest run -t "splash de inicialização"` antes das correções | 3 testes novos falharam: interface bloqueada após falha do vídeo; `<video>` criado com `canPlayType` vazio; interface bloqueada nesse caso |
| `deploy/go/verify-appimage.sh` (com a checagem nova) contra o rc3 | Falhou: `O WebKitWebProcess do AppImage não estava ativo 14 s após abrir, ou veio de fora do AppImage` |
| `npx tsc --noEmit` (Node 26.13.1) | Passou |
| `npx vitest run` | 38/38 testes passaram |
| Bloco do patch de `build-appimage.sh` aplicado ao AppDir do rc3 | 95.202.520 bytes antes e depois; 8 bytes alterados; sem WebKit do sistema, o MiniBrowser renderizou e os auxiliares rodaram de `<AppDir>/usr/lib/webkit2gtk-4.1/` |
| `go build -trimpath -tags desktop,production,webkit2_41` (go1.26.8, fonte `git archive HEAD` mais os arquivos desta correção) no AppDir corrigido | Home renderizada nas variantes com sistema completo, sem plugins GStreamer e sem WebKit do sistema; `WebKitWebProcess` ativo, de dentro do AppDir, aos 40 s |

A primeira versão do patch usava `././lib` (um byte a menos por ocorrência) e encurtou a biblioteca em 2 bytes, o que causou `SIGSEGV` na abertura. O teste no AppDir detectou o erro; o build agora compara o tamanho do arquivo antes e depois.

### v3.0.6-rc4: CI, artefato e publicação

A tag `v3.0.6-rc4` (commit `ff5fbc3`) disparou o workflow **Release** `47593797718`, que passou em todos os jobs: testes de release no Windows e no Ubuntu (incluindo `go test ./...` e, no Ubuntu, `go test -race ./...`), pacote Windows com instalação, atualização e desinstalação, AppImage, checksums Sigstore e criação da release. O smoke do AppImage já exigia o `WebKitWebProcess` ativo de dentro do AppImage e terminou com `AppImage abriu, aplicou atualização e preservou state.db.`

| Artefato | Bytes | SHA-256 |
|---|---|---|
| `AnimeCaos-3.0.6-rc4-windows-amd64.zip` | 669.971.483 | `1cd76c06b9981f062249bd20158e564270f262be5c056742e856d54bb14f99d0` |
| `AnimeCaos-3.0.6-rc4-windows-setup.exe` | 489.717.781 | `e77fd2d5f780ec7e1a737044381c6901cd97db66101e282c206aafdaecca79f5` |
| `AnimeCaos-3.0.6-rc4-x86_64.AppImage` | 342.972.920 | `d20300742d7e6e4ef238d8f018c5aa752b65f7b50c9c262e8b1d3b1495813994` |

O AppImage publicado foi baixado com `gh release download` e conferido contra o `SHA256SUMS` da release (`sha256sum -c`: OK). No ambiente WSL descrito acima:

| Verificação no AppImage do rc4 | Resultado |
|---|---|
| `usr/lib/libwebkit2gtk-4.1.so.0` | 95.202.520 bytes; 2 ocorrências de `././/lib/x86_64-linux-gnu/webkit2gtk-4.1` e nenhuma de `/usr/lib/x86_64-linux-gnu/webkit2gtk-4.1` |
| `apprun-hooks/animecaos.sh` | `cd "$APPDIR/usr"`, `PATH`, `LD_LIBRARY_PATH`, `WEBKIT_INJECTED_BUNDLE_PATH` e `GIO_EXTRA_MODULES`; sem `GDK_BACKEND` e sem `WEBKIT_DISABLE_COMPOSITING_MODE` |
| Frontend embutido em `usr/bin/AnimeCaos` (`strings`) | Contém `animecaos-pose-startup-v2.png` e `video/webm; codecs="vp9"` |
| Execução com sistema completo, sem plugins GStreamer e sem WebKit do sistema | Home renderizada aos 8 e 20 s nas três variantes, com `v3.0.6-rc4` na barra lateral; `WebKitWebProcess` e `WebKitNetworkProcess` ativos, executados de `<AppDir>/usr/lib/webkit2gtk-4.1/` |

Em 06/12/2026, a pedido do mantenedor, a `v3.0.6-rc4` deixou de ser pré-release e passou a ser a release mais recente (`gh release edit v3.0.6-rc4 --prerelease=false --latest`), com uma seção nas notas sobre as correções da 3.0.6. `GET /repos/henriqqw/AnimeCaos/releases/latest`, o endpoint consultado pelo atualizador, retornou `v3.0.6-rc4` até a publicação da `v3.0.6`. `update.Newer` ignora o sufixo ao comparar com a 3.0.5 (`3.0.6 > 3.0.5`) e considera `3.0.6-rc4` anterior à `3.0.6`, que por isso também é oferecida a quem está no rc4.

Pendências: teste em Linux Mint real, com GPU física e sessão Wayland; o quadrado preto de 51×59 px visto no Xvfb (registrado em [CODE_REVIEW.md](CODE_REVIEW.md)). Esta correção não alterou código Go.

## Provider AnimesFHD (PR #3) — 05/12/2026

Revisão e ajustes da contribuição externa no branch `feat/animesfhd`, que contém o commit do PR, os ajustes e o merge da `dev` (`c9429fd`). Ambiente: Windows 10, Go 1.27.4, `CGO_ENABLED=0`. Os testes Go abaixo rodaram antes e depois do merge da `dev`, com o mesmo resultado.

| Comando | Resultado |
|---|---|
| `gofmt -l` (conteúdo normalizado para LF) em `internal/providers/animesfhd.go` e `animesfhd_test.go` | Sem diferenças |
| `go vet ./internal/providers/` (após o merge, também `./internal/app/`) | Passou |
| `go test ./internal/providers/ -run AnimesFHD -count=1 -v` | 16 testes passaram; `TestLiveAnimesFHD` pulado sem `ANIMECAOS_LIVE` |
| `$env:ANIMECAOS_LIVE='1'; go test ./internal/providers/ -run '^TestLiveAnimesFHD$' -count=1 -v` | Passou em 5,49 s: busca `frieren`, 38 episódios e 2 fontes nativas |
| `$env:TEMP='D:\dev\AnimeCaos\.task-cache\gotmp'; $env:TMP=$env:TEMP; go test ./internal/... -count=1` | Todos os pacotes passaram. Com `TEMP=C:\Windows\TEMP`, `TestHistoryMergesDownloadedPlaybackAndResumesOffline` (`internal/app`) falha com `Access is denied` neste ambiente, também num worktree limpo de `origin/main` (`ff5fbc3`); não é efeito desta mudança |
| `wsl -d Ubuntu -- bash -lc 'cd <worktree>; CGO_ENABLED=1 go test -race -count=1 ./internal/providers/'` (Go 1.26.8 no WSL) | Passou, sem corrida detectada na busca concorrente de versões |

Checagens na API pública com `curl`, também em 05/12/2026:

- `GET /api/series?pagination=1&page=1&per_page=2&q=frieren` respondeu 200 com resultados usando o User-Agent `Mozilla/5.0 AnimeCaos/3.0`, com e sem `Referer`.
- Na fonte `s4` legendada do filme das fixtures (`/api/episodes/1049086484300956`), o HLS é uma playlist de mídia sem faixa de legenda (`#EXT-X-MEDIA`) e o `subtitle_url` respondeu 404 com "Legenda indisponível para esta fonte.".

Não validado localmente: reprodução no MPV (`TestLiveProviderPlayerMPVE2E` com `ANIMECAOS_LIVE_PROVIDER=animesfhd`), `go test -race` dos demais pacotes e `go test ./...` na raiz, que exige `frontend/dist` (o CI do PR executa os dois), e testes de interface, porque o frontend não mudou.

## Correção da troca da instalação no Windows — v3.0.5

Evidência da tentativa real em 21/10/2026 às 21:09:28: o log do helper registrou
que o Windows não conseguiu renomear `D:\AnimeCaosDesktop` por estar em uso.
O ZIP v3.0.4 local tinha SHA-256
`059b436d5652639cfea325cdb41443e350a40acd485bde109eb6e301f69e9812`, igual ao
asset da release e ao hash salvo em `verified_updates`; o manifesto da pasta
instalada permaneceu em v3.0.3. Assim, a falha ocorreu depois do download e da
verificação, durante a troca do diretório.

O erro prova que algum processo mantinha o diretório ocupado, mas o log não
capturou seu PID. O WebView2 empacotado é o candidato mais provável: o smoke
Windows encerra esse runtime antes da troca e a [documentação da Microsoft](https://learn.microsoft.com/en-us/microsoft-edge/webview2/concepts/process-related-events)
descreve seu grupo de processos. O helper passa a esperar os processos que
executam arquivos da instalação e, após três segundos, encerra somente o
WebView2 empacotado. O teste Windows exercita espera e encerramento. A
instalação de v3.0.3 ou anterior precisa
rodar o setup da nova versão manualmente uma vez, pois o helper antigo não
consegue atualizar a si próprio com essa correção.

| Comando | Resultado |
|---|---|
| `gofmt -w internal/update/update.go internal/update/parent_windows.go internal/update/parent_unix.go internal/update/parent_windows_test.go` | Passou. |
| `go test ./...` com `GOCACHE=D:\AnimeCaos\.task-cache\gocache` e `GOTMPDIR=D:\AnimeCaos\.task-cache\gotmp` | Passou em todos os pacotes no Windows amd64; `internal/update` executou os novos testes Windows. |
| `go env CGO_ENABLED` | Retornou `0`; `go test -race ./...` não foi executado. |
| `cd frontend; npm exec -- tsc --noEmit` | Passou sem diagnósticos. |
| `cd frontend; npm test -- --run` | Passou: 1 arquivo e 35 testes. |
| `git diff --check` | Passou; Git avisou apenas sobre conversão LF/CRLF no checkout Windows. |
| `gh run watch 39699014182 --exit-status --interval 15` | Passou: testes Windows/Ubuntu, smokes Windows de portátil/instalação/update/reinício/desinstalação, smoke AppImage, checksums Sigstore e publicação da v3.0.5. O smoke Windows encerra o WebView2 antes da troca; não reproduz processos residuais de uma atualização real N→N+1. |
| `gh release download v3.0.5 --pattern SHA256SUMS --pattern SHA256SUMS.sigstore.json --dir .task-cache\release-meta-v305` | Passou; hashes do manifesto conferem com os digests SHA-256 dos três assets na API do GitHub. |

## Validação local da v3.0.4 — 21/10/2026

| Comando | Resultado |
|---|---|
| `go test ./...` com `GOCACHE=D:\AnimeCaos\.task-cache\release-go-cache-v304` e `TEMP/TMP=D:\AnimeCaos\.task-cache\release-go-temp-v304` | Passou em todos os pacotes no Windows amd64. A primeira tentativa usando o temporário padrão falhou porque `C:` estava sem espaço livre; a repetição direcionou os artefatos temporários para `D:`. |
| `go env CGO_ENABLED` | Retornou `0`; `go test -race ./...` não foi executado. |
| `npm exec -- tsc --noEmit` (em `frontend/`) | Passou, sem diagnósticos. |
| `npm test -- --run` (em `frontend/`) | Passou: 1 arquivo e 35 testes. |
| `gh run watch 39693016202 --exit-status --interval 15` | Release workflow passou: testes Windows/Ubuntu, smoke de instalação/update/desinstalação Windows, smoke AppImage, checksums Sigstore e publicação da v3.0.4. |
| `gh release download v3.0.4 --pattern SHA256SUMS --dir .task-cache\release-meta-v304` | Passou; hashes do manifesto conferem com os digests SHA-256 dos três assets na API do GitHub. |

## Aviso de fallback do catálogo da Home — 21/10/2026

O aviso “AniList indisponível; exibindo catálogo do MyAnimeList.” agora reutiliza
o visual da mensagem 403, com a chibi `unexpectedError`, mantendo `role="status"`.
O teste DOM verifica o texto, o estilo compartilhado e a arte da mascote.

| Comando | Resultado |
|---|---|
| `cd frontend; npm exec -- tsc --noEmit` | Passou, sem diagnósticos. |
| `cd frontend; npm test -- --run` | Passou: 1 arquivo e 35 testes. |

## Janelas de console dos subprocessos — 21/10/2026

A inspeção localizou `media.Inspect`, chamada pelo preflight da busca e pela
seleção de stream antes da reprodução. Ela iniciava `ffprobe.exe` sem
`CREATE_NO_WINDOW`, causando a janela de CMD relatada. A chamada agora usa
`platform.HideConsole`. A auditoria dos pontos `exec.Command`/`CommandContext`
também padronizou a ocultação dos processos auxiliares do app; operações de
interface como abrir o navegador, o Explorer e o MPV continuam exibindo suas
janelas gráficas.

| Comando/inspeção | Resultado |
|---|---|
| Busca de todos os pontos de criação de processos Go (`exec.Command`, `exec.CommandContext`, `SysProcAttr`) | Chamadas do runtime revisadas; o comando Unix `kill` só é usado fora do Windows. O utilitário de empacotamento mantém saída redirecionada ao terminal principal. |
| `gofmt -w` nos arquivos Go modificados | Passou. |
| `go test ./...` | Passou em todos os pacotes no Windows amd64. |
| `go env CGO_ENABLED` | Retornou `0`; `go test -race ./...` não foi executado. |
| `git diff --check` | Passou; Git pode avisar sobre a normalização LF/CRLF no checkout Windows. |
| Release v3.0.4 — workflow `39693016202` | O empacotamento Windows e AppImage, os smokes de atualização e instalação e a publicação passaram. A correção de `ffprobe.exe` está nos assets da release. |

## Fallback do catálogo da Home — 21/10/2026

- `POST https://graphql.anilist.co` com uma consulta GraphQL de descoberta — HTTP 403; a resposta informa que a API está temporariamente desativada por problemas de estabilidade.
- `GET https://api.myanimelist.net/v2/anime/ranking?ranking_type=bypopularity&limit=2&fields=id,title,main_picture,alternative_titles,media_type,num_episodes,mean,start_date,synopsis` e `GET https://api.myanimelist.net/v2/anime/season/2026/fall?sort=anime_num_list_users&limit=2&fields=id,title,main_picture,alternative_titles,media_type,num_episodes,mean,start_date,synopsis`, via PowerShell `Invoke-RestMethod` com `X-MAL-CLIENT-ID` — ambas responderam HTTP 200 e duas entradas na amostra.
- `gofmt -w internal/integrations/anilist.go internal/integrations/accounts.go internal/integrations/mal_catalog.go` — passou.
- `cd frontend; npm exec -- tsc --noEmit` — a primeira execução apontou mocks sem o campo `source`, removido do contrato; a repetição passou sem diagnósticos.
- `git diff --check` — passou; Git avisou sobre normalização LF/CRLF em arquivos alterados.
- As sondagens confirmam disponibilidade e formato das APIs, não a execução do fallback dentro do AnimeCaos. Nenhuma suíte Go, frontend ou DOM foi executada nesta alteração; o fallback ainda não tem fixture dedicada.

## Banners do GitHub e do X — 21/10/2026

- Revisão visual direta de `assets/readme-banner.png` e `assets/x-profile-banner.png` — concluída.
- Dimensões da capa X — conferidas: 1500 × 500 px.
- `git diff --check` — passou; os avisos de conversão CRLF existentes não indicaram erros de whitespace.

O X recomenda 1500 × 500 px para cabeçalhos e informa que até 60 px das bordas superior e inferior podem ser cortados em alguns casos. A capa mantém lettering e texto fora do canto inferior esquerdo, ocupado pela sobreposição da foto de perfil. A guia dimensional foi consultada em [Ajuda oficial do X](https://help.x.com/en/managing-your-account/common-issues-when-uploading-profile-photo.html).

## Splash animada e reinício em desenvolvimento — 20/10/2026

O PNG de poster foi removido da splash. O HTML antecipa o carregamento do WebM;
vídeo e wordmark só iniciam juntos o fade de 560 ms após o primeiro quadro ser
decodificado e a logo carregar. Se houver falha, a página tenta o vídeo outra
vez e oferece retry manual, mantendo a logo oculta. O progresso soma vídeo e
wordmark (10% cada), `Initial()` (60%), o tempo mínimo (18%) e o fade-out (2%).
O relógio normaliza os primeiros 3,4 s; o fade-out dura mais 600 ms. A splash
fica visível por pelo menos 4 s e pode demorar mais se o vídeo, o backend ou o
fade-in ainda estiverem em andamento. O layout adapta a composição a janelas
estreitas e baixas. O listener da bandeja não termina após um reinício, então
`wails dev` pode recarregar a interface várias vezes sem encerrar o Vite.

| Comando/inspeção | Resultado |
|---|---|
| `cd frontend; npm exec -- tsc --noEmit` | Passou após a remoção do poster e a implementação do retry de vídeo. |
| `cd frontend; npm test -- --run` | Passou: 34/34, incluindo a entrada sincronizada, ausência de poster e retry após falha do vídeo. |
| `go test ./... -count=1` no Windows | Passou em todos os pacotes, incluindo `internal/platform`. |
| `go test -tags dev . -run '^TestAppInstanceIDUsesDevelopmentNamespace$' -count=1` | Passou; o build `dev` seleciona recarregamento no mesmo processo. |
| `wsl -d Ubuntu-24.04 -- bash -lc 'export PATH=/usr/local/go/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin; cd /mnt/d/AnimeCaos; go test -race ./... -count=1'` | Passou em todos os pacotes. |
| `git diff --check` | Passou; Git mostrou apenas avisos de conversão LF/CRLF no checkout Windows. |
| Build/empacotamento depois desta revisão | Não executado conforme a pausa solicitada. A reprodução visual e os reinícios repetidos ainda precisam de inspeção manual na janela Wails. |

## Auto-update na inicialização e correção do CI — 21/10/2026

Builds instaladas no Windows e AppImage Linux agora consultam a release durante
a splash. A checagem tem limite de 8 s; pacote mais novo é baixado, validado
com SHA-256 e aplicado antes de a interface ser liberada. Download, instalação,
erro de rede e pacote Flatpak não bloqueiam a versão atual. Os testes cobrem
Windows/AppImage/Flatpak e a falha de consulta. A edição Windows v2.0.0 tem um
atualizador Python que pede confirmação e migra pelo ZIP, sem validar SHA-256.
A antiga edição Flatpak exige migrar manualmente para AppImage. O auto-update
Go/Wails valida o pacote e passa a operar após a migração.

| Comando/inspeção | Resultado |
|---|---|
| `npm ci` em `frontend` | Passou depois de encerrar a sessão `wails dev` que mantinha o binário Rollup aberto. Instalou 99 pacotes; `npm audit` informou 0 vulnerabilidades. |
| `cd frontend; npm run build` | Passou; TypeScript e Vite geraram `frontend/dist`. |
| `go test ./... -count=1` | Passou em todos os pacotes, incluindo os testes do auto-update na inicialização. |
| `cd frontend; npm exec -- tsc --noEmit` | Passou. |
| `cd frontend; npm test -- --run` | Passou: 34/34. |
| Parser YAML do Python (`yaml.safe_load`) nos dois workflows | Passou depois de corrigir a indentação das notas da release. |
| CI `39529315094` no GitHub | Ubuntu passou em Go, `-race`, TypeScript e Vitest. Windows passou instalação/build frontend e falhou em `TestHistoryMergesDownloadedPlaybackAndResumesOffline`: alias 8.3 `RUNNER~1` e caminho longo identificavam o mesmo arquivo, mas a associação do download comparava apenas texto. Corrigido com `os.SameFile`; CI será repetido no próximo commit. |
| CI `39529998556` no GitHub | Passou em `windows-latest` e `ubuntu-24.04`; Ubuntu também passou `go test -race ./...`. |
| Workflow de release `39530287789` | Os testes de release passaram em Windows e Ubuntu. O job Linux falhou porque o teste Firefox recebeu o caminho relativo do stage, mas `go test` executa a partir de `internal/providers`. Corrigido para usar o caminho absoluto e validar Firefox/GeckoDriver no stage. |
| Workflow de release `39531224201` | Os testes passaram nos dois sistemas; o pacote Linux ultrapassou o teste do Firefox e entrou na construção do AppImage. O job Windows parou ao verificar `widevinecdm.dll`: o CAB oficial contém esse componente assinado pelo Google, enquanto o script exigia certificado Microsoft em todo EXE/DLL. Corrigido para exigir Microsoft no executável principal e assinatura Authenticode válida nos demais componentes; nova execução da tag pendente. |
| Workflow de release `39533700847` | Testes de código, pacotes Windows/Linux e smoke de instalar/atualizar/desinstalar passaram. A publicação falhou porque o job não fazia checkout do repositório antes de gerar notas com `gh release create`; corrigido no commit `b46e5d3`. |
| Workflow de release `39535484688` | Os testes Go/race/TypeScript/Vitest e o smoke do AppImage passaram; o ZIP Windows também foi construído. O smoke Windows falhou ao conferir o processo depois do update. O script agora espera o encerramento do app/WebView2 antes da troca, aguarda o relançamento e imprime `updater-error.log`/`startup-error.log` em caso de falha. Reexecução após essa correção ainda pendente. |
| Workflow de release `39537337764` | Testes de release passaram nos dois sistemas e o AppImage passou pelo smoke test. O runner Windows recebeu HTTP 504 do feed do Chocolatey ao instalar `mpvio.install`, antes de empacotar. A etapa agora repete a instalação dos pacotes fixados até três vezes com espera progressiva; nova execução pendente. |
| Workflow de release `39538571500` | Passou em `windows-latest` e `ubuntu-24.04`: Go/race/TypeScript/Vitest; empacotamento Windows e AppImage; smoke de instalação, atualização, reinício, desinstalação e preservação do banco no Windows; smoke do AppImage; checksums Sigstore; publicação da release `v3.0.0`. |
| Workflow de release `39681768142` | Passou em `windows-latest` e `ubuntu-24.04`: Go/race/TypeScript/Vitest; ZIP e instalador Windows; AppImage com smoke; atualização, reinício, desinstalação e preservação do banco; publicação da release `v3.0.1` e checksums Sigstore. |

## Correção de janela após auto-update — validação local para v3.0.2 — 21/10/2026

O processo do helper de update e o reinício pelo menu da bandeja agora usam
`HideConsole` ao abrir a interface Wails. `Hide` configurava `SW_HIDE`, podendo
manter o processo ativo sem a janela gráfica. O teste Windows verifica que a
flag de console oculto continua configurada e que `HideWindow` permanece falso.

| Comando/inspeção | Resultado |
|---|---|
| `gofmt -w internal/platform/process_windows_test.go internal/update/update.go main.go` | Passou. |
| `go test ./...` | Passou em todos os pacotes no Windows amd64, incluindo `TestHideConsoleKeepsGUIWindowVisible`. |
| `go env CGO_ENABLED` | Retornou `0`; `go test -race ./...` não foi executado. |
| `cd frontend; npm exec -- tsc --noEmit` | Passou sem diagnósticos. |
| `cd frontend; npm test -- --run` | Passou: 34 testes. |
| Consulta a `AnimeCaos.exe` ativos e aos logs `startup-error.log`/`updater-error.log` locais | Não havia processo ativo nem logs no momento da investigação; a execução mostrada nas capturas não pôde ser inspecionada diretamente. |

O teste confirma os atributos de inicialização, mas não substitui a inspeção da
janela numa instalação empacotada. A pipeline v3.0.2 repetiu testes Windows e
Ubuntu e os smokes dos pacotes; a atualização real de v3.0.1 para v3.0.2 não
foi simulada pelos runners.

## Falha de auto-update observada na instalação v3.0.0 — 21/10/2026

Na máquina usada para reproduzir a falha, `D:\AnimeCaosApp\release-manifest.json`
continuava em `3.0.0`, embora o ZIP `AnimeCaos-3.0.2-windows-amd64.zip` estivesse
em `%APPDATA%\AnimeCaos\updates`. `updater-error.log`, gravado às 19:16:21,
registrou que o Windows não conseguiu renomear `D:\AnimeCaosApp` porque ela
estava em uso. O helper era criado em `%APPDATA%`, mas `exec.Command` herdava o
diretório de trabalho da instalação; assim, o próprio helper podia manter a
pasta alvo aberta. A tentativa das 19:37 deixou o manifesto da instalação em
`3.0.0`; não há log atualizado que permita atribuir um erro específico a essa
tentativa.

O MPV ativo usava `--force-window=yes`, mas não tinha janela (`MainWindowHandle`
igual a zero). Como o processo Wails e o manifesto eram da `3.0.0`, ele não
continha a correção de visibilidade do MPV da `3.0.1`.

O código publicado na `3.0.3` inicia o helper com o diretório de trabalho na
pasta pai do alvo e limpa o stage em falhas de extração/troca.
`TestApplyHelperRunsFromOutsideInstallDirectory` cobre o diretório do helper;
`TestUpdateHelperCleansIncompleteStage` cobre a remoção do stage. Como as
versões anteriores copiam o helper antigo, instalações até a `3.0.2` precisam
rodar o setup da `3.0.3` uma vez para receber a correção; depois disso, o
auto-update usa o helper corrigido.

Após a splash mostrar 100% e “iniciando”, o usuário confirmou que a janela
reabriu ainda em `3.0.0`. A verificação local confirmou o manifesto e a entrada
de desinstalação em `D:\AnimeCaosApp` como `3.0.0`, e o processo aberto veio de
`D:\AnimeCaosApp\AnimeCaos.exe`. O log de erro disponível continua sendo o de
19:16:21; não há um registro novo que identifique a etapa exata da tentativa
das 20:04. Portanto, o progresso completo da splash não confirmou a troca dos
arquivos. A instalação real ainda precisa executar o setup publicado uma vez.

| Comando | Resultado |
|---|---|
| `gofmt -w internal/update/update.go internal/update/update_test.go` | Passou. |
| `git diff --check` | Passou. |
| `go test ./internal/update` | Passou em Windows amd64. |
| `go test ./...` | Passou em todos os pacotes no Windows amd64. |
| `go env CGO_ENABLED` | Retornou `0`; `go test -race ./...` não foi executado localmente. |

O workflow `39689059968` passou nos testes Windows/Ubuntu e nos smokes Windows
e AppImage. O smoke atualiza uma instalação descartável da própria release e
não substitui uma observação manual de `3.0.0` → `3.0.3` nesta máquina. Essa
migração ainda não ocorreu; execute o [setup Windows v3.0.3](https://github.com/henriqqw/AnimeCaos/releases/download/v3.0.3/AnimeCaos-3.0.3-windows-setup.exe)
com o AnimeCaos fechado e confira se a sidebar passa a mostrar `v3.0.3`.

## Release pública v3.0.2 — 21/10/2026

A [release `v3.0.2`](https://github.com/henriqqw/AnimeCaos/releases/tag/v3.0.2)
foi publicada pelo [workflow `39685413215`](https://github.com/henriqqw/AnimeCaos/actions/runs/39685413215)
às 22:35 UTC. Testes Windows/Ubuntu, smoke do AppImage, smoke Windows de
instalação/update/reinício/desinstalação e preservação do banco, assinatura
Sigstore e publicação passaram. `/releases/latest` retorna `v3.0.2`.

| Arquivo | Tamanho | SHA-256 reportado pela API do GitHub |
|---|---:|---|
| `AnimeCaos-3.0.2-windows-amd64.zip` | 669.960.399 bytes | `8a3e948378343501d2a6f3cf23cfdbd402d6e63c827c34f19f7c949b1482bc48` |
| `AnimeCaos-3.0.2-windows-setup.exe` | 489.772.650 bytes | `82196f34be01004d2d630fdba92d84f83672eb78afae32214bdbc29f9f724ad2` |
| `AnimeCaos-3.0.2-x86_64.AppImage` | 342.968.824 bytes | `9f66f1f99525f2197e440c2add1ce2911d56ea9f18d86dcae1d652caaa382b0e` |

O smoke de update dos runners usa o artefato desta própria release numa
instalação descartável; não simula o salto de uma instalação v3.0.1 para
v3.0.2. Usuários afetados pela janela oculta na v3.0.1 devem encerrar o grupo
AnimeCaos no Gerenciador de Tarefas e instalar a v3.0.2 manualmente uma vez.

`gh api repos/henriqqw/AnimeCaos/releases/latest --jq .tag_name` retornou
`v3.0.2`. `Invoke-RestMethod -Uri
'https://github.com/henriqqw/AnimeCaos/releases/download/v3.0.2/SHA256SUMS'`
retornou os três hashes acima, iguais aos digests SHA-256 dos assets reportados
por `gh release view v3.0.2 --repo henriqqw/AnimeCaos --json url,isDraft,tagName,publishedAt,assets,body`.

## Validação local antes da tag v3.0.1 — 21/10/2026

| Comando | Resultado |
|---|---|
| `go test ./...` | Passou em todos os pacotes Go. |
| `cd frontend; npm exec -- tsc --noEmit` | Passou sem diagnósticos. |
| `cd frontend; npm test -- --run` | Passou: 34 testes. |

Esses comandos validam a árvore antes da tag. O workflow da release ainda deve
repetir a validação em Windows e Ubuntu e construir os pacotes. O teste de
integração do MPV usa saída de vídeo nula para medir decodificação/seek; a
visibilidade da janela deve ser confirmada numa execução Windows com interface.

## Release pública v3.0.0 — 21/10/2026

A [release `v3.0.0`](https://github.com/henriqqw/AnimeCaos/releases/tag/v3.0.0)
foi publicada às 03:43 UTC pelo
[workflow `39538571500`](https://github.com/henriqqw/AnimeCaos/actions/runs/39538571500).
O GitHub `/releases/latest` retorna `v3.0.0`. A pipeline publicou os três
pacotes, `SHA256SUMS`, `SHA256SUMS.sigstore.json` (8.377 bytes) e
`WINDOWS-AUTHENTICODE-STATUS.txt`. O arquivo de hashes foi baixado da release;
seus três valores correspondem aos digests SHA-256 dos assets reportados pela
API do GitHub. O job que executou `cosign sign-blob` passou.

| Asset | Tamanho | SHA-256 |
|---|---:|---|
| `AnimeCaos-3.0.0-windows-amd64.zip` | 669.956.620 bytes | `ffe5763dc1ff627b69dd5953741db1f19f2c2100547ccda64723ed38823a4f0b` |
| `AnimeCaos-3.0.0-windows-setup.exe` | 489.729.270 bytes | `0ff74ab5b19b6698a52b813a5121975af31d48a01e25cb3fbf613e50224a15dc` |
| `AnimeCaos-3.0.0-x86_64.AppImage` | 342.960.632 bytes | `a73c2ed323eaf1c0cd0396c0e16ed1054cb8973a92053ea545540e0ca42450da` |

O ZIP e o instalador Windows não têm Authenticode: os secrets de certificado
não estavam configurados. Essa condição está nas notas da release e em
`WINDOWS-AUTHENTICODE-STATUS.txt`; o Windows pode mostrar aviso de editor
desconhecido. A assinatura Sigstore de `SHA256SUMS` foi criada no workflow,
mas não substitui Authenticode.

Os smoke tests foram feitos nos runners GitHub, não em VMs limpas. Naquela
rodada, a aplicação do update foi exercitada com os artefatos da própria
versão `3.0.0`. A validação posterior da `v3.0.1` está na seção abaixo. Também
falta validação em VM limpa e o login MAL continua sem teste com conta real.

## Release pública v3.0.1 — 21/10/2026

A [release `v3.0.1`](https://github.com/henriqqw/AnimeCaos/releases/tag/v3.0.1)
foi publicada às 22:05 UTC pelo
[workflow `39681768142`](https://github.com/henriqqw/AnimeCaos/actions/runs/39681768142).
Os testes Windows/Ubuntu, o smoke do AppImage e a jornada Windows de
instalação, atualização, reinício, desinstalação e preservação do banco
passaram. O endpoint GitHub `/releases/latest` retorna `v3.0.1`.

| Asset | Tamanho | SHA-256 |
|---|---:|---|
| `AnimeCaos-3.0.1-windows-amd64.zip` | 669.959.943 bytes | `8538edfef6a990e02c7de4851689924e49a639f0005a1a29cccd1823c37fe844` |
| `AnimeCaos-3.0.1-windows-setup.exe` | 489.733.176 bytes | `8641e6ec7cb00d5ab5f0b73094a7e6337051273b7750959097941209d067d677` |
| `AnimeCaos-3.0.1-x86_64.AppImage` | 342.968.824 bytes | `1ee00afb2347c27f101e5f3fce9342673b6b99e48c03706710a40ef989752f70` |

O manifesto `SHA256SUMS` foi baixado e conferido contra os digests SHA-256 dos
assets informados pela API GitHub. `SHA256SUMS.sigstore.json` acompanha a
release. Os arquivos Windows não têm Authenticode; `WINDOWS-AUTHENTICODE-STATUS.txt`
registra essa condição.

O smoke Windows aplica o ZIP da própria versão numa instalação descartável;
uma atualização de uma instalação real `v3.0.0` para `v3.0.1` ainda não foi
observada ponta a ponta. O teste MPV automatizado usa saída de vídeo nula, por
isso a visibilidade da janela numa sessão interativa empacotada continua
pendente de validação manual.

Comandos usados para conferir a publicação:

```powershell
gh run view 39681768142 --repo henriqqw/AnimeCaos --json conclusion,url,headSha,createdAt
gh release view v3.0.1 --repo henriqqw/AnimeCaos --json url,isDraft,tagName,publishedAt,assets,body
gh api repos/henriqqw/AnimeCaos/releases/latest --jq '{tag_name,html_url,published_at}'
$releaseVerifyDir = Join-Path $env:TEMP ("animecaos-release-verify-v301-" + [guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $releaseVerifyDir | Out-Null
gh release download v3.0.1 --repo henriqqw/AnimeCaos --pattern SHA256SUMS --pattern WINDOWS-AUTHENTICODE-STATUS.txt --dir $releaseVerifyDir
Get-Content (Join-Path $releaseVerifyDir 'SHA256SUMS')
Get-Content (Join-Path $releaseVerifyDir 'WINDOWS-AUTHENTICODE-STATUS.txt')
```

Comandos usados para conferir o estado remoto:

```powershell
gh run view 39538571500 --repo henriqqw/AnimeCaos --json conclusion,url,headSha,createdAt
gh release view v3.0.0 --repo henriqqw/AnimeCaos --json url,isDraft,tagName,publishedAt,assets,body
$verifyDir = Join-Path $env:TEMP 'animecaos-release-verify-20261021'
gh release download v3.0.0 --repo henriqqw/AnimeCaos --pattern SHA256SUMS --pattern SHA256SUMS.sigstore.json --pattern WINDOWS-AUTHENTICODE-STATUS.txt --dir $verifyDir
gh api repos/henriqqw/AnimeCaos/releases/latest --jq .tag_name
```

Na rodada local interrompida de 20/10/2026, o empacotador Windows já havia escrito um ZIP
`AnimeCaos-3.0.0-windows-amd64.zip` de 673.047.323 bytes. O compilador Inno
escreveu um arquivo `AnimeCaos-3.0.0-windows-setup.exe` de 235.083.780 bytes,
mas a execução foi interrompida e o código de saída não foi registrado. Esses
dois arquivos foram gerados antes da correção atual do fade sincronizado e do
reinício dev; não são builds finais nem foram verificados para distribuição.
O AppImage citado nesta validação local era da rodada anterior. Naquele momento, nenhuma release tinha sido publicada; a v3.0.0 foi publicada em 21/10/2026 conforme a seção acima.

## Pacotes locais de release — 20/10/2026

Os pacotes `3.0.0` para Windows x64 e Ubuntu 24.04 x86_64 foram recompilados
localmente. Esta rodada não publicou uma release.

| Verificação | Resultado em 20/10/2026 |
|---|---|
| `go test ./... -count=1` no Windows e em Ubuntu 24.04/WSL | Passou. |
| `go test -race ./... -count=1` em Ubuntu 24.04/WSL | Passou. |
| `cd frontend; npm exec -- tsc --noEmit` | Passou. |
| `cd frontend; npm test -- --run --reporter=default` | Passou: 32/32. O harness agora espera a splash inicial carregar antes de testar a interface; uma expectativa de categoria foi alinhada à classe atual do componente. |
| `cd frontend; npm run build` e build disparado pelo empacotador Windows | Passaram; Vite gerou os assets de produção. `npm audit` informou 0 vulnerabilidades. |
| ZIP portátil Windows | Gerado como `AnimeCaos-3.0.0-windows-amd64.zip` (656.458.709 bytes); `zipfile.testzip()` leu todos os arquivos e aprovou CRC. |
| Smoke do executável Windows no stage | Passou: iniciou, criou `state.db` em diretório descartável e usou o WebView2 155.0.4283.62 embarcado. Firefox/GeckoDriver, identificação do WebView2 e MPV com seek também passaram nos testes de runtime. |
| Instalador Inno Setup 6.7.1 | Compilação passou; `AnimeCaos-3.0.0-windows-setup.exe` tem 476.601.378 bytes. Authenticode está `NotSigned`. O teste de instalar/atualizar/desinstalar não foi executado porque já existe uma entrada de desinstalação com o mesmo AppId neste perfil; o script de CI substituiria esse registro. Validar em VM limpa. |
| Firefox/GeckoDriver e MPV no stage Linux | Passaram: fixture de iframe JavaScript; reprodução sintética H.264/AAC, seek e EOF. |
| AppImage | `verify-appimage.sh` passou no Ubuntu 24.04/WSL: inicialização, atualização, testes Firefox/MPV e preservação de `state.db`. A VM/instalação Linux limpa ainda não foi testada. |
| Checksums externos | `sha256sum -c SHA256SUMS` passou para os três pacotes. |

| Arquivo | SHA-256 |
|---|---|
| `AnimeCaos-3.0.0-windows-amd64.zip` | `361bcca5948dad1d220415ce02e75cf99a32601f293827d1f9082f48b1a95f97` |
| `AnimeCaos-3.0.0-windows-setup.exe` | `cb63eae618bae704dbb516a58a9778179d5ac9ea717ee9fdb10f7213760c6a58` |
| `AnimeCaos-3.0.0-x86_64.AppImage` | `67f5eb5dc2fdafc47dd20acd59745560092f1d00ca71c448e3196aefb0300fb0` |

Os relatórios de licenças Go/npm foram regenerados; o inventário npm agora
inclui Three.js. `go-licenses` avisou que não analisa dependências dentro de
alguns arquivos C/assembly, então os relatórios refletem os módulos e avisos
das bibliotecas, mas não substituem uma auditoria manual de código nativo.

Estes são candidatos locais, não pacotes aprovados para publicação pública:
falta assinar os binários Windows, fazer a validação do instalador e dos dois
formatos em máquinas limpas, executar os workflows remotos e resolver o fluxo
OAuth do MyAnimeList/rotacionar o segredo exposto, conforme
[`DISTRIBUTION.md`](DISTRIBUTION.md). Portanto, os testes desta rodada não
garantem ausência absoluta de falhas em todo hardware ou distribuição Linux.

## Prévia local da splash

Para abrir a página de iteração contínua, execute `cd frontend; npm run dev` e
acesse `http://127.0.0.1:5173/splash-preview.html` (ou a porta que o Vite
informar se a padrão estiver ocupada). O ciclo de 8 s simula a barra, faz fade
da mascote e da logo e recomeça sem chamar o backend Wails. “Ajustes da prévia”
permite regular amplitude/velocidade e reiniciar o ciclo. Alterações em TSX/CSS
entram via hot reload. A página serve para comparação visual no navegador; não
substitui medição de desempenho nem inspeção Wails/WebView2.

Em 20/10/2026, a renderização foi migrada para Three.js. A camada base e as
duas mechas laterais são máscaras extraídas do PNG original em runtime; franja,
rosto, chifres e corpo permanecem imóveis. A inspeção visual no navegador
confirmou o enquadramento e a identidade da arte nessa prévia. O balanço é
contínuo e reduz sua amplitude em `prefers-reduced-motion`; não foi feita uma
medição de 60 fps nem uma inspeção no Wails/WebView2.

Na validação dessa alteração, `cd frontend; npm exec -- tsc --noEmit` passou.
As requisições `HEAD` locais para a página, os módulos TSX e as imagens usadas
pela prévia retornaram HTTP 200. `cd frontend; npm test -- --run` terminou com
27 falhas e 5 aprovações em 32 testes: as falhas não encontram os elementos da
interface porque a árvore do app está `aria-hidden` e `inert` enquanto a splash
de produção está ativa no JSDOM. A alteração ficou restrita ao preview e não
foi executado build ou empacotamento.

Na implementação da página em 20/10/2026, `npm exec -- tsc --noEmit` passou.
As requisições locais para a página, os módulos TSX, a arte e a wordmark
retornaram HTTP 200. `npm test -- --run` não passou: 27 de 32 testes em
`App.test.tsx` não encontram os elementos porque a árvore principal permanece
`aria-hidden`/`inert` sob a splash durante a execução no JSDOM; 5 testes passaram.
Essa rodada não mediu 60 fps nem inspecionou a janela Wails.

## Preparação para publicação — 19/10/2026

Esta seção registra a rodada de release sem confundir arquivos de automação com
execuções concluídas. O workflow `.github/workflows/ci.yml` executa testes Go,
race no Ubuntu 24.04, TypeScript e Vitest em runners Windows e Linux. O workflow
`.github/workflows/release.yml` constrói pacotes somente em tags `v*`, valida
assinatura/checksums e roda smoke tests. Os resultados da execução local desta
rodada estão registrados na tabela; o workflow remoto só conta como validado
quando um run real estiver concluído.

O smoke test empacotado cobre inicialização do executável, criação do banco,
importação de um histórico legado por JSON e preservação do backup, update do
ZIP, reinício do processo, preservação byte a byte do banco e desinstalação.
O pipeline testa ainda o MPV empacotado com um vídeo audiovisual sintético,
seek e EOF natural. O smoke do AppImage testa MPV/FFmpeg/FFprobe e
Firefox/GeckoDriver extraídos da imagem, abre o aplicativo, aplica atualização
e confere a preservação de `state.db`. As fixtures Go/TS cobrem busca,
capítulos/leitor, conta OAuth e mutations contra servidores locais; não são
login real, sincronização de conta real nem uma jornada visual em janela
instalada.

| Verificação de release | Resultado nesta rodada |
|---|---|
| `go test ./... -count=1` | Passou no Windows em 19/10/2026 após a correção do teste de timeout. |
| `CGO_ENABLED=1 go test -race ./... -count=1` | Primeira execução identificou leitura concorrente de um timeout global mutável; o timeout foi tornado constante e o teste passou na repetição no Ubuntu 24.04/WSL. |
| `cd frontend; npm exec -- tsc --noEmit` | Passou numa cópia temporária isolada do frontend em 19/10/2026. |
| `cd frontend; npm test -- --run` | Passou: 27/27 testes numa cópia temporária isolada do frontend. |
| ZIP portátil Windows — reconstruído com recursos PE Wails, 19/10/2026 | `AnimeCaos-3.0.0-windows-amd64.zip`, 612.758.558 bytes; SHA-256 `caea18f996575df07d5c68444e52e4557337ffcd51f4bc3f401de6ce680f6938`. Inclui MPV, FFmpeg/FFprobe, Firefox 157.0.1, GeckoDriver 0.37.1 e WebView2 fixo 155.0.4283.62. |
| Instalador Inno Setup — recompilado com o stage novo, 19/10/2026 | `AnimeCaos-3.0.0-windows-setup.exe`, 433.118.388 bytes; SHA-256 `60a83095241671d6fb535e389b5949dbba40bee373a7aa3c673edef19df8b6df`. Compilado por Inno Setup 6.7.1 oficial; sem assinatura Authenticode. A jornada Inno install/update/uninstall e VM limpa não foram executadas nesta rodada. |
| WebView2 do Windows | Wails usou o runtime local 155.0.4283.62 incluído no pacote. A instância empacotada abriu uma janela e renderizou a tela inicial; o teste não substitui uma VM limpa. |
| Firefox e MPV do stage Linux | Firefox/GeckoDriver resolveu o iframe criado por JavaScript; MPV/FFmpeg decodificou H.264/AAC, avançou a posição e fez seek no vídeo de teste. |
| AppImage Ubuntu 24.04 x86_64 — reconstruído, 19/10/2026 | `AnimeCaos-3.0.0-x86_64.AppImage`, 283.871.736 bytes; SHA-256 `5fe8bfcfdf71317e1599527d8fcb56fc1a6f5cb15ce2803fa9bc24a22967cd42`. Firefox 157.0.1, GeckoDriver 0.37.1, MPV e FFmpeg/FFprobe estão incluídos. |
| Startup/update AppImage + banco — reconstruído, 19/10/2026 | `verify-appimage.sh` passou em Ubuntu 24.04/WSL: a imagem abriu, testou iframe JavaScript e MPV H.264/AAC com seek, aplicou atualização e preservou `state.db`. É um smoke local, não validação numa VM limpa. |
| Ícone Windows no executável e instalador | O PE do executável extraído do ZIP e o ícone associado ao instalador Inno foram extraídos com `System.Drawing.Icon.ExtractAssociatedIcon`; inspeção visual confirmou o logo AnimeCaos nos dois. Stage do instalador usa o mesmo executável Wails. A janela após instalação em VM limpa ainda não foi inspecionada. |
| Inno Setup local | Instalador oficial 6.7.1 baixado do GitHub oficial, assinatura Authenticode `Valid` (Pyrsys B.V.) e compilação concluída com `ISCC.exe`. |
| Checksums dos pacotes | `cd /mnt/d/AnimeCaos/release && sha256sum -c SHA256SUMS` passou para o ZIP Windows, instalador Windows e AppImage. |
| AniList/MAL reais | Não executado; fixtures validam o protocolo sem alterar contas externas |

Comandos da reconstrução desta rodada:

```powershell
go run ./cmd/package -version 3.0.0 -skip-ui
& 'D:\AnimeCaos\build\tools\inno-setup-6.7.1\ISCC.exe' '/DPackageDir=D:\AnimeCaos\release\stage-windows-4195403612' '/DAppVersion=3.0.0' 'deploy/go/windows.iss'
```

```bash
export PATH=/usr/local/go/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin
export ANIMECAOS_FIREFOX_BUNDLE_DIR=/mnt/d/AnimeCaos/bin/release-linux/firefox
export ANIMECAOS_GECKODRIVER_BUNDLE_PATH=/mnt/d/AnimeCaos/bin/release-linux/geckodriver
cd /mnt/d/AnimeCaos
go run ./cmd/package -version 3.0.0 -skip-ui
bash deploy/go/build-appimage.sh release/stage-linux-1455756168 3.0.0
cd release
sha256sum AnimeCaos-3.0.0-windows-amd64.zip AnimeCaos-3.0.0-windows-setup.exe AnimeCaos-3.0.0-x86_64.AppImage > SHA256SUMS
sha256sum -c SHA256SUMS
```

O compilador Inno Setup 6.7.1 foi baixado do GitHub do fornecedor e a
assinatura Authenticode foi conferida antes da instalação local. Os scripts de
empacotamento substituíram os artefatos e stages anteriores de mesma plataforma
e versão; versões diferentes na pasta `release/` não são removidas.

Comando usado para validar o AppImage final (o executável testado corresponde
ao mesmo hash do arquivo copiado para `release/`):

```bash
wsl -d Ubuntu-24.04 -- bash -lc 'set -e; export PATH=/usr/local/go/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin; cd /mnt/d/AnimeCaos; bash deploy/go/verify-appimage.sh release/AnimeCaos-3.0.0-x86_64.AppImage /tmp/animecaos-build-verify-20261019-instanceid'
```

O AppImage foi construído com bibliotecas/runtime para Ubuntu 24.04, mas ainda
precisa passar por uma VM/instalação limpa. A compatibilidade declarada não
inclui outras distribuições Linux. A validação do instalador Windows em VM
limpa, a primeira execução remota dos workflows, assinatura de código e
assinatura Sigstore de uma release continuam pendentes.

O cofre Linux exige Secret Service em sessão de usuário; o smoke AppImage em
CI sem daemon de segredos valida a abertura do app, mas não prova criação de
credenciais em GNOME Keyring/KWallet. Rotacione o Client Secret MAL que foi
exposto no suporte antes de qualquer release.

## HTTP 502 ao abrir o instalador Windows — 19/10/2026

A janela de erro era a instância antiga `AnimeCaos-dev.exe`, não o WebView2 do
instalador: dev e produção compartilhavam `com.animecaos.App`, e o processo dev
continuava aberto depois que seu servidor Vite parou. O endpoint local do dev
em `127.0.0.1:34115` respondia HTTP 502. O segundo lançamento da build instalada
foi encaminhado para essa janela pelo mutex compartilhado. Agora os build tags
`dev` e produção selecionam, respectivamente, `com.animecaos.App.dev` e
`com.animecaos.App.production`.

| Comando/validação | Resultado |
|---|---|
| `go test ./... -count=1` | Passou em todos os pacotes Go. |
| `go test -tags desktop,production . -run '^TestAppInstanceIDUsesProductionNamespace$' -count=1` | Passou; a configuração exata de tags do executável empacotado usa o ID de produção. |
| `go test -tags dev . -run '^TestAppInstanceIDUsesDevelopmentNamespace$' -count=1` | Passou; a build `dev` usa seu próprio ID. |
| `Invoke-WebRequest -Uri 'http://127.0.0.1:34115/' -TimeoutSec 4 -UseBasicParsing` | Reproduziu HTTP 502 no servidor Vite da instância dev antiga. |
| Executável Windows do stage iniciado com `ANIMECAOS_DATA_DIR` isolado enquanto o PID dev 105132 permanecia ativo | Processo empacotado separado (PID 107500), banco de teste criado e homepage renderizada em janela 1280×820. A janela usada era a cópia do executável incluído no instalador, não uma instalação Inno; a jornada de instalação permanece pendente. |
| `bash deploy/go/verify-appimage.sh release/AnimeCaos-3.0.0-x86_64.AppImage /tmp/animecaos-build-verify-20261019-instanceid` | Passou em Ubuntu 24.04/WSL: app abriu, atualização aplicada e banco preservado. |

Smoke Windows usado para separar o diretório de dados da instalação real:

```powershell
$env:ANIMECAOS_DATA_DIR='D:\AnimeCaos\build\instance-id-smoke-20261019'
Start-Process -FilePath 'D:\AnimeCaos\release\stage-windows-3181843791\AnimeCaos.exe'
```

## AniList e MyAnimeList — conta e sincronização automática — 19/10/2026

Configurações e a tela Contas compartilham cards com os favicons locais, estado da conexão, login pelo navegador, atualizar perfil, desconectar e erro de OAuth. Os campos de Client ID/Secret MAL foram removidos da interface; o Client ID é configuração do app, e um segredo previamente salvo continua no cofre para compatibilidade. O teste de integração frontend foi ajustado para o Rich Presence como switch e não configura segredo pela tela. O jogador só marca o episódio como assistido no EOF natural ou quando encerra com pelo menos 80% da duração conhecida; a sincronização consulta a lista antes de escrever, não regride o progresso e mantém obras concluídas. As gravações de lista foram verificadas contra fixtures HTTP, sem utilizar uma conta real.

| Comando/validação | Resultado |
|---|---|
| `go test ./... -count=1` (reexecução em 19/10/2026) | Passou em todos os pacotes. A tentativa anterior descrita abaixo recebeu `net::ERR_UNSAFE_PORT` em fixture Chromium e passou na repetição. |
| `cd frontend; npm exec -- tsc --noEmit` (19/10/2026) | Passou sem diagnósticos. |
| `cd frontend; npm test -- --run` (19/10/2026) | A primeira execução teve 26/27: falhou o teste de navegação das setas do destaque. A repetição completa passou com 27/27; o teste isolado também passou. O teste de integrações conferia logos, configuração local do Client Secret, conexão AniList e perfil antes da remoção dos campos. |
| `TestSyncUpdatesMALListAtWatchThreshold`, `TestSyncMarksAniListCompleteOnlyAtFinalEpisode`, `TestSyncDoesNotMoveMALProgressBackwards`, `TestMALTokenExchangeUsesBasicClientAuthentication` e `TestMALRefreshUsesBasicAuthenticationAndPreservesRefreshToken` | Passaram dentro do pacote `internal/integrations`; verificam leitura prévia, headers, HTTP Basic com segredo, renovação, progresso, status, proteção contra regressão e mutations contra `httptest`. |
| `TestEpisodeWatchedRequiresEOFOrEightyPercent` | Passou dentro do pacote `internal/player`; fechar aos 31 s ou sem duração não marca como assistido. |
| Download de `https://anilist.co/favicon.ico` e `https://myanimelist.net/favicon.ico` | Ambos responderam HTTP 200; os favicons foram guardados em `frontend/public/`. |
| OAuth com uma conta real e confirmação das listas externas | Não executado: exige autorização da conta do usuário e altera dados nas listas. A atualização HTTP está coberta por fixtures locais. |

`go env CGO_ENABLED` retornou `0`; `go test -race ./...` não foi executado neste ambiente. `git diff --check` passou com avisos de normalização LF/CRLF nos arquivos modificados.

O endpoint OAuth do MAL redirecionou o Client ID do app para a página de login (HTTP 303). A troca do código falso no endpoint de token com autenticação Basic e senha vazia retornou `invalid_client`. Os controles de credenciais foram removidos da tela do usuário; o login de primeira conexão continua pendente até o cadastro OAuth do AnimeCaos suportar cliente público para desktop ou usar um intermediário seguro. Não foi usado código real nem conta autenticada.

### Interface de integrações — 20/10/2026

Os campos MAL de cadastro OAuth saíram de Configurações e o Client ID passou a ser resolvido internamente pelo serviço. Um segredo que já esteja no cofre permanece disponível para a integração nesta instalação. O controle de Rich Presence Discord foi convertido para switch e as instruções do Developer Portal foram retiradas da interface. A suíte TypeScript/frontend não foi executada nesta alteração.

## Comandos locais

Na raiz:

```powershell
go test ./...
go test -race ./...
```

Frontend:

```powershell
cd frontend
npm ci
npm exec -- tsc --noEmit
npm test -- --run
```

`npm run build`, `wails build` e `go run ./cmd/package` compilam partes do produto. Os comandos de teste acima não geram instalador. Execute builds somente quando a etapa permitir.

## Catálogo e leitor de mangá — 19/10/2026

O catálogo não consulta títulos vazios ao abrir. A pesquisa tem estado local de erro/retry e cancela a operação anterior. O leitor busca novamente as URLs ao abrir/retomar um capítulo, salva a página atual e oferece rolagem contínua, página única, direção RTL/LTR, atalhos, controles de página e capítulo; falhas de rede e de imagem exibem retry. Capítulos exibem o grupo de tradução quando a API retorna esse relacionamento. URLs temporárias não entram no histórico.

| Comando/validação | Resultado |
|---|---|
| `ANIMECAOS_LIVE=1 go test ./internal/manga -run '^TestLiveMangaDex$' -count=1 -v` | Passou em 6,34 s: MangaDex retornou One Piece, 61 capítulos em português; páginas foram consultadas, a primeira página `data-saver` respondeu e um CBZ legível com 53 páginas foi criado. Foi executado em Windows via PowerShell com `$env:ANIMECAOS_LIVE='1'`. |
| `go test ./...` | Passou em todos os pacotes após redirecionar `TEMP`, `TMP`, `GOTMPDIR` e `GOCACHE` para `D:\AnimeCaos\.task-cache`, pois o temporário padrão no C: não tinha espaço livre. |
| `cd frontend; npm exec -- tsc --noEmit` | Passou após implementar o fluxo de leitor. |
| `cd frontend; npm test -- --run` | Passou: 26 testes, incluindo pesquisa → capítulos → páginas, progresso salvo e retry de erro de páginas. |
| Inspeção visual da janela Wails | Não executada nesta sessão: a inicialização de automação de tela falhou antes de disponibilizar a janela. A inspeção manual permanece pendente. |

## Pesquisa contextual de mangás — 19/10/2026

O campo global muda o nome acessível e o placeholder para “Buscar mangás...” no catálogo, na lista de capítulos e no leitor. Enviar uma consulta a partir dessas telas abre o catálogo com essa busca; `Ctrl+K` foca o mesmo campo sem trocar para a área de animes. Fora das rotas de mangá, a busca de animes mantém seu fluxo atual.

| Comando/validação | Resultado |
|---|---|
| `cd frontend; npm exec -- tsc --noEmit` | Passou em 19/10/2026 numa cópia isolada do frontend; dependências não estavam instaladas no `frontend/node_modules` do projeto. |
| `cd frontend; npm test -- --run` | Passou: 27/27 testes em 19/10/2026 na mesma cópia. O teste de interface percorre catálogo → capítulos → leitor, envia a busca pelo cabeçalho e verifica o atalho `Ctrl+K`. |

O teste Go inicial falhou ao tentar criar o temporário em `C:\Users\caosdev\AppData\Local\Temp` (C: sem espaço). Usar temporários/cache no D: permitiu executar o live. O acesso HTTPS direto pelo `Invoke-WebRequest`/Schannel também falhou com `ProtocolVersion`, mas o cliente Go do aplicativo consultou MangaDex com sucesso. O usuário não precisa mudar DNS por causa desse resultado local.

## Restauração da janela e menu da bandeja Windows — 19/10/2026

A janela `AnimeCaos` estava fora da tela nas coordenadas `-32000,-32000` enquanto o processo permanecia responsivo. No Windows, a posição salva agora é comparada às áreas úteis de todos os monitores; uma barra de título sem área visível faz o app centralizar a janela. Fechar pelo X oculta a janela na bandeja, cujo menu oferece abrir, minimizar, ocultar e sair.

| Comando/ação | Resultado |
|---|---|
| `gofmt -w main.go internal/platform/window_position.go internal/platform/window_position_windows.go internal/platform/window_position_other.go internal/platform/window_position_test.go internal/platform/tray_windows.go internal/platform/tray_other.go` | Passou |
| `go mod tidy` | Passou; incluiu `github.com/getlantern/systray` para o adaptador Windows |
| `go test ./internal/platform -count=1` | Passou, incluindo casos dentro do monitor, monitor lateral, barra parcialmente visível, coordenadas minimizadas e título abaixo da área útil |
| `go test ./...` | Passou em todos os pacotes |
| `cd frontend; npm exec -- tsc --noEmit` | Passou |
| `cd frontend; npm test -- --run` | Passou: 24 testes |
| `go env CGO_ENABLED` | Retornou `0`; `go test -race ./...` não foi executado |
| `git diff --check` | Passou sem erros de whitespace; Git emitiu avisos de normalização LF/CRLF em arquivos alterados |
| Sessão `wails dev` no Windows | Processo `AnimeCaos-dev` permaneceu responsivo; a janela foi iniciada em coordenadas visíveis após rejeitar a posição antiga |
| Fechar via `WM_CLOSE` e abrir pelo menu da bandeja | Fechamento ocultou a janela sem encerrar o processo. O menu nativo foi exibido com as quatro ações; selecionar `Abrir AnimeCaos` restaurou a janela visível em `350,130`, tamanho `900×600` |

A bandeja foi verificada na sessão local Windows de desenvolvimento; não houve build de distribuição. Linux e macOS ainda não têm adaptador de bandeja nesta etapa.

## Remoção de integrações de catálogo — 18/10/2026

- `gofmt -w internal/app/service.go internal/providers/browser.go internal/providers/catalog_test.go internal/providers/live_ad_audit_test.go internal/providers/player_candidates.go internal/providers/player_candidates_test.go internal/providers/browser_test.go internal/providers/selenium.go internal/providers/selenium_test.go` — passou.
- `go test ./... -count=1` — passou em todos os pacotes Go.
- A busca textual final pela árvore ativa não encontrou referências aos adaptadores removidos nem aos seus seletores específicos.

## Identificação de adaptações nos cards de busca — 18/10/2026

Uma consulta live `hunter` confirmou que as duas adaptações continuavam no resultado apesar do aviso de prazo: AniList 136 (1999), aprovada pela SushiAnimes, e AniList 11061 (2011), aprovada pela Otakulogia. O título sozinho deixava os cards visualmente ambíguos. A UI passou a mostrar ano e número de episódios a partir da identidade canônica. Não há consulta adicional por card para esses campos; `startDate.year`, `format` e `episodes` vêm na mesma resposta GraphQL em lote. A prévia em hover usa o AniList ID quando confirmado, evitando consultar o remake de 1999 apenas porque ambas as obras aparecem como “Hunter x Hunter”.

| Comando | Resultado |
|---|---|
| `$env:ANIMECAOS_LIVE='1'; $env:ANIMECAOS_LIVE_TITLE='hunter'; go test ./internal/app -run '^TestLiveSearchAvailabilityTenAnimeSamples$' -count=1 -v` | Passou em 16,152 s: 8 cards reproduzíveis; Hunter x Hunter 1999 (AniList 136) validado pela SushiAnimes e 2011 (AniList 11061) pela Otakulogia. Aviso de prazo permaneceu para outros candidatos. |
| `gofmt -w internal/domain/models.go internal/integrations/anilist.go internal/integrations/anilist_test.go internal/providers/catalog.go internal/providers/catalog_test.go internal/providers/otakulogia.go internal/app/service.go internal/app/service_test.go` | Passou. |
| `go test ./...` | Primeira execução encontrou falha no teste novo por falta de alias no fixture; após completar o título canônico, reexecução passou em todos os pacotes. |
| `npm exec -- tsc --noEmit` | Primeira execução apontou matcher DOM indisponível no teste; após trocar para a asserção nativa de `textContent`, passou. |
| `npm test -- --run` | Primeira execução: 23/24 passaram; a única falha usava o mesmo matcher DOM ausente. Após ajuste, 24/24 passaram. |
| `go env CGO_ENABLED` | Retornou `0`; `go test -race ./...` não foi executado porque CGO está desativado. |
| `git diff --check` | Passou sem erros de whitespace; Git avisou que normalizará LF para CRLF nos arquivos editados. |

## Testes com rede e mídia reais

Os testes live são opt-in, porque dependem de sites, conta, mídia e ferramentas fora do controle do projeto. Confirme a condição diretamente no teste antes de executar:

- `ANIMECAOS_LIVE=1 go test ./internal/providers -run TestLiveCatalogSearchAndEpisodeGroups -count=1 -v`: consulta os catálogos reais e verifica a mídia retornada. O teste tenta os cinco primeiros itens, um do meio e o mais recente; um URL encontrado não conta como episódio reproduzível.
- `ANIMECAOS_LIVE=1 go test ./internal/app -run TestLiveMultilingualSearchKeepsCanonicalIdentity -count=1 -v`: consulta busca multilíngue e metadados.
- `ANIMECAOS_LIVE=1 go test ./internal/app -run TestLivePlaybackUsesAvailableVariant -count=1 -v`: valida manifesto/stream e tentativa de episódio equivalente em outra fonte. Aceita `ANIMECAOS_LIVE_TITLE` para escolher um título; sem variável, usa Demon Slayer.
- `ANIMECAOS_LIVE=1 go test ./internal/manga -run TestLiveMangaDex -count=1 -v`: consulta MangaDex.
- `ANIMECAOS_PLAYER_TEST=1 go test ./internal/player -run TestMPVIntegration -count=1 -v`: exige MPV, FFmpeg e ambiente com saída audiovisual.
- `ANIMECAOS_DOWNLOAD_TEST=1 go test ./internal/downloads -run TestHLSDownloadThroughGatewayFinishes -count=1 -v`: exige FFmpeg e FFprobe; gera um episódio HLS fMP4 e o baixa pela fila e pelo gateway. O workflow de release roda o teste com o FFmpeg empacotado.
- `ANIMECAOS_MEDIA_TEST_FILE=<arquivo>` habilita o teste de mídia local quando suportado pelo teste.

Encontrar/baixar um manifesto HLS não comprova reprodução contínua, áudio ou EOF. Reprodução e dependências precisam ser validadas no sistema que será distribuído.

### Regressão da busca `hunter` e prazo do preflight — 18/10/2026

O preflight agora agenda no máximo dois trabalhos por provedor dentro do pool global de seis; workers não ficam bloqueados esperando vaga da mesma fonte. Ao atingir o limite de 12 s do lote, a busca retorna os cards cujo preflight já passou e mantém ocultos os candidatos pendentes. O resumo incompleto não entra no cache.

| Comando | Resultado |
|---|---|
| `go test ./internal/app -run 'TestSearchAvailabilityKeepsVerifiedCardsWhenPageDeadlineExpires\|TestSearchAvailabilityDoesNotLetOneProviderStarveOthers\|TestSearchAvailabilityCancellationEmitsNoUnverifiedCards\|TestSearchAvailabilityLimitsChecksPerProviderToTwo' -count=1 -v` | Passou: preservação de card válido, justiça entre provedores, cancelamento e limite de concorrência |
| `$env:ANIMECAOS_LIVE='1'; $env:ANIMECAOS_LIVE_TITLE='hunter'; go test ./internal/app -run '^TestLiveSearchAvailabilityTenAnimeSamples$' -count=1 -v` | Passou: `Search` levou 15,147 s, avisou que a validação atingiu o limite e publicou nove cards com E1 aprovado, incluindo Hunter x Hunter 1999/2011 e City Hunter; qualidade permaneceu não identificada |
| `go test ./...` | Passou em todos os pacotes Go |
| `go env CGO_ENABLED` | Retornou `0`; `go test -race ./...` não foi executado porque CGO está desativado |
| `git diff --check -- internal/app/availability.go internal/app/availability_test.go internal/app/service.go docs/architecture/SEARCH_PIPELINE_PLAN.md docs/PRODUCT_FLOWS.md docs/GO_MIGRATION_MATRIX.md docs/TESTING.md CHANGELOG.md` | Sem erros de whitespace; Git avisou apenas sobre normalização LF/CRLF no `CHANGELOG.md` |

## Execuções desta atualização

Conferidas em 17/10/2026:

| Comando | Resultado |
|---|---|
| `go test ./...` | Passou em todos os pacotes |
| `go test -race ./...` | Não executado: `CGO_ENABLED=0` neste ambiente Windows |
| `ANIMECAOS_LIVE=1 go test ./internal/providers -run TestLiveCatalogSearchAndEpisodeGroups -count=1 -v` | Passou: 10 combinações de título/provedor; detalhes abaixo |
| `npm exec -- tsc --noEmit` | Passou |
| `npm test -- --run` | Passou: 18 testes de `App.test.tsx` |
| `git diff --check` | Passou; houve apenas avisos de normalização de fim de linha em arquivos preexistentes |

Na alteração iniciada em 17/10/2026 e validada em 18/10/2026, `gofmt` foi aplicado aos arquivos Go alterados, `go mod tidy` terminou sem erro e `git diff --check` não encontrou erros de whitespace. A suíte Go completa e os testes live listados abaixo foram executados; o live de catálogo terminou com falha intencional de disponibilidade: AnimeFire retornou 404/sem URL em 9 dos 10 títulos amostrados.

O teste DOM do histórico cobre a paginação em grupos de 24 itens, o intervalo exibido e a navegação para a página seguinte.

### Ícone de play no Histórico — 18/10/2026

| Comando | Resultado |
|---|---|
| `cd frontend; npm exec -- tsc --noEmit` | Passou |
| `cd frontend; npm test -- --run` | Passou: 23 testes, incluindo a retomada pelo ID salvo e a presença do ícone de play no Histórico e em “Continuar assistindo” |

O teste DOM da busca mantém a chamada pendente para verificar os oito skeletons, o indicador acessível, o cancelamento e o descarte de uma resposta que chega depois do cancelamento.

### Skeleton e carregamento da busca — validação em 18/10/2026

| Comando | Resultado |
|---|---|
| `cd frontend; npm exec -- tsc --noEmit` | Passou |
| `cd frontend; npm test -- --run` | Passou: 22 testes, incluindo cancelamento, resposta atrasada e carregamento da próxima página |

### Paginação do histórico — validação em 18/10/2026

| Comando | Resultado |
|---|---|
| `cd frontend; npm exec -- tsc --noEmit` | Passou |
| `cd frontend; npm test -- --run` | Passou: 19 testes, incluindo paginação de 24 itens por página |

### Validação da paginação do histórico — 18/10/2026

| Comando | Resultado |
|---|---|
| `cd frontend; npm exec -- tsc --noEmit` | Passou |
| `cd frontend; npm test -- --run` | Passou: 19 testes, incluindo paginação com 24 itens por página |

### Rodada live de scraping e fallback em 18/10/2026

Comando: `ANIMECAOS_LIVE=1 go test ./internal/providers -run TestLiveCatalogSearchAndEpisodeGroups -count=1 -v`. O teste consultou os 10 títulos abaixo diretamente em AnimeFire e AnimesOnlineCC. Em cada página de episódio AnimesOnlineCC, Chromium headless abriu o player renderizado; os episódios amostrados de cada título incluíram ao menos uma mídia que passou `media.Validate` ou `media.Best`.

| Anime | AnimeFire | AnimesOnlineCC |
|---|---|---|
| Demon Slayer | As amostras iniciais responderam HTTP 404 | Episódio 1 validou como arquivo |
| Frieren | As amostras responderam HTTP 404 | Episódio 1 validou como arquivo |
| Solo Leveling | As amostras responderam HTTP 404 | Episódio 1 validou como arquivo |
| Jujutsu Kaisen | As amostras responderam HTTP 404 | Episódio 1 validou como arquivo; a primeira aba Blogger não tinha renditions |
| One Piece | HLS acessível na amostra do meio (episódio 25) | Episódios 835–838 sem rendition Blogger; episódio 839 validou como arquivo |
| Hunter x Hunter (2011) | As amostras responderam HTTP 404 | Episódio 1 sem rendition Blogger; episódio 2 validou como arquivo |
| Naruto Shippuden | Os episódios amostrados estavam indisponíveis na API | Episódio 1 validou como arquivo |
| Death Note | As amostras responderam HTTP 404 | Episódio 1 validou como arquivo; opção Blogger sem renditions foi ignorada |
| Boruto | As amostras responderam HTTP 404 | Episódio 1 validou como arquivo |
| Chainsaw Man | As amostras responderam HTTP 404 | Episódio 1 validou como arquivo |

O comando completo retornou `FAIL` pelos subtestes AnimeFire que não encontraram mídia acessível; os dez subtestes AnimesOnlineCC passaram. Isso confirma indisponibilidade das amostras remotas consultadas, não erro de decodificação. O matcher do teste live exige que o título corresponda ao início ou ao nome pesquisado, então “Boruto: Naruto Next Generations” não é contado como Naruto.

### Reconsulta live de dez títulos em 18/10/2026

Comando executado nesta revisão: `ANIMECAOS_LIVE=1 go test ./internal/providers -run TestLiveCatalogSearchAndEpisodeGroups -count=1 -v`. Foram consultados os mesmos dez títulos diretamente nos dois adaptadores, com detalhes e episódios; os candidatos do AnimesOnlineCC também passaram pela extração headless de fontes renderizadas por JavaScript e pela validação de arquivo ou manifesto.

| Anime | AnimeFire nesta consulta | AnimesOnlineCC nesta consulta |
|---|---|---|
| Demon Slayer | Amostras responderam HTTP 404 | Episódio 1 validou como arquivo; navegador encontrou duas fontes renderizadas |
| Frieren | Amostras responderam HTTP 404 | Episódio 1 validou como arquivo; navegador encontrou uma fonte |
| Solo Leveling | Amostras responderam HTTP 404 | Episódio 1 validou como arquivo; navegador encontrou duas fontes |
| Jujutsu Kaisen | Amostras responderam HTTP 404 | Episódio 1 validou como arquivo; segunda fonte renderizada resolveu após falha do Blogger |
| One Piece | Episódio 25 validou como HLS; amostras anteriores retornaram 404 | Episódios 835–838 sem rendition Blogger; episódio 839 validou como arquivo |
| Hunter x Hunter (2011) | Amostras responderam HTTP 404 | Episódio 75 validou como arquivo; alguns links temporários falharam por DNS/expiração |
| Naruto Shippuden | API marcou os episódios amostrados como indisponíveis | Episódio 1 validou como arquivo |
| Death Note | Amostras responderam HTTP 404 | Episódio 1 validou como arquivo; opção sem renditions foi ignorada |
| Boruto | Amostras responderam HTTP 404 | Episódio 1 validou como arquivo |
| Chainsaw Man | Amostras responderam HTTP 404 | Episódio 1 validou como arquivo |

O teste terminou com `FAIL` apenas nos nove subtestes AnimeFire sem mídia acessível; os dez subtestes AnimesOnlineCC passaram. O fluxo agregado do aplicativo foi revalidado com `ANIMECAOS_LIVE=1` e `ANIMECAOS_LIVE_TITLE=Demon Slayer`: o primeiro episódio resolveu mídia após a indisponibilidade do catálogo primário. Para `Cyberpunk: Mercenários`, a busca atual do AnimesOnlineCC em `Cyberpunk: Mercenários`, `Cyberpunk: Edgerunners` e `Cyberpunk Edgerunners` não retornou cards. Os caminhos `/anime/cyberpunk-edgerunners/` e `/anime/cyberpunk-edgerunners-dublado/` responderam HTTP 404. Não há variante nessa fonte para mapear com segurança; por isso o erro do AnimeFire não deve ser mascarado por outro título.

Também passaram `ANIMECAOS_LIVE=1 go test ./internal/app -run TestLivePlaybackUsesAvailableVariant -count=1 -v` com `ANIMECAOS_LIVE_TITLE=Demon Slayer` (AnimeFire 404 recuperado pelo AnimesOnlineCC), além da checagem focada do Chromium para Boruto e Naruto Shippuden.

Na execução anterior, o teste live de catálogo contava a obtenção de uma URL como sucesso sem ler o manifesto. A revalidação abaixo fecha essa lacuna. O registro anterior do teste serve como histórico e não representa disponibilidade atual.

## Jornada manual de busca e reprodução

Em 17/10/2026, usei o app de desenvolvimento `AnimeCaos-dev` no Windows como uma pessoa usuária: digitei o título na busca do cabeçalho, escolhi o resultado correspondente, abri os detalhes, selecionei a temporada 1 e o episódio 1 e acionei **Assistir**. Em cada aprovação, confirmei um novo processo MPV, o controle de pausa na interface e a posição do vídeo acima de zero após alguns segundos; depois fechei o player pelo controle do app.

Os 20 títulos distintos que passaram:

| Busca | Resultado aberto | Episódio validado |
|---|---|---|
| Demon Slayer | Demon Slayer: Kimetsu no Yaiba | T1 E1 |
| Jujutsu Kaisen | Jujutsu Kaisen | T1 E1 |
| Solo Leveling | Solo Leveling | T1 E1 |
| Attack on Titan | Attack on Titan | T1 E1 |
| Sousou no Frieren | Frieren e a Jornada para o Além | T1 E1 |
| Spy x Family | SPY x FAMILY | T1 E1 |
| The Apothecary Diaries | Diários de uma Apotecária | T1 E1 |
| Vinland Saga | VINLAND SAGA | T1 E1 |
| Death Note | Death Note | T1 E1 |
| My Hero Academia | My Hero Academia | T1 E1 |
| Chainsaw Man | Chainsaw Man | T1 E1 |
| Haikyuu | HAIKYU!! | T1 E1 |
| Oshi no Ko | Oshi no Ko | T1 E1 |
| Blue Lock | BLUE LOCK | T1 E1 |
| Tokyo Revengers | Tokyo Revengers | T1 E1 |
| Dr. Stone | Dr. Stone | T1 E1 |
| Mushoku Tensei | Mushoku Tensei: Jobless Reincarnation | T1 E1 |
| The Eminence in Shadow | The Eminence in Shadow | T1 E1 |
| Re:Zero | Re:Zero - Começando uma Vida em Outro Mundo | T1 E1 |
| One Punch Man | One-Punch Man | T1 E1 |

Também selecionei Demon Slayer T2 E1 e confirmei avanço no MPV. O teste confirmou início e avanço da reprodução, não a conclusão integral dos episódios, a audição de áudio ou o EOF. Foi feito na sessão de desenvolvimento, não em um pacote instalado; a fonte selecionada não foi registrada para cada título.

### Episódios sem mídia acessível na rodada

Estas falhas foram reproduzidas pelo fluxo da interface. A tentativa de fallback entre fontes não encontrou mídia equivalente acessível nos episódios abaixo:

| Anime | Tentativas | Resultado visível |
|---|---|---|
| One Piece | T1 E1–E3 | Manifesto indisponível, HTTP 404; o catálogo alternativo observado não cobria o início da série com correspondência segura |
| Naruto | T1 E1–E3 | Manifesto indisponível, HTTP 404 |
| Fullmetal Alchemist: Brotherhood | T1 E1 | Manifesto indisponível, HTTP 404 |
| Mob Psycho 100 | T1 E1–E3 | E1: player externo retornou conteúdo não encontrado (404); E2 e E3 não avançaram no MPV |
| Bocchi the Rock | T1 E1–E3 | Manifesto indisponível, HTTP 404 nos três episódios |

Esses 404 indicam mídia ausente no servidor consultado durante a sessão, não um erro de parsing demonstrado. O app conservou os metadados e mostrou o erro do episódio. A disponibilidade pode mudar; repita as tentativas live antes de atribuir um estado permanente à fonte.

Não houve build, empacotamento ou instalação nesta rodada. Para estes testes foram usados `orca` para operar a janela e consultas do estado acessível da interface; nenhum dos arquivos temporários de automação pertence ao produto.

### Checagem live separada por fonte

O teste `TestLiveCatalogSearchAndEpisodeGroups` consultou os adaptadores diretamente e passou nos cinco títulos em cada fonte. Ele verificou busca, detalhes, IDs de episódio, temporadas explícitas e obtenção de uma URL de player entre os cinco primeiros episódios. A obtenção da URL não substitui a validação do manifesto nem a reprodução pelo MPV.

| Anime | AnimeFire | AnimesOnlineCC |
|---|---|---|
| Demon Slayer | 56 episódios, 4 temporadas explícitas; URL HLS no primeiro episódio | 56 episódios, 3 temporadas explícitas; URL de vídeo no primeiro episódio |
| Frieren | 38 episódios, 1 temporada explícita; URL HLS no primeiro episódio | 38 episódios, 2 temporadas explícitas; URL de vídeo no primeiro episódio |
| Solo Leveling | 25 episódios, 1 temporada explícita; URL HLS no primeiro episódio | 26 episódios, 2 temporadas explícitas; URL de vídeo no primeiro episódio |
| Jujutsu Kaisen | 59 episódios, 1 temporada explícita; URL HLS no primeiro episódio | 59 episódios, 3 temporadas explícitas; URL de vídeo no primeiro episódio |
| One Piece | 1180 episódios, 23 temporadas explícitas; a API retornou URL HLS, mas a validação de mídia no fluxo do app devolveu 404 nos episódios iniciais | 356 episódios, 3 temporadas explícitas; os quatro primeiros itens não resolveram; o item com número 839 retornou URL de vídeo |

As contagens são as recebidas em 17/10/2026 e podem mudar. Essa tabela registra a consulta anterior, que confirmava catálogo e URL, não mídia acessível.

### Revalidação do erro do Hunter x Hunter e da mídia HLS

Em 17/10/2026, consultei novamente o caminho completo entre API de episódio e leitura do manifesto. A resposta da API contém `is_offline=false` e uma URL HLS terminada em `.jpg`. O backend solicita essa URL sem transformar o caminho e interpreta o conteúdo da resposta, sem depender da extensão. Os testes locais `TestSelectHighestAndFallback` e `TestGatewayHLSDisguisedAsJPEG` cobrem manifestos e playlists com extensão `.jpg`.

| Fluxo | Resultado ao vivo |
|---|---|
| Pesquisa `Hunter x Hunter` na aplicação | Selecionou a adaptação de 1999, com 62 episódios e identidade AniList própria; não a mistura com a série de 2011 |
| Hunter x Hunter de 1999, episódios 1–3 | AnimeFire retornou URLs; a leitura de cada manifesto respondeu HTTP 404. A resolução falhou antes da chamada ao MPV |
| Hunter x Hunter de 2011 no AnimeFire | Os cinco primeiros episódios, ambos os áudios disponíveis em cada um, e as amostras do meio e do fim responderam HTTP 404 |
| Hunter x Hunter de 2011 no AnimesOnlineCC | O episódio 1 retornou 404; o episódio 2 resolveu para um arquivo de vídeo acessível |
| Fluxo agregado de Hunter x Hunter de 2011 | Episódio 1 falhou; o resolvedor encontrou uma alternativa válida para o episódio 2 |
| One Piece no AnimeFire | Os cinco primeiros episódios e a amostra do meio responderam HTTP 404; a amostra mais recente forneceu HLS acessível, aceito por `media.Best` |
| One Piece no AnimesOnlineCC | Os quatro primeiros itens retornaram 404; o item com número 839 forneceu vídeo acessível |

O bundle JavaScript atualmente entregue por [AnimeFire](https://animefire.one/) também exibe um aviso de manutenção do servidor de vídeo que informa que, durante esse período, somente episódios novos ficam disponíveis. Isso é compatível com o padrão observado: URLs listadas para episódios antigos falham, enquanto uma amostra recente de One Piece tem manifesto HLS válido. A API marcar `is_offline=false` não garante que o arquivo ainda exista.

Esses resultados não demonstram falha de decodificação ou de transporte do app para os casos testados. A playlist HLS `.jpg` mais recente foi lida pelo mesmo `media.Best` usado pelo serviço. Para o Hunter x Hunter da captura, o endereço retornado pela API respondeu 404 antes de o MPV ser iniciado. A disponibilidade pode mudar e esta consulta não prova o estado de todos os títulos nem a reprodução integral com áudio.

O teste do catálogo foi atualizado para validar manifesto/arquivo em vez de encerrar ao encontrar URL. O comando focado em Hunter x Hunter terminou com falha esperada no subteste AnimeFire, pois nenhuma das sete amostras de mídia estava acessível; o subteste da fonte secundária passou ao encontrar o episódio 2. O comando focado em One Piece passou nas duas fontes após encontrar mídia acessível nas amostras mais recentes. O teste do serviço para `Hunter x Hunter` de 1999 falhou nos três primeiros episódios; para `Hunter x Hunter (2011)`, falhou no episódio 1 e resolveu o episódio 2 pelo fallback.

O erro HTTP 404 de uma playlist agora informa que o servidor de vídeo não encontrou o arquivo deste episódio. `internal/media/hls_test.go` cobre esse texto. `go test ./internal/media -count=1` passou nesta revalidação.

| Comando nesta revalidação | Resultado |
|---|---|
| `go test ./...` | Passou após as alterações |
| `git diff --check` | Passou; Git emitiu avisos de normalização CRLF em `CHANGELOG.md` e `README.md` |
| Live Hunter x Hunter, catálogo por fonte | Falhou no subteste AnimeFire por falta de mídia nas sete amostras; AnimesOnlineCC passou ao encontrar E2 |
| Live One Piece, catálogo por fonte | Passou nas duas fontes ao encontrar mídia acessível nas amostras do fim da série |
| Live `Service.resolve` Hunter x Hunter 1999 | Falhou em E1–E3, todos com HTTP 404 |
| Live `Service.resolve` Hunter x Hunter 2011 | E1 falhou; E2 resolveu pelo fallback |

Não houve build nem reinício da janela aberta; as mudanças de código estão no fonte e não alteram um binário que já esteja em execução.

Essas chamadas confirmam resolução/validação de mídia, não início de processo MPV, áudio ou episódio completo. A inspeção gráfica desta revalidação não foi feita: o shell não encontrou o executável `orca` (`orca: The term 'orca' is not recognized as a name of a cmdlet, function, script file, or executable program`).

Não foram executados nesta revisão: `go vet`, testes live de MangaDex/autenticação, reprodução integral pelo MPV, build Wails, empacotamento, instaladores, login real, teste de atualização instalada ou inspeção visual nas janelas empacotadas de Windows/Linux. O race detector foi pulado porque `CGO_ENABLED=0` neste ambiente. Resultados precisam ser renovados após alterações ou mudança de ambiente.

## Anidrive e AnimeOnlineCC — validação em 18/10/2026

O teste live original foi executado com `$env:ANIMECAOS_LIVE = '1'; go test ./internal/providers -run 'TestAnidriveEmbedUsesBrowserFetchMetadata|TestLiveAnidrivePlayerPage' -count=1 -v`. Os dois testes passaram e o iframe Anidrive respondeu HTTP 200 com o documento JWPlayer. Isso isoladamente não validava a mídia.

Para confirmar a extração, usei Selenium 4.51 com Chrome 155 visível (sem headless), abri `https://animesonline.io/17864/`, entrei no iframe Anidrive, iniciei o JWPlayer e li `video.currentSrc` após o vídeo carregar. A URL assinada respondeu 206 com o User-Agent e Referer do navegador, mas 403 com o User-Agent padrão `Mozilla/5.0 AnimeCaos/3.0`. Corrigi `media.Validate` e o gateway para preservar um User-Agent fornecido pela stream, aplicando o padrão do app somente quando ausente. Em seguida, o MPV iniciado por `player.Controller` através do `media.Gateway` avançou 2 s e reportou H.264 e AAC. O teste temporário usou uma captura em arquivo temporário e foi removido; a URL assinada não foi registrada na documentação. Selenium headless recebeu um vídeo de amostra rotulado “Bot Detected” com duração de 8 s e foi descartado como falso positivo. Naquele registro, Firefox ainda não estava instalado e foi usado o ChromeDriver compatível obtido pelo Selenium Manager em ambiente virtual temporário; a configuração Firefox/GeckoDriver desta máquina foi feita posteriormente e está descrita na revalidação abaixo.

O caminho real do provedor AnimeOnlineCC foi executado com `$env:PATH='D:\AnimeCaos\bin;'+$env:PATH; $env:ANIMECAOS_LIVE_TEST='1'; $env:ANIMECAOS_PLAYER_TEST='1'; go test ./internal/providers -run '^TestLiveOnlineCCPlayback$' -count=1 -v`. Passou após a alteração de cabeçalhos: o MPV reportou H.264/AAC, avançou, fez seek e chegou ao EOF natural do episódio. O processo terminou em 9,83 s.

Para o título mostrado na captura, consultei no AnimeOnlineCC os termos “Cyberpunk: Mercenários”, “Cyberpunk: Edgerunners”, “Cyberpunk Edgerunners” e “Cyberpunk”. Os três primeiros não retornaram item correspondente; a busca ampla retornou Koukaku Kidoutai e Maou 2099, que não são correspondências válidas. Assim, o episódio Cyberpunk do AnimeFire não tem alternativa exata no AnimeOnlineCC nessa consulta e não deve ser trocado por um desses resultados.


## Revalidação de busca, FFprobe e Firefox/GeckoDriver — 18/10/2026

O Firefox foi instalado pelo WinGet e o GeckoDriver já disponível em `D:\AnimeCaos\bin` foi configurado para o usuário atual:

- Firefox `157.0.1`: `C:\Program Files\Mozilla Firefox\firefox.exe`.
- GeckoDriver `0.36.0`: `D:\AnimeCaos\bin\geckodriver.exe`.
- Variáveis persistentes: `ANIMECAOS_FIREFOX_PATH` e `ANIMECAOS_GECKODRIVER_PATH` com esses caminhos. `ANIMECAOS_BROWSER_HEADLESS=0` abre o navegador visivelmente para diagnóstico; por padrão ele é headless.
- FFprobe `9.0.2`: `D:\AnimeCaos\bin\ffprobe.exe`, configurado em `ANIMECAOS_FFPROBE_PATH`, para que a inspeção de áudio continue funcionando sem acrescentar a pasta `bin` ao `PATH` do usuário.
- Selenium executa scripts que leem iframes, elementos de vídeo e fontes do playlist/config JWPlayer. FFprobe agora inspeciona codecs e dimensões de arquivos diretos; quando identifica vídeo sem áudio, o preflight e a reprodução descartam a stream.
- Comando de instalação usado: `winget install --id Mozilla.Firefox --exact --source winget --silent --accept-package-agreements --accept-source-agreements`; instalação concluída e hash verificado.

### Busca e reprodução MPV em dez títulos

Comando: `$env:ANIMECAOS_LIVE='1'; $env:ANIMECAOS_PLAYER_TEST='1'; $env:PATH='D:\AnimeCaos\bin;'+$env:PATH; go test ./internal/app -run '^TestLiveSearchAvailabilityTenAnimeSamples$' -count=1 -v`. Passou em 106,78 s. Nove títulos tiveram o episódio 1 aprovado no preflight e o MPV decodificou H.264/AAC, avançou e aceitou seek. Hunter x Hunter 2011 ficou oculto porque nenhum E1 consultado passou no preflight.

| Consulta | Selo máximo do E1 | MPV: fonte, altura e dimensões observadas | Resultado |
|---|---:|---|---|
| Hunter x Hunter 2011 | — | — | Sem card: E1 indisponível nas fontes consultadas |
| Black Clover | 720p | AnimesOnlineCC, 360p, 636×360 | H.264/AAC; seek passou |
| One Punch Man | 720p | OtakuLogia, 720p, 1280×720 | H.264/AAC; seek passou |
| Demon Slayer | 1080p | OtakuLogia, 1080p, 1920×1080 | H.264/AAC; seek passou |
| Frieren | 1080p | OtakuLogia, 1080p, 1920×1080 | H.264/AAC; seek passou |
| Solo Leveling | 1080p | OtakuLogia, 1080p, 1920×1080 | H.264/AAC; seek passou |
| Jujutsu Kaisen | 1080p | OtakuLogia, 1080p, 1920×1080 | H.264/AAC; seek passou |
| One Piece | 720p | OtakuLogia, 720p, 1280×720 | H.264/AAC; seek passou |
| Naruto Shippuden | 720p | OtakuLogia, 360p, 480×360 | H.264/AAC; seek passou |
| Death Note | 720p | OtakuLogia, 720p, 1280×720 | H.264/AAC; seek passou |

O selo é a maior qualidade observada no E1 entre as fontes validadas. A fonte efetivamente selecionada pode ter resolução menor porque a preferência de áudio tem precedência na ordenação, conforme a regra do produto. O teste verificou início, codecs, dimensões, avanço e seek; não assistiu os episódios até o fim.

### Regressão de identidade e disponibilidade do Hunter x Hunter — 18/10/2026

O histórico local identificou a entrada `HUNTER × HUNTER (2011)` como Otakulogia, com E1 salvo em posição de 495 s; a outra entrada genérica era SushiAnimes. A busca `hunter` trazia apenas a adaptação de 1999. O motivo era o resultado Otakulogia ter título principal `HUNTER × HUNTER (2011)` e alias `Hunter x Hunter`: a canonicalização tratava ambos igualmente, ficava ambígua entre AniList 136 e 11061, e o filtro rejeitava o item antes do preflight.

A correção dá precedência ao título principal do provedor e consulta aliases apenas quando ele não identifica uma obra. O teste fixture garante que a versão 2011 continua separada da de 1999. Comando live: `$env:ANIMECAOS_LIVE='1'; $env:ANIMECAOS_LIVE_TITLE='hunter'; go test ./internal/app -run '^TestLiveSearchAvailabilityTenAnimeSamples$' -count=1 -v`. Passou em 8,55 s e publicou dois cards: Hunter x Hunter (AniList 136, AnimeFire/SushiAnimes) e Hunter x Hunter 2011 (AniList 11061, AnimesOnlineCC/Otakulogia). O primeiro foi aprovado pelo E1 da SushiAnimes e o segundo pelo E1 da Otakulogia; ambos tiveram qualidade não identificada nessa consulta. Os streams diretos legendado e dublado da Otakulogia também responderam à validação HTTP nesta rodada. Isso confirma inclusão no catálogo e preflight, não uma nova sessão MPV nem dimensões do arquivo.

Comando de regressão: `go test ./internal/providers -run "TestExactCanonicalPrefersProviderTitleOverAmbiguousAlias|TestSearchExpandedDoesNotCanonicalizeAmbiguousTitles" -count=1 -v`. Os dois testes passaram.

### Títulos relacionados e busca em lote — 18/10/2026

`searchResultMatchesQuery` agora aceita a sequência completa de palavras da consulta dentro do título principal, ignorando acentos e normalizando `×` como `x`. A regra inclui relações como `hunter` → `City Hunter` e permite filmes ou continuações cujo título contenha a consulta completa, sem usar essa relação como identidade canônica. Testes também garantem que `cat` não encontre `Caterpillar` e que `Mugyutto! Black Clover` continue elegível para `Black Clover`.

Comando live: `$env:ANIMECAOS_LIVE='1'; $env:ANIMECAOS_LIVE_TITLE='hunter'; go test ./internal/app -run '^TestLiveSearchAvailabilityTenAnimeSamples$' -count=1 -v`. A rodada mais recente antes da correção sazonal levou 9,34 s dentro do teste. Dez cards tiveram E1 aprovado: Hunter x Hunter (AniList 136; SushiAnimes), Hunter x Hunter 2011 (AniList 11061; Otakulogia), Hunter x Hunter Dublado (AnimesOnlineCC), City Hunter (Otakulogia e SushiAnimes), Vampire Hunter, Witch Hunter ROBIN, Vampire Hunter D: Bloodlust, City Hunter: Hyakuman Doru no Inbou e Irregular Hunter X: The Day of Sigma (demais títulos via Otakulogia). Todos mostraram qualidade não identificada nesta rodada.

Limites da amostra: os dois cards City Hunter tinham IDs de provedores diferentes e nenhum AniList ID; não foram fundidos porque o título sozinho não prova que sejam a mesma adaptação. A página consultada não trouxe os filmes Hunter x Hunter como cards com E1 aprovado. O teste confirmou catálogo e preflight, não uma nova reprodução MPV desses dez resultados. A busca agora publica em lote; consulte o estado atual em [Plano do pipeline de busca](architecture/SEARCH_PIPELINE_PLAN.md).

### Consulta sazonal e publicação em lote — 18/10/2026

Diagnóstico live inicial: AniList encontrou `Tensei Shitara Ken Deshita 2nd Season` (ID 159042), mas `searchCandidates` retornou zero itens. As fontes consultam a obra pelo nome base `Tensei Shitara Ken Deshita`. AnimesOnlineCC apresentou 15 episódios, com 12 na temporada 1 e três na 2; Otakulogia apresentou 13, com 12 e um; ambos resolveram T2 E1. O AnimeFire e a SushiAnimes também tinham página base com temporada 2. A causa foi o filtro de relevância aplicar a consulta inteira com sufixo `2nd Season` ao título base, além do preflight selecionar somente E1 da temporada 1.

A correção acrescentou a busca auxiliar pelo título base e manteve a associação AniList como provisória. O preflight valida E1 da temporada explícita; somente após a aprovação o grupo recebe a identidade canônica. Os quatro candidatos foram agrupados em um card, com `T2 E1`, `sourcesVerified=animefire,animesonlinecc,otakulogia,sushianimes` e máximo observado de 1080p. O frontend passou a receber apenas a resposta final, depois de remover o evento de card progressivo.

- Busca/preflight live e MPV E2E para T2 E1 após o cache de catálogo: `$env:ANIMECAOS_LIVE='1'; $env:ANIMECAOS_PLAYER_TEST='1'; $env:PATH='D:\AnimeCaos\bin;'+$env:PATH; $env:ANIMECAOS_LIVE_TITLE='Tensei Shitara Ken Deshita 2nd Season'; go test ./internal/app -run '^TestLiveSearchAvailabilityTenAnimeSamples$' -count=1 -v` — a chamada de busca levou 3,45 s e o teste completo 12,01 s. Um card `Reincarnated as a Sword`, ID AniList 159042, agrupou quatro fontes; `T2 E1` confirmou até 1080p. MPV escolheu AnimeFire, decodificou AV1/AAC em 1920×1080, avançou e completou seek para 4,1 s.

O preflight confirma acesso HTTP nas quatro fontes. A amostra MPV observou somente o fluxo AnimeFire selecionado; não afirma que os outros três provedores foram tocados pelo MPV nessa rodada. O teste não assistiu o episódio até o fim.

### Busca ampla, deduplicação e cache de identidade AniList — 18/10/2026

Comando: `$env:ANIMECAOS_LIVE='1'; $env:ANIMECAOS_LIVE_TITLE='Tensei Shitara'; go test ./internal/app -run '^TestLiveSearchAvailabilityTenAnimeSamples$' -count=1 -v`. A chamada de busca levou 6,371 s e o pacote terminou em 8,289 s; publicou sete grupos com E1 aprovado. “Tensei Shitara Dai Nana Ouji” apareceu uma vez, com uma fonte principal da SushiAnimes e variantes da AnimesOnlineCC e Otakulogia; o card confirmou até 720p. Slime, Dragon no Tamago, Tensura Nikki e o filme Guren no Kizuna permaneceram como identidades separadas.

Antes de agrupar consultas de identidade em GraphQL, a mesma consulta em outra execução fria levou 12,44 s no pacote. O resultado atual é uma observação isolada, não uma medição p95. O cache AniList dura 30 min para correspondências positivas e 2 min para buscas sem resultado; a validade máxima é 24 h e 30 min, respectivamente. Páginas de catálogo ficam em cache por 30 s quando há itens e 10 s quando vazias. O cache de identidade guarda metadados; o stream continua sendo resolvido novamente ao reproduzir.

Fixtures de batching/cache `TestTitleMatchesBatchUsesOneRequestAndCachesQueries` e `TestSearchExpandedCachesProviderPageBriefly` passaram em `go test ./...`. A primeira cobre consultas em um GraphQL e cache por título; a segunda confirma que a mesma página do provedor não é buscada novamente dentro dos 30 s.

### Anidrive e AnimesOnlineCC com Firefox

- Comando: `$env:ANIMECAOS_LIVE_TEST='1'; $env:ANIMECAOS_PLAYER_TEST='1'; $env:PATH='D:\AnimeCaos\bin;'+$env:PATH; go test ./internal/providers -run '^TestLiveOnlineCCPlayback$' -count=1 -v`. Passou: MPV reportou H.264/AAC, duração de 1.415,35 s, seek e EOF natural no episódio Naruto clássico E1 do AnimesOnlineCC.
- Comando E2E: `$env:ANIMECAOS_LIVE='1'; $env:ANIMECAOS_PLAYER_TEST='1'; $env:ANIMECAOS_BROWSER_HEADLESS='0'; $env:ANIMECAOS_FIREFOX_PATH='C:\Program Files\Mozilla Firefox\firefox.exe'; $env:ANIMECAOS_GECKODRIVER_PATH='D:\AnimeCaos\bin\geckodriver.exe'; $env:PATH='D:\AnimeCaos\bin;'+$env:PATH; go test ./internal/app -run '^TestLiveAnidriveMPVE2E$' -count=1 -v`. O embed Anidrive (`https://animesonline.io/17864/`) entregou um clipe VP9 de 6,876 s, 320×100, sem áudio. FFprobe identificou vídeo sem faixa de áudio; o serviço encerrou antes de iniciar MPV com `o arquivo de vídeo não contém faixa de áudio`. Isso rejeita corretamente o candidato; não confirma reprodução Anidrive. Uma confirmação anterior no Chrome avançou uma URL extraída, mas não confirma a mídia atual.

### Suítes automatizadas — correção sazonal e lote — 18/10/2026

- `go test ./...` — passou em todos os pacotes após o batching AniList e o cache curto de páginas de catálogo.
- `npm exec -- tsc --noEmit` — passou; nenhuma mudança de UI nesta otimização.
- `npm test -- --run` — a primeira execução passou em 19/20, com falha no teste de navegação por teclado; o caso isolado passou e a repetição completa passou em 20/20.
- `git diff --check` — passou; Git emitiu apenas aviso de normalização CRLF para `CHANGELOG.md` e `README.md`.
- `go env CGO_ENABLED` — `0`; `go test -race ./...` não é executável nesta configuração.
- `wails dev` — executado para reiniciar o `AnimeCaos-dev`; geração de bindings/assets, preparação do frontend e compilação de desenvolvimento concluídas. A janela `AnimeCaos` está aberta. Build de distribuição, empacotamento e instalador não foram executados.

## Cobertura de frontend

### Refatoração de Configurações — 18/10/2026

- `cd frontend; npm exec -- tsc --noEmit` — passou.
- `cd frontend; npm test -- --run` — passou: 24 testes.
- `git diff --check` — passou; Git emitiu avisos de normalização LF/CRLF nos arquivos modificados, sem erros de whitespace.

Os testes automatizados incluem o acesso semântico ao tema na tela de Configurações. A checagem confirma tipos e regressões existentes; inspeção visual em diferentes tamanhos de janela desktop não foi realizada nesta rodada.

### Consolidação do histórico de reprodução baixada — 18/10/2026

- `gofmt -w internal/app/service.go internal/app/history_offline_test.go` — passou.
- `go test ./internal/app -run '^TestHistoryMergesDownloadedPlaybackAndResumesOffline$' -count=1 -v` — passou; confirma consolidação sob a identidade original, retomada do arquivo local na posição salva e manutenção de uma única entrada após atualizar o progresso.
- `go test ./...` — falhou em dois testes de `internal/providers`: `TestBrowserAdProxyBlocksKnownTrackerButPassesPlayerRequests` recebeu HTTP 403 no pedido para `tags.crwdcntrl.net/pixel`; `TestRenderedPlayerURLsReadsJWPlayerAndStartsMuted/muted_playback_exposes_video` expirou aguardando o player apesar de `readyState=complete`, JWPlayer e elemento de vídeo presentes. `internal/app` passou nesta execução.
- `cd frontend; npm exec -- tsc --noEmit` — passou.
- `cd frontend; npm test -- --run` — passou: 23 testes.
- `git diff --check` — passou; Git emitiu aviso de normalização de LF/CRLF para `CHANGELOG.md` e `README.md`.

Na inicialização do app, a consulta somente leitura ao histórico confirmou uma entrada `otakulogia:144` para HUNTER × HUNTER (2011) e nenhuma chave local duplicada. O progresso mais recente foi preservado. Entradas locais só são unificadas quando o caminho corresponde a um download concluído registrado; sem essa ligação, o histórico não é inferido pelo título.

### Ações dos arquivos offline — 18/10/2026

- `cd frontend; npm exec -- tsc --noEmit` — passou.
- `cd frontend; npm test -- --run` — passou: 23 testes.
- `go test ./...` — passou em todos os pacotes.
- `git diff --check` — passou; Git alertou sobre normalização CRLF em `CHANGELOG.md` e `README.md`.

O teste DOM confirma que as ações de arquivo são botões de ícone com nomes acessíveis e que “Abrir pasta” encaminha o caminho selecionado ao serviço. O serviço valida o caminho dentro da biblioteca e abre a pasta no gerenciador nativo (Explorer no Windows, Finder no macOS ou `xdg-open` no Linux). No Windows, uma janela existente do Explorer é ativada; se ainda não houver uma janela para a pasta, o serviço abre o diretório e aguarda a nova janela.

### Correção de abertura da pasta no Windows — 18/10/2026

- `gofmt -w internal/platform/system.go` — passou.
- `go test ./...` — passou em todos os pacotes.
- `cd frontend; npm exec -- tsc --noEmit` — passou.
- `cd frontend; npm test -- --run -t 'navega os destaques com as setas do teclado'` — passou isoladamente; na execução completa inicial o mesmo teste falhou uma vez.
- `cd frontend; npm test -- --run` — repetição completa passou: 23 testes.
- `git diff --check` — passou; Git alertou sobre normalização CRLF em `CHANGELOG.md` e `README.md`.

O Explorer recebe o diretório diretamente. A execução de desenvolvimento já ativa reiniciou o app e regenerou os bindings após a mudança no serviço.

### Ativação da pasta no Explorer — 18/10/2026

| Comando | Resultado |
|---|---|
| `gofmt -w internal/platform/system.go internal/platform/reveal_windows.go internal/platform/reveal_other.go` | Passou |
| `go test ./...` | Passou em todos os pacotes |
| `cd frontend; npm exec -- tsc --noEmit` | Passou |
| `cd frontend; npm test -- --run` | Passou: 23 testes |
| `git diff --check` | Passou; Git alertou sobre normalização LF/CRLF em `CHANGELOG.md` e `README.md` |

No Windows, o adaptador busca uma janela visível `CabinetWClass` cujo título corresponda à pasta e solicita sua ativação. Se não encontra a janela, abre o diretório e tenta ativá-la por até cinco segundos; se nenhuma janela correspondente aparecer, retorna um erro visível em vez de indicar sucesso sem abrir a pasta. A ativação do Explorer não teve uma validação por clique físico nesta rodada; os testes Go verificam compilação e comportamento de pacote, não foco real de janela.

### Indicadores animados de carregamento — 18/10/2026

- `cd frontend; npm exec -- tsc --noEmit` — passou.
- `cd frontend; npm test -- --run` — passou: 22 testes.
- `git diff --check` — passou; Git alertou sobre normalização CRLF nos arquivos já modificados `CHANGELOG.md` e `README.md`.

Spinner e shimmer da busca, além dos pontos pulsantes do estado genérico “Carregando…”, mantêm animação ativa enquanto a operação está em andamento, inclusive quando `prefers-reduced-motion` está ativo. O restante das animações continua sujeito à preferência do sistema.

O teste de carregamento inicial também confirma que a busca reserva 10 skeletons para completar a grade.

`frontend/src/App.test.tsx` cobre regressões dos fluxos de home/pesquisa, identidade e aliases, navegação, sidebar, painel de preview, downloads, histórico e ausência de rótulos de fonte. A lista exata e os nomes ficam no próprio teste; use Vitest como autoridade para a contagem.

### Isolamento do player e auditoria de anúncios nas fontes — 18/10/2026

As fixtures cobrem extração limitada à raiz do player, rejeição de iframes externos e wrappers de anúncio, fallback conservador quando não há raiz, política `no-referrer`, bloqueio do proxy em HTTP e CONNECT, preservação de redirects normais, rejeição de redirect para rastreador, HLS/gateway e iframe injetado por JavaScript. O teste fixture também passa com Firefox/GeckoDriver explicitamente configurado.

| Comando | Resultado |
|---|---|
| `go test ./internal/netx ./internal/media ./internal/providers -count=1` | Passou: transporte, HLS/gateway e todos os testes dos provedores |
| `$env:ANIMECAOS_GECKODRIVER_PATH='D:\AnimeCaos\bin\geckodriver.exe'; $env:ANIMECAOS_FIREFOX_PATH='C:\Program Files\Mozilla Firefox\firefox.exe'; go test ./internal/providers -run '^TestRenderedPlayerURLs' -count=1 -v` | Passou: Firefox extrai iframe criado por JavaScript, detecta protector, lê JWPlayer e mantém o vídeo dentro do player |
| `$env:ANIMECAOS_LIVE='1'; $env:ANIMECAOS_GECKODRIVER_PATH='D:\AnimeCaos\bin\geckodriver.exe'; $env:ANIMECAOS_FIREFOX_PATH='C:\Program Files\Mozilla Firefox\firefox.exe'; $env:PATH='D:\AnimeCaos\bin;'+$env:PATH; go test ./internal/providers -run '^TestLiveProviderPlayerAdAudit$' -count=1 -v` | Auditoria Hunter x Hunter das quatro fontes concluída em 28,06 s. Otakulogia passou validação; AnimeFire retornou HLS 404; AnimesOnlineCC encontrou iframe Blogger, mas o RPC não ofereceu rendition; Sushi não retornou resultado Hunter x Hunter nessa repetição (uma execução anterior da mesma auditoria havia validado um arquivo); uma consulta live separada de Naruto Shippuden E1 passou em HLS. O `PASS` desta ferramenta de diagnóstico significa que a consulta terminou, não que todos os provedores passaram mídia |
| `$env:ANIMECAOS_LIVE='1'; $env:ANIMECAOS_LIVE_PROVIDER='sushianimes'; $env:ANIMECAOS_LIVE_QUERY='Naruto'; $env:ANIMECAOS_LIVE_EXPECTED='naruto'; go test ./internal/providers -run '^TestLiveProviderPlayerAdAudit$' -count=1 -v` | Passou na SushiAnimes: Naruto Shippuden E1, arquivo HLS acessível, áudio dublado |

O proxy só bloqueia hosts conhecidos por hostname. As fixtures confirmam que intersticiais conhecidos são identificados, não aceitos como mídia e não seguidos. Hosts publicitários novos podem exigir uma atualização explícita da lista.

### Reprodução real das fontes restantes — 18/10/2026

Foi adicionado `TestLiveProviderPlayerMPVE2E`, opt-in por fonte. Ele executa busca, detalhes, resolução, validação de mídia, gateway local e MPV; exige vídeo/áudio decodificados, dimensões, avanço e seek. `ANIMECAOS_LIVE_EPISODE_NUMBER` permite escolher um episódio explícito. Os testes fixture também cobrem `data-id` na SushiAnimes, fallback para um player embutido sem botões AJAX e vídeo HTML5 que só expõe a mídia após reprodução silenciada.

| Fonte e amostra | Resultado atual |
|---|---|
| SushiAnimes — Hunter x Hunter (1999), T1 E1 | MPV passou: H.264/AAC, 1280×720, avanço até 11 s após seek |
| AnimesOnlineCC — Naruto Shippuden, T1 E1 | MPV passou: H.264/AAC, 478×360, áudio dublado |
| AnimesOnlineCC — Hunter x Hunter (2011), T1 E2 | MPV passou: H.264/AAC, 634×360, áudio legendado, 360p |
| Otakulogia — Hunter x Hunter (2011), T1 E1 | MPV passou: H.264/AAC, 1280×720, áudio legendado |
| AnimesOnlineCC — Hunter x Hunter (2011), T1 E1 | **Não passou**: a resposta RPC Blogger veio com `payload=null`; Firefox e Chrome não expuseram uma URL de mídia antes do timeout. E2 passou. Essa variante não é considerada disponível para E1; a busca agregada usou o E1 confirmado da Otakulogia. |

Comandos live executados para os quatro resultados MPV positivos:

```powershell
$env:ANIMECAOS_LIVE='1'; $env:ANIMECAOS_PLAYER_TEST='1'; $env:ANIMECAOS_LIVE_PROVIDER='sushianimes'; $env:ANIMECAOS_LIVE_QUERY='Hunter x Hunter'; $env:ANIMECAOS_LIVE_EXPECTED='hunter x hunter'; $env:ANIMECAOS_GECKODRIVER_PATH='D:\AnimeCaos\bin\geckodriver.exe'; $env:ANIMECAOS_FIREFOX_PATH='C:\Program Files\Mozilla Firefox\firefox.exe'; $env:PATH='D:\AnimeCaos\bin;'+$env:PATH; go test ./internal/providers -run '^TestLiveProviderPlayerMPVE2E$' -count=1 -v
$env:ANIMECAOS_LIVE='1'; $env:ANIMECAOS_PLAYER_TEST='1'; $env:ANIMECAOS_LIVE_PROVIDER='animesonlinecc'; $env:ANIMECAOS_LIVE_QUERY='Naruto'; $env:ANIMECAOS_LIVE_EXPECTED='naruto'; $env:ANIMECAOS_GECKODRIVER_PATH='D:\AnimeCaos\bin\geckodriver.exe'; $env:ANIMECAOS_FIREFOX_PATH='C:\Program Files\Mozilla Firefox\firefox.exe'; $env:PATH='D:\AnimeCaos\bin;'+$env:PATH; go test ./internal/providers -run '^TestLiveProviderPlayerMPVE2E$' -count=1 -v
$env:ANIMECAOS_LIVE='1'; $env:ANIMECAOS_PLAYER_TEST='1'; $env:ANIMECAOS_LIVE_PROVIDER='animesonlinecc'; $env:ANIMECAOS_LIVE_QUERY='Hunter x Hunter'; $env:ANIMECAOS_LIVE_EXPECTED='hunter x hunter'; $env:ANIMECAOS_LIVE_EPISODE_NUMBER='2'; $env:ANIMECAOS_GECKODRIVER_PATH='D:\AnimeCaos\bin\geckodriver.exe'; $env:ANIMECAOS_FIREFOX_PATH='C:\Program Files\Mozilla Firefox\firefox.exe'; $env:PATH='D:\AnimeCaos\bin;'+$env:PATH; go test ./internal/providers -run '^TestLiveProviderPlayerMPVE2E$' -count=1 -v
$env:ANIMECAOS_LIVE='1'; $env:ANIMECAOS_PLAYER_TEST='1'; $env:ANIMECAOS_LIVE_PROVIDER='otakulogia'; $env:ANIMECAOS_LIVE_QUERY='Hunter x Hunter'; $env:ANIMECAOS_LIVE_EXPECTED='hunter x hunter'; $env:PATH='D:\AnimeCaos\bin;'+$env:PATH; go test ./internal/providers -run '^TestLiveProviderPlayerMPVE2E$' -count=1 -v
```

Comando executado para o caso AnimesOnlineCC Hunter E1 sem mídia extraída (Firefox/GeckoDriver):

```powershell
$env:ANIMECAOS_LIVE='1'; $env:ANIMECAOS_PLAYER_TEST='1'; $env:ANIMECAOS_LIVE_PROVIDER='animesonlinecc'; $env:ANIMECAOS_LIVE_QUERY='Hunter x Hunter'; $env:ANIMECAOS_LIVE_EXPECTED='hunter x hunter'; $env:ANIMECAOS_GECKODRIVER_PATH='D:\AnimeCaos\bin\geckodriver.exe'; $env:ANIMECAOS_FIREFOX_PATH='C:\Program Files\Mozilla Firefox\firefox.exe'; $env:PATH='D:\AnimeCaos\bin;'+$env:PATH; go test ./internal/providers -run '^TestLiveProviderPlayerMPVE2E$' -count=1 -v
```

A expansão segura do sufixo de ano também foi validada no fluxo completo do app. A consulta literal `Hunter x Hunter 2011` retornou as versões 1999 e 2011 em cards separados; E1 de 2011 passou no preflight pela Otakulogia até 1080p. O MPV selecionou 720p, decodificou H.264/AAC em 1280×720, avançou e aceitou seek. A chamada Search levou 14,43 s e avisou que outras fontes excederam o orçamento, preservando os cards aprovados.

```powershell
$env:ANIMECAOS_LIVE='1'; $env:ANIMECAOS_PLAYER_TEST='1'; $env:ANIMECAOS_LIVE_TITLE='Hunter x Hunter 2011'; $env:ANIMECAOS_LIVE_EXPECTED_ANILIST_ID='11061'; $env:ANIMECAOS_GECKODRIVER_PATH='D:\AnimeCaos\bin\geckodriver.exe'; $env:ANIMECAOS_FIREFOX_PATH='C:\Program Files\Mozilla Firefox\firefox.exe'; $env:ANIMECAOS_FFPROBE_PATH='D:\AnimeCaos\bin\ffprobe.exe'; $env:PATH='D:\AnimeCaos\bin;'+$env:PATH; go test ./internal/app -run '^TestLiveSearchAvailabilityTenAnimeSamples$' -count=1 -v
```

AnimeFire não fez parte dos E2E positivos desta etapa, conforme a instabilidade remota observada anteriormente. Estes resultados certificam amostras por fonte, não todos os episódios. Em particular, nesta rodada o endpoint Blogger da página Hunter E1 da AnimesOnlineCC respondeu `null` e não forneceu mídia extraível, enquanto a Otakulogia reproduziu o mesmo E1.

Validação final desta rodada:

| Comando | Resultado |
|---|---|
| `gofmt -w internal/providers/live_player_test.go internal/providers/sushi.go internal/providers/sushi_test.go internal/providers/onlinecc.go internal/providers/player_candidates.go internal/providers/selenium_test.go internal/providers/browser_test.go internal/providers/search_intent.go internal/providers/catalog.go internal/providers/catalog_test.go internal/providers/blogger.go internal/providers/blogger_test.go internal/app/service_test.go` | Passou |
| `go test ./internal/providers -run '^TestBloggerRPC$' -count=1` | Passou; cobre payload Blogger vazio e `null` sem aceitar formatos inválidos |
| `go test ./... -count=1` | Passou em todos os pacotes |
| `cd frontend; npm exec -- tsc --noEmit` | Passou sem diagnósticos TypeScript |
| `cd frontend; npm test -- --run` | Passou: 23 testes |
| `git diff --check` | Passou; Git alertou apenas sobre normalização LF/CRLF em `CHANGELOG.md` e `README.md` |
| `go env CGO_ENABLED` | `0`; `go test -race ./...` não foi executado porque CGO está desabilitado |

## Boas práticas

- Parsers externos devem ter fixtures curtas via `httptest` e cobrir mudança de formato, timeout/cancelamento e erro HTTP relevante.
- Use IDs estáveis em testes de episódio; número visual e posição não são identidade.
- Testes live não devem conter credenciais nem tornar a suite padrão dependente de internet.
- Use `t.TempDir()` ou `ANIMECAOS_DATA_DIR` para não alterar dados reais.
- Descreva exatamente comandos e resultados; não apresente testes anteriores como se fossem desta revisão.

## Responsividade em janela compacta — 19/10/2026

A janela de desenvolvimento foi inspecionada em 900×600 px na tela Configurações. A correção removeu a largura de 145 px da sidebar e compactou o espaçamento entre ícone e rótulo até 1050 px; a captura confirmou que “Configurações” e os demais itens aparecem completos. Abaixo de 760 px permanece a navegação inferior. Não houve alteração de componentes nem de cobertura automatizada.

| Verificação | Resultado |
|---|---|
| Inspeção visual da janela `AnimeCaos-dev` em 900×600 | Rótulos da sidebar completos; painel de Configurações continuou rolável e os cartões de integração permaneceram lado a lado |
| `cd frontend; npm exec -- tsc --noEmit` | Passou sem diagnósticos TypeScript |
| `git diff --check` | Passou; Git avisou apenas que normalizará LF para CRLF nos arquivos alterados |
| Testes automatizados | Não executados nesta alteração de CSS |

## Integração visual e OAuth Discord — 20/10/2026

A tela de integrações agora exibe o símbolo local do Discord, um controle de Rich Presence com indicação Ativo/Desativado e instruções curtas para configurar o nome, ícone e asset `logo` no Developer Portal. Os cartões de Discord/AniList/MAL ajustam as colunas ao espaço disponível. A tela Contas explica que o Discord identifica o perfil; o histórico assistido é sincronizado apenas pelo AniList/MAL.

O OAuth Discord usa callback loopback, `state`, `iss`, PKCE S256 e gravação no cofre seguro. Fixtures validam o fluxo de sucesso e a recusa/cancelamento com retorno imediato. O teste de presença valida payload, anime/episódio, relógio MPV, pausa e retomada.

| Comando | Resultado |
|---|---|
| `go test ./internal/integrations ./internal/app ./internal/netx` | Passou |
| `go test ./...` | Passou em todos os pacotes |
| `cd frontend; npm exec -- tsc --noEmit` | Passou sem diagnósticos TypeScript |
| `cd frontend; npm test -- --run` | Passou: 27 testes |
| `go env CGO_ENABLED` | `0`; `go test -race ./...` não foi executado porque CGO está desabilitado |
| `git diff --check` | Passou; Git avisou sobre normalização LF/CRLF em arquivos modificados |

Não foi possível validar a autorização com uma conta real nem a presença no Discord Desktop nesta rodada. Para testar o fluxo externo, o Developer Portal precisa ter o cliente público habilitado e a URI `http://127.0.0.1:9744/` registrada. Para a imagem no perfil, configure o nome/ícone da aplicação e a arte com a chave `logo`. Até essa validação, o estado de conta real e a apresentação da arte permanecem pendentes.

## Refatoração de Configurações — 20/10/2026

A tela agora usa seções abertas em uma coluna, índice contextual, resumo de integrações e persistência automática. A fila de Configurações pertence ao `App`: aplica alterações imediatamente, aguarda 350 ms para agrupar edições, serializa chamadas Wails e mantém a escolha quando há falha. Manutenção tem feedback independente. Os testes DOM cobrem debounce/coalescência, ausência de gravação ao abrir, gravações em sequência, retry, navegação ao índice e Contas, ativação de switch pela barra de espaço e campos condicionais.

| Verificação | Resultado nesta rodada |
|---|---|
| Executado no diretório `frontend/`: `npm exec -- tsc --noEmit` | Passou sem diagnósticos TypeScript em 20/10/2026. |
| Executado no diretório `frontend/`: `npm test -- --run` | Passou: 30/30 testes DOM em 20/10/2026. |
| `git diff --check` na raiz | Passou sem erros de whitespace; o Git emitiu avisos de normalização LF/CRLF em arquivos já modificados na árvore de trabalho. |
| Inspeção visual Wails em 1440×900, 1280×720, 960×600, 760 px e largura móvel | Pendente. A tentativa de iniciar o helper Computer Use falhou ao criar os assets do kernel (`The system cannot find the path specified`); nenhuma ação foi feita na janela do app. O CSS responsivo e os testes DOM foram revisados. |

## Descoberta da página de Mangás — 20/10/2026

A entrada de Mangás agora segue a descoberta da Home: destaque manual com navegação, prateleiras de títulos populares, capítulos adicionados recentemente e obras em publicação, gêneros do catálogo MangaDex e retomada de leitura. A API MangaDex é a fonte dos metadados; o bloco “Em alta” mede atividade de publicação recente, não audiência. O catálogo MangaDex não fornece uma temporada de anime confiável para classificar mangás, então a tela não inventa essa relação.

| Comando/verificação | Resultado nesta rodada |
|---|---|
| `go test ./...` | Passou em todos os pacotes. |
| Executado em `frontend/`: `npm exec -- tsc --noEmit` | Passou sem diagnósticos TypeScript. |
| Executado em `frontend/`: `npm test -- --run` | Passou: 31 testes. |
| `go env CGO_ENABLED` | Retornou `0`; `go test -race ./...` não foi executado porque CGO está desabilitado. |
| `git diff --check` | Passou sem erros de whitespace; Git avisou que arquivos alterados com LF podem ser normalizados para CRLF. |
| Consulta live das novas prateleiras e inspeção visual na janela Wails | Pendentes. Os testes usam fixtures e DOM; não comprovam disponibilidade live nem acabamento visual em cada resolução. |

## Paridade visual entre Mangás e Home — 20/10/2026

A rota de Mangás passou a reutilizar o banner `spotlight`, os cabeçalhos `shelf-heading`, os trilhos `home-shelf`/`Rail`, os cartões de pôster para retomada e a largura de conteúdo da Home. A busca embutida no destaque foi removida; o cabeçalho contextual é o campo único para buscar mangás. O teste DOM confirma o banner compartilhado, uma única caixa de busca, cartão de retomada, descoberta por gênero e abertura do fluxo de capítulo.

| Comando/verificação | Resultado nesta rodada |
|---|---|
| Executado em `frontend/`: `npm exec -- tsc --noEmit` | Passou sem diagnósticos TypeScript. |
| Executado em `frontend/`: `npm test -- --run` | Passou: 31 testes. |
| `git diff --check` | Passou sem erros de whitespace; avisos de normalização LF/CRLF podem aparecer nos arquivos já modificados. |
| Inspeção visual Wails em janela | Pendente; a revisão desta correção comparou a estrutura JSX/CSS compartilhada e validou o contrato pelo DOM. |

## CTA das capas na Home — 20/10/2026

As capas de “Continuar assistindo”, “Em alta” e “Temporada atual” revelam “Ver anime” no hover e no foco de teclado. A sobreposição não é um controle separado: ativar o card preserva o destino e a ação já existentes. A animação da sobreposição é desligada com `prefers-reduced-motion`. Um teste DOM cobre as três prateleiras e a navegação de um card para a busca.

| Comando/verificação | Resultado nesta rodada |
|---|---|
| Executado em `frontend/`: `npm exec -- tsc --noEmit` | Passou sem diagnósticos TypeScript. |
| Executado em `frontend/`: `npm test -- --run` | Passou: 32 testes. |
| `git diff --check` | Passou sem erros de whitespace. Git avisou que arquivos já alterados na árvore de trabalho podem ser normalizados de LF para CRLF. |

## Prévia de sinopse nas capas de mangá — 20/10/2026

As capas das prateleiras de descoberta exibem um painel com título e sinopse após hover ou foco. A implementação usa o campo `description` já carregado pelo catálogo e não consulta `Preview` nem outro endpoint por card. Os textos auxiliares dos cabeçalhos das seções foram removidos; a ficha mantém o status junto ao título do card.

| Comando/verificação | Resultado nesta rodada |
|---|---|
| Executado em `frontend/`: `npm exec -- tsc --noEmit` | Passou sem diagnósticos TypeScript. |
| Executado em `frontend/`: `npm test -- --run` | Passou: 32 testes DOM; inclui painel, sinopse, associação `aria-describedby`, ausência de chamada por card e remoção dos subtítulos de seção. |
| `git diff --check` | Passou sem erros de whitespace; avisos de normalização LF/CRLF foram emitidos para arquivos já modificados na árvore. |

## Artes da mascote AnimeCaos — 20/10/2026

As artes v3 registram a personagem com cabelo vermelho longo, liso e repartido ao meio, saia preta lisa e contorno preto. A versão mini é superdeformed, com cabeça maior e corpo simplificado; a cópia de 256×256 px foi derivada dela. O diretório `poses/` contém seis vistas (frente, perfis, fisheye e costas) e uma pose adicional de piscada. O diretório `reactions/` contém dez expressões. A integração visual aos cards de categoria ainda não foi feita.

| Verificação | Resultado nesta rodada |
|---|---|
| Inspeção PowerShell com `System.Drawing.Bitmap` (`Width`, `Height`, alpha de `(0,0)` e pixel central) | Normal e mini v3: 1254×1254, alpha 0 no canto e 253 no centro. Miniatura: 256×256, alpha 0 no canto e 252 no centro. As sete poses e dez reações também têm alpha 0 no canto e conteúdo visível no centro. |
| Testes TypeScript e DOM | Não executados: esta rodada altera apenas PNGs e documentação, sem componentes ou comportamento. |
