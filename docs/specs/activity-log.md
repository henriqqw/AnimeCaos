# Especificação — Registro de episódios e capítulos

**Estado:** implementado em 14/12/2026 na PR #48, sem tela. Os testes Go cobrem as regras abaixo; o registro ainda não foi observado numa sessão real do MPV nem do leitor.

A partir desta versão, o app guarda cada episódio assistido até o fim e cada capítulo de mangá lido até a última página. O histórico (`history` e `manga_history`) guarda só o ponto em que cada obra parou e é sobrescrito a cada episódio, então não diz quantas horas foram assistidas nem em quais dias. O registro guarda um item por episódio ou capítulo por dia, com a data e a duração, e é a base da tela de estatísticas, que ainda não existe. O passado não é estimado: os números vão contar a partir do primeiro item do registro.

## Quando um item entra

| Atividade | Regra | Onde |
|---|---|---|
| Episódio | A sessão do player termina com o episódio assistido: fim natural do arquivo ou posição em pelo menos 80% da duração conhecida. É a regra da sincronização com AniList e MyAnimeList (`player.episodeWatched`). Vale também para um episódio baixado que o app associa ao anime | `Service.onPlayer`, no fim da sessão |
| Capítulo | O leitor salva o progresso com a última página do capítulo na tela. A contagem de páginas é a que o MangaDex dá para o capítulo (`Chapter.Pages`); o catálogo descarta capítulos sem contagem | `Service.SaveMangaProgress` |

Ficam de fora:

- arquivos de vídeo que o app não associa a um anime (`provider` igual a `local`), porque a identidade deles é o caminho do arquivo neste computador. Um download fica associado ao anime enquanto está na lista de downloads; depois de "Remover da lista" ou "Limpar finalizados", o arquivo passa a contar como local;
- capítulos lidos de um CBZ baixado: o leitor offline não salva progresso e também não grava no registro;
- sessões que terminam antes dos 80%.

## Um item por dia

A chave junta o episódio (anime, temporada e número) ou o capítulo (ID do MangaDex) e o dia local em que ele aconteceu:

| Tipo | Chave |
|---|---|
| Episódio | `anime\|<provider:id>\|<temporada>\|<número>\|<AAAA-MM-DD>` |
| Capítulo | `manga\|<ID do mangá>\|<ID do capítulo>\|<AAAA-MM-DD>` |

O item só é gravado se a chave ainda não existe (`Store.PutIfAbsent`). Com isso:

- fechar perto do fim e retomar o mesmo episódio no mesmo dia não conta duas vezes, e o item mantém o horário da primeira vez;
- o leitor salva a última página de novo ao fechar, e o capítulo continua com um item só;
- rever um episódio em outro dia cria outro item; rever no mesmo dia, não.

A gravação do item de um capítulo também inicia a sincronização com AniList e MyAnimeList ([manga-sync.md](manga-sync.md)). Como o item só é gravado uma vez por dia, a sincronização também só sai uma vez.

O dia fica gravado no item (`day`) e não é recalculado a partir do horário. Assim, num backup restaurado em outro fuso horário, a chave continua batendo com o conteúdo.

## Formato

Bucket `activity_log` da tabela `records`, com o JSON de `domain.ActivityEntry`:

```json
{ "kind": "anime", "day": "2026-12-14", "at": 1797288748, "work": "animefire:frieren", "title": "Frieren", "cover": "https://…", "anilistId": 154587, "malId": 52991, "season": 1, "episode": 3, "seconds": 1420 }
{ "kind": "manga", "day": "2026-12-14", "at": 1797290000, "work": "<ID do mangá>", "title": "One Piece", "chapter": "<ID do capítulo>", "number": "1100", "language": "pt-br", "pages": 17 }
```

