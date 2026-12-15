# API da aplicação

## Limite importante

AnimeCaos não abre um servidor REST para a UI. O frontend chama bindings Wails locais expostos em `window.go.app.Service` e `window.go.main.Desktop`. Os nomes abaixo são métodos de processo local; não são rotas HTTP. Para endpoints de terceiros consumidos pelo backend, consulte [Rede e provedores](NETWORK_AND_PROVIDERS.md) e [Integrações](INTEGRATIONS.md).

## Serviço principal Wails

As assinaturas exatas de tipos estão em `frontend/src/api.ts`; os DTOs e tags JSON estão em `frontend/src/types.ts` e `internal/domain/models.go`.

| Grupo | Métodos expostos |
|---|---|
| Inicialização e operação | `Initial() → {settings, version, accounts, restartable, platform, whatsNew?}` (`whatsNew: {version, since}` abre o diálogo de novidades uma vez), `MarkWhatsNewSeen()` (grava a versão como vista), `Settings() → Settings`, `SaveSettings(Settings)`, `Diagnose() → Diagnosis`, `Cancel(operationID)`, `ClearCache()` |
| Catálogo | `Search(operationID, query, page, preferred?) → SearchResult`, `Discover(operationID) → Discovery` (prateleiras e aviso quando usa fallback), `Details(operationID, Anime) → Detail`, `Preview(operationID, title, preferredAniListID) → Anime`, `Image(source) → data URL`, `SaveHistoryCover(key, cover)` |
| Biblioteca e histórico | `Library() → Anime[]`, `Favorite(Anime, enabled)`, `History() → History[]`, `RemoveHistory(key)`, `Resume(operationID, key)` |
| Reprodução | `Play(operationID, Anime, Episode[], index, resume)`, `PlayerCommand(command, value)`, `Adjacent(delta)`, `PlayLocal(path)`, `OfflinePages(path) → string[]` |
| Downloads e arquivos | `Enqueue(Anime, Episode[]) → Download[]`, `Downloads() → Download[]`, `CancelDownload(id)`, `RetryDownload(id) → Download` (devolve à fila um item que falhou, foi cancelado ou interrompido), `RemoveDownload(id) → Download[]` e `ClearDownloads() → Download[]` (tiram da lista itens finalizados, sem apagar o arquivo, e devolvem a lista restante), `LocalFiles() → LocalFile[]`, `DeleteFile(path)`, `OpenDownloads()`, `OpenLocalFolder(path)` (abre a pasta do arquivo após validar que ele está dentro da biblioteca) |
| Mangá | `MangaSearch(operationID, query) → Manga[]`, `Chapters(operationID, mangaID) → Chapter[]`, `ChaptersLanguage(operationID, mangaID, language) → Chapter[]`, `Pages(operationID, chapterID) → string[]`, `MangaHistory() → MangaProgress[]`, `SaveMangaProgress(MangaProgress)`, `DownloadManga(operationID, Manga, Chapter[])` |
| Backup | `LastRestore() → {undoable, restoredAt}` (se a última restauração que mudou algo ainda pode ser desfeita), `UndoRestore() → {restored, kept, preferences, settings}` (devolve o que a última restauração mudou, menos o que mudou de novo depois). Exportar e restaurar ficam no objeto `Desktop`, que recebe o caminho do diálogo nativo |
| Presença no Discord | `SetSection(route)` (rota aberta; sair de `reader` encerra a leitura), `SetReading(ReadingActivity)` (mangá, capítulo, página 0-based e total; só vale na rota `reader`; `null` encerra a leitura) |
| Contas | `Accounts() → Account[]`, `Login(operationID, provider)` (`anilist`, `mal`, `discord`), `Logout(provider)`, `RefreshAccount(operationID, provider) → Account` |

O DTO `Account` inclui `externalId` opcional para o ID Discord; tokens permanecem no cofre e não são enviados aos bindings. O login Discord abre o navegador e recebe o OAuth no loopback `127.0.0.1:9744`.
| Atualização | `CheckUpdate(operationID) → Update`, `DownloadUpdate(operationID, Update) → path`, `InstallUpdate(path)`, `StartupUpdateStatus() → {state, percent, version, done, error?}` (`error` vem com `pending` quando a instalação dessa versão falhou há menos de 6 h e a instalação automática dela está pausada), `ClearUpdateFailure()` (esquece a falha; o `Desktop.RestartApp` chama antes de reiniciar) |

Métodos que recebem `operationID` permitem ao frontend cancelar uma chamada ou substituir uma operação antiga. O serviço aplica timeouts próprios; consulte `internal/app/service.go` para valores e mudanças de implementação.

## Objeto Desktop

`window.go.main.Desktop` expõe:

| Método | Uso |
|---|---|
| `ChooseDirectory() → string` | Diálogo nativo de seleção de pasta |
| `ChoosePlayer() → string` | Diálogo nativo de executável do player |
| `ExportBackup() → BackupSummary \| null` | Abre o diálogo de salvar e grava o backup no arquivo escolhido; `null` quando o diálogo é cancelado |
| `RestoreBackup() → RestoreSummary \| null` | Abre o diálogo de abrir e junta o backup escolhido a esta instalação; `null` quando o diálogo é cancelado |
| `OpenLink(url)` | Abre URL no navegador do sistema |
| `StartupSplashToken() → number` e `StartupSplashFinished(token)` | Geração da splash e retirada da janela do topo depois do fade |
| `RestartApp()` | Fecha e reabre o app, como “Reiniciar” na bandeja, depois de apagar o registro de uma instalação que falhou (`ClearUpdateFailure`), para a próxima abertura instalar a versão; a interface só oferece quando `Initial().restartable` |

O caminho do backup nunca vem da interface: `app.ExportBackup` e `app.RestoreBackup` são funções, não métodos do `Service`, e só o `Desktop` as chama, com o arquivo escolhido no diálogo. As regras estão na [especificação de backup e restauração](../specs/backup.md).

## Eventos Wails

| Evento | Payload aproximado |
|---|---|
| `player` | `{state, anime, episode}`, emitido quando algo além da posição muda, no fim do arquivo, em erro ou quando o segundo inteiro da posição muda (cerca de uma vez por segundo durante a reprodução) |
| `download` | Um registro `Download` atualizado, uma vez por percentual inteiro do progresso (a cada 2 s sem tamanho ou duração conhecidos) e a cada mudança de status |
| `error` | Texto de erro assíncrono |
| `update` | `{id, percent}` |
| `startup-update` | `{state, percent, version, done}`, com `state` igual a `checking`, `downloading`, `installing`, `ready`, `failed` ou `pending` |
| `quit` | Sinal de encerramento |

Os eventos não são persistidos para clientes desconectados. A UI deve carregar o estado inicial através dos métodos de consulta.

## Endpoints de terceiros

Não são endpoints internos. O catálogo e integrações chamam os hosts e caminhos documentados nas páginas [NETWORK_AND_PROVIDERS.md](NETWORK_AND_PROVIDERS.md) e [INTEGRATIONS.md](INTEGRATIONS.md). Essa separação é intencional: a UI não conhece HTML, OAuth token endpoints nem URLs assinadas de mídia.
