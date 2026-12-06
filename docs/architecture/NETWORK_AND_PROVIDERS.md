# Rede, scraping e fontes de anime

## Como as chamadas são feitas

`internal/netx.Client` é o transporte comum para integrações e provedores. Ele cria requisições com contexto, aplica o User-Agent definido pelo aplicativo, timeout e tratamento de erro HTTP. Chamadas de corpo de mídia usam `Stream`; JSON usa `JSON`. `netx.Gate` controla o intervalo entre chamadas onde o serviço define um limite. Redirecionamentos para hosts conhecidos de anúncio/rastreamento param na resposta 3xx original; os demais seguem a política HTTP normal.

As fontes remotas mudam sem aviso. Os parsers têm fixtures locais para formatos conhecidos; os testes ao vivo são opcionais e podem falhar por bloqueio, rate limit, indisponibilidade regional ou mudança do site.

A montagem dos candidatos de pesquisa fica em `internal/catalogsearch` e é chamada por `internal/app.Service.Search`. O host Android, na branch `android-mobile`, reutiliza o mesmo pacote; assim a seleção de provedores, os aliases, a identidade canônica e a paginação seguem um único fluxo.

`internal/media.Validate` e o gateway preservam um `User-Agent` definido pelo provedor e aplicam `Mozilla/5.0 AnimeCaos/3.0` somente quando a stream não define um. Isso é necessário para URLs assinadas que o player do site entrega ao navegador: trocar o User-Agent entre a extração e a requisição da mídia pode fazer a origem responder 403, embora a mesma URL responda 206 no navegador.

## AnimeFire

É o provedor principal e usa a API `https://api.animefire.one`:

| Operação | Requisição usada pelo código |
|---|---|
| Pesquisa | `GET /animes/pesquisar?q={termo}&page={página}&v=3` |
| Detalhes e episódios | `GET /anime/{id}?v=3` |
| Streams do episódio | `GET /episode/{id}?v=3` |

A API envia títulos indexados por idioma, poster, backdrop, sinopse, áudio/estado/score; detalhes incluem IDs de episódios e metadados de temporada. A aplicação usa os IDs da API como identidade, paginação da resposta e títulos disponíveis para comparação. A resolução filtra streams sinalizados offline e preserva qualidade/áudio. O URL de mídia pode terminar em `.jpg` sem ser imagem: o backend detecta HLS pelo conteúdo e utiliza cabeçalhos `Origin`/`Referer` de AnimeFire.

## AnimesFHD

Adaptador JSON público em `https://animesfhd.net` (`animesfhd` no catálogo), sem chave nem cookie.

| Operação | Requisição |
|---|---|
| Pesquisa | `GET /api/series?pagination=1&page={n}&per_page=24&q={termo}` |
| Lista sem termo | Mesmo endpoint com `sort=popular` |
| Obra e episódios | `GET /api/series/{id}?page={n}&per_page=200` |
| Fontes | `GET /api/episodes/{id}` |

`Search` faz uma chamada por página e usa `has_more`. `Details` segue só as versões declaradas na primeira página da ficha (`versions[]`), nunca títulos relacionados, e busca essas versões com até três requisições simultâneas (`fhdVersionWorkers`) para caber no preflight de 12 s da busca; uma versão secundária que responde 404 é descartada e as demais seguem; qualquer outra falha cancela as demais e é o erro devolvido, porque o catálogo guarda o `Details` por 30 minutos e uma lista incompleta ficaria em cache depois de um erro transitório. Cada versão define temporada, parte e áudio; uma versão sem temporada mantém a temporada da página da obra. Legendado e dublado com a mesma temporada, parte e número viram uma linha, e o `Resolve` obtém o outro áudio pelo `episode_id` da API. Uma versão declarada com temporada, parte ou áudio conflitantes é descartada; se for a própria obra escolhida, ela usa a temporada do `seo` e o áudio da categoria. Uma versão cujos números colidem com outra parte da mesma temporada também é descartada inteira, porque `domain.Episode` não representa partes. `Format` sai em maiúsculas (`MOVIE`, `TV`), como no AniList, e o adaptador não preenche `MALID`.

