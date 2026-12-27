# Changelog

## Release v3.4.4

- **Publicada em 27/12/2026** pelo workflow `52161832197`, no commit `f96ae0e`, com o APK Android anexado.
- A fonte AnimesFHD usa o endereço `animesfhd.org` (PR #69, de @animesfhd, que mantém o site).
- Notas da versão em `docs/release-notes/v3.4.4.md`.

## Release v3.4.3

- **Publicada em 26/12/2026** pelo workflow `52012767491`, no commit `070ac38`, com o APK Android anexado.
- A tag `v3.4.2` não virou release: no workflow `52010314465`, o FFmpeg 6.1.1 do pacote Linux recusou opções de HLS que só existem em versões novas. Agora o app usa essas opções só quando o FFmpeg as oferece.
- O player e o download funcionam quando o computador bloqueia a conexão do app com ele mesmo (`127.0.0.1`), como podem fazer antivírus, firewall e VPN. Antes, o player ficava em 0:00 e o download falhava.
- Diagnóstico mostra se o servidor local está bloqueado.
- Notas da versão em `docs/release-notes/v3.4.3.md`.

## Release v3.4.1

- **Publicada em 26/12/2026** pelo workflow `51996269990`, no commit `412c8c2`, com o APK Android anexado.
- O APK corrige o login e os downloads com o app fora da tela (PR #64, na `android-mobile`).
- O episódio abre em conexão lenta. O player trocava de fonte a cada 10 s sem imagem, mesmo com o vídeo chegando, e podia percorrer todas sem tocar nenhuma. Agora ele espera até 45 s enquanto a fonte envia vídeo, e continua trocando após 10 s quando ela para.
- O download de um episódio usa a próxima fonte com o mesmo áudio quando a primeira falha. Antes, uma falha encerrava o download.
- Uma falha passageira do servidor de vídeo é repetida até duas vezes antes de derrubar o player ou o download.
- Notas da versão em `docs/release-notes/v3.4.1.md`.

## Release v3.4.0

- **Publicada em 26/12/2026** pelo workflow `51908015117`, no commit `49fbccc`, com o APK Android anexado.
- Primeira release com o app Android: o APK, gerado na `android-mobile` (PR #56, de @Deathfindyou), é anexado à mesma página dos pacotes Windows e Linux.
- O episódio abre sem esperar a fonte mais lenta: quando a fonte escolhida responde com o áudio pedido, as outras têm mais 6 s, e os endereços são conferidos até quatro ao mesmo tempo.
- Cada fonte é procurada por todos os títulos da obra; antes, a primeira que respondia encerrava a busca das outras.
- Um episódio visto até o fim volta a abrir do começo em "Continuar assistindo".
- A releitura (`REPEATING`) marcada no AniList continua marcada enquanto o progresso sobe.
- Importar a lista reconhece pelo título um anime salvo de uma fonte sem ID do AniList nem do MyAnimeList.
- A página de um anime mostra o estado em português ("Em exibição", "Completo").
- O `User-Agent` padrão das requisições é um só, em `netx.UserAgent`; quem confere um endereço e quem o toca usam o mesmo.
- Descobertas de mangá incompletas ficam só um minuto no cache.
- Downloads de mangá e de episódio terminam também onde não existe hard link: no Android e em pendrives exFAT ou FAT32. O arquivo existente continua sem ser substituído.
- O registro de progresso e o backup saíram de `internal/app` para `internal/tracking` e `internal/backup`, usados também pelo Android. Código e estilos sem uso foram removidos.
- A Minha Lista vazia mostra a mascote entediada, à espera de um anime, no lugar da que segurava um coração. Outras telas também ganharam a mascote: fim da Minha Lista, histórico e downloads vazios, título sem episódios, capítulo que não abre, app atualizado e "O que há de novo".
- Notas da versão em `docs/release-notes/v3.4.0.md`.

## Release Go/Wails v3.3.0

- Reúne o backup e a restauração (PR #47), o registro de episódios e capítulos (PR #48), o pular abertura com o AniSkip (PR #49), o progresso de mangá no AniList e no MyAnimeList (PR #50), a importação da lista dessas contas (PR #51), o WebView2 Evergreen no Windows (DES-16, PR #29) e a volta à versão anterior quando uma atualização falha (PR #52).
- O DES-16 muda o empacotamento e os smokes do workflow de release, então a versão passa antes por um ensaio com a tag `v3.3.0-rc1`.
- Notas da versão em `docs/release-notes/v3.3.0.md`; destaques do diálogo em `frontend/src/whatsNew.ts`.
- **Publicada em 15/12/2026** pelo workflow `49475584156`, no commit `d9da531`, depois do ensaio `v3.3.0-rc1` (workflow `49473858332`). O ZIP do Windows caiu de 584,1 MB para 278,2 MB e o instalador, de 415,8 MB para 199,4 MB.

## Atualização que falha não deixa mais o app fechado (15/12/2026)

- Se a versão nova não abre, ou a troca da pasta falha, o helper volta a versão anterior e a reabre. Até a v3.2.0, ele não abria nada, e cada abertura repetia a mesma atualização.
- A versão reaberta mostra que a atualização não foi concluída, com o erro e o botão "Tentar de novo". Por 6 horas, o app não baixa nem instala essa versão sozinho.
- A desfeita da troca usa um nome único para a cópia que não abriu e confere cada renomeação. Antes, uma segunda falha seguida deixava instalada a versão que não abre. No Windows, a renomeação espera até 10 s um antivírus ou o indexador soltar um arquivo recém-extraído.
- Quando o app não consegue abrir, o motivo vai para `startup-error.log` e aparece numa caixa de erro. Antes, uma falha ao abrir os dados não aparecia em lugar nenhum.
- O helper é uma cópia da versão instalada, então quem está na v3.2.0 ainda atualiza pelo helper antigo uma vez. As regras valem a partir da atualização seguinte.
- **Entra na v3.3.0.**

## Importar a lista do AniList e do MyAnimeList (14/12/2026)

- Em Contas, uma conta AniList ou MyAnimeList conectada ganha o botão "Importar lista", que acrescenta à Minha Lista os animes de Assistindo e Planejo assistir. A tela de detalhes abre cada um procurando o título nas fontes, como faz com os animes da Home.
- A importação só acrescenta: um anime que já está na Minha Lista, pela mesma chave ou pelo mesmo ID do AniList ou do MyAnimeList, fica como está, e importar de novo só traz o que entrou na conta depois. Títulos adultos ficam de fora, como na busca. Uma entrada do MyAnimeList é convertida para o AniList pelo ID; a que não tem correspondência é nomeada no resumo.
- O cartão da conta diz quantos animes entraram, quantos já estavam e o que ficou de fora. A Minha Lista vazia ganhou o botão "Abrir Contas".
- O progresso da conta não é copiado para o app. Regras e limites em `docs/specs/list-import.md` (PR #51). A importação não foi exercitada com conta real.
- **Entra na v3.3.0.**

## Progresso de mangá no AniList e no MyAnimeList (14/12/2026)

- Com conta AniList ou MyAnimeList conectada, o capítulo lido até a última página move o progresso do mangá na lista da conta, como o player já fazia com episódios. Vale a parte inteira do número do capítulo, uma vez por capítulo e dia, e a lista nunca volta nem reabre uma obra concluída. A obra fica concluída quando o tracker conhece o total de capítulos e o capítulo chega a ele; em publicação, fica como lendo.
- Os IDs da obra no AniList e no MyAnimeList vêm dos links que o MangaDex mantém para ela, consultados uma vez e guardados no cache. Em 14/12/2026, 44 das 47 obras das prateleiras da descoberta tinham link para o AniList e 43 para o MyAnimeList.
- Os textos de Contas e Configurações passam a citar capítulos. Ao fechar, o app espera as sincronizações em andamento.
- Regras e limites em `docs/specs/manga-sync.md` (PR #50). A sincronização não foi exercitada com conta real.
- **Entra na v3.3.0.**

## Pular abertura e encerramento (14/12/2026)

- Quando o AniSkip tem os tempos de um episódio, o MPV mostra "Pular abertura (Tab)" ao entrar na abertura, no encerramento ou na recapitulação, e a tecla Tab pula até o fim do trecho. Só valem tempos marcados num arquivo com até 3 s de diferença de duração do que está tocando, porque a abertura muda de lugar entre arquivos do mesmo episódio. Regras em `docs/specs/skip-intro.md` (PR #49).
- Nova opção em Configurações › Reprodução, "Abertura e encerramento": "Avisar e pular com Tab" (padrão), "Pular sozinho" ou "Não pular". Ela vai no backup com as outras preferências.
- Os tempos do AniSkip são enviados por quem assiste e podem estar errados: numa conferência de três episódios em 14/12/2026, dois trechos cobriam cenas do episódio. Com "Pular sozinho", um tempo errado pula parte do episódio; o risco está em `docs/CODE_REVIEW.md`.
- Os testes do pacote `app` usam um servidor local no lugar do aniskip.com.
- **Entra na v3.3.0.**

## Registro de episódios e capítulos (14/12/2026)

- O app passa a guardar cada episódio assistido até o fim (fim natural ou 80% da duração, a regra da sincronização com AniList e MyAnimeList) e cada capítulo lido até a última página, um item por episódio ou capítulo por dia, com a data e a duração. Ainda não há tela: o registro é a base das estatísticas. Regras em `docs/specs/activity-log.md` (PR #48).
- O backup leva o registro, e os resumos de exportação e restauração contam os "episódios e capítulos concluídos".
- Os testes do pacote `app` passam a usar um cofre de credenciais vazio. Na primeira execução, um teste novo disparou a sincronização com as contas conectadas no cofre do Windows; ela falhou antes de qualquer requisição (`docs/CODE_REVIEW.md`).
- **Entra na v3.3.0.**

## Backup e restauração (14/12/2026)

- Configurações › Backup exporta para um arquivo JSON a Minha Lista, o histórico de animes, o progresso dos mangás e as preferências, e restaura esse arquivo em outra instalação. Contas conectadas, downloads, a pasta de downloads, o player e a janela ficam de fora.
- Restaurar junta o backup ao que já existe: entra o que falta e, quando um item existe nos dois lados, fica o mais recente (no histórico, o progresso mais recente); nada é apagado. "Desfazer restauração" devolve o que a última restauração mudou, menos o que mudou de novo depois dela.
- O arquivo é escolhido no diálogo nativo e gravado e lido em Go; a interface não passa caminhos ao backend. Regras e limites em `docs/specs/backup.md` (PR #47).
- **Entra na v3.3.0.**

## Release Go/Wails v3.2.0

- Leva o Rich Presence para todo o app e para o leitor de mangá, com o botão do site em toda presença (PR #42), e mostra o diálogo "O que há de novo" na primeira abertura depois de cada atualização (PR #43). Corrige também a corrida que recusava "Tentar de novo" logo depois de uma falha (PR #40).
- O workflow de release não mudou desde a v3.1.1, então a versão sai sem ensaio `-rc`. A gravação da versão vista acontece só na primeira abertura, como os marcadores de migração, e `TestSecondLaunchOfTheSameVersionWritesNothing` cobre a comparação do `state.db` que o workflow faz.
- Notas da versão em `docs/release-notes/v3.2.0.md`; destaques do diálogo em `frontend/src/whatsNew.ts`.
- **Publicada em 07/12/2026** pelo workflow `47867387378`, no commit `3fdaa7b`.

## Interface: diálogo "O que há de novo" (07/12/2026)

- Na primeira abertura depois de uma atualização, o app mostra o que mudou: título da versão, três ou quatro destaques, correções e o link para as notas completas. Ele aparece uma vez por versão e nunca numa instalação nova; quem pulou versões vê as anteriores recolhidas.
- A versão na barra lateral e Configurações › Manutenção reabrem o diálogo. O conteúdo de cada versão fica em `frontend/src/whatsNew.ts`, e a preparação de release passa a exigir a entrada da nova versão (PR #43).

## Discord: presença no app e no leitor de mangá (07/12/2026)

- Fora de um anime, o Rich Presence mostra a seção aberta ("Explorando mangás", "Nos downloads", "Escolhendo um anime"), com o logo do AnimeCaos como imagem e o tempo desde que você começou a navegar. Nenhuma frase cita o título de uma obra.
- Lendo mangá, mostra o título, o capítulo e a página ("Cap. 12 · Página 5 de 20"), com a capa e o logo no círculo menor, como no anime; vale também para CBZ baixados.
- Toda presença tem o botão "Conhecer o AnimeCaos", para o site. As atualizações saem no máximo a cada 4 s, e uma presença que o Discord recusar aparece no Diagnóstico (PR #42).

## Downloads: "Tentar de novo" logo depois da falha (07/12/2026)

- A fila liberava o slot do download depois de avisar a interface do estado final. Um "Tentar de novo" ou "Remover da lista" nesse intervalo era recusado com "o download anterior ainda está terminando", e "Limpar finalizados" deixava o item na lista. Agora o slot é liberado e o estado final gravado no mesmo passo, depois da limpeza do download.
- O CI do merge da v3.1.1 na `main` falhou no Windows por essa corrida, em `TestRetryRequeuesTheSameItem`. Dois testes novos agem dentro do próprio evento do estado final e reproduzem a falha em toda execução (PR #40).

## Release Go/Wails v3.1.1

- Corrige os downloads HLS que paravam em 99% no Windows (PR #34) e revisa a fila e a interface de downloads (PR #35), guiada por `docs/specs/downloads.md`. Reúne também a capa do anime no Rich Presence (PR #36) e o prazo do teste de fumaça do Firefox empacotado (PR #33).
- O workflow de release passou a rodar o download HLS de ponta a ponta com o FFmpeg empacotado, e o teste de fumaça do Firefox mudou de prazo; por isso a versão passa antes por um ensaio `-rc`.
- Notas da versão em `docs/release-notes/v3.1.1.md`.
- **Publicada em 07/12/2026** pelo workflow `47811827547`, no commit da `v3.1.1-rc1` (`f8ec6ba`).

## Discord: capa do anime no Rich Presence (06/12/2026)

- A presença mostra a capa do anime como imagem grande, com o título no hover, e o logo do AnimeCaos no círculo menor, como os apps de música.
- Sem uma capa https utilizável (arquivo local, por exemplo), o logo continua como imagem grande (PR #36).
- O logo é o ícone `public/icon.png` do repositório, por URL. O app do Discord não tem arte de Rich Presence enviada, e a chave `logo` usada antes deixava a imagem vazia.

## Downloads: revisão da fila e da interface (06/12/2026)

- Fechar o app com downloads em andamento os deixa "Interrompido", sem mensagem de erro; antes viravam "Cancelado" com `context canceled`. Ao reabrir, os temporários desses downloads são apagados.
- Novas ações nos cards: "Tentar de novo" para itens que falharam, foram cancelados ou interrompidos, com o mesmo registro; "Remover da lista" e "Limpar finalizados", que não apagam o arquivo.
- A lista mostra primeiro o que está ativo e depois o histórico, do mais recente para o mais antigo; o episódio recém-pedido aparece no topo. O percentual não arredonda para 100% antes de terminar, a velocidade sai em MB/s também no HLS, sem `+Inf`, e o tempo restante sai como "2 min 10 s". Erros do FFmpeg e de rede viram frase curta, com o texto original em "Detalhes".
- Cada tela abre do topo. Requisitos, diagnóstico e plano de testes em `docs/specs/downloads.md` (PR #35).

## Downloads: episódios HLS falhavam no fim no Windows (06/12/2026)

- Downloads de episódios em HLS paravam em 99% e falhavam com `FFmpeg: … Error during demuxing: I/O error`. O FFmpeg já tinha gravado o episódio inteiro, mas terminava com erro, e a fila apagava o arquivo.
- O gateway entregava a playlist ao FFmpeg sem `Content-Length`, em blocos. O FFmpeg 9.0.2 empacotado no Windows trata o fechamento da conexão depois do último bloco como erro de E/S e só o informa no fim do download. O gateway agora declara o tamanho da playlist. O AppImage usa o FFmpeg 6.1.1, que não tem esse comportamento.
- Um teste de ponta a ponta baixa um episódio HLS gerado pela fila e pelo gateway; o workflow de release passa a rodá-lo com o FFmpeg empacotado no Windows e no Linux (PR #34). Comandos e resultados em `docs/TESTING.md`.

## CI: prazo do teste de fumaça do Firefox empacotado (06/12/2026)

- Na primeira tentativa da `v3.1.0-rc2` e da `v3.1.0`, o job Windows do release falhou em `TestBundledFirefoxDynamicPlayerFixture`. A sessão Selenium aplicava 12 s por conta própria e cortava a partida a frio do Firefox no runner, embora o teste desse 18 s.
- A sessão agora herda o prazo de quem chama. O app continua com 12 s por consulta, aplicados em `renderedPlayerURLs` e cobertos por um teste novo; o teste de fumaça dá um minuto ao Firefox e registra o tempo ao lado do prazo do app.
- Confirmado no runner na `v3.1.1-rc1` e na `v3.1.1`: o Firefox levou 10,4 s e 6,4 s no Windows, sem repetição de job (PR #33). Comandos e resultados em `docs/TESTING.md`.

## WebView2 Evergreen no Windows (06/12/2026)

- **Entra na v3.3.0**, depois do ensaio com a tag `v3.3.0-rc1`. É o DES-16 de `docs/specs/performance.md`.
- **Sintoma:** o pacote Windows levava o WebView2 Fixed Version 155.0.4283.62 em `bin\webview2`: 672,5 MB dos 1.441 MB instalados e cerca de 308 MB do ZIP, baixados de novo a cada atualização. A cópia fixa só recebia correções de segurança quando saía uma versão nova do AnimeCaos.
- **Mudança:** o pacote não leva mais o runtime, e o app usa o WebView2 Evergreen do sistema, que vem no Windows 11 e está na grande maioria das máquinas com Windows 10. Quando ele falta, o instalador roda o bootstrapper da Microsoft em modo silencioso, para o usuário atual. O ZIP portátil pergunta antes de abrir a janela e baixa o mesmo bootstrapper, com o diálogo em português. Máquinas sem o runtime precisam de internet uma vez.
- **Instalações antigas:** o setup apaga o `bin\webview2` de instalações até a v3.1.x, e a manutenção de dois minutos apaga o que sobrar, como depois de extrair o ZIP portátil sobre uma pasta antiga. O perfil do WebView2 continua em `%APPDATA%\AnimeCaos.exe`. Se ele foi aberto por um runtime mais novo que o instalado, o app o descarta e o WebView2 cria outro; perdem-se só preferências da interface (barra lateral e modo do leitor de mangá).
- **Smoke Windows:** a detecção do runtime usa as chaves que a Microsoft documenta (a consulta antiga não olhava `WOW6432Node`). O instalador roda antes do portátil, sobre uma pasta com um `bin\webview2` antigo que ele precisa apagar; cada abertura exige o processo WebView2 do sistema; e o helper troca a pasta com esse processo ainda fechando.
- Comandos e resultados em `docs/TESTING.md`. O que falta validar, o ensaio `-rc` e uma VM sem WebView2, está em `docs/CODE_REVIEW.md`.

## Release Go/Wails v3.1.0

- Release de desempenho, consumo de recursos e espaço em disco, a partir de relatos de travamento no Linux e de peso no Windows. Reúne as entradas abaixo marcadas como "Desempenho" (PRs #18 a #23), a checagem de atualização ao reabrir o app (PR #16) e a correção do catálogo de mangás (PR #27). O plano, as medições e os requisitos DES-1 a DES-20 estão em `docs/specs/performance.md`; o texto publicado fica em `docs/release-notes/v3.1.0.md`.
- **Fica para a fase 2:** WebView2 Evergreen no lugar do runtime fixo de 672 MB, Firefox fora do pacote do Windows, ffmpeg e ffprobe compartilhados, compressão dos pacotes e GPU no Linux. Todos mexem só no empacotamento e dependem de um ensaio com tag.
- O `release.yml` mudou na PR #13, então a tag final precisa de um ensaio `-rcN` antes (`CONTRIBUTING.md`, passo 6).
- **Publicada em 06/12/2026** pelo workflow `47621661271`, no commit da `v3.1.0-rc2`. A `rc1` ensaiou o commit anterior; a correção de mangás pediu o segundo ensaio. No `rc2` e na publicação, o job Windows só passou na repetição, porque o Firefox empacotado estourou o prazo de 12 s do smoke test na primeira tentativa (risco registrado em `docs/CODE_REVIEW.md`). Os pacotes ficaram 51 a 55 MB menores que os da v3.0.6; tamanhos e hashes em `docs/DISTRIBUTION.md`.
- Comandos e resultados da verificação em `docs/TESTING.md`.

## Mangás: catálogo bloqueado pelo desafio anti-bot do MangaDex (06/12/2026)

- A borda do MangaDex passou a redirecionar para um desafio anti-bot os pedidos com User-Agent de navegador e a recusar os pedidos sem User-Agent. O app mandava `Mozilla/5.0 AnimeCaos/3.0` em tudo, recebia a página HTML do desafio no lugar do JSON, e a tela de Mangás mostrava "Não foi possível carregar o catálogo de descoberta". Busca, capítulos, leitor e download falhavam pela mesma causa.
- O serviço de mangá agora se identifica como `AnimeCaos (+https://github.com/henriqqw/AnimeCaos)` na API, nas páginas do leitor e no download. As fontes de anime continuam com o User-Agent de antes.
- Testes que imitam a borda do MangaDex cobrem a descoberta, o download e o leitor; o teste live passou a começar pela descoberta. Comandos e resultados em `docs/TESTING.md`.

## Desempenho: interface leve no Linux, imagens e progresso (06/12/2026)

- **Imagens:** `api.Image` devolve a imagem inteira em base64 pela ponte do Wails, e cada montagem pedia de novo. `Image.tsx` guarda as 96 imagens resolvidas mais recentes e compartilha a requisição em andamento: voltar à Home pediu cada capa uma vez, contra quatro vezes antes (card e destaque, duas vezes).
- **Carregamento sem fim:** quando os destaques ou o histórico falhavam, o skeleton e o indicador de carregamento ficavam na tela para sempre, com a animação rodando. Agora a tela fica vazia e o erro aparece no alerta.
- **Linux:** o Wails força o WebKitGTK a renderizar sem GPU. `Initial()` informa a plataforma, e no Linux o CSS desliga o desfoque de fundo do cabeçalho fixo, dos painéis e do leitor e o brilho animado dos skeletons.
- **Progresso de downloads:** publicado uma vez por percentual inteiro, levando a velocidade mais recente; antes, a cada 300 ms nos downloads diretos e duas vezes por bloco de progresso do ffmpeg nos HLS. Cada publicação grava no SQLite e vira um evento.

## Desempenho: eventos do player e renderização (06/12/2026)

- **Sintoma:** com um episódio tocando no MPV e a interface sem uso, o renderer do WebView2 gastava 4,7% de um núcleo e o processo Go 1,6% nesta máquina de 12 núcleos. O MPV informa a posição a cada quadro, cerca de 24 vezes por segundo; cada linha do IPC virava um evento com o anime e o episódio completos, e o `App` guardava o evento no estado raiz, renderizando a árvore inteira, inclusive com a janela na bandeja. No Linux, o WebKitGTK pinta isso na CPU.
- **Correção:** o controlador do player publica o estado quando outro campo muda, no fim do arquivo, em erro ou quando o segundo inteiro da posição muda: 12 publicações em 10 s de reprodução, contra 243. No frontend, o evento vai para um store próprio lido só pela `PlayerBar`; o `App` renderiza de novo apenas quando a reprodução começa ou termina.
- **Prateleiras:** `Rail` recriava o `ResizeObserver` e media o layout a cada renderização da página. Agora só quando muda o número de cards.

## Desempenho: navegador headless, MPV e trabalho descartado (06/12/2026)

- **Firefox órfão:** quando uma consulta do player renderizado passava do prazo, `exec.CommandContext` encerrava só o GeckoDriver e o Firefox continuava rodando, sem pai. Buscas seguidas empilhavam navegadores inteiros na memória, o caso mais provável do relato de máquina travando no Linux. O GeckoDriver agora roda num grupo de processos próprio fora do Windows, e prazo, cancelamento e fim da sessão encerram a árvore inteira enquanto o driver ainda está vivo. Só um navegador roda por vez no app; a checagem da busca abria até seis.
- **Trabalho descartado:** o Play resolvia o próximo episódio em segundo plano e jogava o resultado fora, porque nada guardava cache dele. Saiu; o autoplay resolve o episódio seguinte quando ele começa.
- **MPV:** cache de rede limitado a 64 MiB adiante e 16 MiB atrás (os padrões do mpv são 150 e 50 MiB) e `--hwdec=auto-safe`, que usa decodificação por hardware só por métodos seguros. Durante um episódio o MPV usava 392 MB nesta máquina.
- **Checagem da busca:** a lista de episódios passa pelo cache de detalhes do catálogo, então abrir o título depois da busca reaproveita a leitura.

## Desempenho: restos de atualização e cache de imagens (06/12/2026)

- **Sintoma:** cada atualização deixava a instalação anterior renomeada para `<pasta>.previous-<data>`, o pacote baixado e uma cópia de 80 MB do helper, e nada apagava esses arquivos. Na máquina usada nos testes eram 2,6 GB: `D:\AnimeCaos.previous-20261206-014122` com 1.474 MB, o ZIP da 3.0.6 com 639 MB e seis cópias do helper de outubro. O cache de imagens estava em 205 MB, sem limite.
- **Correção:** dois minutos depois de abrir, o app apaga a instalação anterior e a cópia com falha (só quando contêm `AnimeCaos.exe`, ou cabeçalho ELF no AppImage), cópias do helper e downloads parciais parados há mais de uma hora e pacotes que não são mais novos que a versão atual. A limpeza fica no app porque o helper é uma cópia da versão substituída, então vale já na primeira atualização depois desta release. A mesma manutenção mantém o cache de imagens abaixo de 150 MB, apagando as imagens usadas há mais tempo.
- **Progresso:** o download da atualização reporta o percentual uma vez por valor (antes, uma vez por leitura da rede: 1.280 chamadas para 1 MB lido em blocos de 1.000 bytes), e o helper copia o AppImage por streaming em vez de carregá-lo inteiro na memória.

## Desempenho: assets da interface (06/12/2026)

- **Sintoma:** o executável tinha 79 MB, dos quais 62 MB eram o `frontend/dist` embutido: 43 PNGs da mascote (49,9 MB, de 1,5 a 1,8 MB cada, 36 deles sem nenhuma referência) e o vídeo da splash em 1200 × 1558 a 60 fps (12,3 MB). As artes usadas, exibidas entre 42 e 180 px, eram decodificadas no tamanho do arquivo, cerca de 6 MB de memória cada.
- **Correção:** as artes-mestre foram para `assets/mascots/`, fora do pacote. `frontend/public` ficou só com os derivados usados: seis WebP no dobro do tamanho exibido, lettering e ícone em WebP derivados de `assets/icons/` (as cópias PNG em `frontend/public` eram idênticas a eles) e o vídeo reencodado em 802 × 1040, com alfa e os mesmos 60 fps. `frontend/public` caiu de 62 MB para 2,8 MB e o executável Linux de 79,0 MB para 21,0 MB.
- **Removido:** a prévia local da splash em Three.js (`splash-preview.html`, `splash-preview.tsx`, `splash-preview.css` e `StartupMascot.tsx`) e as dependências `three` e `@types/three`. A página nunca entrou na splash de produção; o commit `2d9584fb` guarda a versão removida.
- **Proteção:** `assets_budget_test.go` exige que todo arquivo de `frontend/public` seja referenciado pela interface e caiba no orçamento.

## Atualização ao reabrir o app (06/12/2026)

- **Sintoma:** fechar a janela pelo X deixa o AnimeCaos na bandeja do Windows, e abrir pelo atalho só mostra a janela da instância que já roda, com a splash de novo. A checagem de atualização só acontecia quando o processo iniciava, então uma instalação aberta havia dias não recebia a versão nova.
- **Correção:** reabrir pelo atalho procura atualização antes de recarregar a interface, e a splash instala a versão nova como na inicialização. Reabrir pela bandeja procura em segundo plano e só avisa. Depois de uma checagem sem versão nova, a próxima ao reabrir espera uma hora.
- **Proteção:** com o player aberto ou um download em andamento, o app não reinicia sozinho. Ele mostra “Versão X disponível” e, no Windows, o botão “Reiniciar e atualizar”, que avisa o que será interrompido; downloads interrompidos por um reinício não são retomados automaticamente.

## Release: consulta do GeckoDriver com o token do job (06/12/2026)

- **Sintoma:** a primeira execução da tag `v3.0.6` perdeu o job Linux com HTTP 403 na consulta à API do GitHub que confere o digest fixado do GeckoDriver. A consulta era anônima, e a cota anônima, de 60 pedidos por hora, é dividida por IP com outros runners. A `v3.0.6-rc5`, no mesmo commit, tinha passado.
- **Correção:** `download-browser-runtime-linux.sh` e `download-browser-runtime.ps1` enviam o `GITHUB_TOKEN` do job quando ele existe, e o `release.yml` o passa aos dois passos. Fora do CI a consulta continua anônima. A correção vale a partir da próxima tag.

## Release Go/Wails v3.0.6

- Reúne as mudanças desde a v3.0.5 descritas nas entradas abaixo: janela vazia do AppImage, limite de 4 s na tradução dos destaques da Home, login de AniList, MyAnimeList (cliente público) e Discord (app novo), a fonte AnimesFHD e a separação do core Go por plataforma para o build Android. O texto publicado fica em `docs/release-notes/v3.0.6.md`.
- **Publicação:** a tag `v3.0.6` (commit `8ec881d`, o mesmo da `v3.0.6-rc5`, que ensaiou o workflow) foi publicada em 06/12/2026 e é a Latest. A primeira tentativa do workflow perdeu o job Linux por um 403 da API do GitHub; a segunda repetiu só esse job e a publicação. Pacotes e hashes em `docs/DISTRIBUTION.md`.
- **Revisão antes da tag:** três revisões de código acharam os defeitos abaixo, todos corrigidos com teste que falhava antes da correção.
  - AnimesFHD: uma versão secundária removida (404) derrubava a obra inteira; com preferência por dublado, o `Resolve` podia tocar o episódio de outra temporada; uma falha ao conferir a legenda deixava passar fonte que depende de legenda externa; uma versão sem temporada apagava a temporada da página.
  - Contas: a página do Discord dizia "Conta conectada" depois de um login com falha; recusar no AniList ou no MyAnimeList deixava o login pendente por dois minutos; o retorno local aceitava qualquer `Host` (DNS rebinding); o token ficava salvo quando o perfil falhava; a limpeza do segredo antigo do MyAnimeList podia bloquear o login; um `Open` nulo causava panic.
  - Inicialização: a splash não tinha limite de tempo se o vídeo da mascote travasse sem responder.
  - Release: as notas repetiam seções antigas, uma delas dizendo que o login do MyAnimeList falha sem segredo, não traziam a v3.0.6 e seriam geradas a partir da rc4. Agora vêm de `docs/release-notes/<tag>.md`, a lista começa na última release final e releases finais saem com `--latest`. Os padrões de versão estavam entre 3.0.2 e 3.0.5; o empacotador e o script do AppImage leem o `wails.json`, e um teste mantém `update.Version`, `package.json` e o instalador iguais a ele.
- Comandos e resultados da verificação em `docs/TESTING.md`.

## Contas: MyAnimeList com cliente público (05/12/2026)

- **Mudança:** `MALClientID` aponta para um cliente MAL novo, do tipo `other`. O cliente anterior era do tipo `web`, o único que exige Client Secret, e por isso a primeira conexão nunca concluía ([issue #4](https://github.com/henriqqw/AnimeCaos/issues/4)).
- **Login:** a autorização com PKCE `plain` abre sem exigir segredo. A troca do código e a renovação enviam `client_id` no corpo, sem `client_secret` nem cabeçalho `Authorization`. O bloqueio provisório, que falhava antes do navegador, saiu.
- **Segredo antigo:** um Client Secret salvo por versões anteriores deixa de ser lido; o login MAL o apaga do cofre e da cópia SQLite. `SetMALClientSecret` e `MALClientSecretConfigured` saíram, porque não tinham uso fora dos testes.
- **Verificação:** com o cliente novo, a troca com código falso e sem segredo devolveu `invalid_request` (o cliente passou na autenticação) e o catálogo público respondeu HTTP 200. Os testes foram escritos antes do código; `go vet`, `go test` e `go test -race` passaram. Login com conta real não foi feito. O cliente anterior continua cadastrado porque as versões publicadas usam o ID dele.

## Contas: login AniList e diagnóstico de Discord e MyAnimeList (05/12/2026)

- **Sintoma ([issue #4](https://github.com/henriqqw/AnimeCaos/issues/4)):** nenhuma conta externa conectava. O Discord mostrava “redirect_uri de OAuth2 inválido” e o AniList respondia `unsupported_grant_type`.
- **Causa no AniList:** a URL de autorização do fluxo implícito enviava `redirect_uri` e `state`. Nesse fluxo o AniList aceita só `client_id` e `response_type=token` e devolve o token ao Redirect URL cadastrado. A origem do JSON foi confirmada comparando a resposta do servidor OAuth do AniList com a do MyAnimeList; relatos de outros clientes descrevem o mesmo comportamento.
- **Correção no AniList:** a URL leva só os dois parâmetros documentados, e o campo `AniListRedirectURI` saiu de `integrations.Accounts`. A página do retorno local embute o `state` da tentativa no `POST /token`, que recusa requisições sem esse valor, e não pode ser carregada em iframe. O Redirect URL do cliente AniList é `http://localhost:9742`, conferido nas configurações do cliente.
- **Discord:** o AnimeCaos passou a usar um app Discord novo, `1578955469748183052`, no login e no Rich Presence. O Developer Portal desse app precisa do Redirect `http://127.0.0.1:9744/`, com a barra final, de Public Client habilitado para a renovação do token, do nome `AnimeCaos` e da arte Rich Presence `logo`.
- **MyAnimeList:** o cadastro atual é do tipo `web`, o único que exige Client Secret. Sem segredo no cofre, o login agora falha antes de abrir o navegador, com uma mensagem que explica o motivo; instalações com segredo legado seguem o fluxo anterior. A solução definitiva é um cliente do tipo `other` ou um serviço intermediário.
- **Validação:** os testes Go foram escritos antes da correção, falharam pelo motivo esperado e passaram depois. Comandos e resultados em [Testes](docs/TESTING.md). Nenhum login com conta real foi feito. Requisitos na [especificação de login OAuth](docs/specs/oauth-account-login.md). O teste do core Android que acompanha este contrato entra na `android-mobile` na sincronização com a `dev`.

## Catálogo: AnimesFHD (05/12/2026)

- Contribuição externa (PR #3): adaptador da API pública do AnimesFHD (`animesfhd` no catálogo), sem chave nem cookie. A busca faz uma requisição por página; `Details` segue só as versões declaradas na ficha, com temporada e áudio explícitos, e junta legendado e dublado do mesmo episódio numa linha; `Resolve` aceita só fontes nativas MP4/HLS.
- Ajustes da revisão: `Format` segue a convenção do AniList (`MOVIE`, `TV`); o adaptador não atribui `MALID`, que continua a cargo do catálogo; as versões são buscadas com até três requisições simultâneas, para caber no preflight de 12 s; uma versão ambígua ou com partes de numeração sobreposta é descartada sem esconder as demais; as requisições usam o User-Agent padrão do app, que a API aceitou em 05/12/2026.
- Fontes legendadas cujo `subtitle_url` entrega arquivo de legenda (WebVTT, ASS ou SRT) são descartadas, porque `domain.Stream` ainda não leva legenda externa ao player. Em 05/12/2026, o `subtitle_url` do filme das fixtures respondeu 404 e o HLS não tinha faixa de legenda; essa fonte continua oferecida.
- Testes offline com seis fixtures reais e casos sintéticos; o teste live opt-in passou em 05/12/2026 (Frieren: 38 episódios, 2 fontes nativas). A reprodução no MPV ainda não foi validada para esta fonte.

## Core: separação por plataforma para o build Android (05/12/2026)

- `internal/store` escolhe o driver SQLite por build tag (`modernc.org/sqlite` no desktop, `github.com/mattn/go-sqlite3` no Android) e ganhou `OpenMobile`, que não importa arquivos do desktop. O `go.mod` passa a declarar `mattn/go-sqlite3`, compilado só no build Android.
- `internal/securestore` separa o contrato (`Store`, `ErrNotFound`, `ErrUnavailable`) do keyring do desktop; no Android, o host injeta o cofre.
- `integrations.Accounts` aceita a função de abertura do navegador (`NewAccountsWithCredentialsAndOpen`), endereço e redirect do AniList configuráveis e um retorno opcional ao app (`animecaos://oauth/complete`), que recusa qualquer outra URL. No desktop, a página de conclusão do OAuth passou a ser HTML com a mesma mensagem.
- Essas mudanças existiam só no working tree da antiga `codex/android-mobile`. Entram na `dev` para que a `android-mobile` receba o core por merge, sem editar `internal/` na branch mobile. Comandos e resultados em `docs/TESTING.md`.

## Repositório: branches `main`, `dev` e `android-mobile` (05/12/2026)

- O repositório passa a ter três branches de longa duração: `main` (desktop estável e releases), `dev` (desktop e core Go compartilhado) e `android-mobile` (`dev` + app Android em `mobile/`). Nomes de branch, commits, PRs, issues e releases estão em `CONTRIBUTING.md`.
- **Motivo:** várias sessões de agente trabalhavam no mesmo checkout, que estava na `codex/android-mobile` desde 23/10/2026. Os commits desktop da 3.0.6 (`b2f1d6a`, `13f612e`, `317471b`, `338569f` e `ff5fbc3`) foram feitos nessa branch, e o código do app Android nunca tinha sido commitado. O `b2f1d6a` importava `internal/catalogsearch` antes de o pacote existir, por isso a tag `v3.0.6-rc1` não compila.
- Os commits da 3.0.6 ficaram na `main`, e a `codex/android-mobile` foi removida. As seções Android que o `b2f1d6a` trouxe para este changelog, para `docs/CODE_REVIEW.md` e para `docs/TESTING.md` foram movidas sem alteração para `mobile/CHANGELOG.md` e `mobile/docs/`, na branch `android-mobile`.
- `AGENTS.md` e o novo `CLAUDE.md` exigem worktree por tarefa e conferência da branch e dos arquivos antes de cada commit. O repositório ganhou templates de PR e de issue (bug no desktop, bug no Android, sugestão), e o CI passou a rodar em push para as três branches, além das PRs.

## Home: tradução dos destaques com limite de 4 s (05/12/2026)

- **Sintoma:** com o cache vazio, a Home podia levar até 30 s para aparecer, esperando a tradução das sinopses dos destaques.
- **Correção:** `Service.Discover` traduz só os cinco primeiros destaques, em paralelo, sob um contexto de 4 s; quando ele expira, `Translate` devolve o texto original. Entrou no commit `b2f1d6a` (v3.0.6-rc1) e não tinha entrada neste changelog.

## Linux: tela preta do AppImage (05/12/2026)

- **Sintoma:** no Linux Mint, o AppImage abria uma janela vazia (preta com tema escuro). O backend Go iniciava e criava `state.db`, por isso o smoke test do CI passava.
- **Causa confirmada:** o AppImage inclui as bibliotecas do GStreamer usadas pelo WebKitGTK, mas nenhum plugin, e o `libgstreamer` incluído procura plugins apenas dentro do AppImage. O vídeo da splash (`avatar_loop.webm`) fazia o WebKit montar um pipeline sem `appsink`/`autoaudiosink`; o `WebKitWebProcess` abortava (`fatal signal 6`) antes de pintar a página. A falha foi reproduzida no WSL Ubuntu 26.04 com o AppImage v3.0.6-rc3, com o mesmo log enviado pelo usuário. O MiniBrowser do próprio AppImage isolou o gatilho: uma página simples funciona; uma página só com o vídeo derruba o processo.
- **Segundo defeito:** o patch do diretório dos auxiliares WebKit rodava antes de o `linuxdeploy` copiar `libwebkit2gtk` e nunca foi aplicado. O app usava `WebKitWebProcess` e `WebKitNetworkProcess` do sistema e encerrava na abertura (`SIGTRAP`) quando o sistema não tinha `libwebkit2gtk-4.1-0`.
- **Correções:** a splash só cria o `<video>` quando o WebView informa suporte a WebM VP9; caso contrário, mostra a pose estática da mascote. Depois de duas falhas de carga, o vídeo deixa de segurar a splash. O build aplica o patch depois do `linuxdeploy`, troca apenas o prefixo `/usr` e falha se o tamanho da biblioteca mudar. O smoke test do AppImage passa a exigir um `WebKitWebProcess` ativo, executado de dentro do AppImage.
- **Revisão do rc3:** as causas atribuídas no rc3 não se confirmaram. `GDK_BACKEND=x11` já era definida pelo hook do linuxdeploy-plugin-gtk e `WEBKIT_DISABLE_COMPOSITING_MODE=1` não tinha evidência; as duas saíram do hook. O `cd "$APPDIR/usr"` permanece porque o caminho corrigido é relativo.

## Release Go/Wails v3.0.5

- Publicada em 21/10/2026 (horário de Brasília) pelo workflow `39699014182`; testes, smokes Windows/AppImage, assinatura Sigstore e publicação passaram.
- O helper de auto-update aguarda processos que ainda estejam executando arquivos dentro da instalação. Se o WebView2 fixo permanecer depois do fechamento do app, encerra apenas os processos desse runtime empacotado antes de trocar a pasta.
- Se o helper atingir o limite de espera, o log identifica os processos que ele detectou executando de dentro da pasta instalada.
- O teste Windows cobre um processo filho dentro da pasta instalada e o encerramento do WebView2 empacotado.
- Quem estiver na v3.0.4 ou anterior deve instalar o setup v3.0.5 manualmente uma vez; os helpers antigos não incluem a espera pelo WebView2.

## Release Go/Wails v3.0.4

- Publicada em 21/10/2026 pelo workflow `39693016202`; testes Windows/Ubuntu, smokes Windows/AppImage, checksums Sigstore e publicação passaram.
- O aviso de fallback da Home agora usa o visual do alerta 403, com a chibi de erro e a barra lateral; continua anunciado como status informativo.
- Ocultadas as janelas de console de todos os subprocessos do app no Windows. A inspeção de mídia chamava `ffprobe.exe` sem `CREATE_NO_WINDOW`, fazendo o CMD aparecer durante a Home e a validação para reprodução.

## Release Go/Wails v3.0.3

- Publicada em 21/10/2026 pelo workflow `39689059968`; os testes Windows/Ubuntu, os smokes Windows/AppImage, a assinatura Sigstore e a publicação passaram.
- Corrigido o auto-update no Windows: o helper agora usa a pasta pai da instalação como diretório de trabalho, permitindo renomear a pasta do app depois que o processo antigo fecha.
- O atualizador remove o estágio temporário quando a extração ou a troca falha.
- A release inclui as correções do MPV e do catálogo MAL fallback já publicadas na v3.0.1.
- Instalações até a v3.0.2 precisam executar o setup da v3.0.3 uma vez para substituir o helper antigo; as atualizações seguintes voltam a ser automáticas.

## Release Go/Wails v3.0.2

- Publicada em 21/10/2026 pelo workflow `39685413215`; testes Windows/Ubuntu, smokes dos pacotes, checksums Sigstore e publicação passaram.
- No Windows, o helper de atualização e o reinício pela bandeja iniciam o AnimeCaos sem a flag que oculta a janela gráfica, que podia deixar o processo ativo sem mostrar a interface.

## Release Go/Wails v3.0.1

- Publicada em 21/10/2026 pelo workflow `39681768142`; os testes Windows/Ubuntu, smokes dos pacotes, checksum Sigstore e publicação passaram.
- No Windows, iniciar o MPV sem ocultar sua primeira janela gráfica; a configuração anterior permitia áudio e IPC com a janela de vídeo invisível.
- A Home usa o catálogo público do MyAnimeList como fallback quando a AniList falha; um aviso informa a fonte, e o cache local ainda válido fica disponível se as duas APIs falharem.

## Release Go/Wails v3.0.0
- Builds instaladas Windows e AppImage Linux verificam releases ao abrir. A versão nova é baixada e validada por SHA-256 durante a splash e aplicada antes de liberar a interface; falhas de rede ou pacote deixam o app atual iniciar. `wails dev` e Flatpak não são atualizados por esse fluxo. Na migração da release v2.0.0 para Windows, o atualizador Python legado encontra o ZIP 3.x e pede confirmação; depois dessa atualização, a linha Go/Wails aplica as próximas versões durante a inicialização. Instalações Flatpak antigas devem migrar manualmente para o AppImage, pois o atualizador legado não sabe aplicar esse formato.
- Retomada de downloads reconhece aliases de caminho do Windows pelo arquivo de destino, preservando a posição salva quando o runner ou o sistema usa caminhos 8.3.
- Corrigido o CI que executava Go tests antes de criar `frontend/dist`; agora os runners instalam e compilam o frontend antes dos testes Go que incorporam seus assets.
- O workflow de release permite publicação Windows sem Authenticode quando os secrets de certificado não estão configurados, e registra essa condição nas notas e num asset. Quando os secrets existem, continua assinando/verificando os executáveis; `SHA256SUMS` recebe assinatura Sigstore em ambos os casos.
- A etapa Windows do release valida o executável principal WebView2 com certificado Microsoft e exige Authenticode válido nos componentes auxiliares; `widevinecdm.dll` é assinado pelo Google no CAB oficial.
- O smoke test Windows aguarda o encerramento efetivo do app/WebView2 antes de substituir o diretório e espera até 60 segundos pelo reinício após o update; erros do updater e da inicialização são mostrados no log do workflow.
- A preparação Windows da release repete até três vezes a instalação dos pacotes Chocolatey fixados, com espera progressiva, para tolerar indisponibilidade temporária do feed.
- Em 21/10/2026, `v3.0.0` foi publicada pelo workflow GitHub Actions após testes de CI Windows/Ubuntu, smoke do AppImage e teste Windows de instalação, atualização, reinício, desinstalação e preservação do banco. Os assets, hashes, assinatura Sigstore do manifesto e a ausência de Authenticode estão registrados em `docs/DISTRIBUTION.md` e `docs/TESTING.md`.
- Na rodada local de 20/10/2026, foram recompilados o ZIP e instalador Windows x64 e o AppImage Ubuntu 24.04 x86_64 da versão 3.0.0. Naquela data, os pacotes ainda não haviam sido publicados. A publicação ocorreu em 21/10/2026; permanecem pendentes Authenticode, VMs limpas e validação do fluxo MAL.
- Wails `dev` e o pacote instalado usam identificadores de instância separados. Abrir a build instalada não redireciona mais para uma janela `AnimeCaos-dev.exe` presa a um servidor Vite parado.
- Tokens OAuth AniList/MAL e Client Secret MAL passaram a usar Credential Manager no Windows e Secret Service no Linux. Instalações antigas migram credenciais do SQLite para o cofre e apagam a cópia ativa com secure delete/checkpoint/VACUUM; indisponibilidade do cofre aparece como erro, sem fallback em texto.
- Pacotes agora usam `3.0.0` como versão padrão; adicionados avisos de terceiros, textos de licença, inventário SHA-256 e coleta de proveniência/licenças dos pacotes MPV/FFmpeg.
- Criado CI Windows/Ubuntu e pipeline tag-based para portátil, instalador Inno Setup e AppImage; verifica Authenticode, checksums, assinatura Sigstore, reprodução MPV sintética com seek, update e preservação de dados.
- Adicionados smoke tests do Windows para migração de histórico legado e desinstalação sem remoção do banco, além de smoke do AppImage para startup e update.
- O pacote de produção agora falha se MPV/FFmpeg/FFprobe, Firefox ou GeckoDriver estiverem ausentes. Scripts baixam Firefox 157.0.1 e GeckoDriver 0.37.1 dos fornecedores oficiais com validação de SHA-512/SHA-256; o runtime completo vai no ZIP, instalador e AppImage, e o teste de release abre fixture com iframe criado por JavaScript usando esses binários empacotados. As DLLs do MPV também passam ao stage Windows.
- O AppImage local passou a preservar os binários upstream do Firefox e GeckoDriver após a coleta de dependências: o linuxdeploy alterava RPATH e corrompia a execução do GeckoDriver estático. A imagem final foi validada com fixture Selenium, reprodução/seek MPV, startup, update e preservação do banco em Ubuntu 24.04/WSL.
- WebView2 agora usa Fixed Version 155.0.4283.62, baixado do endpoint oficial; o executável principal é validado por assinatura Microsoft e os componentes têm suas assinaturas Authenticode verificadas. O app carrega o runtime da própria instalação/ZIP, inclusive no modo portátil, sem depender de runtime no sistema ou download durante a primeira execução. A versão deve ser atualizada em cada ciclo de release.
- O smoke test Windows confirmou que o processo WebView2 veio do bundle. O workflow de release `39538571500` passou e publicou `v3.0.0`; a validação offline em VM limpa e o certificado Authenticode continuam pendentes.

## Em desenvolvimento — interface, janela e documentação

- O banner do README ganhou slogan pixelado e efeitos de retícula/linhas controlados; foi criada também uma capa de perfil para X em 1500 × 500 px, com a zona da foto de perfil preservada.
- O README foi reorganizado com o banner de marca fornecido, galeria de capturas do app, instruções de instalação e uso, requisitos, opções, arquitetura, fluxos, stack, API, integrações, FAQ e links para a documentação detalhada.
- O cabeçalho do README agora resume release, stack Go/Wails/React/TypeScript, CI, plataformas, checksums Sigstore e documentação em badges clicáveis.
- Adicionado um banner horizontal da identidade AnimeCaos para perfil social.
- A splash de produção usa somente o loop local `frontend/public/avatar_loop.webm` para a mascote; não carrega PNG de poster nem fallback estático. A página antecipa o download do vídeo, espera o primeiro quadro decodificado e sincroniza o fade-in de 560 ms com a wordmark. Se houver erro, tenta recarregar uma vez e oferece nova tentativa sem revelar a logo sozinha. O fundo preto acompanha o vídeo opaco.
- A página local `frontend/splash-preview.html` usa Three.js para separar, diretamente do PNG original, a camada base e duas mechas laterais sem alterar o rosto, a pose ou o enquadramento. Uma malha suave balança as pontas continuamente; amplitude e velocidade podem ser ajustadas, o ciclo de fade/progresso reinicia a cada 8 s e movimento reduzido mantém o balanço em menor amplitude. Essa deformação vale só para a página de prévia; a splash de produção toca o arquivo WebM local.
- Na inicialização, a janela é trazida para frente e fica acima das demais até a splash terminar; um limite de segurança de 30 segundos evita mantê-la no topo caso a interface falhe. Abrir uma segunda instância do mesmo canal também traz a janela para frente e reapresenta a splash. O comando Reiniciar na bandeja recarrega a UI sem reiniciar o processo durante `wails dev`, preservando o servidor Vite; no pacote continua relançando o aplicativo.
- O menu da bandeja do Windows oferece “Reiniciar”: no pacote instalado, encerra e relança o app após liberar o mutex; em `wails dev`, recarrega a UI dentro do processo atual para preservar o servidor Vite.
- O listener do menu da bandeja permanece ativo depois de `Reiniciar`, permitindo repetir a ação durante várias sessões de `wails dev` sem perder o item após o primeiro clique.
- A splash mantém fade-in e fade-out sincronizados entre vídeo e wordmark, barra fluida de 10 px com percentual e layout adaptável à largura e altura da janela. O progresso contabiliza vídeo, wordmark, `Initial()` e tempo; a tela fica visível por pelo menos 4 s e aguarda vídeo e inicialização antes de sair.
- A mascote de Mangás usa a arte chibi de leitura e a da Home usa a reação de piscadela; ambas têm fundo transparente e carregam imediatamente.
- As mascotes ficam no fim do conteúdo das páginas de Home e Mangás, alinhadas à direita e com espaço próprio no fluxo. Não ficam fixas à janela e não cobrem os cards durante a rolagem.
- O espaço final foi reduzido nas duas páginas para aproximar as mascotes das bordas inferior e direita, mantendo uma margem segura para não cortar a arte.
- A raiz do documento ocupa a janela sem rolagem própria; a rolagem vertical do app fica em `main`.
- A grade de gêneros aparece logo abaixo do banner e antes de “Continue lendo”, com tiles monocromáticos e relevo sutil; as linhas se equilibram para preencher a largura sem deixar um card isolado esticado. A sinopse dos cards da Home aparece com os dados locais enquanto a consulta complementar carrega.
- A grade de categorias mostra duas fileiras por padrão; “+ Ver mais” revela as restantes e “− Ver menos” recolhe a lista.
- Configurações agora tem uma seção “Found a bug?” com a mascote detetive: bugs e melhorias abrem GitHub Issues e dúvidas vão para Q&A em Discussions. Os links sociais continuam sozinhos no rodapé da sidebar.
- A seção “Found a bug?” agrupa texto e ações à esquerda e posiciona a mascote à direita, inclusive no layout responsivo.
- A mascote de feedback foi ampliada para ficar legível sem competir com as ações; o tamanho diminui em telas compactas.
- O catálogo de mangás ganhou a mascote lendo no canto inferior direito, com cabelo simplificado e tamanho responsivo.
- A mascote do catálogo agora é renderizada fora da área rolável para ficar fixa na janela durante a rolagem.
- A arte fixa da Home foi atualizada para a reação de piscadela, com cabelo simplificado e caveira alinhada ao centro do torso.
- Estados vazios agora oferecem acesso ao repositório GitHub e ao site oficial por ícones compactos, com tooltip e rótulos acessíveis.
- As artes da mascote em busca sem resultados e erros inesperados agora usam as versões de cabelo simplificado: a reação de dúvida tem mechas agrupadas e arredondadas, e erros recuperáveis reutilizam a detetive com lupa.
- A mascote aparece apenas em estados contextuais: busca sem resultados, lista vazia e erros inesperados/recuperáveis; a reação da busca e a arte com lupa usam as referências escolhidas.
- A mascote dos estados vazios foi ampliada para até 180 px, mantendo a proporção e a centralização.
- Na tela Downloads, “Abrir pasta” e “Atualizar biblioteca” agora aparecem como botões somente com ícones; nomes acessíveis e tooltips preservam a identificação das ações.
- Campos MyAnimeList Client ID/Client Secret removidos da tela do usuário; o Client ID é definido internamente, o backend mantém compatibilidade com segredo legado no cofre, e o fluxo MAL sem segredo segue pendente de cliente público para desktop ou intermediário seguro.
- Rich Presence do Discord agora usa um switch visual acessível estilo Apple; a configuração técnica do Developer Portal não aparece mais em Configurações.
- O executável Windows de distribuição agora é compilado pela CLI Wails na versão do projeto; assim, o ícone da marca, o manifesto e os metadados de versão são incorporados aos recursos PE do `.exe`, usados pela janela, barra de tarefas e atalho do instalador.
- Integrações AniList e MyAnimeList agora aparecem com os favicons oficiais e ações de conectar/desconectar dentro de Configurações e da tela Contas; falhas de OAuth ficam visíveis junto ao serviço.
- Discord agora tem vínculo de perfil via OAuth PKCE, cartão com símbolo oficial, ações de atualizar/desconectar e controle visual de Rich Presence; o painel diferencia presença pública do registro de episódios no AniList/MAL.
- A presença Discord acompanha título, temporada/episódio, pausa, tempo e seek conforme o estado do MPV; o Developer Portal precisa registrar o callback `http://127.0.0.1:9744/` e a arte `logo`. Autorização e presença contra conta/cliente reais seguem pendentes.
- O Client Secret opcional do MAL pode ser salvo/removido em campo de senha local sem ser devolvido ao frontend; a troca de token envia autenticação HTTP Basic conforme a documentação oficial.
- Sincronização automática só marca progresso depois do EOF natural ou de 80% da duração conhecida, evitando enviar como assistido quando o usuário fecha o episódio cedo. Antes de gravar, consulta a lista remota para não regredir progresso nem reabrir obra concluída; testes com servidores locais validam as duas APIs.
- A área de Mangás agora funciona como fluxo completo de catálogo, capítulos e leitor: busca sob demanda, retomada visual do progresso, filtro de idioma, ordenação/seleção/download, navegação entre capítulos, modos contínuo/paginado, direção RTL/LTR, retry quando o MangaDex@Home falha e crédito do grupo de tradução quando disponível. URLs temporárias continuam fora do histórico salvo.
- O campo global de pesquisa agora acompanha o contexto de mangás no catálogo, nos capítulos e no leitor: identifica a busca como “Buscar mangás...” e envia a consulta ao catálogo MangaDex; nas demais telas, permanece como busca de animes.
- O resolvedor de páginas do MangaDex aceita capítulos em que só a qualidade `data-saver` esteja listada e valida base HTTP(S), hash e páginas antes de criar a sessão do leitor.
- Corrigida a restauração de janelas posicionadas fora da tela, incluindo o sentinel `-32000,-32000` gravado ao minimizar no Windows. No Windows, fechar pelo X oculta o app na bandeja, cujo menu permite abrir, minimizar, ocultar e sair.

- A marca enviada substituiu os ícones anteriores. O lettering foi recortado com transparência e agora aparece na sidebar expandida e no carregamento; os ícones PNG/ICO de janela e pacote usam a versão quadrada.
- Configurações agora usa uma coluna com seções abertas e índice que acompanha a rolagem. Preferências são aplicadas imediatamente e salvas por fila serializada com debounce; falhas preservam as escolhas e oferecem retry. O resumo de integrações abre a tela Contas, switches são consistentes e acessíveis, e ações de manutenção exibem feedback próprio sem barra fixa global.
- A entrada de Mangás ganhou hierarquia de catálogo: busca em destaque sincronizada com o cabeçalho, retomada em grade sem rolagem horizontal, progresso por página quando conhecido, resultados com status/idiomas/sinopse e estados vazios com caminho de retorno.
- Descoberta de mangás agora usa banner de destaque, trilhos no padrão da Home, gêneros filtráveis e ranking/atividade de publicação do MangaDex. As prateleiras são carregadas em paralelo, cacheadas por 15 minutos e usam imagens sob demanda. “Em alta” reflete capítulos enviados recentemente; “Em publicação” substitui temporada porque o catálogo não fornece um calendário sazonal confiável para mangás.
- A tela de Mangás agora reutiliza o `spotlight`, a largura de conteúdo, os cabeçalhos, os cartões de pôster para retomada e os carrosséis da Home. A busca duplicada saiu do banner e permanece no cabeçalho contextual; o destaque gira no mesmo intervalo da Home e aceita indicadores e teclas de direção.
- As capas das prateleiras da Home agora revelam “Ver anime” ao passar o mouse ou navegar por teclado, seguindo o CTA visual dos pôsteres de mangá e preservando a ação existente do card.
- As capas das prateleiras de mangá agora abrem uma prévia com título e sinopse em hover/foco, usando os dados do catálogo sem consultas extras por card; os títulos das seções ficaram sem subtítulos explicativos.
- A mascote-base ganhou cabelo longo vermelho mais liso, saia preta sem detalhes vermelhos e uma versão mini superdeformed, com cabeça maior e corpo simplificado. O pacote de artes inclui miniatura de 256 px, seis vistas de pose/ângulo, uma pose adicional de piscada e dez reações; a integração nos cards de categorias continua pendente.
- Em janelas de 761 a 1050 px, a sidebar mantém 188 px e compacta o espaçamento dos itens para preservar rótulos como “Configurações”; antes, a regra de 145 px cortava os nomes das telas.
- Cards de busca agora identificam adaptações com ano e contagem de episódios (por exemplo, Hunter x Hunter 1999/62 e 2011/148). Os valores vêm dos metadados canônicos já consultados em lote e só são associados após uma correspondência de identidade sem ambiguidade.
- O painel de prévia usa o AniList ID da obra quando confirmado, evitando exibir a contagem de episódios de outra adaptação com título parecido.
- A resolução da SushiAnimes aceita os atributos `data-id` e `data-embed` e usa o extrator de player filtrado quando a opção AJAX não está disponível. O fallback Blogger da AnimesOnlineCC tenta Selenium quando o RPC não publica renditions; o navegador também pode iniciar silenciadamente um vídeo HTML5 dentro do player.
- Consultas que terminam em ano, como `Hunter x Hunter 2011`, pesquisam também o título base, mas só mantêm resultados que correspondam ao ano consultado; isso recupera o título na Otakulogia sem misturar a versão de 1999.
- Testes live recentes confirmaram busca → resolução → gateway → MPV para SushiAnimes, AnimesOnlineCC e Otakulogia. AnimesOnlineCC Hunter E1 recebeu `payload=null` do RPC Blogger e continua sem mídia extraível; Hunter E2 e Naruto E1 tocaram. No app, Hunter 2011 E1 passou pelo fallback Otakulogia. Detalhes e limites em `docs/TESTING.md`.
- A busca passa a consultar quatro fontes registradas; fontes sem fluxo reproduzível confirmado foram retiradas do catálogo.
- O encerramento de árvore do GeckoDriver no Windows limita `taskkill` a 2 s e mantém a tentativa de terminar o processo do driver se o comando falhar. Um teste Selenium opt-in usa servidor HTTP local para validar a rejeição de um desafio persistente.
- A sessão Firefox usa `pageLoadStrategy=eager` para iniciar o polling após o DOM inicial e um diretório temporário exclusivo para cache em disco, removido no encerramento. Erros de timeout registram o último estado observado e continuam identificáveis com `errors.Is`; `$env:ANIMECAOS_BROWSER_HEADLESS='0'` abre a janela para auditoria visual, mantendo a rejeição rápida de catálogo ausente/incompleto e de páginas de verificação.
- Arquivos disponíveis offline agora usam ícones compactos para reproduzir/ler, abrir a pasta do item e excluir; o backend valida o caminho antes de revelar a pasta.
- As ações “Continuar” do Histórico e do carrossel “Continuar assistindo” agora mostram o ícone de play à esquerda, mantendo o rótulo acessível e a retomada existente.
- Reprodução de arquivo baixado agora compartilha o histórico canônico do anime; entradas locais duplicadas são consolidadas e continuam retomando pelo arquivo offline.
- Abrir pasta reutiliza a janela do Explorer quando já existe e a traz para frente; caso contrário, abre o diretório e aguarda a janela aparecer.
- O scraping de players agora usa contêineres de vídeo em vez de varrer iframes da página toda; navegadores Selenium/Chromium bloqueiam hosts conhecidos de anúncio/rastreamento por proxy local e não abrem pop-ups automáticos. Clientes HTTP, validação e gateway MPV também interrompem redirects para esses hosts; intersticiais reconhecidos ficam indisponíveis, sem seguir o link.
- Spinner da busca volta a girar mesmo em sistemas com movimento reduzido; skeletons recebem shimmer suave, discreto e escalonado durante o carregamento.
- Estados genéricos “Carregando…” agora mostram três pontos pulsantes em vermelho, incluindo o carregamento de episódios.
- Skeleton inicial da busca agora exibe 10 cards para completar melhor a grade durante o carregamento.
- Busca só publica animes cujo episódio de amostra passou pelo preflight de mídia; cards chegam em um lote final, sem URLs de stream no resumo. Consultas com temporada explícita validam E1 daquela temporada.
- Corrigida a busca vazia quando o preflight atingia o prazo: cards já aprovados são preservados no lote final; candidatos pendentes seguem ocultos. Filas separadas por provedor evitam starvation, e o orçamento do preflight caiu de 20 s para 12 s.
- Busca prioriza títulos principais sobre sinônimos ambíguos do AniList e agrupa fontes apenas quando a identidade canônica coincide.
- Canonicalização agora prioriza o título principal do provedor sobre aliases genéricos: a busca `hunter` volta a mostrar separadamente Hunter x Hunter (1999) e (2011), com o E1 da Otakulogia aprovado no preflight.
- A busca também aceita títulos relacionados quando a consulta aparece como sequência completa de palavras no título principal. `hunter` pode encontrar `City Hunter`; o preflight continua obrigatório e cada identidade permanece separada. A lista final é exibida em lote com limites de descoberta/preflight e cancelamento.
- Busca com temporada, como `Tensei Shitara Ken Deshita 2nd Season`, também consulta o título base. Variantes só recebem a identidade AniList da temporada depois de uma fonte confirmar o E1 sazonal; a disponibilidade e o cache distinguem T2 E1 de E1.
- Consultas AniList auxiliares para identidade são agrupadas em uma chamada GraphQL e cacheadas por título. Na amostra live `Tensei Shitara`, sete grupos reproduzíveis levaram 8,29 s no pacote; as três fontes de Dai Nana Ouji foram consolidadas em um card.
- Páginas de busca dos provedores têm cache curto (30 s com itens, 10 s vazias); o preflight de mídia segue sendo uma etapa separada para limitar cards sem stream funcional.
- Preflight usa concorrência 6/2 por provedor, timeout por fonte e cache efêmero; a seleção de playback compara áudio, resolução e bitrate e tenta outra candidata apenas antes de avançar no MPV.
- MPV agora reporta dimensões; FFprobe mede arquivos diretos quando instalado. Selenium WebDriver com GeckoDriver/Firefox é opcional para players dinâmicos, preservando Chromium como fallback.
- Selenium agora lê playlist/config do JWPlayer e pode ser aberto visivelmente por `ANIMECAOS_BROWSER_HEADLESS=0`. Firefox 157.0.1 e GeckoDriver 0.36.0 foram configurados neste ambiente; a validação também rejeita arquivos que FFprobe confirma não terem áudio.
- `ANIMECAOS_FFPROBE_PATH` configura FFprobe fora do `PATH`, e a busca também detecta `bin/ffprobe.exe` no workspace.
- O `AnimeCaos-dev` foi reiniciado com `wails dev` e está aberto para validação manual.
- Um teste atual do embed Anidrive retornou apenas um clipe VP9 de 6,876 s, 320×100 e sem áudio. FFprobe o recusou antes do MPV; Anidrive segue sem E2E reproduzível confirmado para esse episódio.

- Corrigido o recorte das prévias de anime: o painel agora fica acima dos carrosséis e acompanha rolagem/redimensionamento.
- Sidebar recolhível com animação curta, controle visível no desktop e no cabeçalho compacto.
- Ação do destaque da home agora usa ícone de play e texto “Assistir”; a busca de opções permanece parte do fluxo.
- Reprodução agora valida variantes HLS e tenta a mesma temporada/episódio em outra fonte quando o vídeo primário retorna erro.
- Fallback de episódio resolve fontes alternativas em paralelo, conserva preferência determinística, remove URLs repetidas e decodifica escapes comuns do player HTML do AnimesOnlineCC antes da validação de mídia.
- Scraper do AnimesOnlineCC agora usa Chrome/Chromium/Edge headless como fallback quando o player só aparece após JavaScript; o `src` renderizado passa pela resolução e validação habituais.
- Validação live em 10 títulos encontrou mídia amostrada nos 10 casos AnimesOnlineCC; Demon Slayer também passou pelo fallback agregado após 404 no AnimeFire. AnimeFire forneceu mídia acessível em apenas um dos dez títulos amostrados.
- Sessões de MPV encerradas limpam os controles antigos; o fallback entre catálogos aceita um título de episódio exato e único quando as fontes organizam as temporadas de formas diferentes.
- Validação manual no app Windows de desenvolvimento: busca, seleção de temporada e reprodução no MPV aprovadas em 20 títulos. Também foram registrados erros HTTP 404 em cinco outros títulos; os resultados estão em `docs/TESTING.md`.
- Checagem live anterior consultou dez combinações de título e fonte para cinco séries, mas só confirmava a obtenção de URL. O teste agora valida a resposta de mídia antes de contar um episódio como acessível; resultados atuais estão em `docs/TESTING.md`.
- Teste live de catálogo agora lê playlists HLS ou valida arquivos diretos em amostras do início, meio e fim da série; o teste anterior contava apenas o retorno de uma URL.
- Revalidação de Hunter x Hunter e One Piece separou URL de catálogo e mídia acessível: episódios antigos amostrados responderam 404, enquanto o episódio recente de One Piece teve HLS válido; Hunter x Hunter 2011 abriu o episódio 2 pelo fallback secundário.
- Mensagem de HLS 404 agora explica que o servidor não encontrou o arquivo do episódio; o teste cobre essa distinção.
- Ícones-fonte do Wails foram alinhados à logo AnimeCaos e incluídos nas exceções de versionamento. O executável ainda precisa ser reconstruído para confirmar o ícone da janela/taskbar.
- Organizada a documentação em capítulos de arquitetura, backend, frontend, dados, rede, integrações, fluxos de produto, operações e testes; criado `AGENTS.md` para orientar atualização contínua.
- Documentada a arquitetura de expansão do catálogo, o estado real dos provedores e os critérios para integrar novas fontes públicas sem contornar controles de acesso.
- `media.Validate` e o gateway agora preservam o User-Agent específico da fonte. Selenium/Chrome visível extraiu a mídia do JWPlayer Anidrive e o MPV avançou 2 s com H.264/AAC; o teste de AnimeOnlineCC também chegou ao EOF com H.264/AAC.
- AnimeOnline.io/Anidrive ainda não tem adaptador de catálogo no app.
- Validação automatizada registrada em `docs/TESTING.md`: `go test ./...`, checagem TypeScript e 18 testes de frontend passaram. Build e empacotamento continuam sem execução.

## Próxima versão Go

- Busca agora mostra indicador de progresso e skeletons de cards com acento vermelho discreto; carregar mais preserva os resultados já visíveis.
- Histórico de animes paginado em grupos de 24, com controles responsivos para avançar e voltar.
- Seletor de temporada da tela de detalhes substituído por um menu próprio acessível.
- Ação de Minha Lista nos detalhes usa o ícone da sidebar e fica vermelha quando salva.
- Preview dos cards compactado, ancorado ao card e com sinopse limitada, sem rolagem interna.
- Migração da aplicação desktop para Go, Wails 2, React e TypeScript.
- Catálogo multilíngue, resolução de variantes entre AnimeFire, AnimesOnlineCC, SushiAnimes e Otakulogia, e seleção de áudio por player.
- Temas claro, escuro e sistema; splash com identidade AnimeCaos; layout responsivo e skeletons.
- Fontes, testes, scripts e documentos do aplicativo Python preservados em `Legacy/`.
- Revisão técnica e especificação visual/UX atualizadas em `docs/`.

O histórico detalhado da versão Python está em `Legacy/CHANGELOG.python.md`.
