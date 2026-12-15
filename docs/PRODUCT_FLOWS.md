# Fluxos e regras de produto

Estas regras descrevem o comportamento implementado. Para a hierarquia visual e estados por tela, consulte [Frontend](architecture/FRONTEND.md) e [System design](SYSTEM_DESIGN.md).

## Janela e bandeja do Windows

- Ao iniciar, o app restaura a posição salva somente se a barra de título continuar visível em pelo menos um monitor conectado. Posições inválidas ou gravadas pelo Windows ao minimizar (`-32000,-32000`) são descartadas e a janela é centralizada.
- O botão X oculta a janela e mantém o processo ativo na bandeja. A ação `Sair` do menu encerra o processo e remove o ícone.
- Se o Windows não conseguir inicializar o ícone da bandeja, o botão X encerra o app para evitar deixá-lo invisível.
- O menu da bandeja oferece `Abrir AnimeCaos`, `Minimizar`, `Ocultar para bandeja`, `Reiniciar` e `Sair`. Ao abrir, a janela é mostrada e desminimizada. Em `wails dev`, `Reiniciar` recarrega a interface dentro do processo atual para reapresentar a splash sem encerrar o servidor Vite; o listener permanece ativo para aceitar reinícios consecutivos. Na build instalada, fecha o processo e o helper reabre o executável sem ocultar sua janela gráfica após liberar o mutex. Uma segunda instância do mesmo canal reativa a janela já existente; `wails dev` e a build instalada usam mutexes distintos para que um servidor Vite parado não capture a abertura da versão de produção.
- Na inicialização, a janela é trazida para frente e fica acima das demais enquanto a splash está visível; o frontend remove essa prioridade quando a animação termina. Um limite de segurança de 30 segundos evita manter a janela sempre no topo se a interface não conseguir concluir a splash. Abrir uma segunda instância do mesmo canal também traz a janela para frente e recarrega a interface para reapresentar a splash.
- Minimizar pelo controle nativo da janela continua minimizando para a barra de tarefas; a ação do menu da bandeja tem o mesmo comportamento. `Ocultar para bandeja` remove a janela da barra de tarefas sem encerrar o app.
- O menu de bandeja está implementado para Windows. Em Linux e macOS o app mantém o comportamento nativo de fechamento até existir um adaptador de bandeja específico para essas plataformas.

## Splash de inicialização

- A primeira tela combina a mascote à esquerda e a wordmark AnimeCaos à direita, sobre fundo preto. Quando o WebView informa que decodifica WebM VP9 (`canPlayType`), a mascote é o vídeo local, pré-carregado pelo documento de entrada e sem poster. Quando não decodifica, como no WebKitGTK do AppImage Linux, a splash não cria o elemento de vídeo e mostra a pose estática `animecaos-pose-startup-v2.png`; nesse WebView, um `<video>` encerra o processo de renderização e deixa a janela vazia. Mascote e logo iniciam juntas o fade de 560 ms quando o primeiro quadro do vídeo está decodificado, ou a imagem estática terminou de carregar, e a wordmark carregou. Se o vídeo falhar, o app tenta uma nova carga; se a segunda tentativa também falhar, mostra a ação de retry, mantém a logo oculta e deixa de segurar a abertura por causa da mascote. A logo e a mascote desaparecem em 600 ms. O rótulo “INICIANDO” permanece estático. A barra espessa mostra o percentual à direita e considera vídeo, wordmark, resposta de `Initial()` e tempo mínimo, avançando até 100% durante a saída. Não há escala, desfoque, faixas, zoom, respiração ou parallax. As transições continuam ativas mesmo quando o sistema pede movimento reduzido. O layout ajusta proporções e espaçamentos em janelas estreitas ou baixas.
- A abertura dura pelo menos 4 segundos no total: 3,4 s antes do início do fade-out e 600 ms de fade. A interface abaixo permanece sem interação até que esse tempo, a mascote (carregada ou com falha definitiva), a logo e a inicialização estejam concluídos.
- A janela nativa começa com o mesmo fundo da splash para evitar um flash de cor diferente.

