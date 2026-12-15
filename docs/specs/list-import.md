# Especificação — Importar a lista do AniList e do MyAnimeList

**Estado:** implementado em 14/12/2026 na PR #51. Os testes Go cobrem as regras abaixo com servidores de fixture, e os testes de interface cobrem o botão e o resumo; a importação ainda não foi exercitada com uma conta real do AniList ou do MyAnimeList.

A sincronização só leva progresso do app para o AniList e o MyAnimeList. A importação faz o caminho de volta: em Contas, uma conta AniList ou MyAnimeList conectada ganha o botão "Importar lista", que traz para a Minha Lista os animes de Assistindo e Planejo assistir. A importação só acrescenta; nada é removido nem alterado na Minha Lista ou nas listas das contas.

## O que entra

| Lista na conta | AniList | MyAnimeList | Importa |
|---|---|---|---|
| Assistindo | `CURRENT` | `watching` | sim |
| Planejo assistir | `PLANNING` | `plan_to_watch` | sim |
| Reassistindo | `REPEATING` | `completed` com `is_rewatching` | não |
| Completos, pausados e abandonados | `COMPLETED`, `PAUSED`, `DROPPED` | `completed`, `on_hold`, `dropped` | não |

- No AniList, uma lista personalizada repete entradas das listas de status; cada anime entra uma vez, na ordem em que aparece primeiro.
- Títulos adultos ficam de fora, como na busca e na descoberta, que pedem `isAdult: false` ao AniList. A importação lê `isAdult` de cada obra e conta as que ficaram de fora.
- Só animes. As listas de mangá não são importadas.

## Como cada anime vira um item da Minha Lista

Cada anime entra como item `anilist:<ID do AniList>`, montado pela mesma conversão da busca e da descoberta (`aniMedia.model()`): título romaji, títulos alternativos, capa, banner, nota, ano, formato, quantidade de episódios e os IDs do AniList e do MyAnimeList. A tela de detalhes já abre esse tipo de item: `Catalog.Details` procura os títulos nas fontes e abre o primeiro resultado com o mesmo título, como faz com os itens da descoberta. Quando nenhuma fonte tem o anime, a tela pede para escolher o título no catálogo.

Uma conta MyAnimeList não fornece o item do AniList, então cada entrada é convertida pelo ID do MyAnimeList: `Page(page: 1, perPage: 50) { media(idMal_in: [...], type: ANIME) }`, 50 IDs por pedido, sem token, porque são dados públicos. Uma entrada sem obra no AniList fica sem correspondência, e o resumo diz o título dela como está no MyAnimeList. Quando dois animes do AniList têm o mesmo ID do MyAnimeList, vale o primeiro da resposta.

## O que já estava na Minha Lista

Um anime conta como "já estava" quando a Minha Lista tem:

- o mesmo item `anilist:<id>`, de uma importação anterior ou da descoberta;
- um item de fonte (`animefire:…`, por exemplo) com o mesmo ID do AniList;
- um item com o mesmo ID do MyAnimeList.

O item que já estava fica como está. Os novos entram com `PutIfAbsent`, então um anime adicionado pela tela de detalhes durante a importação também conta como "já estava". Importar de novo só acrescenta o que entrou nas listas da conta desde a última vez.

## Progresso

A importação não copia o progresso da conta. A Minha Lista guarda só os títulos; o progresso do app fica no histórico ("Continuar assistindo"), e o progresso da conta continua no AniList ou no MyAnimeList, que a sincronização segue movendo. Um "Ep. 5/12 no AniList" guardado no item, como propunha o planejamento, ficaria velho no primeiro episódio assistido pelo app, porque a sincronização move a lista da conta e não o item. Essa exibição está nas pendências.

## Resumo na tela

O cartão da conta mostra o que a importação fez, por exemplo: "3 animes entraram na Minha Lista. 2 já estavam lá. 1 título adulto ficou de fora. 2 títulos ficaram sem correspondência no AniList: Título A e Título B." Com mais de cinco títulos sem correspondência, o resumo nomeia cinco e diz quantos faltam. Uma conta sem nada em Assistindo e Planejo assistir mostra "Nada em Assistindo ou Planejo assistir no AniList." (ou no MyAnimeList). A Minha Lista é recarregada quando algum anime entra.

Durante a importação, o botão mostra "Importando…" e os botões de todas as contas ficam desativados. A Minha Lista vazia aponta para a importação, com o botão "Abrir Contas".

## Requisições

| Serviço | Pedido | Quantidade |
|---|---|---|
| AniList | `Viewer { id }`, com o token da conta | 1 por importação |
| AniList | `MediaListCollection(userId, type: ANIME, status_in: [CURRENT, PLANNING], chunk, perChunk: 500)`, com o token | 1 por bloco de 500 entradas |
| MyAnimeList | `GET /v2/users/@me/animelist?status=…&limit=1000&offset=…&nsfw=true`, com o token e o Client ID | 1 por página de 1000 entradas, para `watching` e para `plan_to_watch` |
| AniList | `Page(page: 1, perPage: 50) { media(idMal_in: [...], type: ANIME) }`, sem token | 1 para cada 50 entradas do MyAnimeList |

