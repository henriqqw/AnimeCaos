# Especificação — Pular abertura e encerramento

**Estado:** implementado em 14/12/2026 na branch `feat/pular-abertura`. Os testes Go cobrem as regras abaixo com um MPV simulado. Com o MPV 0.41 de verdade, sem janela (`--vo=null`), foram verificados a tecla ligada, o texto e o salto até o fim do arquivo. A cobertura do AniSkip foi medida com arquivos reais das fontes, e três trechos foram conferidos quadro a quadro: dois estavam errados ([Cobertura medida](#cobertura-medida)). O aviso ainda não foi visto numa sessão real com janela.

Quando o AniSkip tem os tempos da abertura, do encerramento ou da recapitulação de um episódio, o MPV mostra "Pular abertura (Tab)" ao entrar no trecho, e a tecla Tab pula até o fim dele. Os tempos são enviados ao AniSkip por quem assiste, pela extensão do navegador e pelos players que usam o serviço. O app só lê: não envia tempos nem votos.

## Opção

Configurações › Reprodução › "Abertura e encerramento" (`Settings.SkipMode`):

| Opção | Valor | O que faz |
|---|---|---|
| Avisar e pular com Tab | `ask`, o padrão | Ao entrar num trecho, mostra o aviso por até 8 s. Tab pula enquanto a posição estiver no trecho, com ou sem o aviso na tela |
| Pular sozinho | `auto` | Pula a abertura e o encerramento na primeira vez que a posição entra neles e mostra "Abertura pulada" ou "Encerramento pulado". Abertura ou encerramento com cenas do episódio misturadas e a recapitulação só mostram o aviso. Voltar a um trecho já pulado mostra o aviso. Um tempo errado faz o app pular parte do episódio |
| Não pular | `off` | Não consulta o AniSkip e não liga a tecla |

A opção vai no backup com as outras preferências. Uma configuração salva antes de ela existir, ou com um valor que o app não conhece, carrega como `ask`. Só o MPV integrado tem a conexão IPC que o aviso e o pulo usam; com "Player padrão do sistema" ou "Player personalizado", nada acontece.

## Quando o app consulta

O episódio precisa:

- tocar no MPV integrado, que informa a duração do arquivo;
- ter o ID do MyAnimeList do anime (`Anime.MALID`), o mesmo da sincronização. Como nela, um episódio de temporada depois da primeira só vale se o anime aberto for o daquela temporada (`Anime.Season`);
- ter número inteiro a partir de 1. Nas consultas de 14/12/2026, o episódio 0 e o 1.5 receberam 404.

Episódios baixados que o app associa ao anime também consultam; arquivos locais sem anime, não.

A consulta acontece uma vez por sessão do player, no primeiro estado que traz a duração. Quando o app troca de fonte no início da reprodução, a sessão é outra e a consulta se repete, porque a duração pode mudar. A resposta de uma sessão que já acabou é descartada.

Cada consulta diz ao AniSkip qual anime e qual episódio estão tocando, com a duração do arquivo e o endereço IP do computador. Com "Não pular", nada é enviado.

## A duração identifica o arquivo

O AniSkip guarda, com cada tempo, a duração do arquivo em que ele foi marcado (`episodeLength`). Um episódio tem arquivos de durações diferentes, e a abertura muda de lugar entre eles: em 14/12/2026, a abertura do episódio 1 de Frieren começava em 0 s, 3,2 s, 34,5 s, 43,9 s ou 116,7 s, conforme o arquivo. O app pede os tempos com a duração do arquivo que está tocando, e o AniSkip escolhe, para cada tipo, o tempo mais votado entre arquivos de duração próxima. Nas consultas de 14/12/2026, ele aceitou arquivos até 14 s mais curtos. Por isso o app aplica um filtro próprio (`integrations.fitting`):

- só usa tempos marcados num arquivo com no máximo 3 s de diferença da duração real;
- termina no fim do arquivo um trecho que passa dele;
- descarta trechos com menos de 5 s, com início negativo ou de tipo desconhecido;
- quando dois trechos se sobrepõem, fica o primeiro nesta ordem: abertura, encerramento, recapitulação, abertura misturada, encerramento misturado.

O último caso aconteceu na consulta de 14/12/2026 para o episódio 1 de Frieren com 1470 s. O AniSkip devolveu uma abertura em 43,9 s, marcada num arquivo de 1469,9 s, e uma abertura misturada em 58,7 s, marcada num arquivo de 1470 s. As duas passam pelo filtro de 3 s, e o app usa a primeira. Arquivos de mesma duração também podem ter a abertura em lugares diferentes, então o filtro reduz o erro, mas não o elimina.

Os 3 s não vêm de uma medição: são uma margem pequena para diferenças de contêiner entre cópias da mesma codificação. A medição abaixo mostra quantos tempos ficam de fora com ela.

## Aviso e tecla

- O aviso é um `show-text` do MPV, no canto superior esquerdo do vídeo: "Pular abertura (Tab)", "Pular encerramento (Tab)" ou "Pular recapitulação (Tab)". Ele fica 8 s, ou o que falta do trecho, se for menos.
- Depois de uma consulta com tempos, o app liga Tab no MPV daquela sessão com o comando `keybind`, para `script-message animecaos-skip`. A mensagem chega ao app como evento `client-message`. Sem tempos, a tecla não é ligada e mantém a função padrão do MPV: no 0.41, nenhuma; no 0.37, não conferido. Cada episódio abre um processo novo do MPV, então a tecla ligada não passa para o episódio seguinte.
- O pulo é um `seek` até o fim do trecho. Quando o encerramento vai até o fim do arquivo, o salto termina a reprodução como fim natural (`eof`): o episódio conta como assistido e o próximo começa se o autoplay estiver ligado.
- O último segundo de um trecho não conta: não há o que pular.
- A tecla usa a última posição que o player publicou, que muda a cada segundo inteiro. Tab apertado no primeiro segundo de um trecho pode não pular.

O comando `keybind` existe no MPV 0.37, que o AppImage traz do Ubuntu 24.04, e no 0.41, que vai no pacote Windows. O app não usa `define-section`, que o manual do MPV marca como "deprecated, except for mpv-internal uses".

## Cache e falhas

| Resposta do AniSkip | Guardada por | Disponível se o AniSkip falhar |
|---|---|---|
| Com tempos | 7 dias | até 30 dias |
| Sem tempos (404) | 1 dia, porque um episódio novo costuma ganhar tempos em poucos dias | até 7 dias |

A chave do cache é `aniskip:{MAL}:{episódio}:{duração em segundos}`. Se a consulta falha e não há resposta guardada, o episódio toca sem o aviso, e o app não mostra erro. O endpoint está em [NETWORK_AND_PROVIDERS.md](../architecture/NETWORK_AND_PROVIDERS.md).

## Testes

| Teste | O que cobre |
|---|---|
| `TestFittingKeepsTimesOfTheSameEncode` | Filtro de 3 s com as respostas reais de 14/12/2026, sobreposição, fim do arquivo, trecho curto, início negativo e tipo desconhecido |
| `TestAniSkipAsksByLengthAndKeepsTheAnswer` | Endereço, tipos e duração pedidos; a mesma duração ao segundo usa o cache |
| `TestAniSkipRemembersEpisodesWithoutTimes` | 404 vira "sem tempos" e fica guardado |
| `TestAniSkipDoesNotAskWithoutAnEpisode` | Sem ID, episódio ou duração válida, nada é pedido |
| `TestAniSkipUsesTheOldAnswerWhenItCannotAsk` | AniSkip fora do ar usa a resposta guardada; sem ela, devolve o erro |
| `TestSkipShowsThePromptAndTabSkips` | Aviso ao entrar, um aviso por entrada, Tab pula, mensagem de outra sessão é ignorada, aviso mais curto no fim do trecho, opção desligada durante o episódio |
| `TestSkipOnItsOwnSkipsAStretchOnce` | "Pular sozinho" pula a abertura uma vez e o encerramento até o fim do arquivo |
| `TestSkipOnItsOwnLeavesMixedOpeningsToTheViewer` | Abertura misturada só mostra o aviso |
| `TestSkipAsksAniSkipOnlyForEpisodesItKnows` | Sem ID do MAL, episódio 12.5, temporada sem ID próprio, sem duração e opção desligada não consultam |
| `TestSkipBindsNothingWithoutTimesThatFit` | 404, tempos de outro arquivo e AniSkip com erro não ligam a tecla |
| `TestSkipIgnoresTheLookupOfAnEpisodeNoLongerOpen` | A resposta de uma sessão que acabou não liga a tecla |
| `TestSkipModeIsASetting` | Padrão `ask`, valor desconhecido recusado, configuração antiga carrega como `ask` |
| `TestBoundKeysReachTheApp`, `TestSkipCommandsGoOnlyToTheirEpisode` | `client-message` chega ao app com a sessão; os comandos só vão para o MPV da sessão |
| `TestMPVIntegration` (com `ANIMECAOS_PLAYER_TEST=1`) | Com o MPV de verdade: `keybind`, `keypress TAB` chegando ao app e `show-text`. O workflow de release roda esse teste no Windows e com o MPV do AppImage |
| `TestServiceAniSkipIsLocal` | Os testes do pacote `app` não consultam o aniskip.com |

## Cobertura medida

Em 14/12/2026, um teste temporário, que não faz parte da PR, usou o próprio app para pesquisar oito títulos, resolver os episódios 1 e 2 em até duas fontes, medir a duração de cada arquivo com FFprobe pelo gateway local e consultar o AniSkip com essa duração. Spy x Family ficou de fora: a pesquisa trouxe o filme CODE: White, cuja fonte (AnimesFHD) depende de legenda externa. Na Otakulogia, a lista de Jujutsu Kaisen trouxe como episódio 1 dois arquivos de 105 e 110 minutos, que não são o episódio da série; o AniSkip respondeu 404 para os dois, e eles não entram na conta. Ficaram 27 arquivos de 7 animes, da AnimeFire, da AnimesOnlineCC e da Otakulogia.

| Resultado | Arquivos |
|---|---|
| O AniSkip respondeu com tempos | 27 |
| Ao menos um trecho passou pelo filtro de 3 s | 24 |
| Passaram abertura e encerramento | 14 |
| Passou a abertura | 18 |
| Passou o encerramento | 20, dois deles o "encerramento" do começo de Kaiju No. 8 ep. 1 (abaixo) |
| Nenhum trecho passou | 3: Dandadan ep. 1 nas duas fontes, com tempos marcados em arquivos 9 a 15 s diferentes, e Jujutsu Kaisen ep. 1 na AnimeFire, cujo arquivo tem 6,8 s a menos que o da AnimesOnlineCC |

Para o mesmo episódio, a AnimeFire e a AnimesOnlineCC entregaram arquivos com menos de 0,2 s de diferença, exceto em Jujutsu Kaisen ep. 1. Quatro tempos ficaram de fora por pouco: o encerramento de Solo Leveling ep. 2, a 4,6 s, e o de Kaiju No. 8 ep. 2, a 3,5 s, nas duas fontes. Não se sabe se eles serviriam.

### Os tempos no lugar certo

A duração igual mostra que o tempo foi marcado num arquivo do mesmo tamanho, não que ele esteja certo. No mesmo dia, o app abriu três episódios pela AnimeFire, e o FFmpeg tirou quadros em volta de cada trecho: a cada 0,5 s no começo e a cada 1 s no fim da abertura de Frieren, e a cada 8 s e 6,25 s ao longo dos trechos de Chainsaw Man e Kaiju No. 8.

| Episódio | Trecho do AniSkip | O que há no arquivo |
|---|---|---|
| Frieren ep. 1 | abertura, 3,2 s a 93,2 s | Os créditos começam em 0,5 s e terminam em 89 s; a narração do episódio começa em 90 s. O trecho está cerca de 3 s atrasado, e Tab pula também o começo da narração |
| Chainsaw Man ep. 1 | abertura, 363,9 s a 453,9 s | Cenas do episódio com diálogo do começo ao fim; não há abertura nesse trecho |
| Kaiju No. 8 ep. 1 | encerramento, 2,5 s a 92,5 s | A cena inicial do episódio, com diálogo; não há créditos |

A amostra é pequena e não foi sorteada: Kaiju No. 8 entrou porque um encerramento no começo do arquivo já parecia errado. Ela não dá uma taxa de erro, mas mostra o efeito de um tempo errado em cada opção. Com "Avisar e pular com Tab", o aviso aparece fora de lugar por até 8 s, e nada muda se a tecla não for apertada. Com "Pular sozinho", o app pula 90 s do episódio; no caso de Kaiju No. 8, logo no começo, porque o tempo está marcado como encerramento. O AniSkip devolve o tempo mais votado sem dizer quantos votos ele tem, então o app não tem como separar um tempo bom de um ruim.

## Pendências

- O aviso não foi visto numa sessão com janela: posição, legibilidade e convivência com o OSC do MPV.
- Tempos errados do AniSkip: com "Pular sozinho", um deles pula parte do episódio sem perguntar. O risco está registrado em [CODE_REVIEW.md](../CODE_REVIEW.md).
- Os tempos dependem de quem assiste ao mesmo arquivo e envia ao AniSkip. Episódios novos e arquivos com vinheta própria da fonte tendem a ficar sem tempos.
- O caminho do player no Android é outro, e o pulo não foi exercitado lá.