## Atualização automática

- Builds instaladas no Windows e AppImage Linux verificam `/releases/latest` durante a splash. A consulta termina em até 8 s; sem rede ou release válida, a inicialização continua normalmente.
- Quando encontra uma versão mais nova, baixa o ZIP Windows ou AppImage correspondente, valida seu SHA-256 usando `SHA256SUMS` e aplica o pacote antes de liberar a interface. A barra da splash mostra o progresso do download. O helper substitui os arquivos e abre a nova versão; falha de verificação ou instalação libera a versão atual.
- Se a versão nova não abre, ou a troca da pasta falha, o helper volta a versão anterior e a reabre. Ela mostra “A atualização para a versão X não foi concluída, e o AnimeCaos continua na versão Y”, com o erro abaixo e o botão “Tentar de novo” no Windows. Por 6 horas, o app não baixa nem instala essa versão sozinho; o botão reinicia e instala na hora. Antes, cada abertura repetia a atualização que falhava, e o helper não abria nada depois da falha. Se nenhuma versão pode ser reaberta, uma caixa de erro do Windows diz o que aconteceu e onde ficou a versão anterior.
- Quando o app não consegue abrir (WebView2, pasta de dados, janela), ele grava o motivo em `startup-error.log` e mostra uma caixa de erro com o texto e o caminho do arquivo. Antes, uma falha ao abrir os dados não aparecia em lugar nenhum.
- Dois minutos depois de abrir, a versão nova apaga a instalação anterior que a troca deixou ao lado da pasta, o pacote baixado e as cópias do helper. Até a v3.0.6 eles ficavam para sempre: 2,6 GB na máquina usada nos testes.
- Fechar a janela pelo X mantém o app na bandeja do Windows. Reabrir pelo atalho repete a checagem antes de recarregar a interface na splash, que instala a versão nova como na inicialização; reabrir pela bandeja procura em segundo plano e só avisa. Depois de uma checagem sem versão nova, a próxima ao reabrir espera uma hora. Com o player aberto ou um download em andamento, o app não reinicia sozinho: mostra “Versão X disponível” e, no Windows, o botão “Reiniciar e atualizar”, que avisa o que será interrompido.
- Flatpak continua gerenciado pelo sistema. `wails dev` não busca nem instala releases. O fluxo manual de Configurações continua disponível.
- Na primeira abertura depois de uma atualização, quando a splash sai, o app mostra o diálogo "O que há de novo": título da versão, três ou quatro destaques, correções e o link para as notas completas no GitHub. "Continuar", Esc ou um clique fora fecham e gravam a versão como vista; ele não volta nessa versão. Instalação nova não mostra nada. Quem pulou versões vê a atual e, recolhidas, as que perdeu. Com uma atualização esperando instalação, o diálogo fica para a próxima abertura. A versão na barra lateral e o botão "Novidades desta versão" em Configurações › Manutenção reabrem o diálogo sem gravar nada.
- A release Windows `v2.0.0` antecede a aplicação Go/Wails, mas o atualizador Python legado consulta a mesma API e seleciona o ZIP Windows. Na primeira release 3.x, ele pede confirmação e copia o ZIP para a pasta existente; depois disso, o atualizador Go/Wails instala automaticamente as próximas versões 3.x. O atualizador legado não valida SHA-256; o atualizador Go/Wails valida o pacote antes da instalação. A edição Flatpak antiga não consegue instalar AppImage e precisa migrar manualmente.
- Ao retomar um vídeo baixado pelo histórico no Windows, caminhos longos e aliases 8.3 são reconhecidos pelo arquivo real (`os.SameFile`), para preservar o ponto de reprodução após a deduplicação do histórico local.

## Descobrir, pesquisar e abrir um anime