| Campo | Conteúdo |
|---|---|
| `kind` | `anime` ou `manga` |
| `day`, `at` | Dia local (AAAA-MM-DD) e horário Unix da primeira vez naquele dia |
| `work` | `provider:id` do anime ou ID do mangá no MangaDex |
| `title`, `cover` | Título e capa para a tela de estatísticas. Só ficam capas com endereço `http(s)`: uma capa em data URL pesaria em cada item |
| `anilistId`, `malId` | IDs do anime nos rastreadores, quando o app os conhece; servem para buscar os gêneros depois |
| `season`, `episode`, `seconds` | Temporada, número e duração do episódio em segundos (0 quando o player não informou) |
| `chapter`, `number`, `language`, `pages` | ID, número, idioma e páginas do capítulo |

Mesmo um uso intenso, de dez episódios e cinquenta capítulos por dia durante anos, fica em dezenas de milhares de itens de poucas centenas de bytes: alguns megabytes no `state.db` e no backup.

## Backup

O backup leva o registro com a checagem dos outros itens. O item precisa decodificar, ter `kind` `anime` ou `manga`, `day` válido, `work` preenchido (e o capítulo, no mangá), não ser de arquivo local e estar na chave que o app daria a ele. Uma capa que não é endereço web é descartada. Na junção vale o horário da linha; como a chave inclui o dia, o mesmo episódio visto em dois computadores no mesmo dia vira um item só. Os resumos de exportação e de restauração contam esses itens como "episódios e capítulos concluídos". As regras gerais estão em [backup.md](backup.md).

## Erros

Uma falha ao gravar o item de um episódio aparece na interface como "Registro de atividade: …", como as falhas da sincronização. No mangá, `SaveMangaProgress` salva o progresso primeiro e devolve o erro do registro, que o leitor mostra.

## Testes e o cofre de credenciais

O cofre de credenciais é do computador, não da pasta de dados. Na primeira execução destes testes, um episódio assistido com os IDs reais de Frieren disparou a sincronização com as contas AniList e MyAnimeList conectadas no cofre do Windows de quem rodava os testes. As seis tentativas falharam ao pedir o token, porque o banco de teste já estava fechado, e nenhuma requisição saiu. Desde esta mudança, `New` monta as contas por `newAccounts`, e o `TestMain` do pacote `app` troca esse construtor por um com o cofre vazio.

| Teste | O que cobre |
|---|---|
| `TestWatchedEpisodeEntersTheLogOncePerDay` | Campos, chave, dia e horário do item; a sessão retomada não conta de novo; 80% conta, metade não |
| `TestOfflineEpisodeEntersTheLogUnderItsAnime` | Episódio baixado entra com a identidade do anime; arquivo local sem anime fica de fora |
| `TestActivityLogKeepsOneEntryPerEpisodePerDay` | O item mantém o horário da primeira vez no dia; outro dia cria outro item |
| `TestLastPageOfAChapterEntersTheLog` | Só a última página conta; salvar de novo não duplica; capítulo sem contagem de páginas não entra; o progresso continua salvo |
| `TestActivityEntryKeepsOnlyWebCovers` | Capa em data URL é descartada; episódio sem anime não entra |
| `TestBackupCarriesTheActivityLog` | O registro vai e volta pelo backup com as contagens; itens de arquivo local, sem data, de tipo desconhecido ou com chave trocada ficam de fora |
| `TestPutIfAbsentKeepsWhatIsThere` | A segunda gravação na mesma chave não muda o valor |
| `TestServiceAccountsUseTheEmptyVault` | Nenhum serviço criado nos testes do pacote `app` vê uma conta conectada |

Os comandos executados e os resultados estão em [Testes](../TESTING.md).

## Pendências

- A tela de estatísticas ainda não existe. Ela deve mostrar horas por semana e por mês, sequência de dias, animes e gêneros mais vistos e capítulos lidos; os gêneros dependem de uma consulta ao AniList pelos IDs guardados.
- O registro não foi observado numa sessão real do MPV nem do leitor; os testes simulam os eventos do player e as chamadas do leitor.
- Não há como apagar itens do registro, nem um a um nem todos.
- O caminho do player no Android é outro, e o registro não foi exercitado lá.