`Resolve` aceita apenas fontes nativas (MP4/HLS, sem `embed`) e detecta HLS pelo conteúdo quando a URL não diz. Quando uma fonte não dublada traz `subtitle_url`, o adaptador lê os primeiros 128 bytes desse endereço e descarta a fonte se ele entregar WebVTT, ASS/SSA ou SRT, porque `domain.Stream` não leva legenda externa ao player. Só um 404, ou uma resposta que não seja legenda, conta como fonte sem legenda externa; qualquer outra falha nessa conferência também descarta a fonte, para não oferecer episódio legendado sem legenda. Quando as versões que contêm o dono do episódio se contradizem, ou declaram uma temporada diferente da que o `Details` listou, o `Resolve` não busca áudio alternativo e oferece só as fontes do próprio episódio. Em 05/12/2026, o `subtitle_url` do filme das fixtures respondeu 404 ("Legenda indisponível para esta fonte.") e o HLS não declarava faixa de legenda; essa fonte continua oferecida. As chamadas enviam `Referer: https://animesfhd.net/` e o User-Agent padrão do `netx` (`Mozilla/5.0 AnimeCaos/3.0`), que a API aceitou na mesma data.

## AnimesOnlineCC

Provedor secundário em `https://animesonlinecc.to`. Busca e detalhes são obtidos via HTML com goquery. Os seletores toleram alguns formatos de card e atributos alternativos de capa; URLs relativas são resolvidas em relação à página atual. A paginação é inferida pelos links `next` da página.

Para episódios, temporada é lida do cabeçalho explícito do grupo e o número do episódio vem do marcador ou título. Se não há evidência explícita, o backend deixa o valor sem informar; não transforma a posição do item em temporada/número.

A resolução percorre opções de áudio e iframes/player de forma limitada, reconhece HLS por `#EXTM3U`, arquivo por `Content-Type` `video/*` e URLs disponíveis no HTML. O caminho Blogger usa primeiro o RPC público do player para recuperar renditions assinadas; se o RPC não as publicar, tenta ler o player renderizado no navegador antes de falhar. URLs assinadas não devem ser guardadas como duráveis.

As URLs encontradas em `src`, `data-src` e strings de configuração dentro de `<script>` são normalizadas como o `iframe.src` obtido pelo Selenium do scraper legado: entidades HTML e escapes comuns de JavaScript são decodificados, referências relativas são resolvidas contra a página e só são aceitos endereços HTTP(S). O extrator prioriza raízes de player; quando não há raiz, ignora candidatos genéricos ambíguos e exige marcador de player se houver mais de um iframe/vídeo. Iframes dentro de wrappers de anúncio, hosts conhecidos de tracking e URLs repetidas são descartados. Arquivos `.js`, imagens e fontes não são tratados como players. Se o scraping HTTP não encontrar um player, `browser.go` abre a página primeiro em Selenium/Firefox incluídos na instalação; Chromium/Chrome/Edge são fallback de desenvolvimento. O Firefox empacotado fica junto ao app no Windows e dentro de `usr/lib/firefox` no AppImage; GeckoDriver fica em `bin/` ou `usr/bin/`. Os caminhos `ANIMECAOS_GECKODRIVER_PATH` e `ANIMECAOS_FIREFOX_PATH` continuam disponíveis para diagnóstico e teste. Esses fluxos usam um proxy loopback temporário que bloqueia hosts conhecidos de anúncio/rastreamento e mantém o tráfego HTTPS normal em túnel; Firefox ativa proteção contra rastreamento quando esse proxy está ligado. O navegador não clica em links do documento. Um intersticial `.mypopads_protector_link` e páginas de verificação de segurança falham fechados, sem seguir links externos. `ANIMECAOS_BROWSER_PATH` configura Chromium.