1. A Home combina descoberta da AniList com histórico local. Se a consulta de descoberta falhar, busca o ranking por popularidade e a temporada atual no catálogo público do MyAnimeList e informa a fonte no aviso. Quando as duas APIs falham, mantém o cache local ainda válido de uma delas. Cards de catálogo consultam resumo detalhado sob demanda.
2. Selecionar um destaque ou anime da home leva à pesquisa pelo título, conservando a referência canônica quando disponível.
3. O catálogo pesquisa aliases relevantes nas fontes registradas. Para consultas que terminam em uma temporada explícita, também tenta o título base. O preflight deve validar E1 daquela temporada antes de associar a variante ao resultado; um título base que só tenha E1 de outra temporada continua oculto.
4. A identidade canônica prefere títulos principais do AniList. Sinônimos só ajudam quando nenhum título principal corresponde e o sinônimo é único; um sinônimo ambíguo nunca transforma outro anime em resultado. Correspondências fuzzy fortes podem ser exibidas, mas não fundem identidades.
5. A busca mantém os candidatos fora da tela até concluir o preflight ou atingir o prazo de 12 s. Então devolve em um lote os cards que já passaram; candidatos que ainda não foram validados continuam ocultos. O frontend troca a grade de uma vez; consultas antigas são canceladas e suas respostas não substituem a busca atual.
6. O selo do poster informa `Até 1080p` ou `Qualidade não identificada`, com base no episódio 1. Ele aparece apenas na busca; home, histórico e biblioteca não exibem essa informação.

## Temporadas, idiomas e episódios

- Temporadas só são mostradas como fato quando a fonte/metadado fornece essa informação explicitamente.
- O identificador do episódio vem do provedor. O número humano é metadado separado; nunca substituir o ID por índice da lista.
- Um catálogo pode mostrar a mesma obra com cobertura de temporadas diferente. O app prefere o conjunto com mais temporadas explicitamente nomeadas; não combina listas de IDs diferentes.
- Áudio preferido vem da configuração; se não existir correspondência, o resolvedor usa uma alternativa disponível.
- Na validação do card, apenas o episódio 1 com número explícito é amostrado. Uma consulta com temporada explícita exige E1 daquela temporada; a cache de disponibilidade separa temporadas. Sem temporada na consulta, a temporada 1 explícita tem precedência; uma temporada ausente só é aceita quando há um único E1 não agrupado. Posição na lista nunca preenche identidade ausente.
- A busca verifica no máximo seis fontes simultaneamente e duas por provedor, com filas isoladas por provedor, prazo de 12 s para o lote e timeout de 12 s por fonte. Um prazo vencido mantém os cards já aprovados; fontes pendentes não são contadas nem entram no cache. Cancelar a busca cancela o preflight. Cache em memória guarda só o resumo: 2 min para resultado positivo e 20 s para negativo.
- A disponibilidade do primeiro episódio não garante episódios posteriores. Ao iniciar a reprodução, streams são obtidos novamente e validados; o áudio preferido vem primeiro e, dentro dele, altura e bitrate ordenam as fontes. HLS usa a variante acessível mais alta; arquivos diretos usam FFprobe para confirmar codecs e dimensões quando instalado. `ANIMECAOS_FFPROBE_PATH` configura o executável. Se FFprobe identifica um arquivo sem faixa de áudio, a fonte é descartada antes do MPV.
- Antes de avançar a posição no MPV, um erro ou timeout de início permite tentar a próxima candidata. Depois de haver avanço, a fonte não muda silenciosamente. A URL de mídia e seus cabeçalhos ficam apenas na resolução/gateway em memória, nunca no resumo de disponibilidade.
- A resolução entre variantes usa temporada/número explícitos; sem esse par, usa apenas título normalizado único, mesmo que os grupos de temporada sejam diferentes. Títulos repetidos e posição na lista não são usados para adivinhar.
- O scraping estático segue como caminho rápido. Quando uma página de player só é criada por JavaScript, o AnimesOnlineCC usa Firefox/GeckoDriver via Selenium se configurado e mantém Chromium como fallback. O navegador usa proxy local temporário para bloquear hosts conhecidos de anúncios/rastreadores e não clica em links nem resolve desafios de segurança. A extração prioriza contêineres de vídeo, filtra iframes de anúncios e rejeita intersticiais; uma verificação que continua ativa mantém a fonte indisponível. FFprobe descarta arquivos diretos sem áudio quando consegue inspecioná-los.
- O cliente HTTP, a validação de mídia e o gateway recusam redirecionamentos para hosts conhecidos de anúncios/rastreadores; o MPV não recebe a URL de destino desse redirecionamento. A lista é baseada em host e não altera URLs de CDNs comuns.
- O scraper AnimesOnlineCC decodifica entidades HTML e escapes comuns do `iframe.src`, resolve URLs relativas e rejeita esquemas diferentes de HTTP(S), seguindo o contrato do scraper Python legado.

