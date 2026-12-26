# Especificação — Downloads de anime

**Estado:** publicados na v3.1.1 em 07/12/2026. DL-11 entrou pela PR #34; DL-1, DL-5 a DL-8, DL-12 a DL-14 e DL-16 a DL-19, pela PR #35. Depois da publicação, a PR #40 fez a fila liberar o slot do download no mesmo passo em que grava o estado final (DL-6 e DL-7). As propostas P-1 a P-5 dependem de decisão. A tabela de [Validação](#validação) diz o estado de cada requisito.

Esta especificação descreve o comportamento esperado da fila de downloads, do arquivo gerado e da interface (gaveta e tela Downloads). Ela nasceu de um relato de usuários: downloads parados em 99% com `Error during demuxing: I/O error`. A causa daquele erro está corrigida (DL-11). A revisão que veio depois baixou episódios reais, abriu a interface em todos os estados e leu o código da fila. Cada correção entra com um teste que falha antes dela.

## Evidência

### Downloads reais — 06/12/2026

Seis episódios pela fila do app (`Service.Enqueue`), com a correção da PR #34, 3 downloads simultâneos, dados e pasta de downloads isolados e o FFmpeg 9.0.2 da instalação. O quinto foi cancelado de propósito aos 15%.

| Episódio | Fonte escolhida | Resultado |
|---|---|---|
| Tempal: Item no Chikara, ep. 3 a 5 | HLS fMP4 da CDN do AnimeFire, AV1 1080p e AAC | Concluídos em cerca de 1 min cada; 222 a 253 MB; 1420 s, a duração da playlist |
| Sousou no Frieren, ep. 1 | MP4 direto da Otakulogia, H.264 1080p | Concluído; 340 MB; 1560 s |
| Sousou no Frieren, ep. 2 | HLS | Cancelado aos 15,4%; sem mensagem de erro e sem arquivo parcial |
| Sousou no Frieren, ep. 3 | HLS H.264 720p | Concluído; 290 MB; 1470 s |

Numa segunda execução, o serviço foi fechado aos 21,6% de um episódio real e aberto de novo: com a correção de DL-5, os dois episódios pedidos ficaram "Interrompido", sem mensagem de erro e sem arquivo parcial.

O conjunto levou 4 min 25 s, nunca passou de 3 downloads ativos, pedir de novo um episódio na fila devolveu o mesmo item e pedir de novo um episódio concluído devolveu o item concluído. Defeitos observados nessa execução: o primeiro progresso do MP4 direto mostrou `+Inf MB/s` e `Restam 0s`; o HLS mostra a velocidade como múltiplo do tempo real (`23x`), e o MP4 em MB/s; o tempo restante sai em segundos (`Restam 130s`).

Antes da correção da PR #34, o mesmo caminho falhava em 99% com a mensagem dos usuários e a pasta de downloads ficava vazia (seção "Downloads HLS que falhavam no fim" de [Testes](../TESTING.md)).

### Fontes candidatas

A fila baixa a primeira candidata de `resolveCandidates`, que junta todos os provedores com o mesmo título e ordena por áudio preferido (configuração global), altura e bitrate (`betterStream`, em `internal/app/availability.go`). Em 06/12/2026, para os dois títulos acima, as candidatas foram HLS da CDN do AnimeFire (1080p ou 720p, segmentos `.jpg`), MP4 da Otakulogia (`nsrv.classotaku.app`), MP4 do Blogger (`googlevideo.com`) pelo AnimesOnlineCC e HLS ou MP4 da AnimesFHD. Abrir a variante "dublado" e baixar entrega o áudio da preferência global, como `docs/PRODUCT_FLOWS.md` define para a reprodução; o card, porém, mostra os áudios disponíveis do episódio ("legendado & dublado"), não o áudio baixado.

### Interface com backend simulado

A interface real (`frontend/src`) rodou no navegador com um backend simulado que devolve itens em todos os estados, na área útil da janela mínima do app (784 × 521 px; `MinWidth` 800 e `MinHeight` 560 em `main.go`). Achados:

