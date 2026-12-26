# Revisão técnica — AnimeCaos

Revisão base de 20/10/2026; atualização em 21/10/2026 após as releases `v3.0.1`, `v3.0.2` e `v3.0.3`, e em 05/12/2026 para o login de contas da issue #4. O escopo inclui os pacotes Windows/Linux com Firefox/GeckoDriver, MPV/FFmpeg/FFprobe e WebView2, CI, instaladores, update e licenças. A revisão original recompilou ZIP, instalador e AppImage; o smoke local passou, mas o instalador não foi executado no perfil de desenvolvimento por já haver uma entrada com o mesmo AppId. Os resultados das releases estão em [Distribuição](DISTRIBUTION.md) e [Testes](TESTING.md). A árvore Python antiga está preservada em `../Legacy/`.

### [P1] Conexão local bloqueada impedia tocar e baixar — corrigido na `dev`, não publicado

- **Evidência:** em 26/12/2026, o usuário do relato abaixo enviou o erro do download: `dial tcp 127.0.0.1:54444: connectex: A connection attempt failed because the connected party did not properly respond`. O endereço é o do gateway do próprio app. O tempo esgotado, e não uma recusa, indica um programa descartando a conexão. Qual programa, não se sabe.
- **Impacto:** o MPV e o FFmpeg liam o vídeo só pelo gateway, então nenhuma fonte tocava nem baixava.
- **Correção:** `Gateway.Open` testa a conexão e entrega a própria fonte quando ela falha.
- **Limites:** com a conexão local bloqueada, as páginas do leitor de mangá, o retorno do login das contas e as fontes que usam o Firefox continuam dependendo de `127.0.0.1`. Um programa que bloqueie só o MPV ou o FFmpeg não é detectado.

### [P1] Episódio que não abre e download que falha — corrigido na v3.4.1

- **Evidência:** em 26/12/2026, um usuário relatou que o player fica em 0:00 (Horimiya, episódio 7) e que o download falha. No computador de desenvolvimento, o mesmo episódio abriu e baixou. Com a conexão limitada a 1 Mbps, a v3.4.0 passou por oito fontes em 85 s, uma a cada 10 s, e não tocou nenhuma.
- **Causa:** `monitorStartup` trocava de fonte após 10 s sem imagem, mesmo com vídeo chegando. O download usava só a primeira fonte, e o FFmpeg (`-xerror`) desiste no primeiro segmento que falha.
- **Correção:** a troca depende do vídeo recebido (`Gateway.Received`), o download passa para a próxima fonte e o gateway repete falhas passageiras.
- **Limites:** a causa na máquina do usuário não foi confirmada; faltam a versão do app e o texto de "Detalhes". O player continua em 0:00, sem aviso, enquanto espera ou troca de fonte. Trocar de fonte no download recomeça do zero.

### [P1] Atualização que falhava deixava o app fechado e se repetia a cada abertura — corrigido na v3.3.0; vale para as atualizações que partem dela

- **Evidência:** em 14/12/2026, um usuário relatou que o app "atualiza, mas não abre mais". O relatório de diagnóstico dessa máquina ainda não chegou, então a causa lá não está identificada. A leitura do código da v3.2.0 mostrou quatro defeitos no caminho de falha:
  1. Depois de qualquer erro, o helper só gravava `updater-error.log` e terminava. Nada era reaberto, e a abertura seguinte baixava e instalava a mesma versão de novo.
  2. A desfeita da troca usava o nome fixo `<pasta>.failed` e ignorava os erros das renomeações. Numa segunda falha antes da limpeza de dois minutos, a versão nova não podia ir para um nome que já existia, e a versão que não abre ficava instalada. `TestUpdateHelperRestoresThePreviousVersionAfterRepeatedFailures` falhou no código da v3.2.0: a segunda tentativa deixou `new-app` na pasta.
  3. Uma falha de `app.New` (banco ou pasta de dados) ia só para o stderr, que um app de janela não tem.
  4. Com conexão lenta, a splash fica até 30 min baixando, sem opção de seguir sem atualizar.
- **Correção:** para o item 1, o helper grava o erro em `updates/updater-error.log` e em `updates/update-status.json` e reabre a versão que ficou na pasta. Sem versão para reabrir, mostra uma caixa de erro. O app pausa por 6 h a instalação automática da versão que falhou e mostra o erro no aviso, com "Tentar de novo". Para o item 2, a versão que não abre vai para `.failed-<data>` (com `-2`, `-3`) e cada renomeação é conferida. No Windows, a renomeação é repetida por até 10 s com acesso negado ou arquivo em uso, e os processos na pasta são conferidos logo antes da troca. Para o item 3, a falha de abertura vai para `startup-error.log` e para uma caixa de erro, e o processo sai com código 1.
- **Limites:** o helper que roda é a cópia da versão instalada, então quem está na v3.2.0 passa pelo helper antigo na próxima atualização: sem reabertura, sem pausa e com o nome fixo. Nesse caso, uma versão nova que falha ao abrir mostra a caixa de erro e fica instalada. Os erros fatais que o Wails e o WebView2 escrevem pelo `log` padrão durante a criação da janela não chegam ao `startup-error.log`. O item 4 continua em aberto. Os testes simulam a troca em pastas temporárias; nada disso foi exercitado com um pacote real, nem num Windows com antivírus segurando a pasta.

### [P2] Testes do pacote `app` usavam o cofre de credenciais do computador — corrigido na `dev`

- **Evidência:** em 14/12/2026, a primeira execução de `TestWatchedEpisodeEntersTheLogOncePerDay` terminou episódios com os IDs reais de Frieren (AniList 154587, MAL 52991). `New` montava as contas com `securestore.System{}`, o cofre do sistema, que é do computador e não da pasta de dados do teste; na máquina de desenvolvimento ele tem contas AniList e MyAnimeList conectadas. Cada episódio assistido disparou `syncWatched`, e a sincronização tentou as duas contas seis vezes.
- **Impacto:** as seis tentativas falharam ao pedir o token, porque o banco do teste já estava fechado (`sql: database is closed`). Em `Accounts.Sync`, o token é pedido antes de qualquer requisição, então nada chegou ao AniList nem ao MyAnimeList. Com o banco ainda aberto, a sincronização usaria o token real e poderia acrescentar Frieren à lista de quem roda os testes.
- **Correção:** `New` monta as contas por `newAccounts`, e o `TestMain` do pacote `app` troca o construtor por um com cofre vazio. `TestServiceAccountsUseTheEmptyVault` falha se um serviço de teste vir uma conta conectada.
- **O mesmo caso com o AniSkip:** com o pulo de abertura, um teste que toca um episódio com ID do MyAnimeList passaria a consultar o aniskip.com, inclusive os testes do registro de episódios. O mesmo `TestMain` troca o cliente (`newAniSkip`) por um servidor local sem tempos, e `TestServiceAniSkipIsLocal` confere.
- **Limite:** esse teste só distingue numa máquina com contas conectadas; no CI o cofre já está vazio. Um `Service` criado em testes de outro pacote não passa por esse `TestMain`; hoje nenhum outro pacote cria.
- **Sincronização depois do fim do teste:** o `sql: database is closed` daquela execução vinha de sincronizações que ainda rodavam quando o teste fechava o banco. Desde 14/12/2026, as sincronizações começam por `goSync`, `Service.Close` espera as que estão em andamento e nenhuma começa depois dele; a que termina por causa do fechamento não mostra erro (`TestCloseWaitsForSyncsAndStartsNoneAfter`).

### [P2] Uma fonte lenta segurava a abertura do episódio — corrigido na `dev`

- **Evidência:** `Catalog.ResolveCandidates` esperava todas as fontes alternativas terminarem, mesmo com os streams da fonte escolhida já prontos. A busca de um nome alternativo parava na primeira fonte que respondia, e as outras não eram consultadas pelos próprios títulos. Depois disso, `Service.resolveCandidates` conferia os endereços um por um, com até 12 s cada.
- **Correção (26/12/2026):** cada fonte resolve na própria goroutine, pelos próprios títulos. Quando a fonte escolhida responde com o áudio pedido, as outras têm mais 6 s (`alternateGrace`) e são canceladas em seguida. A conferência dos endereços roda em até quatro ao mesmo tempo e mantém a ordem de preferência.
- **Cobertura:** `TestResolveCandidatesDoesNotWaitForASlowAlternate` e `TestResolveCandidatesSearchesEverySourceByItsOwnTitles`.

### [P3] Episódio visto até o fim reabria nos créditos — corrigido na `dev`

- **Evidência:** o histórico guardava a posição final do episódio, e "Continuar assistindo" abria no último segundo.
- **Correção (26/12/2026):** ao chegar ao fim do arquivo, a posição salva é 0. `TestEpisodePlayedToTheEndResumesFromTheStart` cobre o caso.

### [P3] Releitura marcada no AniList voltava para "lendo" na sincronização — corrigido na `dev`

- **Evidência:** uma entrada `REPEATING` do AniList com progresso menor recebia `status: CURRENT` na gravação, em episódios e capítulos.
- **Correção (26/12/2026):** `keepRepeating` mantém `REPEATING` enquanto o progresso sobe (`TestSyncMangaKeepsTheRereadingMark`). No último episódio ou capítulo a entrada passa a `COMPLETED`.
- **Limite:** não foi verificado como o AniList conta a releitura quando recebe `COMPLETED` pela API numa entrada `REPEATING`.

### [P3] Importar a lista repetia um anime salvo de uma fonte sem ID — corrigido na `dev`

- **Evidência:** um item de fonte salvo sem ID do AniList nem do MyAnimeList não era comparado por título e entrava de novo como `anilist:<id>`.
- **Correção (26/12/2026):** `tracking.Sync.ImportList` compara esses itens com `providers.SameTitle` e conta o caso como "já estava".

### [P3] Tempos errados do AniSkip pulam parte do episódio com "Pular sozinho" — em aberto