## Reprodução e histórico

- O MPV é controlado por JSON IPC; o modo padrão do app é MPV, com opções `custom` e `system` previstas em configuração.
- O estado de player carrega identificador de sessão. Eventos de uma sessão antiga não podem substituir a seleção mais recente.
- Ao tocar mídia online, o app resolve stream com áudio/configuração atual. Mídia local abre sem depender do catálogo remoto.
- Histórico guarda anime, episódio, posição e timestamp. O evento de player atualiza a retomada durante a execução.
- Reprodução de arquivo associado a um download concluído usa a identidade original do anime/episódio. Registros offline antigos ligados ao mesmo arquivo são consolidados no histórico canônico, preservando a posição mais recente; Continuar retoma pelo arquivo local quando esse for o progresso salvo.
- Autoplay requer término natural (`EOF`) e opção habilitada. Parar/fechar o player não equivale a EOF.
- Pular abertura e encerramento: quando o AniSkip tem os tempos do episódio para um arquivo com a mesma duração (até 3 s de diferença), o MPV mostra "Pular abertura (Tab)", "Pular encerramento (Tab)" ou "Pular recapitulação (Tab)" ao entrar no trecho, e Tab pula até o fim dele. Com "Pular sozinho", abertura e encerramento são pulados sem perguntar, uma vez por sessão; trechos com cenas do episódio misturadas e recapitulações só mostram o aviso. Pular um encerramento que vai até o fim do arquivo termina o episódio como fim natural. Depende do MPV integrado e do ID do MyAnimeList do anime. Regras em [specs/skip-intro.md](specs/skip-intro.md).
- Fechar o player encerra a sessão e limpa os controles antigos da interface. Eventos atrasados de uma sessão encerrada não podem restaurar esses controles.
- Na importação antiga, índice sem ID atual recebe `needsResolve`; a UI permite procurar opções e não associa episódio por posição.

## Downloads

- Uma seleção de episódios cria trabalhos individuais, com duplicata identificada pela chave persistente da tarefa/arquivo.
- Simultaneidade aceita 1–5. Tarefas publicam progresso e estado por evento; a UI pode continuar em segundo plano.
- Cancelamento sinaliza o contexto e não libera o slot de concorrência antes de o worker terminar.
- Arquivo é baixado para temporário; só é publicado no caminho definitivo depois de verificação e finalização. Cancelamento/falha não deve aparecer como arquivo concluído.
- A biblioteca local lê arquivos já existentes e metadados, permitindo reprodução offline; excluir arquivo também remove metadado associado.
- Capítulos de mangá baixam como CBZ; erro em página impede publicação do capítulo incompleto.
- Fechar o app com downloads na fila, preparando ou baixando os deixa "Interrompido", sem mensagem de erro; ao reabrir, os temporários desses downloads são apagados. "Cancelado" fica só para o cancelamento pelo usuário.
- Itens que falharam, foram cancelados ou interrompidos têm "Tentar de novo", que devolve o mesmo registro à fila; se o episódio já estiver na fila em outro item, vale esse item. Itens finalizados saem da lista por "Remover da lista" ou "Limpar finalizados", sem apagar o arquivo.
- A gaveta e a tela Downloads mostram primeiro os ativos, na ordem em que vão rodar, e depois os finalizados, do mais recente para o mais antigo. O percentual é truncado (100% só no concluído), a velocidade sai em MB/s também no HLS e o tempo restante, como "2 min 10 s". Erros técnicos aparecem como frase curta, com o texto original em "Detalhes".
- O formato do arquivo é automático: HLS vira MKV com cópia dos fluxos, e arquivo direto mantém os bytes da origem como `.mp4`. Não há escolha de formato nem de qualidade; as propostas estão em [specs/downloads.md](specs/downloads.md).