O cliente HTTP, a validação de HLS/arquivos e o gateway também recusam redirecionamentos para os mesmos hosts conhecidos. O gateway responde 502 nesses destinos, em vez de devolver o `Location` ao MPV. A lista é intencionalmente baseada no hostname, não em fragmentos do caminho ou query, para preservar streams em CDNs que usam URLs assinadas. O conjunto conhecido não cobre todo domínio publicitário da web; páginas com um intersticial reconhecido permanecem indisponíveis até o provedor publicar um fluxo público de mídia.

### Anidrive e fontes com verificação do navegador

O Anidrive (`anidrive.click`) rejeita requisições HTTP genéricas com 403. Um teste anterior com Chrome visível extraiu `video.currentSrc`; a URL assinada respondeu 206 com o User-Agent e o Referer do navegador, mas 403 com o User-Agent padrão do app. `media.Validate` e o gateway preservam os cabeçalhos da fonte. Na rodada mais recente, Firefox 157.0.1 com GeckoDriver 0.36.0 abriu o mesmo endpoint público e identificou uma mídia curta de 6,876 s, 320×100, VP9 e sem áudio. FFprobe confirmou a ausência de áudio e a reprodução normal do app rejeitou o arquivo antes de entregar ao MPV. Portanto, a extração Selenium desse endpoint não confirmou um episódio reproduzível; a observação anterior de avanço no MPV não deve ser generalizada para esta resposta atual.

Não há adaptador de catálogo dedicado para `animesonline.io`; o Anidrive só é consultado quando uma página de episódio o incorpora. O caminho Selenium agora lê `iframe`, `video` e fontes JWPlayer; o serviço usa FFprobe, quando instalado, para verificar codecs de arquivos diretos e recusa mídia identificada sem faixa de áudio. A página atual acima continua pendente de uma fonte de episódio com áudio confirmada no MPV.

### Outras fontes e auditoria de anúncios

AnimeFire entrega streams estruturados pela API. SushiAnimes recebe o endereço de player por uma chamada AJAX e lê o `playerEmbed` do `srcdoc`; Otakulogia retorna URLs de mídia no GraphQL e verifica o acesso ao episódio. Esses três caminhos não percorrem iframes aleatórios da página para descobrir mídia. Na primeira amostra live Hunter x Hunter E1 desta revisão, SushiAnimes e Otakulogia passaram validação; na repetição, Sushi não retornou resultado para esse termo. Uma amostra independente de Naruto Shippuden E1 da Sushi passou HLS. AnimeFire retornou HLS 404 nas amostras Hunter x Hunter.

SushiAnimes aceita os identificadores de incorporação `data-embed` e `data-id`. Se a página não fornecer controles AJAX ou a chamada de incorporação falhar, usa o extrator comum, restrito ao contêiner de vídeo e com o mesmo filtro de anúncios; Selenium continua sendo acionado somente se a extração HTTP não resolver o player. Em 18/10/2026, Hunter x Hunter (1999) E1 avançou e aceitou seek no MPV em 1280×720, H.264/AAC.

AnimesOnlineCC reproduziu Naruto Shippuden E1 e Hunter x Hunter (2011) E2 no MPV. No E1 de Hunter x Hunter (2011), o RPC Blogger respondeu com `payload=null` e Firefox/Chrome não expuseram uma URL de mídia antes do limite do navegador; o app não deve contar essa variante como disponível para E1. O fluxo agregado confirmou o E1 da série pela Otakulogia e o MPV reproduziu por essa fonte. A extração Selenium também tenta iniciar silenciados vídeos HTML5 dentro de uma raiz identificada como player, sem clicar em links ou pop-ups.