- **Evidência:** em 14/12/2026, três trechos que passaram pelo filtro de duração foram conferidos quadro a quadro nos arquivos da AnimeFire ([specs/skip-intro.md](specs/skip-intro.md#os-tempos-no-lugar-certo)). A abertura de Chainsaw Man ep. 1 (363,9 s a 453,9 s) cobre cenas do episódio com diálogo; o "encerramento" de Kaiju No. 8 ep. 1 (2,5 s a 92,5 s) é a cena inicial do episódio; a abertura de Frieren ep. 1 está cerca de 3 s atrasada.
- **Risco:** com "Pular sozinho", o app pula 90 s do episódio sem perguntar e mostra "Abertura pulada" ou "Encerramento pulado". Com "Avisar e pular com Tab", o padrão, o aviso aparece fora de lugar e nada muda sem a tecla. O AniSkip não informa quantos votos cada tempo tem, então o app não tem como descartar um tempo ruim.
- **Mitigação atual:** "Pular sozinho" não é o padrão, a dica da opção diz que alguns tempos estão errados, e voltar a um trecho já pulado mostra o aviso em vez de pular de novo.
- **Limite:** a amostra tem três trechos e não foi sorteada; não há taxa de erro medida.

### [P3] Verificação do `state.db` na release não enxerga gravações no WAL — coberto por teste

- **Evidência:** `deploy/go/verify-windows-install.ps1` e `deploy/go/verify-appimage.sh` calculam o hash só do `state.db`, com o app morto à força; o banco roda em WAL, então uma gravação da segunda abertura pode ficar no `state.db-wal` e passar sem mudar o hash.
- **Risco:** a checagem que protege os dados do usuário durante a atualização deixaria passar uma gravação nova na inicialização.
- **Cobertura:** `TestSecondLaunchOfTheSameVersionWritesNothing` abre o serviço duas vezes na mesma pasta e falha se a segunda abertura gravar qualquer registro (PR #43). Os scripts da release continuam sem olhar o WAL.

### [P3] Presença de seção e de mangá no Discord real — conferida pelo usuário; botão do site pendente

- **Evidência:** a presença da seção aberta, do mangá lido e o botão do site têm testes com um Discord simulado pelo IPC (PR #42). Em 07/12/2026 o usuário abriu o app de teste (dados isolados, Rich Presence ligado), conferiu a presença no Discord dele e a confirmou como correta; não ficou registrado quais estados ele percorreu.
- **Risco:** o `uploads.mangadex.org` manda User-Agents de navegador para um desafio anti-bot (`NETWORK_AND_PROVIDERS.md`); não se sabe se o proxy de imagens do Discord consegue baixar a capa do mangá. O Discord também pode recusar a atividade com botões; nesse caso ele derruba a presença sem aviso, e a mensagem passa a aparecer no Diagnóstico (`discordError`).
- **Conferência pendente:** app de teste com Rich Presence ligado — seção, leitura com capa e página, volta ao anime — e uma segunda conta olhando o perfil, porque o Discord não mostra a quem publica os próprios botões.

### [P3] Fila liberava o slot do download depois de publicar o estado final — corrigido na v3.2.0

- **Evidência:** o CI do merge da v3.1.1 na `main` ([run 47809157988](https://github.com/henriqqw/AnimeCaos/actions/runs/47809157988)) falhou no Windows em `TestRetryRequeuesTheSameItem`: ao ver "failed", o teste chamou `Retry` e recebeu "o download anterior ainda está terminando". O mesmo teste passou 300 vezes seguidas nesta máquina; dois testes que agem dentro do próprio evento falharam em todas as execuções.
- **Causa:** o worker gravava e publicava "falhou" ou "concluído" e só depois tirava o item de `active`. `Retry` e `Remove` recusam um item que ainda está em `active`, e `ClearFinished` o mantém na lista. O "concluído" ainda saía de dentro de `run`, antes da limpeza adiada do download.
- **Impacto:** um "Tentar de novo" ou "Remover da lista" nesse intervalo era recusado, e "Limpar finalizados" deixava o item na lista. O intervalo é curto demais para um clique; o efeito visto foi o CI vermelho na `main`. A v3.1.1 publicada tem a mesma corrida.
- **Correção:** `run` devolve o caminho do arquivo, e `finish` libera o slot e grava o estado final sob a mesma trava, depois da limpeza e antes de avisar a interface. Um item cancelado continua com o slot até o worker parar.
- **Validação:** `TestRetryWorksAsSoonAsTheFailureIsPublished` e `TestRemoveWorksAsSoonAsTheDownloadIsDone` falham antes e passam depois; `go test ./...` no Windows e `go test -race ./...` no WSL passaram (PR #40).
- **Limite:** o aviso à interface sai depois da trava, como nos demais eventos da fila. Um "Limpar finalizados" entre a gravação e o aviso faria o item reaparecer na tela até a próxima limpeza, sem voltar ao banco. Isso não foi observado.

### [P2] Pacote Windows levava 672 MB de WebView2 fixo — trocado pelo Evergreen na v3.3.0; VM sem o runtime pendente

- **Evidência:** em 06/12/2026, `bin\webview2` ocupava 672,5 MB da instalação de 1.441 MB e cerca de 308 MB do ZIP, e cada atualização baixava o runtime de novo. A cópia fixa (155.0.4283.62) não recebe correções de segurança sozinha: dependia de a pipeline trocar a versão a cada release. Processos desse runtime empacotado também eram a causa provável da troca de pasta que falhou até a v3.0.4.
- **Decisão revertida:** a entrada "Pacotes não incluíam todos os runtimes que o app usa" registrou a escolha de não depender do WebView2 Evergreen, para o app abrir offline em máquinas sem o runtime. O DES-16 da [especificação de desempenho](specs/performance.md) troca isso por pacotes menores e por um runtime que a Microsoft atualiza; máquinas sem o runtime passam a precisar de internet uma vez.
- **Correção:** `cmd/package` não copia o runtime e recusa `msedgewebview2.exe` no stage. O app não define `WebviewBrowserPath`, traduz os diálogos que o Wails mostra quando o runtime falta e descarta o perfil WebView2 quando `EBWebView/Last Version` é mais novo que o runtime instalado. O setup roda o bootstrapper da Microsoft com `/silent /install` quando o valor `pv` falta e apaga `bin/webview2` de instalações antigas; a manutenção de dois minutos apaga o que sobrar.
- **Riscos que continuam:** sem runtime e sem internet, o app não abre. O runtime pode ser removido ou ter as atualizações bloqueadas por política. Se o download do bootstrapper falhar dentro do app, o Wails mostra o texto do erro do Go, em inglês. O descarte do perfil depende do arquivo `Last Version`, que o Chromium grava mas a Microsoft não documenta; sem ele, o perfil fica como está.
- **Limite:** o ensaio `v3.3.0-rc1` (workflow `49473858332`, 15/12/2026) compilou o `windows.iss`, baixou o bootstrapper e passou no smoke do instalador, da atualização e da desinstalação com o WebView2 do sistema; a `v3.3.0` repetiu tudo no workflow `49475584156`. O runner já tem o runtime, então o bootstrapper do setup e o diálogo do Wails continuam sem rodar de fato. Isso só acontece numa VM Windows sem o runtime, ainda não testada.

### [P2] Fila de downloads marcava cancelado ao fechar o app e escondia o que estava baixando — corrigido na v3.1.1

- **Evidência:** a revisão de 06/12/2026 (`docs/specs/downloads.md`) baixou episódios reais e abriu a interface em todos os estados. Fechar o app durante um download deixava o item "Cancelado" com `context canceled`, embora a interface avisasse que seria interrompido. A gaveta listava do mais antigo para o mais novo, então o episódio recém-pedido ficava fora da vista. Um item que falhou em 99,9% mostrava 100%, e o erro aparecia como log cru do FFmpeg. Não havia como tentar de novo nem limpar a lista. O primeiro progresso do MP4 mostrava `+Inf MB/s`, e o HLS mostrava a velocidade como `23x`.
- **Impacto:** quem fechava o app com downloads ativos via itens cancelados sem ter cancelado. Downloads que falhavam só podiam ser refeitos pela página do anime, deixando o registro antigo na lista para sempre.
- **Correção:** `Close` distingue o fechamento do cancelamento; `Retry`, `Remove` e `ClearFinished` na fila, com ações nos cards; ordem por grupo; percentual truncado; mensagens traduzidas com "Detalhes"; velocidade em MB/s e tempo restante legível; temporários de downloads interrompidos apagados ao abrir; cada tela abre do topo.
- **Validação:** 9 testes Go e 7 de interface falharam antes e passam depois (PR #35); seis episódios reais e um fechamento no meio do download pela fila do app.
- **Limite:** "Tentar de novo" recomeça do zero. Escolha de formato e de qualidade, fonte alternativa no download, extensão pelo contêiner e o áudio baixado no card são propostas (P-1 a P-5) que dependem de decisão. A rolagem horizontal do mascote da Início na janela mínima, fora de downloads, segue aberta.

### [P1] Downloads HLS falhavam no fim com "I/O error" no Windows — corrigido na v3.1.1

- **Evidência:** em 06/12/2026, usuários relataram downloads parados em 99% com `FFmpeg: [in#0/hls @ …] Error during demuxing: I/O error … (exit status 0xfffffffb)`. Com o episódio 1 de "Tempal: Item no Chikara" (HLS fMP4 da CDN do AnimeFire, 237 segmentos), o FFmpeg 9.0.2 da instalação gravou pelo gateway os 1420 s do episódio e saiu com código −5 logo depois do último segmento. O arquivo decodificava até o fim.
- **Causa:** o gateway mandava a playlist reescrita sem `Content-Length`, e o `net/http` envia em blocos toda resposta acima de 2 KB. O FFmpeg 9.0.2 fecha a conexão no último bloco, a leitura seguinte devolve erro de E/S, e o demuxer devolve esse erro guardado no lugar do fim do arquivo. O `-xerror` da fila transforma o erro em falha, e a fila apaga o temporário completo.
- **Impacto:** no Windows, todo download HLS cuja playlist reescrita passa de 2 KB, o que inclui qualquer episódio, falhava no fim. O FFmpeg 9.0.2 vai no pacote Windows desde a v3.0.0; não foi apurado desde quando isso atinge os usuários. O AppImage usa o FFmpeg 6.1.1 do Ubuntu 24.04, que devolve fim de arquivo nessa leitura.
- **Correção:** o gateway declara `Content-Length` na playlist reescrita. O `-xerror` continua: sem ele, um erro no meio do download terminaria o arquivo antes da hora e a fila o publicaria como concluído.
- **Validação:** `TestGatewayDeclaresTheLengthOfRewrittenPlaylists` e `TestHLSDownloadThroughGatewayFinishes`, este com o FFmpeg 9.0.2, falham antes da correção e passam depois. Um episódio real da mesma fonte falhou pela fila do app com o gateway antigo e concluiu com a correção (PR #34). O workflow de release passa a rodar o teste de ponta a ponta com o FFmpeg empacotado, que passou na `v3.1.1-rc1` e na `v3.1.1` no Windows (FFmpeg 9.0.2) e no Linux (FFmpeg 6.1.1).
- **Limite:** o MPV também recebe as playlists pelo gateway, e o efeito da mudança no player não foi testado.

### [P1] MangaDex bloqueava o User-Agent com cara de navegador — corrigido na v3.1.0

- **Evidência:** em 06/12/2026, a tela de Mangás da v3.0.6 mostrava "Não foi possível carregar o catálogo de descoberta". Com `Mozilla/5.0 AnimeCaos/3.0`, o padrão do `netx`, a API do MangaDex e o host das capas respondiam 302 para `https://mangadex.org/edge/challenge`; o Go seguia o redirecionamento e recebia HTML no lugar do JSON (`invalid character '<'`). Sem User-Agent, a API responde 400.
- **Impacto:** na v3.0.6, descoberta, busca, categorias, capítulos, leitor e download de mangás paravam de funcionar.
- **Correção:** o serviço de mangá envia `AnimeCaos (+https://github.com/henriqqw/AnimeCaos)` na API, e as páginas levam o mesmo cabeçalho até o gateway do leitor e o CBZ. O padrão do `netx` continua igual para as fontes de anime, que raspam sites onde se espera um navegador.
- **Validação:** três testes com uma borda que imita a do MangaDex falham antes da correção e passam depois; `TestLiveMangaDex` passou contra o MangaDex real (PR #27).
- **Limite:** se outro host adotar a mesma regra, o sintoma é o mesmo: HTML no lugar de JSON, com a mensagem "formato inesperado da fonte".

### [P2] Interface repetia trabalho e mantinha animações sem fim — corrigido na v3.1.0

- **Evidência:** a auditoria do frontend de 06/12/2026 encontrou imagens pedidas de novo a cada montagem (`Image.tsx` sem cache; num teste, quatro pedidos da mesma capa ao voltar à Home), skeleton e indicador de carregamento eternos quando a Home ou o Histórico falhavam e `main.go` sem opções Linux, o que faz o Wails 2.16 forçar o WebKitGTK sem GPU (`HARDWARE_ACCELERATION_POLICY_NEVER`) com `backdrop-filter` no cabeçalho fixo e brilho animado em áreas grandes. O progresso de downloads era publicado a cada 300 ms e duas vezes por bloco do ffmpeg.
- **Correção:** cache de 96 imagens com requisição compartilhada, estado vazio nas falhas, `data-platform` com regras de CSS só para o Linux e progresso publicado por percentual inteiro.
- **Limite:** a GPU no Linux continua desligada (DES-20 da especificação de desempenho); as regras de CSS não são exercitadas pelo jsdom e não houve conferência visual no Linux.

### [P1] Cada quadro do MPV renderizava a interface inteira — corrigido na v3.1.0

- **Evidência:** em 06/12/2026, com um episódio tocando e a interface sem uso, o renderer do WebView2 usou 4,7% de um núcleo e o processo Go 1,6% numa amostra de 60 s. `Controller.read` publicava o estado a cada linha do IPC, e o MPV informa `time-pos` a cada quadro. O `App` guardava cada evento no estado raiz, sem `memo`; num teste, 30 eventos de posição causaram 60 medições de layout das prateleiras.
- **Impacto:** CPU constante durante toda a reprodução, também com a janela escondida, e maior no WebKitGTK sem GPU.
- **Correção:** `worthPublishing` publica o estado quando outro campo muda ou quando muda o segundo inteiro da posição; a `PlayerBar` lê o evento de um store próprio; `Rail` só mede o layout quando muda o número de cards.
- **Limite:** a redução de CPU não foi medida numa reprodução real depois da mudança; os testes contam publicações, renderizações e medições de layout.

### [P1] Firefox headless ficava rodando depois do prazo da consulta — corrigido na v3.1.0

- **Evidência:** `TestSeleniumDeadlineStopsTheWholeBrowserTree` usa o binário de teste como GeckoDriver falso, que inicia um processo filho no papel do Firefox e nunca responde. Com o código anterior, o filho sobreviveu ao prazo da sessão no Windows e no Linux (WSL). `exec.CommandContext` matava só o GeckoDriver; `close` tentava `kill -KILL` ou `taskkill /T` no PID que já tinha morrido, e no Unix não havia grupo de processos.
- **Impacto:** cada consulta que passava do prazo deixava um Firefox inteiro rodando. A checagem da busca rodava até seis consultas ao mesmo tempo, e AnimesOnlineCC e SushiAnimes recorrem ao navegador quando o HTML não traz o player; a memória se esgotava em poucas buscas.
- **Correção:** `platform.IsolateProcessTree` e `platform.KillProcessTree` (grupo de processos fora do Windows, `taskkill /T` no Windows), chamados pelo `cmd.Cancel` do GeckoDriver e por `close`. Um semáforo limita o app a um navegador por vez, e o Play deixou de resolver o próximo episódio em segundo plano.
- **Limite:** o teste usa um GeckoDriver falso; o Firefox real não foi exercitado nesta verificação. O caminho com Chromium (sem Firefox empacotado) já encerrava o navegador junto com o contexto.

### [P1] Atualizações deixavam 2,2 GB por versão no disco — corrigido na v3.1.0

- **Evidência:** em 06/12/2026, `D:\AnimeCaos.previous-20261206-014122` (1.474 MB), `%APPDATA%\AnimeCaos\updates` com o ZIP da 3.0.6 (639 MB) e sete cópias de 80 MB do helper, a mais antiga de outubro. `runHelper` renomeava a instalação para `.previous-<data>` e retornava sem apagá-la; nem o pacote nem a cópia do helper eram removidos.
- **Impacto:** cada atualização somava o tamanho da instalação mais o do pacote no disco do usuário, e o cache de imagens crescia sem limite.
- **Correção:** `StartMaintenance` roda dois minutos depois de abrir, depois da janela de rollback do helper, e apaga só o que reconhece como resto: nomes exatos do helper, pasta com `AnimeCaos.exe` ou arquivo ELF, arquivos parados há mais de uma hora em `updates/` e pacotes não mais novos que a versão atual. Uma simulação sobre os arquivos reais desta máquina listou exatamente os 2,6 GB de restos e preservou a instalação, um setup baixado pelo usuário e o log do helper.
- **Limite:** a v3.0.6 e as anteriores não têm a limpeza; os restos atuais somem na primeira inicialização da versão que a contém.

### [P2] Pacote embutia 59 MB de arte sem uso ou superdimensionada — corrigido na v3.1.0

- **Evidência:** em 06/12/2026, o `frontend/dist` tinha 62 MB e o executável Linux 79,0 MB. Só 7 dos 43 PNGs da mascote eram referenciados (um deles só pela prévia local em Three.js); os outros 36 somavam 39 MB. As artes usadas tinham entre 1254 e 1446 px no maior lado, para exibição entre 42 e 180 px, e o vídeo da splash tinha 1200 × 1558 px para exibição de até 520 px de altura.
- **Impacto:** download, instalação e cada atualização maiores nos três pacotes, e memória de decodificação de cerca de 6 MB por arte exibida.
- **Correção:** artes-mestre em `assets/` e só derivados usados em `frontend/public` (2,8 MB). O executável Linux caiu para 21,0 MB.
- **Prevenção:** `assets_budget_test.go` falha se um arquivo de `frontend/public` não for referenciado pela interface, se uma referência apontar para arquivo inexistente ou se imagem, vídeo ou total passarem do orçamento.

### [P1] Login AniList recusado com `unsupported_grant_type` — corrigido no código; login real pendente

- **Evidência:** a [issue #4](https://github.com/henriqqw/AnimeCaos/issues/4) mostrou o JSON `unsupported_grant_type`. O servidor OAuth do AniList devolve exatamente esse JSON; o do MAL usa outra dica. A URL do app tinha `redirect_uri` e `state`, que a documentação do fluxo implícito não lista e que outros clientes (izumi, AniSequel, AnymeX) relatam como causa do mesmo erro.
- **Correção:** a URL leva só `client_id` e `response_type=token`. A página do retorno local embute o `state` da tentativa no `POST /token`, que recusa requisições sem ele, e envia `frame-ancestors 'none'`.
- **Cobertura:** `TestAniListLoginOpensDocumentedImplicitGrantURL` e `TestAniListLoginAcceptsTokenOnlyFromItsOwnCallbackPage`. O teste AniList do Engine Android segue o mesmo contrato e entra na `android-mobile` na sincronização com a `dev`.
- **Limite:** o AniList não devolve `state`, então uma página que navegue a janela principal para `http://localhost:9742/#access_token=...` durante os dois minutos do login consegue entregar outro token. O nome da conta conectada aparece na tela Contas. O Redirect URL do cliente AniList (`http://localhost:9742`) foi conferido pelo mantenedor em 05/12/2026; o login com conta real não foi verificado.

Os riscos e achados do app Android ficam em `mobile/docs/CODE_REVIEW.md`, na branch `android-mobile`.

### [P2] Teste de fumaça do Firefox empacotado era cortado por um prazo escondido de 12 s — corrigido na v3.1.1

- **Evidência:** em 06/12/2026, `TestBundledFirefoxDynamicPlayerFixture` falhou na primeira tentativa do [workflow `47619420820`](https://github.com/henriqqw/AnimeCaos/actions/runs/47619420820) (tag `v3.1.0-rc2`), ao abrir a sessão Selenium, e na primeira tentativa do [workflow `47621661271`](https://github.com/henriqqw/AnimeCaos/actions/runs/47621661271) (tag `v3.1.0`), na navegação depois de a sessão abrir; as duas com `context deadline exceeded` perto de 14 s. Nas repetições, o teste levou 6,7 s e 6,2 s; nas três execuções de release anteriores, 6,1 s, 7,8 s e 8,3 s.
- **Causa:** `startSeleniumSession` aplicava 12 s por conta própria, além dos 12 s que `renderedPlayerURLs` dá ao navegador do app. No app, o prazo de fora começa antes e sempre vencia primeiro, então o de dentro não mudava nada. No teste de fumaça, que chama a sessão direto e dava 18 s, era ele que cortava a partida a frio do Firefox no runner Windows.
- **Correção:** a sessão herda o prazo de quem chama. O app continua com 12 s em `renderedPlayerURLs`; o teste de fumaça dá um minuto ao Firefox e registra no log o tempo ao lado do prazo do app.
- **Validação:** `TestSeleniumSessionKeepsTheCallerDeadline` falhava antes (prazo da sessão de 12 s, contra 1 h dado por quem chamou) e passa depois. `TestRenderedPlayerURLsStopsTheBrowserAtTheAppBudget` confere que o app para o navegador no prazo e falha quando o prazo é retirado de `renderedPlayerURLs`. O teste de fumaça passou nesta máquina com o Firefox 157.0.1 e o GeckoDriver 0.37.1 da instalação, em 3,9 s e 3,5 s (PR #33). No runner, a `v3.1.1-rc1` e a `v3.1.1` passaram na primeira tentativa, com o Firefox em 10,4 s e 6,4 s no Windows.
- **Limite:** no app, o prazo continua 12 s, e a primeira consulta com o Firefox numa máquina lenta pode estourá-lo. Isso não foi medido em máquina de usuário.

### [P2] Windows sem Authenticode quando não há certificado configurado — risco conhecido

- **Evidência:** o repositório não tem os secrets `WINDOWS_CERTIFICATE_PFX_BASE64` e `WINDOWS_CERTIFICATE_PASSWORD`. O workflow publica ZIP e instalador sem assinatura Authenticode nesse caso e inclui um aviso nas notas e nos arquivos da release.
- **Impacto:** o Windows pode mostrar aviso de editor desconhecido e a primeira execução pode exigir confirmação adicional. A assinatura Sigstore de `SHA256SUMS` autentica o manifesto, não fornece reputação Authenticode aos executáveis.
- **Mitigação:** o atualizador valida o SHA-256 do pacote e a release identifica explicitamente a falta de assinatura. Para retirar esse aviso, será necessário configurar um certificado Authenticode válido nos secrets do GitHub.

### [P1] Pacotes não incluíam todos os runtimes que o app usa — corrigido no stage

- **Evidência:** a configuração anterior podia depender de MPV/FFmpeg no `PATH`, Firefox/GeckoDriver do computador e do WebView2 Evergreen instalado. Isso fazia um app abrir em desenvolvimento e falhar em máquinas sem ferramentas externas.
- **Correção:** o empacotador agora exige MPV, FFmpeg/FFprobe, Firefox e GeckoDriver em `bin/`; Windows também carrega WebView2 Fixed Version junto ao app, selecionado por `WebviewBrowserPath`. O AppImage inclui Firefox, mídia e suas bibliotecas GTK/WebKitGTK selecionadas. O helper Windows configura ACL de leitura AppContainer uma vez no primeiro início para cobrir Windows 10 e ZIP portátil.
- **Validação:** o stage Windows passou no Firefox/GeckoDriver com iframe dinâmico e MPV com seek; Wails reconheceu WebView2 155.0.4283.62 dentro do stage. O AppImage final passou no Ubuntu 24.04/WSL: Firefox/GeckoDriver extraídos da imagem executaram a fixture Selenium, MPV fez decode/seek e o smoke abriu, atualizou e preservou o banco.
- **Limite:** a validação do AppImage precisa ser repetida numa VM/instalação Linux limpa. Os runtimes fixos exigem atualização e revalidação a cada release; workflows remotos e assinatura dos artefatos ainda dependem de credenciais e configuração.
- **Revisão em 06/12/2026:** a parte do WebView2 foi revertida pelo DES-16 na `dev`. O pacote Windows usa o runtime Evergreen do sistema, e o ACL do AppContainer saiu junto com o runtime empacotado; MPV, FFmpeg/FFprobe e Firefox/GeckoDriver continuam no pacote. Detalhes na entrada "Pacote Windows levava 672 MB de WebView2 fixo".

### [P1] linuxdeploy alterava os binários de Firefox e GeckoDriver — corrigido no empacotamento AppImage

- **Evidência:** a imagem extraída continha GeckoDriver estático com RPATH modificado; o executável de 0,37.1 retornava `SIGSEGV`, embora a cópia do stage funcionasse. `linuxdeploy` também reescrevia o launcher/binário Firefox durante a coleta.
- **Impacto:** a aplicação Linux não conseguiria iniciar scraping dinâmico apesar de carregar Firefox e GeckoDriver dentro do AppImage.
- **Correção:** o script guarda as cópias upstream, executa a coleta de dependências e licenças, restaura Firefox/GeckoDriver sem alterações, verifica os bytes e empacota o AppDir com o `appimagetool` incluído na ferramenta, sem uma segunda varredura.
- **Cobertura:** `verify-appimage.sh` extrai e testa Firefox/GeckoDriver do próprio artefato, executa iframe JavaScript e MPV, abre o app, aplica update e confirma que `state.db` mantém o hash.
- **Limite:** a verificação ocorreu em Ubuntu 24.04/WSL; a VM limpa ainda precisa ser testada.

### [P2] WebView do AppImage não reproduz áudio nem vídeo — limitação conhecida

- **Evidência:** o AppImage não inclui plugins GStreamer e o `libgstreamer` incluído não consulta os plugins do sistema. No WebKit do AppImage, `canPlayType` responde vazio para WebM, VP8, VP9 e H.264; criar um `<video>` com fonte derruba o `WebKitWebProcess`.
- **Impacto:** a interface atual não depende disso: episódios abrem no MPV e a splash usa a pose estática. Um `<video>`, `<audio>` ou Web Audio novo na interface voltaria a deixar a janela vazia no Linux.
- **Mitigação:** qualquer mídia nova no WebView precisa verificar `canPlayType` antes de criar o elemento, ou o empacotamento precisa incluir e validar os plugins GStreamer necessários.

### [P2] AnimesFHD: legenda externa e partes de temporada sem representação no domínio — limitação conhecida

- **Evidência:** a API declara `subtitle_url` em fontes `s4`, mas `domain.Stream` não tem campo de legenda e o MPV não recebe `--sub-file`. A API também divide temporadas em partes (`part`), que podem reiniciar a numeração; `domain.Episode` só tem temporada e número.
- **Impacto:** fontes legendadas cujo `subtitle_url` entrega arquivo de legenda são descartadas, e uma versão cujos números colidem com outra parte some da lista. O adaptador falha fechado em vez de tocar sem legenda ou misturar episódios.
- **Mitigação:** levar legenda externa até o player (campo em `domain.Stream`, gateway e MPV) e representar partes no domínio, se esses casos aparecerem com frequência no catálogo.

### [P3] Quadrado preto no canto superior esquerdo da janela no Xvfb — causa não identificada

- **Evidência:** nas execuções com a correção no Xvfb sem gerenciador de janelas, um retângulo preto de 51×59 px cobre o início da wordmark no canto da janela. Ele aparece com tema claro ou escuro, com a splash em outra cor e com `WEBKIT_DISABLE_COMPOSITING_MODE=1`; não é uma janela X separada. Não aparecia no rc3 porque a página nem chegava a ser pintada.
- **Pendente:** conferir se ocorre num desktop real (captura do usuário Linux) antes de investigar WebKit ou GTK.

## Achados corrigidos nesta etapa

### [P2] App na bandeja não recebia atualização — corrigido na v3.1.0

- **Evidência:** em 06/12/2026, o processo `D:\AnimeCaos\AnimeCaos.exe` da v3.0.5 rodava desde 04/12, depois da publicação da v3.0.6. `OnBeforeClose` esconde a janela quando há bandeja, `OnSecondInstanceLaunch` só recarrega a interface com a splash e `StartStartupAutoUpdate` rodava apenas no `OnStartup`.
- **Impacto:** quem fecha pelo X e reabre pelo atalho ou pela bandeja continuava na versão antiga até sair pela bandeja ou reiniciar o Windows, e a splash repetida parecia uma inicialização.
- **Correção:** `StartReopenAutoUpdate` repete a checagem ao reabrir, com uma execução por vez e intervalo de uma hora depois de uma checagem sem versão nova. Pelo atalho, a splash instala como na inicialização. Pela bandeja, ou com player aberto ou download em andamento, a interface só anuncia a versão e, no Windows, oferece “Reiniciar e atualizar”.
- **Limite:** a v3.0.6 e as anteriores não têm a correção. Quem estiver numa delas com o app na bandeja só recebe a próxima versão depois de usar “Reiniciar” na bandeja ou sair e abrir de novo. O botão de reinício só aparece no Windows, porque o helper relança `os.Executable()`, que no AppImage aponta para dentro de uma montagem que termina com o processo.

### [P2] Release dependia da cota anônima da API do GitHub — corrigido na v3.1.0

- **Evidência:** na primeira tentativa do [workflow `47605523915`](https://github.com/henriqqw/AnimeCaos/actions/runs/47605523915) (tag `v3.0.6`), o job Linux parou às 03:57 UTC em `download-browser-runtime-linux.sh` com `curl: (22) The requested URL returned error: 403`. O script consulta `api.github.com` para conferir o digest fixado do GeckoDriver, e a consulta era anônima. A cota anônima é de 60 pedidos por hora por IP, e os runners hospedados dividem IPs. A `v3.0.6-rc5`, no mesmo commit, tinha passado. O `download-browser-runtime.ps1` do Windows faz a mesma consulta.
- **Impacto:** a release podia falhar sem defeito no código. Como a tag não pode ser reaproveitada, a saída é repetir os jobs que falharam.
- **Correção:** os dois scripts enviam o `GITHUB_TOKEN` do job quando ele existe, e o `release.yml` o passa aos dois passos; com ele, vale a cota do repositório. Fora do CI a consulta continua anônima. O `curl` do Linux ganhou `--retry 3`, como os demais downloads do script.
- **Validação:** sem token, a consulta dos dois scripts devolve o digest fixado; com um token inválido, a API responde 401, o que mostra que o cabeçalho é enviado. No workflow de release, a consulta com o token do job passou nos jobs Windows e Linux dos ensaios `v3.1.0-rc1` e `v3.1.0-rc2` e da publicação da `v3.1.0`.
- **v3.0.6:** publicada pela segunda tentativa do mesmo workflow (`gh run rerun --failed`), que repetiu só o job Linux e a publicação, no commit da tag.

### [P2] Revisão pré-release da v3.0.6 — corrigido antes da tag

- **Escopo:** o código que muda desde a v3.0.5 (AnimesFHD, contas, core por plataforma, AppImage, splash e pipeline de release), revisado em três frentes paralelas, além de `go vet`, `go test`, race e testes de frontend em toda a base.
- **Corrigido, cada item com teste que falhava antes da correção:** no AnimesFHD, 404 de versão secundária derrubando a obra, áudio alternativo de outra temporada no `Resolve`, conferência de legenda que falhava aberta e versão sem temporada apagando a da página. Nas contas, página do Discord anunciando sucesso em login com falha, recusa travando o login por dois minutos, retorno local sem validar `Host`, token salvo sem perfil, limpeza do segredo do MyAnimeList bloqueando o login e `Open` nulo causando panic. Na splash, falta de limite para vídeo travado.
- **Release:** as notas repetiam seções antigas (uma afirmava que o login do MyAnimeList falha sem segredo), não tinham a v3.0.6 e seriam geradas a partir da rc4; os padrões de versão estavam entre 3.0.2 e 3.0.5. Corrigido com `docs/release-notes/`, `--notes-start-tag` na última release final, `--latest` e o teste `TestVersionDefaultsMatchWailsJSON`.
- **Mantido por decisão de design:** quando a animação da splash falha duas vezes, a wordmark continua escondida e a splash mostra "Tentar novamente". Mascote e wordmark entram juntas, e o teste "não revela a logo se a animação falhar" documenta isso.
- **Fora desta versão:** o smoke do AppImage amostra os processos uma única vez aos 14 s, e um início lento ou a troca de PID nesse instante pode reprovar a release por engano. Uma mudança no smoke só se valida no workflow de release, por isso fica para um ensaio dedicado.

### [P2] Commits desktop na branch do Android e tags `v3.0.6-rc1`/`rc2` sem release — corrigido no fluxo

- **Evidência:** os commits da 3.0.6 foram feitos na `codex/android-mobile`, branch em que o checkout compartilhado estava desde 23/10/2026. O CI só rodava em push para a `main`, então nada foi testado antes das tags. O workflow da `v3.0.6-rc1` (`13f612e`) falhou em `go test` com `no required module provides package github.com/henriqqw/animecaos/internal/catalogsearch`: o `b2f1d6a` passou a importar o pacote, que só entrou no `317471b`. O da `v3.0.6-rc2` (`317471b`) falhou no empacotamento com `Tag 3.0.6-rc2 diverge de wails.json (3.0.5)`; o bump veio no `338569f` (rc3).
- **Impacto:** as duas tags continuam no GitHub, mas não geram release e não devem ser reaproveitadas. Commits intermediários sem build também atrapalham `git bisect`.
- **Correção:** três branches com papéis fixos e regras em `CONTRIBUTING.md`, `AGENTS.md` e `CLAUDE.md`, incluindo worktree por tarefa. O CI passou a rodar em push para `main`, `dev` e `android-mobile`, e o roteiro de release manda atualizar `wails.json` antes de criar a tag.
- **Limite:** não há rulesets no GitHub; um push direto continua possível e a separação depende do processo descrito.

### [P1] AppImage Linux abria janela vazia — corrigido na splash e no empacotamento

- **Evidência:** usuário do Linux Mint enviou captura da janela preta e o log `GStreamer element appsink not found`, `autoaudiosink not found` e `g_signal_connect_data: assertion 'G_TYPE_CHECK_INSTANCE (instance)' failed` no `WebKitWebProcess`. O mesmo log e a janela vazia foram reproduzidos no WSL Ubuntu 26.04 com o AppImage v3.0.6-rc3, inclusive com plugins GStreamer instalados no sistema. O kernel registrou `WebKitWebProcess: potentially unexpected fatal signal 6`.
- **Causa:** o AppImage leva as bibliotecas do GStreamer, mas nenhum plugin. O `libgstreamer` incluído se localiza por `dladdr()` e só procura plugins em `$APPDIR/usr/lib/gstreamer-1.0` (`GST_DEBUG=GST_REGISTRY:5`: 0 plugins). O único `<video>` da interface, o mascote da splash, fazia o WebKit montar um pipeline com elementos nulos e o processo abortava antes de pintar. No MiniBrowser do próprio AppImage, uma página simples manteve o processo ativo; uma página só com `avatar_loop.webm` o derrubou.
- **Defeito associado:** o `sed` do diretório dos auxiliares WebKit rodava antes de o `linuxdeploy` copiar `libwebkit2gtk-4.1.so.0` para o AppDir. A biblioteca publicada ainda apontava para `/usr/lib/x86_64-linux-gnu/webkit2gtk-4.1`; sem esse diretório no sistema, o app encerrava com `Failed to spawn … WebKitNetworkProcess` e `SIGTRAP`.
- **Correção:** a splash consulta `canPlayType('video/webm; codecs="vp9"')` antes de criar o vídeo e usa a pose estática quando a resposta é vazia; após a segunda falha de carga, o vídeo deixa de segurar a splash. O build aplica o patch depois do `linuxdeploy`, troca só o prefixo `/usr` por `././` e falha se o tamanho do arquivo mudar. `verify-appimage.sh` passou a exigir um `WebKitWebProcess` ativo, executado de dentro do AppImage, 14 s após a abertura. O rc3 também adicionara `GDK_BACKEND=x11` (já definida pelo hook do linuxdeploy-plugin-gtk) e `WEBKIT_DISABLE_COMPOSITING_MODE=1` (sem evidência); ambas foram removidas.
- **Validação:** testes da splash e a checagem nova do smoke falharam antes das correções e passaram depois. O binário de `HEAD` com a correção, montado no AppDir do rc3 com o patch do build, renderizou a Home nas variantes com sistema completo, sem plugins GStreamer e sem WebKit do sistema. Detalhes em [Testes](TESTING.md).
- **Limite:** ainda não houve teste em Linux Mint real nem em sessão com GPU física ou Wayland; o AppImage do CI com as correções precisa ser conferido nesses ambientes.

### [P2] FFprobe abria console durante busca e validação de reprodução — corrigido no código; release pendente

- **Evidência:** `internal/media/probe.go` iniciava FFprobe sem `CREATE_NO_WINDOW`. `media.Inspect` é chamado pelo preflight em `internal/app/availability.go` e pela resolução de stream em `internal/app/service.go`; o usuário confirmou que a janela mostrava `ffprobe.exe`.
- **Impacto:** uma janela CMD aparecia brevemente durante a Home e ao validar episódios.
- **Correção:** `media.Inspect` agora aplica `platform.HideConsole`. Os demais subprocessos do app também foram auditados e padronizados para essa configuração, preservando as janelas gráficas intencionais.
- **Cobertura/limite:** `go test ./...` passou no Windows amd64. A configuração oculta o console no processo; a correção só chega às instalações existentes após uma próxima release.

### [P1] Janela de vídeo do MPV podia iniciar oculta no Windows — correção publicada na v3.0.1; validação visual pendente

- **Evidência:** `internal/player/player.go` iniciava o MPV com `platform.Hide`. No Windows, esse helper define `HideWindow`, que configura a primeira janela gráfica do processo para `SW_HIDE`; o player ainda pode decodificar áudio e responder pelo IPC sem exibir o vídeo.
- **Impacto:** a interface do AnimeCaos continua mostrando o episódio e o progresso, mas o usuário só ouve o áudio e não vê a janela separada do MPV.
- **Correção:** o player agora usa `HideConsole`, que mantém `CREATE_NO_WINDOW` para não abrir console e não altera o estado inicial das janelas gráficas. O MPV/DLLs já são incluídos pelos pacotes de distribuição.
- **Limite:** a release `v3.0.1` publicou a correção e os testes automatizados passaram. O teste MPV automatizado usa saída nula, então a janela ainda precisa de validação manual numa execução Windows empacotada. A atualização de uma instalação real `v3.0.0` para `v3.0.1` também não foi observada ponta a ponta.

### [P1] O atualizador podia deixar a interface do AnimeCaos oculta no Windows — corrigido na v3.0.2

- **Evidência:** o helper de update e o relançamento após “Reiniciar” iniciavam o executável Wails com `platform.Hide`, que ativa `STARTF_USESHOWWINDOW/SW_HIDE`. A instância podia permanecer ativa sem apresentar sua janela.
- **Correção:** ambos usam `platform.HideConsole`, que evita uma janela de console sem passar estado oculto ao processo gráfico. Um teste Windows confirma esses atributos de inicialização.
- **Limite:** o teste de atributos não substitui a inspeção visual de uma instalação empacotada. Usuários que ficaram com uma instância oculta precisam encerrá-la e instalar manualmente a v3.0.2 uma vez, pois o helper da v3.0.1 é o código que executa o primeiro relançamento.

### [P1] Auto-update não substituía a pasta instalada no Windows — correção do diretório de trabalho publicada na v3.0.3

- **Evidência:** `updater-error.log` da instalação local registrou falha ao renomear `D:\AnimeCaosApp` por estar em uso; o manifesto permaneceu em `3.0.0` apesar do ZIP `3.0.2` baixado. `Apply` iniciava o helper sem definir `Cmd.Dir`, herdando o diretório atual da própria instalação. A splash só confirmava que o helper iniciou, não que a substituição terminou.
- **Impacto:** a instalação antiga continuava sendo aberta; por isso o usuário não recebia a janela do MPV, cuja correção já estava na `3.0.1`.
- **Correção:** o helper passa a usar a pasta pai do alvo como diretório atual. O stage também é removido quando a extração ou substituição falha.
- **Cobertura/limite:** testes Go e o smoke da release cobriam o helper fora da pasta instalada, mas não o encerramento do WebView2 no fluxo real. A investigação atual confirmou um segundo bloqueio, detalhado abaixo. O caso `3.0.0` permanece como registro histórico da primeira falha.

### [P1] Processos WebView2 podiam bloquear a troca da instalação Windows — corrigido na v3.0.5

- **Evidência:** em 21/10/2026 às 21:09:28, `updater-error.log` registrou `rename D:\AnimeCaosDesktop ...: The process cannot access the file because it is being used by another process`. O ZIP local `AnimeCaos-3.0.4-windows-amd64.zip` tem SHA-256 `059b436d5652639cfea325cdb41443e350a40acd485bde109eb6e301f69e9812`, igual ao asset publicado e ao hash registrado em `verified_updates`. O manifesto da instalação continuou em `3.0.3`. O log não registra qual PID mantinha a pasta aberta.
- **Causa provável:** o helper esperava apenas o processo principal do AnimeCaos. O smoke Windows encerrava também `msedgewebview2.exe` antes de tentar a troca, então não exercitava processos residuais do runtime no fluxo automático. A [documentação da Microsoft sobre processos WebView2](https://learn.microsoft.com/en-us/microsoft-edge/webview2/concepts/process-related-events) confirma o grupo de processos e a liberação de recursos após a saída do browser principal; ainda assim, não foi possível identificar retrospectivamente o PID desta tentativa.
- **Correção:** o helper espera processos executando a partir da instalação e, após uma tolerância de três segundos, encerra somente `msedgewebview2.exe` da pasta `bin/webview2` empacotada. Se a espera atingir o limite, o log lista nome e PID dos processos detectados dentro da instalação.
- **Cobertura/limite:** testes Windows simulam um processo executável dentro da instalação e verificam que o helper espera ou encerra o WebView2 empacotado. A migração desta instalação de `3.0.3` para `3.0.5` ainda exige executar o setup manualmente uma vez, pois o helper `3.0.3` não contém essa correção.
- **Depois do DES-16:** os pacotes da `dev` não levam `bin/webview2`, e o WebView2 do sistema roda de fora da instalação. A atualização a partir da 3.1.x usa o helper da 3.1.x, que tem esta correção. O código continua no helper atual e, sem a pasta, não espera nada (`TestPrepareInstallDirectoryWithoutBundledWebView`). O smoke Windows passou a trocar a pasta com o WebView2 do sistema ainda fechando.

### [P2] Encerramento curto podia marcar episódio como assistido na sincronização — corrigido

- **Evidência:** `internal/player/player.go` definia `Watched` depois de 30 s de processo ativo, sem considerar duração ou posição do vídeo. `syncWatched` então gravava o número inteiro do episódio no AniList/MAL.
- **Impacto:** fechar um episódio logo no início podia avançar a lista externa como se ele tivesse sido assistido.
- **Correção:** só EOF natural ou posição de pelo menos 80% de duração conhecida produz estado `Watched`; sem duração, parar manualmente não sincroniza.
- **Cobertura:** `TestEpisodeWatchedRequiresEOFOrEightyPercent`, `TestSyncUpdatesMALListAtWatchThreshold`, `TestSyncMarksAniListCompleteOnlyAtFinalEpisode` e teste DOM das ações AniList/MAL.
- **Limite:** autenticação e escrita em conta externa real não foram feitas nesta execução.

### [P1] Leitor de mangá podia ficar sem resposta quando a fonte de páginas falhava — corrigido

- **Evidência:** a busca MangaDex vazia era disparada ao abrir a página; falha em `Pages` deixava o leitor sem um estado final visível, sem retry e sem navegação de capítulo. A interface não oferecia modo de página única, RTL/LTR ou indicação do grupo de tradução.
- **Impacto:** a pesquisa podia aparecer vazia sem ação do usuário e um erro de atribuição MangaDex@Home parecia uma tela eternamente carregando, impedindo iniciar/retomar a leitura.
- **Correção:** busca passou a ser sob demanda; o leitor mostra erro recuperável e pede nova atribuição ao repetir, valida listas `data`/`data-saver`, persiste progresso com debounce e oferece modos/controles de leitura e navegação de capítulo. O parser conserva crédito de grupos quando presente no feed.
- **Cobertura:** fluxo DOM de busca → capítulo → página, erro/retry, fixture de grupo e página apenas `data-saver`; live MangaDex de One Piece leu/baixou 53 páginas para CBZ.
- **Limite:** não houve inspeção gráfica da janela Wails nesta execução; a superfície de automação de tela não iniciou. Retomada de capítulo CBZ segue coberta apenas pelo contrato existente, não por jornada visual manual.

### [P1] Janela iniciava fora da tela após minimizar — corrigido

- **Evidência:** a janela Wails permanecia com processo responsivo e título `AnimeCaos`, mas seu retângulo era `-32000,-32000`, coordenada de janela minimizada no Windows. O `OnBeforeClose` persistia essa posição e o próximo início reaplicava como posição normal; por isso havia miniatura na barra, mas nenhuma janela visível.
- **Impacto:** o usuário não conseguia reabrir o app clicando no ícone da barra de tarefas, apesar de o processo continuar ativo.
- **Correção:** a restauração enumera as áreas úteis de todos os monitores e reaplica uma posição apenas quando uma parte utilizável da barra de título está visível. Caso contrário, centraliza. O fechamento pelo X oculta na bandeja; o menu oferece abrir, minimizar, ocultar e sair. O app não grava geometria enquanto minimizado ou fora dos monitores.
- **Limite:** a bandeja está implementada nesta etapa apenas no Windows; Linux e macOS mantêm o ciclo de janela nativo.

### [P1] Alias genérico escondia adaptação reproduzível no catálogo — corrigido

- **Evidência:** a busca live `hunter` recebia da Otakulogia o título principal `HUNTER × HUNTER (2011)` e o alias `Hunter x Hunter`. A correspondência agregava o título principal da versão 2011 e o alias da versão 1999, marcava o ID como ambíguo e depois rejeitava o resultado. O histórico local registra reprodução da Otakulogia até 495 s; na validação desta correção, os streams do E1 passaram pela validação HTTP.
- **Impacto:** a busca podia mostrar só a adaptação de 1999, embora a versão de 2011 ainda tivesse E1 reproduzível.
- **Correção:** o título principal do provedor agora é comparado primeiro; aliases só entram quando esse título não resolve a identidade. A consulta live passou a retornar 1999 e 2011 em cards separados; fixture protege contra misturar os remakes.
- **Limite:** a consulta atual identificou a qualidade dos dois E1 como desconhecida; não houve MPV nesta revalidação.

### [P1] Busca por idioma não encontrava a mesma obra nem deduplicava provedores — corrigido

- **Evidência:** `internal/providers/catalog.go` fazia busca textual igual nas fontes e `SameTitle` só comparava títulos normalizados. O modelo AniList anterior não incluía `title.native` nem `synonyms`. A API AnimeFire retorna o mesmo ID para “Kimetsu no Yaiba” e “Demon Slayer”, mas não para a consulta japonesa `鬼滅の刃`.
- **Impacto:** título em outro idioma resultava em catálogo vazio ou duplicado; pesquisa na home não podia manter identidade canônica.
- **Correção:** metadados agora incluem título nativo e sinônimos; a busca consulta um conjunto limitado de aliases, associa ID canônico somente por igualdade não ambígua e agrupa resultados equivalentes em variantes internas. Se o título regional não estiver indexado na AniList, a busca resolve nomes alternativos encontrados no primeiro resultado do catálogo e repete a consulta expandida. Similaridade textual só ordena e remove resultados muito fracos quando há referência canônica; nunca funde identidades.
- **Cobertura:** fixtures verificam expansão japonesa, deduplicação entre fontes, ambiguidade e ordenação fuzzy sem fusão.

### [P1] Clique em destaque da home pulava a escolha de resultados — corrigido

- **Evidência:** `frontend/src/App.tsx` navegava diretamente da home para detalhes usando o item do AniList, sem verificar disponibilidade de episódios nas fontes.
- **Impacto:** o detalhe podia abrir sem opções reproduzíveis e ignorava diferenças de título/temporada das fontes.
- **Correção:** clique em destaque ou card da home abre a busca preselecionada; a busca usa o ID canônico do card, expande aliases e mostra as opções disponíveis antes dos detalhes.
- **Cobertura:** teste React verifica a chamada de busca com o título escolhido e ID preferido.

### [P1] Fonte secundária inventava temporada com base na ordem da lista — corrigido

- **Evidência:** `internal/providers/onlinecc.go` atribuía `season + 1` ao índice de cada `ul.episodios`, mesmo sem nome/numero explícito.
- **Impacto:** agrupamento incorreto ou aparente temporada em especiais e alterações na ordem HTML.
- **Correção:** extrai número do cabeçalho `.se-q .se-t`; sem número explícito, grava temporada `0` (indisponível). O número de episódio vem do marcador do item ou do título; não usa o índice do item como substituto. A tela agora mostra “Sem temporada informada” e não renderiza números zero como valores reais.
- **Cobertura:** fixture confirma temporada/episódio explícitos e que ausência de metadados não produz valores inventados.

### [P2] Resultados internos expunham o nome da fonte na interface — corrigido

- **Evidência:** cards e detalhes renderizavam `anime.provider`; a navegação também listava fontes ativas e desativadas.
- **Impacto:** violava a regra de uma experiência uniforme e expunha detalhes de integração em fluxos comuns.
- **Correção:** rótulos removidos dos cards, detalhes e navegação; identificadores seguem no backend e no diagnóstico. Warnings de busca permanecem genéricos.
- Mensagens comuns também removem hosts/nomes de fonte; logs completos continuam restritos à área de diagnóstico.
- **Cobertura:** teste React garante ausência dos nomes de fontes na navegação inicial.

### [P2] Resultados de busca não tinham variantes independentes na seleção de detalhes — corrigido

- **Evidência:** cada resultado apontava para uma fonte, e a tela de detalhes usava apenas aquela listagem. Em Jujutsu Kaisen, AnimeFire fornece 59 episódios com temporada 1, enquanto a fonte secundária fornece grupos explícitos 1, 2 e 3.
- **Impacto:** uma fonte podia ocultar estrutura de temporadas disponível na outra.
- **Correção:** identidade canônica mantém variantes separadas; detalhes consultam cada variante e escolhem o conjunto com mais temporadas explícitas, desempate por quantidade de episódios. IDs e episódios não são combinados entre fontes.
- **Limite:** caso as duas fontes discordem sobre um mesmo grupo, ainda é necessário preferir a informação verificável da fonte escolhida; não há algoritmo que prove que episódios de IDs diferentes são equivalentes.

### [P2] Download podia marcar arquivo vazio existente como concluído — corrigido

- **Evidência:** `internal/downloads/queue.go` tratava qualquer destino existente como concluído sem verificar tamanho; temporadas/números desconhecidos também colidiam em `S00E0`.
- **Impacto:** arquivos vazios bloqueavam uma nova tentativa e episódios com identidade incompleta podiam sobrescrever/duplicar o mesmo caminho.
- **Correção:** arquivo existente só é reaproveitado se tiver conteúdo; arquivo vazio é removido antes de repetir. Para identificação incompleta, nome usa `??` e sufixo curto derivado do ID estável do episódio; nomes conhecidos mantêm o padrão anterior.
- **Cobertura:** `internal/downloads/queue_test.go` cobre duplicados, cancelamento e publicação; nomes com identidade incompleta ainda não têm fixture isolada.

## Achados corrigidos na execução dos documentos

### [P1] Fonte secundária não oferecia seleção de áudio — corrigido

- **Evidência nova:** a página de episódio separa `Dublado` e `Legendado` em abas com IDs de contêineres e iframes próprios.
- **Correção:** `OnlineCC.Resolve` associa cada rótulo ao player correspondente e tenta resolver cada stream individualmente; se nenhuma aba resolver, usa o caminho de player único. A escolha de áudio agora ignora caixa e aceita correspondência textual.
- **Cobertura:** fixture confirma dois manifests HLS resolvidos com áudio dublado/legendado preservado.
- **Limite:** disponibilidade real dos players depende do episódio; falha de uma aba não invalida uma alternativa que resolva.

### [P1] Busca da fonte secundária dependia de seletor HTML estreito — corrigido

- **Correção:** busca agora cobre variações comuns de cards, links de série, capas lazy-load e remove duplicatas por URL. Paginação segue detectada pelos links `next`.
- **Cobertura:** fixture simula dois formatos de card e paginação.
- **Limite:** mudanças estruturais futuras ainda devem ser monitoradas em consulta real para distinguir catálogo vazio de markup desconhecido.

### [P2] Sistema visual não estava implementado — implementado

- **Correção:** a interface usa a logo AnimeCaos, splash com versão, temas claro/escuro/sistema, skeletons, tokens monocromáticos com acento vermelho, estados focados e regras responsivas para navegação compacta, fila e player. Contas e diagnóstico agora ficam dentro de Configurações.
- **Cobertura:** teste React verifica tema padrão e opções. CSS respeita `prefers-reduced-motion`.
- **Limite:** não houve build nem inspeção visual em janela empacotada, conforme instrução para adiar builds.

### [P2] Downloads diretos usavam `http.DefaultClient` — corrigido

- **Correção:** fila injeta o cliente de transferência `netx.Client.Stream`, que aplica User-Agent, contexto, timeout de conexão/cabeçalhos e tentativas GET limitadas para falha de conexão/HTTP 5xx. Não reinicia transferências após começar a gravação do corpo.
- **Limite:** a política de tentativa após bytes recebidos não faz retomada automática, para evitar publicar conteúdo duplicado ou corrompido.

## Revisão complementar de interface

### [P1] Streams expirados eram enviados ao player sem validar uma alternativa — corrigido

- **Evidência:** antes da correção, `Service.Play` entregava o stream escolhido ao player sem verificar se a playlist de qualidade existia. Um manifesto removido podia produzir HTTP 404 no MPV, e a fonte secundária não era consultada.
- **Correção:** resolução valida HLS e prefere a maior variante acessível; diante de falha, busca correspondência de título/alias exata na outra fonte. Usa temporada e número explícitos quando coincidem; sem esse par, aceita apenas um título de episódio normalizado e único, inclusive quando os grupos de temporada divergem. A seleção também é usada pelo resolver comum da fila de downloads.
- **Cobertura automatizada:** teste garante fallback para um stream válido após 404 e testes do catálogo impedem associação por posição ou episódio ambíguo.
- **Verificação manual na interface em 17/10/2026:** 20 títulos abriram o MPV e avançaram a posição; a lista e o método estão em `docs/TESTING.md`. Também houve HTTP 404 em títulos fora desse conjunto. Com a validação atual, esses erros acontecem antes de iniciar o MPV; o fallback só é aceito quando a correspondência de título e episódio é segura.

### [P2] Teste live considerava qualquer URL resolvida como mídia reproduzível — corrigido

- **Evidência:** `TestLiveCatalogSearchAndEpisodeGroups` parava quando o adaptador retornava uma URL. O resultado podia ser contado como sucesso mesmo se a URL respondesse 404 ao carregar a playlist.
- **Correção:** o teste agora chama `media.Best` para HLS e `media.Validate` para arquivos diretos. Amostra os cinco primeiros itens, um do meio e o mais recente, porque o servidor remoto informa manutenção com disponibilidade concentrada em episódios novos.
- **Verificação ao vivo em 17/10/2026:** Hunter x Hunter (2011) retornou URLs AnimeFire para sete amostras, mas todas as playlists deram 404; a fonte secundária falhou no episódio 1 e abriu o episódio 2. One Piece teve 404 nas amostras antigas e manifesto HLS acessível na mais recente. O registro completo e os limites estão em `docs/TESTING.md`.
- **Mensagem de erro:** um 404 ao buscar a playlist agora informa que o servidor de vídeo não encontrou o arquivo do episódio, para distinguir esse caso de uma falha de leitura do manifesto. `TestBestExplainsMissingManifestAsRemote404` cobre o texto.

### [P2] Controles de player antigo permaneciam visíveis após encerrar a sessão — corrigido

- **Evidência:** depois de fechar uma reprodução, a interface podia conservar os controles da sessão anterior enquanto tentava iniciar outro episódio. Uma falha de resolução deixava os controles antigos ao lado do erro novo.
- **Correção:** `PlayerCommand("stop")` invalida a sessão, cancela a seleção pendente, libera o stream e publica estado vazio. Ao substituir uma sessão já encerrada, `Service.play` também limpa o player antes de resolver o próximo stream; o frontend interpreta o estado vazio removendo os controles.
- **Cobertura:** `TestStoppingPlayerClearsThePublishedSession` em `internal/app/service_test.go`.

### [P2] O catálogo pode manter episódios cujo arquivo remoto está indisponível — confirmado nas amostras

- **Evidência:** o catálogo AnimeFire retornou `is_offline=false` e URLs para as amostras de Hunter x Hunter e One Piece; pedidos às URLs de episódios antigos responderam HTTP 404. A amostra mais recente de One Piece retornou HLS válido. O bundle atual do site comunica manutenção do servidor de vídeo e disponibilidade temporária de episódios novos.
- **Impacto:** o título, a temporada e o episódio aparecem no catálogo, mas a opção não inicia quando as fontes não entregam mídia válida.
- **Tratamento atual:** validação prévia de HLS, seleção de variante acessível e tentativa de outra fonte quando existe uma correspondência segura. O app mostra erro por episódio quando não há stream acessível.
- **Limite:** os resultados variam por episódio e podem mudar sem alteração do app. Esta evidência não estabelece que todos os episódios antigos estejam indisponíveis; ela confirma apenas as amostras citadas em `docs/TESTING.md`. Não foi demonstrada falha de decodificação para as URLs testadas.

### [P2] Scraping dinâmico AnimesOnlineCC depende de navegador instalado — confirmado

- **Evidência:** páginas de episódio podem inserir o `iframe.src` após executar JavaScript; o scraper HTTP sozinho não enxerga essa mudança.
- **Tratamento atual:** quando o scraping estático não resolve, `browser.go` executa a página em Chromium ou Selenium/Firefox, lê `iframe`/`video` e a configuração JWPlayer, e valida mídia antes do MPV. `ANIMECAOS_BROWSER_PATH`, `ANIMECAOS_GECKODRIVER_PATH` e `ANIMECAOS_FIREFOX_PATH` configuram os binários.
- **Verificação em 18/10/2026:** fixtures locais confirmam iframe JavaScript e player HTML5 silenciado. O E2E MPV passou em Naruto Shippuden E1 e Hunter x Hunter (2011) E2, com H.264/AAC, dimensões, avanço e seek. No Hunter E1, a resposta do RPC Blogger foi `payload=null` e Firefox/Chrome não expuseram mídia antes do timeout; a busca agregada usou E1 validado pela Otakulogia.
- **Limite:** se não houver browser configurado/instalado, ou o site mudar o player, a etapa dinâmica falha com erro controlado. O embed Anidrive inspecionado pela Firefox mais recente expôs apenas um clipe sem áudio e foi rejeitado; a validação live de outros episódios/hosts não garante a disponibilidade futura. A amostra Hunter E1 confirma uma limitação dessa página, não de todos os episódios da fonte.

### [P2] Iframes de anúncio e redirects podiam ser confundidos com o player — corrigido para hosts conhecidos

- **Evidência:** em uma página de player inspecionada no Firefox, um intersticial substituiu o iframe legítimo e trackers como `t.dtscout.com` e `crwdcntrl.net` apareceram fora do contêiner de reprodução. A extração antiga podia percorrer iframes da página inteira. O cliente HTTP também seguia redirects antes de inspecionar o destino.
- **Correção:** extratores HTML/JavaScript priorizam raízes de player, ignoram wrappers de anúncio e descartam candidatos genéricos ambíguos. Chromium e Firefox usam um proxy local temporário que bloqueia hosts de anúncio/rastreamento conhecidos; Firefox ativa proteção contra rastreamento e bloqueio de pop-ups automáticos. Cliente HTTP, validação de mídia e gateway interrompem redirects para a mesma lista. Intersticiais reconhecidos falham fechados sem abrir links publicitários.
- **Verificação em 18/10/2026:** fixtures de iframe/player, proxy HTTP/CONNECT, redirects, `no-referrer`, JWPlayer e HTML5 passaram. E2E MPV confirmou SushiAnimes e Otakulogia em Hunter E1, além de AnimesOnlineCC em Naruto E1 e Hunter E2; Hunter E1 da AnimesOnlineCC ainda não oferece rendition Blogger. AnimeFire retornou HLS 404 na amostra anterior.
- **Limite:** a lista é por hostname e finita. A auditoria não remove um intersticial incorporado pelo site. Hosts publicitários novos/rotativos podem exigir atualização da lista.

### Estado dos itens solicitados em 17/10/2026

Os pontos visuais desta sequência foram conferidos em `App.tsx` e `style.css` e ganharam testes de interface quando aplicável:

- **Prévia recortada pelo carrossel — corrigido.** O `overflow-y: hidden` da rail cortava o painel de hover mesmo com `z-index`. O painel agora é portal em `document.body`, usa posição viewport-fixed, reposiciona em scroll/resize e aceita o cursor durante a transição.
- **Controle de sidebar indisponível — corrigido no layout.** O botão estava oculto abaixo de 760 px e tinha margem negativa no desktop. Há agora um controle no cabeçalho compacto e outro junto à marca no desktop, com transições e preferência persistida. Teste DOM verifica o estado persistido; visibilidade geométrica precisa ser validada na janela real.
- **Ação do destaque e carrosséis — atualizado.** Hero usa ícone play e rótulo “Assistir”; setas de rail e teclado continuam disponíveis. A ação busca as opções do anime, não inicia playback sem seleção.
- **Ícone Wails — corrigido e verificado no executável de distribuição.** A compilação anterior usava `go build` diretamente e não gerava os recursos PE do Wails. `cmd/package` agora chama a CLI Wails na versão fixada pelo módulo para compilar o executável Windows, incorporando ícone, manifesto e metadados. Em 19/10/2026, o ícone associado ao executável do novo ZIP foi extraído e comparado visualmente com a marca; o stage usado no instalador contém o mesmo executável. O instalador foi compilado pelo Inno Setup 6.7.1 oficial. A instalação e inspeção da janela em uma VM limpa ainda não foram feitas.
- **Capa antiga/histórico.** O importador aproveita cache AniList/imagens legadas e o serviço permite salvar a capa recuperada. O código tem testes de cache e persistência; não foi repetida uma migração sobre diretório real de usuário nesta revisão.

Os itens visuais acima descrevem a implementação e a validação registrada. A checagem do ícone extraído confirma o recurso PE do executável empacotado, mas não substitui uma instalação limpa para verificar título, barra de tarefas e atalhos no Windows.

## Achados pendentes

### [P2] Login Discord e Rich Presence ainda dependem de configuração e validação no Developer Portal — pendente

- **Evidência em 20/10/2026:** fixtures locais validam o callback OAuth com PKCE, leitura do perfil, cofre de credenciais e payload de Rich Presence; nenhuma autorização real nem inspeção em cliente Discord Desktop foi feita nesta rodada. O guia de cliente público do Discord demonstra a troca via SDK `Client::GetToken`; a chamada HTTP equivalente do adaptador Go ainda precisa de confirmação live.
- **Evidência em 05/12/2026:** a issue #4 mostrou “redirect_uri de OAuth2 inválido”. O app envia `http://127.0.0.1:9744/`, e o Discord exige correspondência exata com um Redirect cadastrado, inclusive a barra final. A documentação atual aceita a troca do código sem segredo com PKCE S256 para qualquer app, mas a renovação sem segredo exige Public Client. Desde 14/10/2026, o Discord envia `iss=https://discord.com`, que o retorno valida.
- **Troca de app em 05/12/2026:** o código passou a usar o app `1578955469748183052` no login e no Rich Presence. O encaminhamento abaixo vale para esse app. As versões publicadas enviam o ID anterior, então manter o app anterior evita quebrar a presença delas.
- **Capa no Rich Presence em 06 e 07/12/2026:** a presença passou a usar a capa do anime como imagem grande e o ícone do app no círculo pequeno (PR #36). No primeiro teste com o app compilado, o perfil do usuário no Discord mostrou a capa, mas não o logo: a lista pública de assets do app continuava vazia, então a chave `logo` não existia. O logo passou a ser a URL de `public/icon.png` no repositório, e o usuário confirmou capa e logo no perfil.
- **Impacto:** se o Developer Portal não tiver o callback local `http://127.0.0.1:9744/`, e o cliente público habilitado, o vínculo não funcionará. As imagens da presença não dependem mais de arte no portal.
- **Encaminhamento:** configurar nome/ícone, habilitar cliente público e cadastrar o callback exato; testar autorização, reprodução, pausa, seek e parada em um Discord Desktop com compartilhamento de atividade habilitado. Se a troca HTTP for recusada, substituir por `Client::GetToken` via SDK oficial ou por um backend confidencial sem distribuir segredo no app. A conta Discord apenas identifica o perfil; progresso de episódios continua nas integrações AniList/MAL.

### [P2] Login MyAnimeList exigia Client Secret — corrigido com cliente público; login real pendente

- **Evidência em 05/12/2026:** o cliente anterior tinha App Type `web`, o único tipo confidencial do MAL, e devolvia `invalid_client` à troca sem segredo, com e sem o cabeçalho Basic. O tipo não pode ser trocado depois de criado. A pessoa passava pelo login e pela aprovação no MAL e só então recebia o erro.
- **Correção:** `MALClientID` aponta para um cliente novo do tipo `other`. Nesse cliente, a troca com código falso e sem segredo devolveu `invalid_request`, ou seja, o cliente passou na autenticação. O login abre a autorização sem exigir segredo; troca e refresh enviam só `client_id` no corpo; o segredo antigo é apagado do cofre e do SQLite no login. O bloqueio provisório, que falhava antes do navegador, saiu.
- **Cobertura:** `TestMALLoginOpensPublicClientAuthorization`, `TestMALTokenExchangeSendsPublicClientWithoutSecret`, `TestMALRefreshSendsPublicClientAndPreservesRefreshToken` e `TestMALLoginRemovesObsoleteClientSecret`.
- **Limite:** login com conta real não foi feito. O cliente anterior continua cadastrado porque as versões publicadas usam o ID dele.

### [P2] Credenciais de contas em instalações antigas no SQLite — mitigado no caminho ativo; revisão de release pendente

- **Evidência atual:** tokens AniList/MAL/Discord são gravados em `internal/securestore` via Windows Credential Manager ou Linux Secret Service. A migração legacy grava primeiro no cofre e só então apaga a linha antiga com `secure_delete`, checkpoint e `VACUUM`; testes verificam os dois caminhos. Desde 05/12/2026, o Client Secret MAL legado não é mais usado nem migrado: o login MAL o apaga do cofre e do SQLite.
- **Limite:** cópias do diretório de dados, snapshots/backup anteriores e o Client Secret MAL que foi compartilhado fora do banco ativo não podem ser limpos pelo app. O cofre Linux precisa estar desbloqueado/disponível. Não foi validada ainda uma conta real em cada sistema operacional.
- **Ação de publicação:** rotacionar no painel MyAnimeList o segredo do cliente anterior, exposto durante o suporte; remover a cópia antiga de backups sob controle do usuário; confirmar o cofre Linux em uma sessão gráfica limpa.

### [P2] Teste da home verifica navegação de busca, mas não o ciclo de resultados reais — parcialmente coberto

- **Evidência:** o teste de interface cobre o ID canônico e o início automático da consulta; ainda não cobre card resultante, temporadas expostas em detalhe e retorno ao resultado após voltar.
- **Impacto:** mudanças posteriores podem preservar o primeiro clique e quebrar a seleção ou o histórico de navegação.
- **Encaminhamento:** incluir jornada Search → escolher variante → detalhes → voltar em teste de interface e E2E empacotado quando os builds forem retomados.

### [P2] Revisão do legado Python continua ligada à matriz de paridade — pendente

- **Evidência:** `Legacy/` contém 83 módulos Python e 56 arquivos `test_*.py` (mais `conftest.py`). A matriz ainda lista funcionalidades com estado parcial e itens sem equivalente Go/TS.
- **Impacto:** não é seguro remover ou simplificar o legado antes de mapear cada comportamento residual.
- **Encaminhamento:** continuar a leitura/teste por área, marcar equivalentes em `GO_MIGRATION_MATRIX.md` e manter a árvore de referência intacta até que todos os estados pendentes tenham evidência.

### [P2] Títulos relacionados sem identidade canônica podem aparecer em mais de uma fonte — confirmado

- **Evidência em 18/10/2026:** a busca live `hunter` aprovou dois cards `City Hunter`, um da Otakulogia e outro da SushiAnimes; ambos vieram sem AniList ID. A consulta AniList pelo título não encontrou identidade para essa amostra. Na busca ampla `Tensei Shitara`, Dai Nana Ouji foi consolidado em um card com três fontes após a consulta em lote confirmar o mesmo ID AniList.
- **Impacto:** fundir cards somente pelo texto pode misturar adaptações homônimas; mantê-los separados pode exibir duplicatas quando duas fontes apontam para a mesma obra.
- **Encaminhamento:** manter títulos sem identidade canônica separados até que formato, ano, contagem ou títulos de episódios comprovem equivalência. A publicação em lote e a busca AniList agrupada já foram aplicadas; o fluxo está em `docs/architecture/SEARCH_PIPELINE_PLAN.md`.

### [P2] Numeração de temporada varia entre provedores — risco controlado

- **Evidência em 18/10/2026:** `Tensei Shitara Ken Deshita 2nd Season` só apareceu após pesquisar também o nome base. AnimesOnlineCC, Otakulogia, SushiAnimes e AnimeFire identificaram T2 E1 e passaram no preflight live. O teste MPV decodificou AV1/AAC a 1920×1080, avançou e fez seek.
- **Impacto:** uma fonte que não numera temporadas explicitamente não pode comprovar T2 E1 e ficará oculta para uma consulta sazonal, mesmo que possua a mídia.
- **Encaminhamento:** manter a exigência de número explícito para evitar validar a temporada errada; ampliar o adaptador de uma fonte somente quando houver metadado confiável que relacione seu E1 à temporada solicitada.

### [P1] Preflight não comprova todos os episódios nem todas as fontes — confirmado

- **Implementação:** a busca só retorna cards depois que E1 passa no preflight. Quando FFprobe está disponível (`ANIMECAOS_FFPROBE_PATH`, `PATH` ou `bin` do workspace), arquivos diretos têm codecs e dimensões inspecionados; uma faixa de vídeo sem áudio é rejeitada. O MPV não é aberto por card na busca. Ao tocar, o stream é resolvido novamente e o fallback só pode ocorrer antes de a posição avançar.
- **Evidência atual em 18/10/2026:** a consulta literal `Hunter x Hunter 2011` passou a encontrar a edição correta via expansão do ano e publicou o card após E1 aprovado pela Otakulogia; a edição 1999 ficou separada. O MPV selecionou Otakulogia, decodificou H.264/AAC em 1280×720 e passou avanço/seek. A busca mostrou aviso porque fontes lentas excederam o orçamento. A amostra AnimesOnlineCC Hunter E1 continua indisponível, mas não impede o card quando outra fonte valida esse episódio. A tabela e os comandos estão em `docs/TESTING.md`.
- **Limite:** o selo representa somente o E1 e a resolução máxima validada entre fontes. A ordenação de playback prioriza o áudio configurado e pode selecionar resolução inferior ao selo. A rodada não assistiu episódios completos. A qualidade/servidor remoto pode mudar entre preflight e reprodução.
- **Encaminhamento:** repetir amostras quando os provedores mudarem e manter o estado “indisponível” para títulos sem evidência do episódio 1. Não contar challenge ou URL sem mídia decodificável como sucesso.

## Verificações executadas

### Testes automatizados registrados em 18/10/2026

- `go test ./...` — passou em todos os pacotes após o batching AniList e o cache curto de páginas de catálogo.
- `go test -race ./...` — não executado; `CGO_ENABLED=0` neste ambiente Windows.
- `npm exec -- tsc --noEmit` — passou.
- `npm test -- --run` — primeira execução 19/20; o teste de navegação por teclado passou isolado e a repetição completa passou em 20/20.
- A busca live ampla `Tensei Shitara` levou 6,371 s dentro de `Search` e publicou sete grupos; Dai Nana Ouji ficou em um card com três provedores. A busca sazonal levou 3,45 s e o MPV tocou o E1 em AV1/AAC, 1920×1080, com seek. Estes são exemplos pontuais, não percentis.
- `git diff --check` — passou, com aviso de normalização CRLF em `CHANGELOG.md` e `README.md`.
- A rodada anterior de dez títulos passou com nove reproduções MPV. Testes opt-in também registram a mídia sem áudio rejeitada no embed Anidrive. Comandos e limites estão em `docs/TESTING.md`.
- `wails dev` compilou e abriu o app de desenvolvimento. Não executados: build de distribuição, empacotamento ou instalador.

### Registro live anterior (não reexecutado nesta atualização)

As seguintes observações foram registradas numa rodada anterior e servem como histórico, não como estado verificado hoje:

- As fontes responderam a consultas de Demon Slayer, Frieren, Solo Leveling, Jujutsu Kaisen e One Piece; contagens/agrupamentos variaram entre provedores.
- O parser/resolvedor secundário retornou 404 para algumas páginas de episódio, e pesquisa por “Demon Slayer” chegou a apresentar Berserk sem referência canônica; a busca por alias expandido e filtro fraco foram adicionados em resposta.
- Login em conta real AniList/MyAnimeList ainda não foi executado. O fluxo MAL chegou à página de login, mas a troca do código falso retornou `invalid_client` sem Client Secret. Os campos de credencial de desenvolvedor foram removidos da UI; antes da publicação, o cadastro precisa funcionar como cliente público para desktop ou a troca deve passar por um serviço seguro. Consulte o registro de integrações em `docs/TESTING.md`.

Consulte `docs/TESTING.md` para os comandos opt-in. Atualize esta seção somente depois de rodar de novo e registrar o dia, ambiente e resultado real.

### Integrações de conta — validação local em 19/10/2026

- `go test ./... -count=1` — passou em todos os pacotes.
- `cd frontend; npm exec -- tsc --noEmit` — passou.
- `cd frontend; npm test -- --run` — primeira execução 26/27 por falha intermitente no teste de setas do destaque; repetição completa passou em 27/27 e o teste isolado de setas também passou.
- `go env CGO_ENABLED` — retornou `0`; `go test -race ./...` não foi executado porque CGO está desabilitado.
- `git diff --check` — passou; Git emitiu somente avisos de normalização LF/CRLF nos arquivos modificados.
- As mutations do AniList e as operações MAL usam fixtures locais; nenhuma conta real foi autorizada ou alterada nesta rodada.
