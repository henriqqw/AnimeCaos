# Especificação — Progresso de mangá no AniList e no MyAnimeList

**Estado:** implementado em 14/12/2026 na PR #50. Os testes Go cobrem as regras abaixo com servidores de fixture; a sincronização ainda não foi exercitada com uma conta real do AniList ou do MyAnimeList.

Com uma conta AniList ou MyAnimeList conectada, o leitor de mangá passa a mover o progresso da obra na lista da conta, como o player já faz com episódios. O capítulo conta quando entra no [registro de episódios e capítulos](activity-log.md), isto é, quando o progresso salvo mostra a última página. A interface só muda nos textos de Contas e Configurações que descrevem a sincronização.

## Quando sincroniza

- O leitor salva o progresso 350 ms depois de cada troca de página e de novo ao sair. O capítulo conta como lido quando a página salva é a última (`readEntry`).
- Só a primeira vez no dia sincroniza. `SaveMangaProgress` inicia a sincronização quando o `PutIfAbsent` do registro grava o capítulo; gravar a última página de novo, ou voltar a ela, não lê as listas outra vez. Reler o capítulo em outro dia sincroniza de novo, e a leitura prévia vê que a lista já chegou nele.
- É preciso uma conta AniList ou MyAnimeList conectada e um número de capítulo. Sem conta, o app não pede nada, nem ao MangaDex.
- A sincronização roda em segundo plano, e o leitor não espera por ela. `Service.Close` espera as sincronizações em andamento, que terminam logo depois do cancelamento do contexto do serviço; nenhuma começa depois do `Close`, e a que termina por causa do fechamento não mostra erro (`syncFailed`).
- A leitura offline de CBZ não salva progresso e não sincroniza.

## Número do capítulo

A lista recebe a parte inteira do número que o MangaDex dá ao capítulo, como a sincronização de anime faz com o número do episódio (`chapterNumber`).

| Número no MangaDex | Vai para a lista |
|---|---|
| `12` | 12 |
| `12.5`, um extra depois do capítulo 12 | 12 |
| `10.1` e `10.2`, um capítulo dividido em duas partes | 10, já na primeira parte |
| sem número (oneshot), `0`, `0.5` ou texto | nada |

Na conferência de 14/12/2026, os capítulos em pt-br de Kage no Jitsuryokusha ni Naritakute! tinham 15 números com fração entre 72 (`10.1`, `10.2`, `66.1`, `69.5`…); números com fração são comuns no MangaDex.

## Onde o mangá está no AniList e no MyAnimeList

O MangaDex mantém em `attributes.links` os endereços da obra em outros sites. A chave `al` é o ID no AniList e `mal`, o ID no MyAnimeList, os dois como texto. O app lê esses links com `GET /manga/{id}` (`manga.Service.TrackerLinks`); um valor que não é número inteiro positivo conta como ausente.

- Os IDs ficam no cache como `manga:links:v1:<id do MangaDex>`, renovados depois de sete dias e guardados por 30 dias para quando o MangaDex falhar. Uma obra sem links também vai para o cache, para não consultar o MangaDex a cada capítulo.
- Sem o link de uma conta conectada, essa conta não é alterada.
- Os IDs não ficam em `domain.Manga`: o histórico e a Minha Lista têm obras salvas antes desta versão, então a consulta seria necessária de qualquer jeito.

Cobertura em 14/12/2026, nas três prateleiras da descoberta (Top, Em alta e Em publicação, 20 obras cada, 47 obras diferentes): 44 tinham `al`, 43 tinham `mal`, 42 tinham os dois e 2 não tinham nenhum (uma entrada de JoJo no Kimyou na Bouken: Part 1 e uma obra de título chinês). Os 44 IDs do AniList eram de tipo `MANGA`, formato `MANGA`.

## Total de capítulos e conclusão

O total vem do próprio tracker, na mesma leitura que confere a entrada: `Media.chapters` no AniList e `num_chapters` no MyAnimeList.

- Com total conhecido e capítulo igual ou maior, a entrada fica concluída (`COMPLETED` no AniList, `completed` no MyAnimeList) com o total como progresso. Um capítulo numerado depois do total, como um extra, não passa do total.
- Sem total, a entrada fica como lendo (`CURRENT`, `reading`), mesmo no último capítulo publicado.
- Em 14/12/2026, o AniList tinha total para 12 das 44 obras das prateleiras, todas com status `FINISHED`; as `RELEASING` tinham `chapters: null`. A referência do MyAnimeList descreve `num_chapters` como 0 quando o total não é conhecido.

## Regras comuns com os episódios