As consultas ao AniList passam pelo `Metadata.Gate`, que espaça os pedidos em 2,1 s, e os pedidos ao MyAnimeList pelo `MALGate`. A importação tem cinco minutos para terminar (`listImportTimeout`) e para com erro depois de 20 blocos ou 20 páginas por status: 10.000 entradas no AniList, o limite que o próprio AniList declara para `status_in`, e 20.000 por status no MyAnimeList.

### Evidência

Conferido em 14/12/2026:

- O esquema público do AniList (introspecção) tem `MediaListCollection` com `userId`, `type`, `status_in` ("max 10,000 items"), `chunk` e `perChunk` ("max 500"), e devolve `hasNextChunk` e `lists { entries }`. `Page` aceita `perPage` até 50, e `Page.media` aceita `idMal_in`. `MediaListStatus` tem `CURRENT`, `PLANNING`, `COMPLETED`, `DROPPED`, `PAUSED` e `REPEATING`.
- `Page(perPage: 50) { media(idMal_in: [1, 20, 21, 5114, 16498, 999999999], type: ANIME) }` devolveu cinco obras, com o ID do MyAnimeList igual ao do AniList nesses casos; o ID inexistente ficou de fora, e One Piece veio com `episodes: null`.
- O limite estava em 30 pontos por minuto. A consulta `Page` com seis IDs gastou um ponto (`X-RateLimit-Remaining`), e uma consulta com quatro campos de raiz gastou quatro. Por isso a conversão usa uma página com até 50 IDs, e não um alias por título.
- A [referência oficial da API v2 do MyAnimeList](https://myanimelist.net/apiconfig/references/api/v2) descreve `GET /users/{user_name}/animelist` com `user_name` igual a `@me`, `status` (`watching`, `completed`, `on_hold`, `dropped`, `plan_to_watch`), `limit` até 1000 e `offset`. A resposta tem `data[].node` (`id`, `title`, `main_picture`) e `paging.next`. A referência também diz que algumas rotas omitem conteúdo nsfw sem o parâmetro `nsfw`; o app pede `nsfw=true` para receber a lista inteira e decide pelo `isAdult` do AniList, como numa conta AniList.

A rota de lista do MyAnimeList não foi chamada com token: o formato vem da referência e dos testes.

## Erros

Uma falha aparece no painel de contas, como as de login e atualização de perfil: "conta não conectada", "AniList: leitura da lista: …", "MyAnimeList: leitura da lista: …" ou "AniList: correspondência dos títulos do MyAnimeList: …". A lista da conta é lida inteira antes de qualquer gravação, então uma falha de leitura não acrescenta nada. Uma falha ao gravar na Minha Lista deixa o que já entrou; importar de novo completa o resto.

## Testes

| Teste | O que confere |
|---|---|
| `TestReadAnimeListTakesWatchingAndPlanningFromAniList` (`internal/integrations/animelist_test.go`) | Usuário pelo `Viewer`, dois blocos de `MediaListCollection` com `status_in`, `perChunk: 500` e o token; entrada repetida por lista personalizada entra uma vez; título adulto contado e fora; campos do item |
| `TestReadAnimeListMatchesMyAnimeListThroughAniList` | Duas páginas de `watching` e uma de `plan_to_watch`, com `limit=1000` e `nsfw=true`; 63 entradas convertidas em dois pedidos (50 e 13 IDs) sem token, na ordem da lista; títulos sem correspondência nomeados; título adulto contado |
| `TestReadAnimeListNeedsAConnectedTracker` | Discord e conta desconectada recusados sem pedido |
| `TestImportListAddsOnlyWhatIsMissing` (`internal/app/listimport_test.go`) | Item `anilist:` igual, item de fonte com o mesmo ID do AniList e item com o mesmo ID do MyAnimeList contam como "já estava"; só o anime novo entra; a segunda importação não acrescenta nada; sem conta MyAnimeList, erro |
| "abre Contas pela Minha Lista vazia, importa e diz o que entrou e o que ficou de fora" (`frontend/src/App.test.tsx`) | Botão "Abrir Contas" na Minha Lista vazia; sem botão de importar no Discord; texto do resumo com cinco títulos e "e mais 1"; Minha Lista recarregada |
| "diz quando a lista não tem nada para importar e não recarrega a Minha Lista" | Texto da lista vazia; Minha Lista não recarregada |

Duas mutações conferiram que os testes falham pelo motivo certo: sem a comparação pelo ID do MyAnimeList, `TestImportListAddsOnlyWhatIsMissing` contou dois animes novos; sem o controle de repetidos, `TestReadAnimeListTakesWatchingAndPlanningFromAniList` recebeu Frieren duas vezes.

## Pendências e limites

- Não houve importação com conta real; os testes usam fixtures, e os tokens do cofre da máquina de desenvolvimento não são usados em teste.
- O progresso da conta não aparece na Minha Lista nem na tela de detalhes. Mostrá-lo sem ficar velho exige ler a entrada do AniList ou do MyAnimeList ao abrir os detalhes, ou atualizar o item a cada sincronização.
- Um item de fonte salvo sem ID do AniList e sem ID do MyAnimeList não é reconhecido, e o anime pode aparecer duas vezes na Minha Lista, como item da fonte e como item `anilist:`.
- Um anime que nenhuma fonte tem entra na Minha Lista, mas a tela de detalhes pede para escolher o título no catálogo.
- Reassistindo, completos, pausados, abandonados e as listas de mangá não são importados.
