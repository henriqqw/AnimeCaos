# Backend Go

## Composição

`internal/app.Service` é o ponto de entrada da aplicação. `New` abre a base SQLite, cria o gateway de mídia e um cliente HTTP compartilhado; instancia o catálogo com AnimeFire, AnimesOnlineCC, SushiAnimes, Otakulogia e AnimesFHD, além de AniList, contas, Discord, MangaDex, player, fila e atualizador. Wails e CLI recebem a mesma instância de serviço e, portanto, compartilham as regras de negócio.

| Pacote | Responsabilidade atual |
|---|---|
| `internal/domain` | Modelos JSON e interface `AnimeProvider` |
| `internal/app` | Casos de uso, operações canceláveis, coordenação de reprodução e eventos |
| `internal/providers` | Fontes de anime, parser e agregação/busca canônica |
| `internal/providers/browser.go`, `selenium.go` | Chromium ou Selenium/Firefox para ler player criado por JavaScript quando o scraping HTTP não encontra uma fonte |
| `internal/integrations` | AniList, OAuth/contas, Discord Rich Presence e tempos de abertura do AniSkip |
| `internal/tracking` | Registro do que foi visto e lido, progresso nas contas e importação da lista; compartilhado com o Android |
| `internal/backup` | Formato, exportação, restauração e desfazer do backup; compartilhado com o Android |
| `internal/manga` | Catálogo, capítulos, imagens e arquivo CBZ MangaDex |
| `internal/downloads` | Fila concorrente, persistência de tarefas e biblioteca local |
| `internal/media` | Proxy/gateway de mídia, HLS e arquivos locais/compactados |
| `internal/player` | Processo MPV, IPC, estado de playback e comandos da sessão (tecla ligada, texto sobre o vídeo e salto) |
| `internal/netx` | Cliente HTTP, limites, timeout e erros de rede |
| `internal/store` | SQLite, cache TTL, buckets e importação do legado |
| `internal/platform` | Caminhos e operações do sistema operacional; separa o ocultamento de console de processos auxiliares da visibilidade de janelas gráficas |
| `internal/update` | Verificação, download validado, staging e helper de substituição |

O detalhe por arquivo está em [CODE_MAP.md](../CODE_MAP.md).

## Serviço Wails

O binding é a API do aplicativo desktop, não uma API de rede. Métodos exportados presentes em `internal/app.Service`:

`Initial`, `Settings`, `SaveSettings`, `Cancel`, `Search`, `Discover`, `Details`, `Preview`, `SaveHistoryCover`, `Library`, `Favorite`, `History`, `RemoveHistory`, `Resume`, `Play`, `PlayerCommand`, `Adjacent`, `Enqueue`, `Downloads`, `CancelDownload`, `RetryDownload`, `RemoveDownload`, `ClearDownloads`, `LocalFiles`, `DeleteFile`, `OpenDownloads`, `OpenLocalFolder`, `PlayLocal`, `MangaSearch`, `Chapters`, `ChaptersLanguage`, `Pages`, `MangaHistory`, `SaveMangaProgress`, `DownloadManga`, `Accounts`, `Login`, `Logout`, `RefreshAccount`, `CheckUpdate`, `DownloadUpdate`, `InstallUpdate`, `ClearCache`, `Diagnose` e `OfflinePages`.

Os tipos e argumentos visíveis para o frontend estão definidos em `frontend/src/api.ts` e `frontend/src/types.ts`. Os métodos do objeto `Desktop` em `main.go` abrem diálogo para pasta/player e navegador. Para assinaturas completas, use o código como referência.

### Eventos enviados do Go ao frontend

| Evento | Conteúdo | Uso |
|---|---|---|
| `player` | `PlayerEvent`: estado, anime e episódio; o MPV informa a posição a cada quadro, e o controlador publica quando outro campo muda ou quando muda o segundo inteiro | Atualiza player, histórico e progresso de reprodução |
| `download` | `domain.Download`, publicado uma vez por percentual inteiro do progresso, ou a cada 2 s sem tamanho ou duração conhecidos | Atualiza fila e estado de cada tarefa |
| `error` | texto de erro | Exibe falhas não associadas ao retorno de uma chamada normal |
| `update` | mapa com `id` e `percent` | Progresso do download do pacote de atualização |
| `quit` | sem payload relevante | Fecha a janela após preparar a troca de versão |

Não há contrato de replay dos eventos; a UI consulta `Initial`, `Downloads`, `History` etc. para obter estado inicial.

## Operações, cancelamento e concorrência

Operações de busca, descoberta, preview, detalhes e fluxo de player recebem um identificador opaco da UI. `Service.operation` substitui a operação anterior com o mesmo identificador e cria contexto com timeout. `Cancel(id)` encerra a operação associada. O código também protege a sessão de reprodução contra callbacks antigos.