Otakulogia reproduziu Hunter x Hunter (2011) E1 no MPV em 1280×720, H.264/AAC. O teste separado de catálogo/preflight continua útil, mas só `TestLiveProviderPlayerMPVE2E` confirma decodificação, avanço e seek no MPV. Os detalhes, hosts e comandos da auditoria estão em [Testes](../TESTING.md). O resultado `PASS` do teste diagnóstico significa que a consulta terminou; cada fonte ainda precisa passar validação de mídia para ser contada como disponível.

Para páginas JavaScript do player, Selenium WebDriver usa GeckoDriver/Firefox quando disponíveis; `ANIMECAOS_GECKODRIVER_PATH` e `ANIMECAOS_FIREFOX_PATH` selecionam os executáveis. O navegador usa o proxy local de anúncios, bloqueia pop-ups e mantém filtragem dos candidatos do DOM. Selenium lê playlist/config JWPlayer e solicita reprodução silenciada uma vez quando necessário. Para auditar visualmente, defina `$env:ANIMECAOS_BROWSER_HEADLESS='0'` no PowerShell antes de iniciar a execução local; o Firefox abrirá uma janela e exibirá o carregamento que o polling acompanha. Remova a variável ou defina outro valor para voltar ao modo headless padrão. Páginas de player sem mídia identificável e telas de verificação de segurança são rejeitadas sem clique ou resolução automatizada. Um GeckoDriver detectado sem Firefox não bloqueia o caminho Chromium/Chrome/Edge.

## Catálogo MangaDex

O cliente `internal/manga.Service` usa `https://api.mangadex.org`. A descoberta faz três consultas limitadas a 20 obras em paralelo: `order[followedCount]=desc` para o ranking, `order[latestUploadedChapter]=desc` para atividade recente e `status[]=ongoing` junto ao ranking para séries em publicação. Outra chamada lê `/manga/tag` e seleciona gêneros; a tela aplica a tag pelo `includedTags[]` usando o ID que a API retornou. Conteúdo erotica/pornographic fica fora da consulta.

O gate mantém 250 ms entre requisições. O serviço de aplicação cacheia descoberta e filtros por 15 minutos, com dados antigos disponíveis por até seis horas se a fonte falhar. Se uma consulta de prateleira falhar, as demais podem aparecer com aviso; a falha de todas retorna erro recuperável. As capas das prateleiras usam `.256.jpg` e o banner usa `.512.jpg`; imagens permanecem sob demanda.

“Em alta” é uma ordenação por capítulo enviado mais recentemente, não uma medição de visualizações. MangaDex não dá ao mangá uma grade confiável por temporada de anime; o shelf ativo usa o status `ongoing`. O catálogo mantém crédito à plataforma e ao grupo de tradução quando ele vem no capítulo, e precisa atender pedidos de remoção dos grupos. A política oficial do MangaDex proíbe anúncios e serviços pagos no aplicativo consumidor.

## Agregação e identidade

`providers.Catalog.SearchExpanded` pesquisa a consulta inicial e até oito termos em paralelo. `providers.InferSearchIntent` reconhece sufixos de temporada (`2nd Season`, `Season 2`, `2ª temporada`, `S2` e `第2期`) e acrescenta o título base. Quando só esse termo encontra um card, ele fica agrupado provisoriamente com a entrada canônica da consulta; o grupo só recebe o ID AniList e pode aparecer depois que o preflight valida E1 da temporada pedida. Isso permite resolver páginas de série que contêm várias temporadas sem aprovar E1 de uma temporada diferente. Cache positivo e negativo também são separados pelo número da temporada. Aliases canônicos vêm dos metadados AniList, incluindo títulos nativo e alternativos. A identidade canônica é associada apenas quando há correspondência exata não ambígua. A comparação prioriza o título principal retornado pelo provedor; aliases só são usados quando o título principal não identifica uma obra. Consultas adicionais usadas para deduplicar títulos semelhantes são agrupadas em um único pedido GraphQL (até oito buscas) e os metadados têm cache temporário no SQLite. Além da correspondência exata, a busca aceita a sequência completa de palavras da consulta: `hunter` encontra `City Hunter`; a busca também pode retornar filmes e continuações cujo título contenha a consulta completa. A comparação ignora acentos e trata `×` como `x`; correspondência parcial dentro de uma palavra, como `cat` em `Caterpillar`, não basta. Similaridade textual ajuda no ranking, mas não prova identidade nem autoriza juntar continuações, filmes ou temporadas.

