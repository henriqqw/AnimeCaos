# Especificação — Release de desempenho

**Estado:** DES-1 a DES-15 implementados na `dev` em 06/12/2026, pelas PRs #18 a #23, e preparados para a v3.1.0. A fase 2 (DES-16 a DES-20) mexe só no empacotamento, que o CI não exercita, e depende de um ensaio com tag `-rc`. DES-16 foi implementado na `dev` em 06/12/2026 (PR #29) e ainda não passou pelo ensaio nem por uma VM sem WebView2; DES-17 a DES-20 continuam pendentes.

O objetivo é reduzir CPU, memória, disco e tamanho dos pacotes sem mudar o comportamento visível. Cada correção entra com um teste que falha antes dela. Os relatos que motivam esta release são três: um usuário Linux com a máquina inteira travando, o app pesado no Windows e o espaço em disco ocupado.

## Evidência

### Medições de 06/12/2026

| Medição | Valor | Como |
|---|---|---|
| Instalação Windows (`D:\AnimeCaos`, v3.0.6) | 1.441 MB: `bin\webview2` 672,5; `bin\firefox` 349,3; `mpv.exe` 110,4; `ffmpeg.exe` 100,5; `ffprobe.exe` 100,3; `AnimeCaos.exe` 80,3 | `Get-ChildItem` somando tamanhos |
| Restos de atualização | `%APPDATA%\AnimeCaos\updates` com 1.146,6 MB (ZIP da 3.0.6 com 639 MB e 7 cópias de 80 MB do helper, a mais antiga de outubro) e `D:\AnimeCaos.previous-20261206-014122` com 1.474 MB | idem |
| Cache de imagens | `%APPDATA%\AnimeCaos\images` com 204,7 MB em 541 arquivos | idem |
| Episódio tocando no MPV, interface sem uso (Windows, 12 núcleos) | renderer do WebView2 4,7% de um núcleo; processo Go 1,6%; MPV 8,3% e 392 MB | duas leituras de `TotalProcessorTime` com 60 s de intervalo |
| App ocioso na Home (Linux no WSLg, WebKitGTK 2.52.6, sem GPU) | CPU 1,5% de um núcleo; RSS 478 MB (`WebKitWebProcess` 226, processo do app 199, `WebKitNetworkProcess` 50) | `/proc` da árvore de processos, 2 × 60 s após 30 s de aquecimento |
| `frontend/dist` embutido | 62 MB (PNGs 49,9 MB, vídeo 12,3 MB) num executável de 79,0 MB | `du` sobre o build da `dev` `c653fb28` |

### Causas encontradas no código

Três auditorias, de frontend, backend e empacotamento, leram o código com referência de arquivo e linha. As causas abaixo explicam as medições.