## Minha Lista e contas

- Minha Lista usa a chave `provider:id`; ligar/desligar é persistido no bucket `watchlist`.
- Em Contas, uma conta AniList ou MyAnimeList conectada tem o botão "Importar lista", que acrescenta à Minha Lista os animes de Assistindo e Planejo assistir como itens `anilist:<id>`, abertos na tela de detalhes pela busca dos títulos nas fontes. A importação só acrescenta: um anime que já está na Minha Lista, pela mesma chave ou pelo mesmo ID do AniList ou do MyAnimeList, fica como está. Títulos adultos ficam de fora, e uma entrada do MyAnimeList sem anime no AniList fica sem correspondência. O cartão diz quantos entraram, quantos já estavam e o que ficou de fora; o progresso da conta não é copiado. A Minha Lista vazia leva a Contas pelo botão "Abrir Contas". Regras em [specs/list-import.md](specs/list-import.md).
- AniList/MAL são opcionais. A reprodução continua mesmo quando a sincronização falha; erro de integração é relatado separadamente.
- A tela Contas conecta/desconecta AniList, MyAnimeList e Discord pelo navegador do sistema; os cartões apresentam ícones, estado e perfil conectado. Configurações mantém apenas um resumo de conexão e o atalho “Gerenciar contas”. O Discord solicita apenas `identify`; ele não sincroniza episódios nem capítulos. As credenciais OAuth do aplicativo MAL são internas ao AnimeCaos e não são solicitadas ao usuário. O Client ID vem da configuração da aplicação e aponta para um cliente público, que dispensa Client Secret; um segredo salvo por versões anteriores é apagado no login MyAnimeList. As regras de login das três contas estão na [especificação de login OAuth](specs/oauth-account-login.md).
- Após o MPV encerrar um episódio, a sincronização avança a lista se houve EOF natural ou se o vídeo chegou a pelo menos 80% da duração conhecida. Fechar antes disso não marca o episódio como assistido. A integração consulta primeiro o progresso remoto, não diminui a contagem nem reabre uma obra concluída. Apenas IDs AniList/MAL canônicos e correspondentes são aceitos; sem ID, o serviço externo não é alterado.
- A sincronização usa `SaveMediaListEntry` no AniList e `PATCH /anime/{id}/my_list_status` no MyAnimeList. A reprodução não espera a resposta dessas chamadas; erros aparecem como erro de integração.
- No leitor de mangá, um capítulo lido até a última página move o progresso da obra no AniList e no MyAnimeList, uma vez por capítulo e dia, pelas mesmas regras: leitura prévia, contagem que não diminui e obra concluída que continua concluída. Vale a parte inteira do número do capítulo (12.5 conta como 12), e capítulo sem número não sincroniza. A obra só fica concluída quando o tracker conhece o total de capítulos e o capítulo chega a ele; os IDs vêm dos links que o MangaDex mantém para a obra. Regras em [specs/manga-sync.md](specs/manga-sync.md).
- Tokens são locais e a interface recebe estado de perfil, não o segredo/token.
- A opção Discord Rich Presence publica no perfil, enquanto o Discord Desktop está aberto, o anime que toca (título, temporada/episódio e tempo), o mangá aberto no leitor (título, capítulo e página) ou, fora disso, a seção do app ("Explorando mangás", "Nos downloads"), sem nomear obras. Anime e mangá levam a capa como imagem grande e o logo do app no círculo menor; a seção leva só o logo; sem capa https, o logo fica como imagem grande. Toda presença tem o botão "Conhecer o AnimeCaos", para o site. Pausa congela o contador e parar limpa a atividade; a opção é independente do login de conta. O nome e o ícone precisam estar configurados no Developer Portal; a capa e o logo da presença vão por URL e não dependem de arte enviada lá.