Resultados iguais por `provider:id` são deduplicados. Uma identidade AniList comum pode agrupar opções de provedores em `variants`, preservando os IDs. Em detalhes de variantes, os provedores são consultados sem misturar episódios: o conjunto com mais grupos de temporada explícitos vence; a quantidade de episódios desempata.

Títulos principais AniList (romaji, inglês e nativo) têm precedência sobre sinônimos. Isso evita que sinônimos compartilhados ou incorretos, como “Demon Slayer” associado a Onigiri na resposta atual da API, atribuam uma identidade canônica errada. Um sinônimo só é aceito como identidade quando não existe título principal correspondente e ele é único entre os candidatos. Correspondência relacionada torna o item candidato; ela não atribui um ID canônico. Sem correspondência canônica, títulos de fontes diferentes podem permanecer em cards separados se a identidade não puder ser demonstrada. Não juntar apenas pelo texto evita misturar adaptações homônimas. Uma falha de um provedor produz aviso de resultado parcial; só falha de todos os provedores/aliases encerra a busca com erro.

## Cache e falhas

Na busca, `Service.verifySearchAvailability` valida E1 por um pool de seis verificações, com no máximo duas por provedor e timeout de 12 s por fonte. A fase de descoberta tem limite de 15 s e o preflight tem 12 s, dentro de um teto de 35 s para a operação. Se um limite expira, a resposta inclui somente os cards que já passaram no preflight e um aviso de resultado parcial. O frontend recebe o lote final por `Search`; nenhum card provisório é emitido. O resumo temporário informa altura/qualidade, fontes aprovadas e episódio amostrado, sem guardar URLs assinadas. O SQLite cacheia páginas de catálogo por 30 s (10 s quando vazias) e metadados de identidade AniList por 30 min (2 min quando vazios); a disponibilidade em memória dura 2 min positiva e 20 s negativa, separada por temporada consultada. O stream é sempre re-resolvido ao reproduzir. A checagem lê a lista de episódios pelo cache de detalhes do catálogo (30 min), pedindo só a fonte verificada, e abrir o título depois da busca reaproveita essa leitura.

Antes de abrir o player, a app valida o endereço resolvido e, para HLS, procura a maior variante acessível. Para arquivos diretos, FFprobe também confirma a faixa de vídeo e os codecs quando está disponível; se a leitura confirma vídeo sem áudio, a candidata é rejeitada. `ANIMECAOS_FFPROBE_PATH` seleciona o executável; na ausência da variável, o app procura no `PATH`, ao lado do executável e no diretório `bin` do workspace. Se FFprobe não está instalado ou não consegue inspecionar o formato, a app mantém a validação HTTP e metadados do provedor, sem afirmar codecs. Se o stream estiver indisponível, o catálogo procura o título/alias exato em outra fonte. Primeiro tenta a mesma temporada e o mesmo número explícitos. Se não houver esse par, aceita somente um título de episódio normalizado e único, inclusive quando as fontes agrupam a série em temporadas diferentes. Títulos repetidos continuam ambíguos. Similaridade fuzzy e posição na lista não escolhem streams alternativos. A mesma resolução é usada pela fila de downloads.

Para playback manual, todas as candidatas acessíveis são validadas antes da escolha. A preferência de áudio vem antes da maior altura e bitrate; FFprobe mede arquivo direto sem qualidade conhecida quando instalado. MPV pode tentar outra candidata somente antes de a posição avançar; depois disso não há troca silenciosa. O player publica codec e dimensões que o MPV reporta. FFprobe, MPV e Selenium são opcionais, então ausência desses binários limita a evidência de qualidade ou E2E, mas não autoriza inventar metadados.