- Leitura antes da gravação (`keepsEntry`, a mesma função da sincronização de episódios): entrada concluída continua concluída, o progresso não diminui, e o mesmo capítulo com o mesmo status não grava nada.
- Uma obra fora da lista entra como lendo. Uma entrada pausada, abandonada ou planejada com progresso menor passa a lendo.
- Uma sincronização por vez (`Accounts.syncMu`), na mesma fila dos episódios.
- Volumes não são sincronizados (`progressVolumes` no AniList, `num_volumes_read` no MyAnimeList).

## Requisições

| Serviço | Leitura | Gravação |
|---|---|---|
| MangaDex | `GET /manga/{id}` (links) | — |
| AniList | `Media(id, type: MANGA) { chapters mediaListEntry { progress status } }` | `SaveMediaListEntry(mediaId, progress, status)` |
| MyAnimeList | `GET /v2/manga/{id}?fields=num_chapters,my_list_status` | `PATCH /v2/manga/{id}/my_list_status`, formulário com `status` e `num_chapters_read` |

Os nomes do MyAnimeList foram conferidos na [referência oficial da API v2](https://myanimelist.net/apiconfig/references/api/v2) em 14/12/2026: o PATCH aceita `status` (`reading`, `completed`, `on_hold`, `dropped`, `plan_to_read`) e `num_chapters_read`, e `my_list_status` traz `num_chapters_read`. O filtro `type: MANGA` faz o AniList recusar um ID que seja de anime: em 14/12/2026, `Media(id: 21, type: MANGA)`, com o ID do anime de One Piece, respondeu 404 "Not Found.", e a sincronização para com erro em vez de gravar em outra obra.

## Erros

Uma falha aparece como "Sincronização: …", como nos episódios: o MangaDex sem resposta e sem IDs no cache, uma leitura ou gravação recusada pelo AniList ou pelo MyAnimeList, um token expirado. A leitura continua e nada é repetido; como o progresso só sobe, o próximo capítulo lido põe a lista em dia. Uma sincronização interrompida pelo fechamento do app não mostra erro, nem nos episódios.

## Testes

| Teste | O que confere |
|---|---|
| `TestTrackerLinksReadsAniListAndMyAnimeListIDs` (`internal/manga/links_test.go`) | Links como texto, `{}`, `null`, só outros sites, valores que não são ID, espaços; obra que o MangaDex não tem |
| `TestSyncMangaMovesChaptersWhileTheTotalIsUnknown` (`internal/integrations/mangasync_test.go`) | Sem total, o AniList recebe `CURRENT` e o MyAnimeList `reading` com o capítulo; a consulta do AniList pede `type:MANGA` e `chapters` |
| `TestSyncMangaCompletesAtTheTrackerTotal` | No total, a entrada fica concluída; um capítulo depois do total grava o total |
| `TestSyncMangaKeepsListsThatAreAheadOrCompleted` | Entrada concluída, à frente ou no mesmo capítulo não recebe gravação |
| `TestSyncMangaRefusesWhatItCannotSync` | Conta desconhecida, ID 0 e capítulo 0 não geram pedido |
| `TestChapterNumberCountsTheWholePart` (`internal/app/mangasync_test.go`) | A tabela de números acima |
| `TestFinishedChapterSyncsMangaProgressOncePerDay` | Três gravações da última página geram uma consulta ao MangaDex e uma leitura e uma gravação em cada lista; o capítulo seguinte usa os IDs do cache; um oneshot não sincroniza |
| `TestFinishedChapterWithoutAccountsAsksNothing` | Sem conta conectada, o MangaDex não recebe pedido |
| `TestCloseWaitsForSyncsAndStartsNoneAfter` | `Close` espera a sincronização em andamento, que termina sem erro na tela, e recusa uma nova |

Os testes do pacote `app` que sincronizam usam um cofre com tokens falsos e servidores em `127.0.0.1`; os demais continuam com o cofre vazio do `TestMain`. Duas mutações conferiram que os testes falham pelo motivo certo: sincronizar a cada gravação da última página fez `TestFinishedChapterSyncsMangaProgressOncePerDay` contar três leituras e três gravações em cada lista, e gravar o capítulo no lugar do total fez `TestSyncMangaCompletesAtTheTrackerTotal` receber `progress=141`.

## Pendências e limites

- Não houve sincronização com conta real; os testes usam fixtures, e os tokens do cofre da máquina de desenvolvimento não são usados em teste.
- Uma releitura marcada no AniList (`REPEATING`) com progresso menor volta para `CURRENT`, como acontece com episódios. O risco está em [CODE_REVIEW.md](../CODE_REVIEW.md).
- A numeração do MangaDex pode não bater com a contagem do tracker: se o tracker conta menos capítulos, a obra é concluída antes do fim; se conta mais (extras, por exemplo), nunca é concluída pelo app.
- Um capítulo dividido (`10.1`, `10.2`) marca o capítulo 10 já na primeira parte.
- Não há opção para desligar só a sincronização de mangá; como nos episódios, conectar a conta liga a sincronização.
- Volumes não são sincronizados.