1. **Eventos do player.** `time-pos` é observado no MPV (`internal/player/player.go`, lista de `observe_property`) e cada linha do IPC gera um evento (`Controller.read`), cerca de 24 por segundo, cada um com o anime e o episódio completos (`Service.onPlayer`). `App.tsx` guarda o evento no estado do componente raiz, sem `memo`, então a árvore inteira é renderizada de novo a cada evento, mesmo com a janela escondida na bandeja.
2. **Progresso de downloads e do atualizador.** O atualizador chama o progresso a cada leitura da rede (`internal/update/update.go`, `Download`). Downloads emitem a cada 300 ms e a cada bloco de progresso do ffmpeg (`internal/downloads/queue.go`). Cada evento também renderiza o App inteiro.
3. **Firefox headless.** A checagem de disponibilidade da busca roda até 6 workers, 2 por fonte (`internal/app/availability.go`). AnimesOnlineCC e SushiAnimes abrem GeckoDriver e um Firefox novo quando o HTML não traz o player (`internal/providers/onlinecc.go`, `sushi.go`, `selenium.go`). No prazo de 12 s, `exec.CommandContext` mata só o GeckoDriver e o Firefox fica rodando; no Unix não há grupo de processos (`internal/platform/process_unix.go`). Depois do Play, o próximo episódio é resolvido em segundo plano e o resultado é descartado (`Service.Play`), porque `Catalog.Resolve` não guarda cache.
4. **Atualizador.** O pacote baixado, a cópia do helper e a instalação anterior renomeada para `<alvo>.previous-<data>` nunca são apagados (`internal/update/update.go`, `internal/app/updater.go`).
5. **Imagens.** Pôsteres voltam como data URL em base64 pela IPC do Wails, copiados várias vezes no Go e guardados no estado do componente; o cache em disco não tem limite (`internal/app/images.go`).
6. **MPV.** Roda com `--no-config` e sem limites de cache, então valem os padrões de 150 MiB de leitura adiante e 50 MiB atrás, com decodificação só por software (`internal/player/player.go`).
7. **Linux.** `main.go` não passa opções Linux, e o Wails 2.16 força `HARDWARE_ACCELERATION_POLICY_NEVER` (contorno do [Wails #2977](https://github.com/wailsapp/wails/issues/2977)). O WebKitGTK pinta na CPU o `backdrop-filter` do cabeçalho fixo e as animações infinitas de carregamento.
8. **Pacote.** 36 dos 43 PNGs da mascote não tinham referência; o WebView2 fixo ocupa 672,5 MB; o Firefox só serve ao fallback renderizado de duas fontes; `ffmpeg` e `ffprobe` do Windows são builds estáticos com as mesmas bibliotecas.

## Requisitos

### Pacote e disco

- **DES-1 — Assets embutidos.** `frontend/public` só contém arquivos referenciados pela interface, cada imagem com até 256 KiB, o vídeo com até 3 MiB e o total com até 4 MiB. As artes-mestre ficam em `assets/`.
- **DES-2 — Restos do atualizador.** Dois minutos depois de abrir, bem depois dos três segundos em que o helper ainda pode restaurar a instalação anterior, o app apaga `<instalação>.previous-<data>` e `<instalação>.failed` quando contêm `AnimeCaos.exe` (no AppImage, quando começam com cabeçalho ELF), cópias do helper e downloads parciais parados há mais de uma hora e pacotes cuja versão não é mais nova que a atual. A limpeza fica no app, e não no helper, porque o helper é uma cópia da versão substituída: assim ela vale já na primeira atualização depois desta release e apaga os restos das anteriores.
- **DES-3 — Progresso do atualizador.** O download reporta progresso só quando o percentual inteiro muda (no máximo 101 chamadas), e o helper copia o AppImage por streaming, sem carregá-lo inteiro na memória.
- **DES-4 — Cache de imagens.** `images/` tem teto de 150 MB. Na mesma manutenção de DES-2, os arquivos usados há mais tempo são apagados até 120 MB, assim como gravações parciais paradas há mais de uma hora. Cada leitura do cache atualiza a data do arquivo, no máximo uma vez por dia.

### Processos e memória

- **DES-5 — Navegador headless.** No máximo uma sessão de GeckoDriver e Firefox por vez no app. Prazo, cancelamento e fim da sessão encerram a árvore inteira, Firefox incluído.
- **DES-6 — Sem trabalho descartado.** O Play não resolve o próximo episódio em segundo plano.
- **DES-7 — MPV.** Cache limitado a 64 MiB adiante e 16 MiB atrás, com `--hwdec=auto-safe`, que volta para software quando a decodificação por hardware não serve.
- **DES-8 — Checagem de disponibilidade.** A checagem lê a lista de episódios pelo cache do catálogo (30 minutos), pedindo só a fonte verificada, e abrir o título depois reaproveita essa leitura. O FFprobe mantém os limites padrão de leitura: um limite menor poderia esconder episódios cuja trilha de áudio aparece tarde no arquivo.

### CPU e responsividade

- **DES-9 — Eventos do player.** O backend emite o estado quando algo além da posição muda, no fim do arquivo, em erro, ou quando o segundo inteiro da posição muda.
- **DES-10 — Renderização isolada.** Eventos do player não renderizam o App inteiro: a barra do player lê o estado de um store próprio, e o App só reage quando a reprodução começa ou termina.
- **DES-11 — Progresso de downloads.** Emitido só quando o percentual inteiro muda, levando a velocidade mais recente; sem tamanho ou duração conhecidos, a cada 2 s.
- **DES-12 — Carregamento que termina.** Skeletons e indicadores de carregamento param quando a requisição falha.
- **DES-13 — Prateleiras.** `Rail` cria o `ResizeObserver` uma vez por montagem e não mede o layout a cada renderização do pai.
- **DES-14 — Linux sem efeitos caros.** No Linux, a interface não usa `backdrop-filter` nem o brilho animado dos skeletons. Ficam só os indicadores pequenos de carregamento.
- **DES-15 — Imagens na interface.** Voltar a uma tela não pede de novo as mesmas imagens, e o banner do destaque não é buscado outra vez a cada troca automática.

### Fase 2: depende de ensaio com tag

| Requisito | Ganho estimado | Pré-requisitos |
|---|---|---|
| **DES-16 — WebView2 Evergreen** com o bootstrapper da Microsoft como fallback | ZIP −308 MB (48%), disco −672 MB, e o mesmo em cada atualização | Ensaio `-rc`; instalação numa VM sem WebView2; tratar o perfil criado pela 155 fixa num Evergreen mais antigo; manter o encerramento do WebView2 empacotado no helper para quem atualiza a partir da 3.0.x. Reverte a decisão registrada em `docs/CODE_REVIEW.md` de não depender do Evergreen |
| **DES-17 — Firefox no Windows**: usar o chromedp com o Edge do sistema, que já é o fallback do código | ZIP −138 MB | Teste no CI Windows forçando o caminho chromedp; o Edge pode ser desinstalado na União Europeia |
| **DES-18 — ffmpeg e ffprobe compartilhados no Windows** | ZIP −38 MB, disco −100 MB | Ensaio `-rc`; `cmd/package` já copia `bin/*.dll` |
| **DES-19 — Compressão** do AppImage (zstd 19, blocos de 1 MiB) e do Inno (`ultra64`) | 1% a 8% por pacote | Ensaio `-rc` |
| **DES-20 — GPU no Linux** | menos CPU em máquinas com driver estável | Só com evidência de hardware real: o Wails 2.16 troca `OnDemand` e `Always` entre o Go e o C, e a GPU traz de volta janelas vazias em drivers NVIDIA com DMA-BUF |

#### DES-16 como implementado

O pacote Windows deixa de levar `bin/webview2`. O app não define mais `WebviewBrowserPath` e usa o WebView2 Evergreen do sistema; uma pasta `bin/webview2` que tenha sobrado ao lado do executável é ignorada. Os pré-requisitos da tabela foram tratados assim:

| Ponto | Como ficou |
|---|---|
| Máquina sem o runtime, pelo instalador | O setup consulta o valor `pv` das chaves que a Microsoft documenta (por máquina, na visão de 32 bits; e por usuário). Sem versão válida, extrai o bootstrapper Evergreen embutido no instalador e roda `MicrosoftEdgeWebview2Setup.exe /silent /install`. O setup roda sem elevação, então o runtime é instalado para o usuário. Se continuar ausente, avisa e termina a instalação mesmo assim. |
| Máquina sem o runtime, pelo ZIP portátil ou se o setup falhou | O Wails, com a estratégia `-webview2 download` explícita no `cmd/package`, pergunta antes de abrir a janela, baixa o bootstrapper atual da Microsoft e o executa. As mensagens desse diálogo estão em português. Não se usa a estratégia `embed` porque o bootstrapper que o Wails 2.16 embute é a versão 1.3.143.57, assinada com um certificado que venceu em dezembro de 2021. |
| Perfil criado pela 155 fixa aberto por um Evergreen mais antigo | Antes de abrir a janela, o app compara a versão em `EBWebView/Last Version` com a do runtime instalado. Se o perfil vier de uma versão mais nova, ele é renomeado e apagado, e o WebView2 cria outro. O perfil guarda só preferências da interface (barra lateral, cópia do tema, modo do leitor de mangá) e caches; os dados do app estão em `state.db`. A Microsoft não documenta abrir um perfil com um runtime mais antigo. |
| Atualização a partir da 3.x | O helper é uma cópia da versão substituída, então a troca para esta versão roda o helper da 3.1.x, que já espera e encerra o WebView2 empacotado. O código continua no helper atual e, sem `bin/webview2`, não espera nada. |
| `bin/webview2` de uma instalação antiga | O setup apaga a pasta (`[InstallDelete]`), porque o Inno não remove arquivos que saíram do pacote. A manutenção de dois minutos (DES-2) apaga a que sobrar, por exemplo depois de extrair o ZIP portátil sobre uma pasta antiga. |
| Internet | Máquinas sem o runtime precisam de conexão uma vez. O Windows 11 traz o runtime, e a Microsoft diz que a grande maioria das máquinas com Windows 10 também já o tem. |

Só o ensaio com tag `-rc` exercita o download do bootstrapper no workflow, a compilação do `windows.iss` e o smoke do instalador com o WebView2 do sistema. Uma VM Windows sem o runtime é o único lugar em que o bootstrapper do setup e o diálogo do Wails rodam de fato, porque os runners do GitHub podem já ter o runtime.

## Fora do escopo

- Dividir `App.tsx` em vários arquivos. A release isola só os pontos quentes; uma reorganização ampla não tem teste que a proteja e não muda o consumo por si.
- Virtualizar listas longas (episódios de séries muito longas, leitor de mangá). Fica para quando houver medição que a justifique.
- Trocar ou remover fontes de anime.

## Validação

Cada requisito tem um teste automatizado que falha antes da correção, exceto onde a tabela abaixo diz o contrário. As medições de antes e depois usam o mesmo método: o app aberto no WSLg com uma pasta de dados isolada (`ANIMECAOS_DATA_DIR`), amostra de CPU e RSS de toda a árvore de processos por `/proc`, e no Windows duas leituras de `TotalProcessorTime`.

| Requisito | Teste | Estado |
|---|---|---|
| DES-1 | `TestFrontendPublicShipsOnlyReferencedLightAssets` | Implementado (PR #18) |
| DES-2 | `TestRemoveUpdateLeftoversDeletesOnlyOwnBackupsAndOldPackages`, `TestRemoveUpdateLeftoversHandlesAppImageBackups` | Implementado (PR #20) |
| DES-3 | `TestDownloadReportsProgressOncePerPercent`, `TestUpdateHelperReplacesAppImage`, `TestUpdateHelperRejectsPackageThatIsNotAnAppImage` | Implementado (PR #20) |
| DES-4 | `TestPruneImageCacheRemovesLeastRecentlyUsedFirst`, `TestImageCacheHitRefreshesUseTime` | Implementado (PR #20) |
| DES-5 | `TestSeleniumDeadlineStopsTheWholeBrowserTree`, `TestBrowserSessionsRunOneAtATime` | Implementado (PR #21) |
| DES-6 | `TestPlayDoesNotResolveTheNextEpisodeInTheBackground` | Implementado (PR #21) |
| DES-7 | `TestMPVArgsBoundTheCacheAndPreferSafeHardwareDecoding` | Implementado (PR #21) |
| DES-8 | `TestSearchAvailabilityFillsTheDetailsCache` | Implementado (PR #21) |
| DES-9 | `TestPlayerPublishesPositionOncePerSecondAndEveryOtherChange` | Implementado (PR #22) |
| DES-10 | "atualiza só a barra do player quando muda a posição do vídeo" (`App.test.tsx`) | Implementado (PR #22) |
| DES-13 | "não mede de novo as prateleiras a cada tecla na busca do cabeçalho" (`App.test.tsx`) | Implementado (PR #22) |
| DES-11 | `TestDirectProgressPublishesOncePerPercent`, `TestHLSProgressPublishesOncePerPercentWithTheLatestSpeed` | Implementado (PR #23) |
| DES-12 | "troca o skeleton da Home pelo conteúdo vazio quando os destaques falham" e "encerra o carregamento do histórico quando a leitura falha" (`App.test.tsx`) | Implementado (PR #23) |
| DES-14 | `TestInitialReportsThePlatform` e "marca a plataforma para o CSS desligar efeitos caros no Linux" (`App.test.tsx`); as regras de CSS não são exercitadas pelo jsdom | Implementado (PR #23) |
| DES-15 | "não pede de novo as mesmas imagens ao voltar para a Home" (`App.test.tsx`) | Implementado (PR #23) |
| DES-16 | `TestWebViewOptionsIgnoreAFixedRuntimeNextToTheExecutable`, `TestDiscardsWebViewProfileLastOpenedByANewerRuntime`, `TestKeepsWebViewProfileForTheSameOrANewerRuntime`, `TestKeepsWebViewProfileWhileAFileInItIsOpen`, `TestWebViewMessagesTranslateEveryWailsDialog`, `TestRemoveUpdateLeftoversDeletesTheWebView2RuntimeOfOlderPackages`, `TestDistributionRejectsTheWebView2FixedVersion`, `TestWailsBuildKeepsTheEvergreenDownloadStrategy`, `TestPrepareInstallDirectoryWithoutBundledWebView`; o smoke Windows do workflow de release e a VM sem WebView2 ainda não rodaram | Implementado (PR #29); ensaio `-rc` e VM pendentes |
| DES-17 a DES-20 | Ensaio com tag | Fase 2 |