Essa recuperação depende de existir uma opção equivalente publicada em outra fonte. Uma API pode listar um episódio cujo vídeo não está mais disponível; nesse caso a app retorna o erro daquele episódio e não substitui por outro conteúdo. Um erro recebido pelo MPV depois que o processo inicia é relatado no estado do player e não provoca uma nova busca automática no catálogo.

Na resolução de episódio, o provedor selecionado começa em paralelo à descoberta/resolução de variantes alternativas. Cada fonte usa o mesmo contexto cancelável; falha ou timeout de uma fonte não cancela as demais. A coleta preserva a fonte primária e a ordem das variantes para manter a preferência determinística. Antes do MPV, `Service.resolve` valida arquivos e manifestos HLS e tenta o próximo candidato se a mídia não responder. URLs repetidas são removidas antes dessa validação; resultados de busca repetidos pelo mesmo ID ou URL da mesma fonte também são consolidados. A tentativa live de 18/10 encontrou player renderizado em 10 páginas do AnimesOnlineCC; em quatro, o primeiro candidato Blogger estava indisponível ou sem rendition, e uma opção alternativa validada foi encontrada nos episódios amostrados.

- Detalhes: TTL suave de 30 min, TTL rígido de 24 h.
- AniList discovery: 4 h suave e 7 dias rígido (ver `integrations.Metadata.Discover`).
- Metadata individual e tradução têm políticas próprias descritas no código.
- Streams resolvidos não devem ser tratados como duráveis: URLs externas podem expirar ou retornar 404. Resolução bem-sucedida é distinta de reprodução sustentada.
- Erro de parser, catálogo vazio, timeout e episódio sem stream são situações diferentes. Alterações de seletor devem ganhar fixture e teste de erro correspondente.

`internal/providers/*_test.go` documenta os formatos de entrada que o parser atualmente suporta. `ANIMECAOS_LIVE=1` habilita testes de rede quando declarado em cada teste.

## Reprodução observada no app

Em 17/10/2026, a sessão local `AnimeCaos-dev` no Windows abriu o MPV e avançou o indicador de posição para 20 títulos distintos. A lista e os casos com erro remoto estão em [Testes](../TESTING.md). Essa validação confirma o início do avanço no player, mas não um episódio completo, a saída de áudio ou o EOF. A fonte selecionada não foi capturada individualmente para cada título.

Na revalidação de 17/10/2026, `TestLiveCatalogSearchAndEpisodeGroups` passou a ler o manifesto HLS ou validar o arquivo direto, além de consultar busca e detalhes. A API de AnimeFire pode responder `is_offline=false` e ainda devolver um endereço cujo arquivo retorna 404. Para Hunter x Hunter de 2011, as sete posições amostradas falharam no AnimeFire; no AnimesOnlineCC o episódio 1 falhou e o episódio 2 tinha arquivo acessível. Para One Piece, os primeiros itens e a amostra do meio falharam, mas a amostra mais recente tinha HLS válido e foi aceita por `media.Best`. O bundle público do site informa manutenção do servidor de vídeo e disponibilidade temporária concentrada em episódios novos. A tabela completa, os comandos e os limites estão em [Testes](../TESTING.md).

Essas amostras indicam indisponibilidade dos arquivos remotos testados, não prova de erro do parser. A resposta HLS de AnimeFire pode usar `.jpg`; o backend identifica `#EXTM3U` pelo conteúdo, valida as variantes e o gateway reescreve playlists/segmentos. Para a adaptação de Hunter x Hunter com 62 episódios, a pré-validação recebe 404 antes de chamar o MPV. A aplicação mantém as identidades de 1999 e 2011 separadas para não usar, pelo mesmo número, um episódio de outra adaptação. Um manifesto acessível ainda não comprova reprodução integral ou áudio; esses limites constam em [Testes](../TESTING.md).