## Mangás

  - A página de catálogo começa com um banner de destaque da lista mais acompanhada. A seção “Categorias” fica logo abaixo do banner e antes de “Continue lendo”; mostra duas fileiras por padrão e revela as demais por “+ Ver mais”. Depois vêm as prateleiras “Top mangás”, atividade recente e séries em publicação. O banner e os cartões abrem a página da obra; não iniciam a leitura até que uma pessoa escolha capítulo.
  - “Top mangás” segue `followedCount`, “Em alta” segue o capítulo enviado mais recentemente e “Em publicação” vem do status `ongoing` do MangaDex. O catálogo não declara temporada para mangás; a interface não reaproveita a temporada de anime como se fosse calendário de publicação de uma obra.
  - Categorias são gêneros provenientes das tags oficiais do MangaDex. Selecionar uma aplica o filtro por ID, apresenta as obras retornadas e permite voltar à descoberta.
  - A estante “Continue lendo” usa carrossel horizontal ordenado pelo progresso mais recente. Cada item mostra obra, capítulo, página e, quando há contagem de páginas, uma barra de progresso; a ação retoma o ponto salvo. Durante uma busca, os resultados ficam antes da estante para manter a resposta perto do campo.
  - A busca não dispara consulta vazia. Os campos da página e do cabeçalho contextual mantêm a mesma consulta; enviar um título mostra carregamento, falha com nova tentativa, resultados com capa, status, idiomas e sinopse curta. Resultado vazio identifica a consulta e oferece retorno ao catálogo.
- Ao abrir uma obra, a tela apresenta capa, sinopse, status, idioma e capítulos, incluindo crédito do grupo de tradução quando fornecido pela API. É possível alternar idioma, ordenar capítulos, selecionar um conjunto para baixar e abrir um capítulo individual.
- O leitor abre páginas em sequência contínua por padrão e também oferece modo de página única, seletor de página, atalhos por teclado, direção RTL/LTR e botões de página/capítulo anterior e seguinte. O modo e a direção ficam salvos localmente.
- O progresso é salvo por obra, capítulo e página. Retomar uma leitura busca novamente as páginas no MangaDex; URLs temporárias não são persistidas. Com conta AniList ou MyAnimeList conectada, o capítulo lido até a última página também avança a lista da conta (ver "Minha Lista e contas").
- Falha ao buscar páginas sai do estado de carregamento, explica o problema e oferece nova tentativa para obter uma atribuição MangaDex@Home atualizada. Falha de uma imagem também mostra ação de recuperação.
- Catálogo MangaDex escolhe texto em pt-BR quando disponível e tem fallback por idiomas em `manga.Service`.
- A resposta de descoberta e os resultados por categoria usam cache local de 15 minutos (até seis horas como fallback). Se uma origem de catálogo falhar após parte das prateleiras carregar, a tela preserva as demais e exibe um aviso.
- O aplicativo mantém os créditos ao MangaDex e ao grupo de tradução quando fornecido. A política do MangaDex exige atender pedidos de remoção dos grupos e proíbe monetizar o cliente por anúncios/serviços pagos.
- Download individual/em lote é registrado na mesma fila de atividade. Cada imagem tenta qualidade original e alternativa data-saver; capítulos incompletos não são publicados. Leitura offline usa páginas do CBZ sem pedir lista de páginas à API.

## Registro de episódios e capítulos

- Cada episódio assistido até o fim (fim natural ou 80% da duração, a mesma regra da sincronização com AniList e MyAnimeList) e cada capítulo lido até a última página entram num registro, com a data e a duração do episódio. O registro guarda um item por episódio ou capítulo por dia: retomar o fim de um episódio no mesmo dia não conta duas vezes, e rever em outro dia conta.
- Episódios baixados entram com a identidade do anime enquanto o download está na lista. Arquivos locais sem anime e a leitura offline de CBZ ficam de fora.
- O primeiro registro do dia de um capítulo também inicia a sincronização da obra com AniList e MyAnimeList ([specs/manga-sync.md](specs/manga-sync.md)).
- Ainda não há tela: o registro é a base das estatísticas. Regras em [specs/activity-log.md](specs/activity-log.md).