A fila de downloads tem concorrência configurável entre 1 e 5. Tarefas possuem estado próprio e são persistidas; ao reabrir, operações interrompidas são recuperadas como não concluídas. Cancela-se pela identidade do trabalho. A fila de mangá mantém o slot ocupado até o worker finalizar, mesmo depois do cancelamento. Quando o worker termina, a fila libera o slot e grava o estado final (concluído, falhou ou interrompido) no mesmo passo, depois da limpeza do download, e só então avisa a interface: quem vê o estado final já pode tentar de novo ou remover o item. Um item cancelado pelo usuário mantém o slot até o worker parar, e "Tentar de novo" nesse intervalo responde que o download anterior ainda está terminando.

## Erros e logs

Erros de métodos Wails retornam como rejeição de Promise. Erros assíncronos de player e integração podem chegar como evento. O frontend sanitiza mensagens comuns para não mostrar URL nem nome de fonte; diagnósticos técnicos ficam na tela Diagnóstico. Não inclua credenciais em logs nem copie tokens para documentação.

## Regras de domínio importantes

- O diálogo "O que há de novo" depende da chave `app_state/whats_new_seen`, avaliada uma vez em `New`, logo depois de abrir o store (`loadWhatsNew`). Versão guardada anterior à atual mostra o diálogo, com `since`; mesma versão base (`3.2.0-rc1` para `3.2.0`) grava em silêncio; versão mais nova (downgrade) não faz nada. Sem a chave, uma instalação já usada (`Store.HasUserData`: registro fora de `migration` e `app_state`, ou cache) mostra o diálogo sem `since`, e uma instalação nova grava a versão em silêncio. A verificação da release mata o app, aplica a atualização da mesma versão e compara o hash do `state.db`; por isso só a primeira abertura de uma versão pode gravar, e `TestSecondLaunchOfTheSameVersionWritesNothing` cobre isso também para o WAL, que o hash não vê.
- A chave de anime e episódio inclui fonte e ID: `provider:id`.
- Um índice de episódio antigo não é identidade suficiente para retomar. A UI exige escolha quando `needsResolve` indica essa incerteza.
- O catálogo preserva variantes de provedor; episódios de IDs diferentes não são concatenados como se fossem o mesmo conjunto.
- O player dinâmico AnimesOnlineCC usa Chrome/Chromium/Edge ou Selenium com Firefox/GeckoDriver. `ANIMECAOS_BROWSER_PATH`, `ANIMECAOS_GECKODRIVER_PATH` e `ANIMECAOS_FIREFOX_PATH` selecionam executáveis. Selenium lê a configuração JWPlayer e não tenta resolver telas de verificação. Só um navegador roda por vez no app, e as demais consultas esperam dentro do próprio prazo. O GeckoDriver roda num grupo de processos próprio fora do Windows; prazo, cancelamento e fim da sessão encerram a árvore inteira, Firefox incluído, enquanto o driver ainda está vivo. Para arquivos diretos, FFprobe identifica codecs/dimensões e a app rejeita vídeo sem áudio quando a inspeção é possível.
- Temporada não informada fica em `0` no backend e não deve ser apresentada como temporada 0.
- Autoplay é disparado por término natural de reprodução e não pelo fechamento manual do processo. O Play não resolve o próximo episódio antes da hora; o autoplay o resolve quando ele começa.
- Pular abertura consulta o AniSkip uma vez por sessão do player, quando o MPV informa a duração, e só usa tempos marcados num arquivo com até 3 s de diferença dessa duração. A tecla Tab só é ligada (`keybind`) quando há tempos, e os comandos do player para pular (`BindKey`, `ShowText`, `SeekTo`) recusam uma sessão que não é a que está tocando. Ver [specs/skip-intro.md](../specs/skip-intro.md).
- O MPV recebe `--demuxer-max-bytes=64MiB`, `--demuxer-max-back-bytes=16MiB` e `--hwdec=auto-safe`: o cache de rede fica em 64 MiB adiante e 16 MiB atrás (os padrões do mpv são 150 e 50 MiB), e a decodificação por hardware só usa métodos seguros, voltando para software nos demais.
- Downloads gravam em temporário e só publicam arquivo final quando a operação conclui com sucesso.
- Ao abrir a pasta de um arquivo offline no Windows, a plataforma reutiliza uma janela existente do Explorer quando encontra a pasta e a traz para frente; caso contrário, abre o diretório e aguarda a janela aparecer.
- Reprodução offline de um download mantém a identidade canônica do anime e do episódio. Ao consultar o histórico, uma entrada antiga `local:<caminho>` só é consolidada quando o registro de download concluído aponta para o mesmo arquivo existente; a posição mais recente é preservada e a retomada usa o arquivo local.

Mais regras e limites estão em [PRODUCT_FLOWS.md](../PRODUCT_FLOWS.md).
