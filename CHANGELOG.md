# Changelog

## Catálogo: AnimesFHD (05/12/2026)

- Contribuição externa (PR #3): adaptador da API pública do AnimesFHD (`animesfhd` no catálogo), sem chave nem cookie. A busca faz uma requisição por página; `Details` segue só as versões declaradas na ficha, com temporada e áudio explícitos, e junta legendado e dublado do mesmo episódio numa linha; `Resolve` aceita só fontes nativas MP4/HLS.
- Ajustes da revisão: `Format` segue a convenção do AniList (`MOVIE`, `TV`); o adaptador não atribui `MALID`, que continua a cargo do catálogo; as versões são buscadas com até três requisições simultâneas, para caber no preflight de 12 s; uma versão ambígua ou com partes de numeração sobreposta é descartada sem esconder as demais; as requisições usam o User-Agent padrão do app, que a API aceitou em 05/12/2026.
- Fontes legendadas cujo `subtitle_url` entrega arquivo de legenda (WebVTT, ASS ou SRT) são descartadas, porque `domain.Stream` ainda não leva legenda externa ao player. Em 05/12/2026, o `subtitle_url` do filme das fixtures respondeu 404 e o HLS não tinha faixa de legenda; essa fonte continua oferecida.
- Testes offline com seis fixtures reais e casos sintéticos; o teste live opt-in passou em 05/12/2026 (Frieren: 38 episódios, 2 fontes nativas). A reprodução no MPV ainda não foi validada para esta fonte.

## Linux: tela preta do AppImage (05/12/2026)

- **Sintoma:** no Linux Mint, o AppImage abria uma janela vazia (preta com tema escuro). O backend Go iniciava e criava `state.db`, por isso o smoke test do CI passava.
- **Causa confirmada:** o AppImage inclui as bibliotecas do GStreamer usadas pelo WebKitGTK, mas nenhum plugin, e o `libgstreamer` incluído procura plugins apenas dentro do AppImage. O vídeo da splash (`avatar_loop.webm`) fazia o WebKit montar um pipeline sem `appsink`/`autoaudiosink`; o `WebKitWebProcess` abortava (`fatal signal 6`) antes de pintar a página. A falha foi reproduzida no WSL Ubuntu 26.04 com o AppImage v3.0.6-rc3, com o mesmo log enviado pelo usuário. O MiniBrowser do próprio AppImage isolou o gatilho: uma página simples funciona; uma página só com o vídeo derruba o processo.
- **Segundo defeito:** o patch do diretório dos auxiliares WebKit rodava antes de o `linuxdeploy` copiar `libwebkit2gtk` e nunca foi aplicado. O app usava `WebKitWebProcess` e `WebKitNetworkProcess` do sistema e encerrava na abertura (`SIGTRAP`) quando o sistema não tinha `libwebkit2gtk-4.1-0`.
- **Correções:** a splash só cria o `<video>` quando o WebView informa suporte a WebM VP9; caso contrário, mostra a pose estática da mascote. Depois de duas falhas de carga, o vídeo deixa de segurar a splash. O build aplica o patch depois do `linuxdeploy`, troca apenas o prefixo `/usr` e falha se o tamanho da biblioteca mudar. O smoke test do AppImage passa a exigir um `WebKitWebProcess` ativo, executado de dentro do AppImage.
- **Revisão do rc3:** as causas atribuídas no rc3 não se confirmaram. `GDK_BACKEND=x11` já era definida pelo hook do linuxdeploy-plugin-gtk e `WEBKIT_DISABLE_COMPOSITING_MODE=1` não tinha evidência; as duas saíram do hook. O `cd "$APPDIR/usr"` permanece porque o caminho corrigido é relativo.

## Android: toolchain e diagnósticos do build de mídia (26/10/2026)

- Meson 1.11.0 agora é fixado como wheel por SHA-256 porque Fontconfig 2.18.3 o exige. A normalização do staging cobre CRLF de metadados FFmpeg/libass, tabelas Unicode e arquivos Autotools; libunibreak gera `configure` no checkout Git.
- O runner preserva detalhes `config.log` em falhas. Um build real chegou ao libass e identificou `RELEASEVERSION` com CRLF; teste red/green adicionado, novo build ainda pendente.
- A suíte de ferramentas nativas passou 24 testes; nenhuma biblioteca final ou reprodução Android foi validada.
- Evidências em `mobile/docs/TESTING.md`, estado em `mobile/docs/EXECUTION_STATE.md` e especificação em `mobile/specs/011-android-native-media-build.md`.

## Android: inicialização sem quadro vazio (26/10/2026)

- O SplashScreen AndroidX fica visível até a primeira pintura React; a WebView recebe uma cobertura durante o primeiro quadro e oferece retry se a página local falhar. O teste instrumentado também cobre navegação para documento local inexistente e recuperação.
- Build debug, lint, testes unitários e seis testes instrumentados passaram no AVD API 36. Capturas frias mostram a marca nos primeiros dois segundos e a interface iniciando no terceiro. APK debug, não release: SHA-256 `31CD453E24F5B8A01396D088BA4B3A8124CA96476B1A3F414B740830B0A21B57`.
- `mobile/specs/012-android-startup-rendering.md` e `mobile/CHANGELOG.md` registram os requisitos e evidências.

## Android: licença explícita da receita de mídia (26/10/2026)

- A fonte FFmpeg fixada inclui mbedTLS na lista `EXTERNAL_LIBRARY_VERSION3_LIST`; sem `--enable-version3`, o configure aborta. A receita agora registra LGPL-3.0-or-later, mantém `--disable-gpl`/`--disable-nonfree` e valida licença/flags em conjunto.
- `mobile/native/media.lock.json` e SPEC-011 documentam o motivo. A compilação real ainda não produziu as bibliotecas finais; o gate continua aberto.

## Android: especificação inicial do build de mídia (25/10/2026)

- `mobile/specs/011-android-native-media-build.md` registra requisitos de pins, licenças, FFmpeg/libmpv para ARM64/x86_64 e validação real de playback.
- Docker no host foi habilitado e testado com container. A auditoria do build upstream mpv-android encontrou GPL/version3 ativos no FFmpeg e dependências em branches móveis, por isso essa configuração não foi copiada.
- `mobile/native/media.lock.json` registra commits candidatos, container/pacotes e toolchain Android; seu status continua `candidate-not-built`. Os 13 commits e submódulos foram buscados/verificados; libxml2 teve um HTTP 503 transitório e passou na tentativa seguinte. O NDK Linux r29 baixado correspondeu ao tamanho e SHA-1 do manifesto oficial.
- O container Docker foi construído. Validador, fetcher, patcher, verificador ELF e normalizador passaram 19 testes Python com fixtures. No terceiro ensaio, mbedTLS e dav1d compilaram; FFmpeg configure parou ao ler nomes C com CRLF. A normalização foi ampliada via TDD e ainda precisa ser validada no próximo build. Ver estado e evidências em `mobile/docs/TESTING.md` e `mobile/docs/EXECUTION_STATE.md`.

## Android: conteúdo respeita as barras do sistema (25/10/2026)

- A WebView agora recebe o padding calculado dos insets de status bar, navigation bar e recortes de tela; o conteúdo deixa de ficar por baixo da barra superior em target SDK 36.
- `SystemBarInsetsTest` reproduziu o defeito antes da correção e passou depois. Quatro testes instrumentados e Android lint passaram no AVD API 36; o APK debug foi instalado e a captura mostra a marca e as abas abaixo da status bar.
- APK de desenvolvimento, não release: SHA-256 `E4122BDEA7DFC66CB7BD7531057A689C75F85B6609E113B590E0AF5A105A958D`. Ver limitações e captura em `mobile/docs/TESTING.md`.
- Especificação: `mobile/specs/010-android-system-bar-layout.md`.

## Android: Minha Lista e histórico sem progresso simulado (25/10/2026)

- A bridge Go agora lê e atualiza Minha Lista no SQLite mobile com chave canônica `provider:id`; disponibilidade temporária não é persistida. A alteração sobrevive à reabertura do Engine.
- A interface ganhou navegação por toque entre descoberta, Minha Lista e histórico. Favoritos podem ser adicionados/removidos nos detalhes; o histórico mostra somente posição já persistida e permite remover um item.
- Enquanto player Android não registra progresso, histórico vazio é explícito e não há ação de retomar; o ponto salvo usa rótulo que não declara tempo assistido. Go core e frontend passaram fixtures (22 testes Vitest). O APK debug instalou no AVD API 36; um favorito live foi adicionado, conferido na Minha Lista e removido. A captura confirma a seção visível abaixo das abas fixas; build e smoke passaram, mas não incluem reprodução nem validação física.
- APK debug local: SHA-256 `946B642636BA1E65A879EAC332ABF20EFFF12AEB63DD3861175242C16CAC0F3F`, assinatura debug. Evidências em `mobile/docs/TESTING.md`.
- Especificação: `mobile/specs/009-mobile-library-and-history.md`.

## Android: Minha Lista e histórico sem progresso simulado (24/10/2026)

- Primeira implementação dos handlers SQLite e navegação por toque descrita acima. Nesta data apenas os testes de fixture estavam registrados; a validação do APK foi concluída em 25/10.
- Especificação: `mobile/specs/009-mobile-library-and-history.md`.

## Android: primeira navegação de detalhes e episódios (24/10/2026)

- Cards da descoberta e da busca agora abrem detalhes pelo método Go `catalog.details`, reutilizando `providers.Catalog.Details` e seu cache/seleção de variantes. Temporadas mantêm o número informado; a temporada não classificada aparece sem número.
- A tela tem loading, erro/retry, estado vazio, botão de retorno e seleção de episódio sem iniciar ou simular reprodução. Cancelamento de detalhe substituído e descarte de resposta antiga têm teste. Outro ajuste empilha as linhas de contas para eliminar overflow horizontal em telas estreitas.
- Contrato em `mobile/specs/008-android-catalog-details.md`. APK instalado no AVD API 36 abriu Naruto live com 220 episódios em quatro temporadas; viewport e documento permaneceram em 320 px. Não houve teste de reprodução.

## Android: pesquisa inicial e correção de overflow visual (24/10/2026)

- A pesquisa mobile agora chama a mesma orquestração Go de catálogo usada no desktop, com os quatro provedores, paginação, cancelamento, descarte de respostas antigas, mensagens de erro/retry e aviso de que reprodução não foi validada.
- A captura enviada pelo usuário confirmou cards cortados. A inspeção WebView identificou uma coluna principal de 2.644 px causada pela contribuição intrínseca das prateleiras, além de overflow residual pela largura mínima fixa. Grid, root e contêineres foram corrigidos; teste responsivo passou e o APK final no AVD API 36 confirmou `scrollWidth=clientWidth=320` e `scrollX=0`.
- A busca live “Naruto” no APK final retornou 20 cards na primeira página; a página 2 também foi carregada. O aviso de preflight aparece uma vez. Não é uma validação de episódio ou reprodução.
- Contratos em `mobile/specs/007-android-catalog-search.md`; consulta live Android, E1/preflight e outros fluxos de paridade seguem pendentes.

## Android: descoberta inicial conectada ao catálogo Go (24/10/2026)

- A Home Android agora chama `integrations.Metadata.Discover`, preservando as regras compartilhadas de AniList, fallback do catálogo público MAL e cache. A interface exibe prateleiras de descoberta, estados vazios, erro com retry e aviso de fallback.
- Testes Go usam resposta GraphQL fixture e verificam o mapeamento; TypeScript e 11 testes Vitest passaram. O APK debug foi instalado no AVD API 36 e o DOM exibiu dados atuais da AniList; a captura de framebuffer depois do carregamento ficou preta. Busca, detalhes, histórico e ação dos cards continuam ausentes.
- Contrato e limites registrados em `mobile/specs/006-android-discovery.md`.

## Android: primeiras ações de contas e OAuth (24/10/2026)

- O core Android agora compõe `integrations.Accounts` com o broker Keystore e expõe perfil, conexão e desconexão pelo bridge tipado. React mostra estado de AniList, MyAnimeList e Discord; AniList/Discord iniciam a autorização em Custom Tabs.
- O host aceita apenas origens HTTPS exatas dos provedores, correlaciona o resultado nativo e consome o evento antes da WebView. O callback loopback existente retorna ao app por `animecaos://oauth/complete` sem colocar código ou token no deep link.
- MyAnimeList continua indisponível para novo login até o usuário configurar o cliente OAuth; nenhum Client Secret é embutido. Testes usam fixtures e não autenticam contas reais. Rich Presence Android, login real e validação no Moto g06 continuam pendentes.
- Spec, matriz de paridade e evidências estão em `mobile/specs/005-mobile-oauth-and-accounts.md` e `mobile/docs/`.

## Início da área do projeto Android (23/10/2026)

- Definida a arquitetura Kotlin + AAR Go (`gomobile bind`) + React/TypeScript e registrado o plano completo, as especificações iniciais e a matriz de paridade em `mobile/`.
- Criado o core Go mobile com bridge JSON versionado, allowlist de método, limite de payload, resposta correlacionada, cancelamento e testes.
- Separada a abertura `store.OpenMobile`, que não importa arquivos legados; driver Android selecionado por build tag com `mattn/go-sqlite3`, mantendo `modernc.org/sqlite` no desktop. O AAR abriu o banco privado no emulador API 36.
- Criado o host Android inicial com Gradle 8.13, SDK/target 36, minSdk 26, WebViewAssetLoader, CSP e WebMessageListener restrito ao frame/origem local.
- O APK debug foi compilado/assinado, instalado no emulador API 36 e mostrou a resposta real do core Go e o evento assíncrono `system.health.checked` do Go até React. Essa fatia vertical não representa paridade; aparelho físico, cancelamento pela UI e integrações de produto seguem pendentes.
- O core Android abre a persistência SQLite privada sem importar dados legados e implementa `settings.get/save` com validação. A tela inicial de diagnóstico já grava o tema; o emulador preservou `dark` após o processo ser encerrado e iniciado novamente. As demais configurações e fluxos seguem pendentes.
- A tela Android agora expõe tema, escala, áudio preferido, quantidade de downloads simultâneos e autoplay. Autosave é serializado, erros oferecem retry e o tema `system` observa a preferência de cor do WebView. A própria tela avisa que áudio/autoplay/concorrência ainda não são consumidos porque player e fila mobile não foram integrados. Vitest 9/9 passou; APK debug novo foi instalado no emulador API 36, e a preferência “Dublado” sobreviveu a encerramento e reabertura do processo. Catálogo e demais fluxos continuam pendentes.
- Foi adicionado o broker Go de credenciais e o cofre Android AES-GCM com chave Android Keystore em armazenamento privado sem backup. O keyring desktop agora é excluído do build `android`; requests nativos são consumidos pelo host e filtrados antes dos listeners da WebView. Testes Go/race e instrumentação no AVD API 36 (3/3) passaram. O cofre ainda não foi integrado aos fluxos OAuth AniList/MAL/Discord.
- Resultados, hash, assinatura debug, ambiente e limitações estão em `mobile/docs/TESTING.md` e `mobile/docs/EXECUTION_STATE.md`.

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