## Backup e restauração

- Configurações › Backup exporta para um arquivo JSON a Minha Lista, o histórico de animes, o progresso dos mangás, os episódios e capítulos concluídos e as preferências. Contas conectadas, a fila e os arquivos baixados, a pasta de downloads, o player, a janela, o cache e as entradas do histórico de arquivos locais sem anime ficam de fora.
- O arquivo é escolhido no diálogo nativo do sistema, tanto para salvar quanto para restaurar; a interface não informa caminhos ao backend.
- Restaurar junta o backup ao que já está aqui. Uma entrada que só existe no backup é adicionada; quando ela existe nos dois lados, fica a mais nova (o progresso mais recente no histórico de animes e mangás, a data de inclusão na Minha Lista) e, no empate, a daqui. Nada é apagado. As entradas mantêm a data do backup, então "Continuar assistindo" mantém a ordem.
- As preferências do backup substituem as daqui, menos o player, a pasta de downloads e a janela. Preferências inválidas para esta versão são ignoradas inteiras e o resumo avisa.
- Um arquivo que não é backup, de versão mais nova ou corrompido é recusado sem mudar nada. Entradas que esta versão não restaura (credenciais, buckets desconhecidos, chave que não bate com o conteúdo) ficam de fora e são contadas.
- "Desfazer restauração" devolve o que a última restauração mudou, menos o que mudou de novo depois dela (um episódio assistido, uma preferência alterada). Só a última restauração que mudou alguma coisa pode ser desfeita. As regras completas estão na [especificação de backup e restauração](specs/backup.md).

## Interface e acessibilidade observadas

- Pesquisa no cabeçalho é compartilhada; `Ctrl+K` leva o foco ao campo.
- Sidebar desktop pode ser recolhida; em largura compacta a navegação fica no rodapé e o controle vai para o cabeçalho.
- Prévia de anime é montada fora do carrossel para não ser cortada por overflow; no layout compacto fica oculta, pois depende de hover.
- Capas podem falhar sem bloquear cards; mantém-se placeholder.
- Tema aceita `system`, `light`, `dark`; escala de UI é validada entre 1 e 1,5.
- Configurações apresenta Aparência, Reprodução, Downloads, Integrações, Backup, Manutenção e Feedback em seções abertas numa coluna. Um índice navegável acompanha a seção visível; controles relacionados usam duas colunas quando cabe e empilham em larguras menores. Tema, escala, player, autoplay, abertura e encerramento, downloads e Discord Rich Presence atualizam o estado da interface imediatamente. O ícone de navegação da tela é uma engrenagem.
- Uma fila central com debounce de 350 ms serializa `SaveSettings` e mantém apenas o snapshot mais recente pendente. Se uma gravação falhar, a escolha visual é preservada e há ação para tentar novamente. Limpeza de cache e operações de atualização têm feedback próprio e não passam pelo autosave.
- Aparência oferece opções segmentadas Sistema/Claro/Escuro; autoplay, fechamento do painel e Rich Presence usam switches com semântica `role="switch"`, foco visível e movimento reduzido respeitado. Abertura e encerramento é uma lista com "Avisar e pular com Tab" (padrão), "Pular sozinho" e "Não pular". O caminho customizado só aparece para player personalizado; o atraso do fechamento só aparece se a opção estiver ativa.
- O botão da hero continua iniciando a pesquisa pelo anime destacado; texto/ícone apresentados são “Assistir” com play.
- A seção “Found a bug?” em Configurações encaminha bugs e melhorias para o GitHub Issues e dúvidas para a categoria Q&A do Discussions. O painel mantém a mascote detetive à direita do texto e das ações.
- Downloads usa somente ícones para “Abrir pasta” e “Atualizar biblioteca”; cada botão preserva `aria-label` e tooltip.
- A base da sidebar exibe atalhos iconográficos para GitHub, site, Instagram e Twitter/X no desktop. Os estados vazios mantêm ícones para GitHub e site, sem chamada textual “Projeto e comunidade”. Os atalhos abrem no navegador do sistema.