1. Um item que falhou com 99,9% mostra **100%** ao lado de "Falhou"; um download em 99,6% mostra 100% ainda baixando (`Math.round`).
2. O erro do FFmpeg aparece cru, em cinco linhas com endereços de memória (`userMessage` só troca URLs e nomes de fonte).
3. A lista vem do mais antigo para o mais novo. Ao pedir um episódio, a gaveta abre mostrando o histórico; o item recém-pedido fica no fim, fora da vista.
4. Itens que falharam, foram cancelados ou interrompidos só oferecem "Abrir anime". Baixar de novo pelo anime cria outro item e deixa o antigo na lista, que nunca é limpa.
5. Trocar de tela mantém a rolagem da tela anterior: a tela Downloads abriu no meio da lista (`navigate` não volta o `main` ao topo).
6. A linha do episódio é cortada com reticências sem tooltip.
7. Fora de downloads: o mascote da Início passa 17 px da área principal e cria rolagem horizontal na janela mínima.

### Código da fila

- Fechar o app durante um download marca o item **"Cancelado"**, com o texto do cancelamento como erro, embora a interface avise que ele será "interrompido" (`Queue.Close` cancela o contexto, e o worker trata todo contexto cancelado como cancelamento do usuário).
- Arquivos `.<id>.part.*` de um download interrompido por queda do app ficam na pasta para sempre. A biblioteca os ignora (`library.go`), mas ocupam disco.
- O download não tenta a candidata seguinte quando a primeira falha no meio; a reprodução tenta (`docs/PRODUCT_FLOWS.md`).
- Arquivo direto é sempre salvo como `.mp4`, qualquer que seja o contêiner da origem.

## Requisitos

### Fila e estados

- **DL-1 — Pedido repetido.** Pedir um episódio que já está na fila, preparando ou baixando devolve o item existente, sem criar outro.
- **DL-2 — Episódio já baixado.** Pedir um episódio concluído cujo arquivo existe devolve o item concluído, sem baixar de novo.
- **DL-3 — Simultaneidade.** No máximo N downloads ativos ao mesmo tempo, com N de 1 a 5 vindo das configurações.
- **DL-4 — Cancelar.** Cancelar para o download, apaga o temporário e deixa o item "Cancelado", sem mensagem de erro.
- **DL-5 — Fechar o app.** Fechar o app com downloads na fila, preparando ou baixando deixa esses itens "Interrompido", sem mensagem de erro, e apaga os temporários.
- **DL-6 — Tentar de novo.** Um item que falhou, foi cancelado ou interrompido volta para a fila pelo próprio card, com o mesmo registro: percentual, velocidade, tempo restante e erro zerados. Se o mesmo episódio já estiver na fila em outro item, a ação devolve esse item. A ação vale assim que o estado final aparece; enquanto o download de um item cancelado ainda está parando, a fila responde que ele ainda está terminando.
- **DL-7 — Limpar a lista.** Itens finalizados (concluído, falhou, cancelado, interrompido) podem sair da lista um a um ou todos de uma vez. Itens na fila ou baixando não saem por essa ação. O arquivo baixado continua na pasta e na biblioteca. Um item pode sair assim que o estado final aparece, exceto um cancelado cujo download ainda está parando.
- **DL-8 — Temporários órfãos.** Ao abrir, o app apaga os temporários dos downloads que encontrou interrompidos.

### Arquivo

- **DL-9 — Formato.** HLS vira MKV com cópia dos fluxos, sem recodificar; arquivo direto mantém os bytes da origem, com extensão `.mp4`. O arquivo só aparece no caminho final depois de completo.
- **DL-10 — Nome.** `<anime> - S<temporada>E<episódio>-<áudio>.<extensão>`, sem caracteres inválidos no Windows; sem temporada ou número, o nome usa `??` e um trecho do hash da chave do episódio.
- **DL-11 — Fim do HLS.** O gateway entrega a playlist reescrita com `Content-Length`, e o download termina sem erro com o FFmpeg 9.0.2 empacotado (PR #34).

### Fontes

- **DL-20 — Próxima fonte.** Quando uma fonte falha, o download recomeça na próxima com o mesmo áudio. Se todas falham, o erro mostrado é o da primeira.
- **DL-21 — Falha passageira.** Erro de conexão, HTTP 429 ou 5xx num pedido ao servidor de vídeo é repetido até duas vezes, desde que a falha tenha vindo em até 5 s. Um 404 não é repetido.

### Progresso

- **DL-12 — Percentual.** O card mostra o percentual truncado; 100% só aparece em item concluído.
- **DL-13 — Velocidade.** HLS e arquivo direto mostram a velocidade em MB/s. Nenhuma velocidade nem tempo restante aparece antes de 1 s de transferência, nem com valor infinito.
- **DL-14 — Tempo restante.** Formato legível: `45 s`, `2 min 10 s`, `1 h 05 min`.
- **DL-15 — Frequência.** Um evento por percentual inteiro e a cada mudança de estado; sem duração conhecida, a cada 2 s (DES-11, `docs/specs/performance.md`).

### Erros

- **DL-16 — Mensagem.** Erros técnicos conhecidos aparecem como frase curta em português: interrupção da leitura pelo FFmpeg, FFmpeg ausente, falta de espaço em disco, falha de rede ou prazo esgotado. O texto original fica em "Detalhes", recolhido. Mensagens que o backend já escreve em português continuam como estão.

### Interface

- **DL-17 — Ordem.** Gaveta e tela Downloads mostram primeiro os itens ativos, na ordem em que vão rodar, e depois os finalizados, do mais recente para o mais antigo. O item recém-pedido aparece no grupo de cima quando a gaveta abre.
- **DL-18 — Rolagem.** Abrir uma tela começa do topo.
- **DL-19 — Janela mínima.** Na área útil da janela mínima (784 × 521) a gaveta não cria rolagem horizontal; títulos e linhas de episódio cortados têm o texto completo no tooltip.

## Propostas que dependem de decisão

Nenhuma delas está implementada.

- **P-1 — Escolher o formato.** Uma configuração "Formato do arquivo: MKV (padrão) ou MP4". Com `-c copy`, MP4 aceita AV1, H.264, HEVC e AAC sem recodificar. O que não cabe em MP4 (algumas legendas embutidas) seria descartado.
- **P-2 — Escolher a qualidade.** "Qualidade: melhor disponível, até 1080p, até 720p, até 480p", para economizar disco e banda. `media.Best` já conhece as variantes; a regra seria a maior altura que não passe do limite.
- **P-3 — Fonte alternativa no download.** Quando o download da primeira candidata falhar, tentar a seguinte, como a reprodução faz antes de avançar.
- **P-4 — Extensão pelo contêiner.** Inspecionar o arquivo direto com FFprobe e usar a extensão do contêiner real.
- **P-5 — Áudio baixado no card.** Guardar no item o áudio da fonte escolhida e mostrá-lo no lugar dos áudios disponíveis do episódio.

## Fora do escopo

- Retomar um download do ponto em que parou. Tentar de novo recomeça do zero.
- Reescrever a interface de downloads fora de `App.tsx`.
- O app Android (`mobile/`), que tem pipeline e telas próprios.

## Plano de diagnóstico

Quando um download falha, nesta ordem:

1. **Mensagem do card e "Detalhes".** `FFmpeg: …` indica falha na leitura do HLS; `HTTP 4xx/5xx` ou "fonte indisponível" indicam origem fora do ar; mensagens em português vêm das validações do backend.
2. **Qual fonte foi escolhida.** `resolveCandidates` com o mesmo anime e episódio mostra as candidatas e a ordem (teste local com a tag `repro`, descrito em [Testes](../TESTING.md)).
3. **A fonte responde?** Playlist e segmentos pelo gateway, com status, `Content-Length`, `Transfer-Encoding` e caixas MP4 dos últimos segmentos.
4. **O FFmpeg empacotado com os argumentos da fila e log detalhado.** `-loglevel level+verbose` mostra a sequência de segmentos; `debug` mostra as requisições e o fechamento de conexões. Comparar com o mesmo conteúdo salvo em disco separa problema de rede de problema de conteúdo.
5. **Versão do FFmpeg.** O comportamento muda entre versões: no 9.0.2, ler uma resposta chunked depois do último bloco devolve erro; no 6.1.1 e no 8.0.1, fim de arquivo.

## Plano de testes

| Nível | O que cobre | Onde roda |
|---|---|---|
| Unidade (Go) | Fila, estados, retry, limpeza, nomes, progresso, formatação | `go test ./...` no CI |
| Unidade (frontend) | Ordem, percentual, mensagens, ações dos cards, rolagem | `npm test` no CI |
| Integração com FFmpeg real | Download HLS fMP4 gerado, pela fila e pelo gateway (`TestHLSDownloadThroughGatewayFinishes`) | Opt-in com `ANIMECAOS_DOWNLOAD_TEST=1`; o workflow de release roda com o FFmpeg empacotado no Windows e no Linux |
| Live | Episódios reais de vários provedores e formatos, cancelamento, pedido repetido, fechamento com download ativo | Teste local descartável com a tag `repro`; resultados em [Testes](../TESTING.md) |
| Interface simulada | Gaveta e tela Downloads em todos os estados, na janela mínima e em 1280 × 800 | Navegador com backend simulado |
| App real | O executável com as correções, dados isolados, downloads reais e a interface com capas reais | Build local, antes da release |

## Validação

Cada teste novo da tabela falhou antes da correção: os de Go, contra stubs com o comportamento anterior; os de interface, antes da implementação. A saída de antes e depois está em [Testes](../TESTING.md).

| Requisito | Teste | Estado |
|---|---|---|
| DL-1 | `TestEnqueueReturnsTheItemAlreadyInProgress`; execução live | Implementado (PR #35) |
| DL-2 | Execução live (pedido repetido de episódio concluído) | Comportamento atual confirmado |
| DL-3 | `TestMangaQueueCancellationKeepsSlotUntilWorkerExits`; execução live (no máximo 3 ativos) | Comportamento atual confirmado |
| DL-4 | Execução live (cancelado aos 15,4%) | Comportamento atual confirmado |
| DL-5 | `TestCloseMarksRunningDownloadsInterrupted`; execução live (fechado aos 21,6%) | Implementado (PR #35) |
| DL-6 | `TestRetryRequeuesTheSameItem`, `TestRetryReturnsTheItemAlreadyInProgress`, `TestRetryWorksAsSoonAsTheFailureIsPublished`; card "Tentar de novo" (`App.test.tsx`) | Implementado (PR #35); vale assim que o estado final aparece (PR #40) |
| DL-7 | `TestRemoveDeletesOnlyFinishedItems`, `TestRemoveWorksAsSoonAsTheDownloadIsDone`; ações "Remover da lista" e "Limpar finalizados" (`App.test.tsx`) | Implementado (PR #35); vale assim que o estado final aparece (PR #40) |
| DL-8 | `TestRestartRemovesPartialFilesOfInterruptedDownloads` | Implementado (PR #35) |
| DL-9, DL-10 | `TestHLSDownloadThroughGatewayFinishes`; execução live | Comportamento atual confirmado |
| DL-11 | `TestGatewayDeclaresTheLengthOfRewrittenPlaylists`, `TestHLSDownloadThroughGatewayFinishes` | Implementado (PR #34) |
| DL-12 | Percentual truncado (`App.test.tsx`) | Implementado (PR #35) |
| DL-13 | `TestTransferRateWaitsForTheFirstSecond`, `TestHLSProgressReportsMegabytesPerSecond` | Implementado (PR #35) |
| DL-14 | `TestFormatETA` | Implementado (PR #35) |
| DL-15 | `TestDirectProgressPublishesOncePerPercent`, `TestHLSProgressPublishesOncePerPercentWithTheLatestSpeed` | Implementado (PR #23) |
| DL-16 | Mensagem e "Detalhes" do erro do FFmpeg (`App.test.tsx`) | Implementado (PR #35) |
| DL-17 | Ordem dos cards (`App.test.tsx`) | Implementado (PR #35) |
| DL-18 | Rolagem ao trocar de tela (`App.test.tsx`) | Implementado (PR #35) |
| DL-19 | Interface simulada na janela mínima; tooltip da linha do episódio (`App.test.tsx`) | Implementado (PR #35) |
| DL-20 | `TestDownloadUsesTheNextSourceWhenOneFails`, `TestDownloadSourcesKeepTheAudioOfTheBestStream` | Implementado, não publicado |
| DL-21 | `TestGatewayCountsTheMediaOfASessionAndRetriesPassingFailures` | Implementado, não publicado |
