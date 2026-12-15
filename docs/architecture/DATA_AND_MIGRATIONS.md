# Dados locais, cache e migração

## Diretórios de dados

`platform.DataDir()` escolhe, nesta ordem:

1. `ANIMECAOS_DATA_DIR`, se definida;
2. `%APPDATA%/AnimeCaos` no Windows (ou `%USERPROFILE%/AppData/Roaming/AnimeCaos` quando `APPDATA` não está definido);
3. `~/.local/state/AnimeCaos` nos demais sistemas suportados pelo caminho Unix atual.

O store cria o diretório com permissão restrita no sistema Unix. MPV, FFmpeg e FFprobe são localizados primeiro ao lado do executável em `bin/`, depois na pasta do executável, no diretório `bin/` relativo à execução e, por fim, no `PATH`.

Dentro do diretório de dados, `images/` guarda as capas baixadas, com o SHA-256 da URL como nome. O cache tem teto de 150 MB: dois minutos depois de abrir, `StartMaintenance` apaga as imagens usadas há mais tempo até 120 MB, e cada leitura do cache atualiza a data do arquivo uma vez por dia. `updates/` recebe o pacote e a cópia do helper de cada atualização, e a mesma manutenção apaga os que não servem mais. Ali ficam também `update-status.json`, o registro da última instalação (versão, versão de origem, hora e o erro do helper, quando houver), e `updater-error.log`, o último erro do helper. O registro é apagado quando a versão que ele instalou, ou uma mais nova, abre. Ele fica fora do `state.db` porque a verificação da release compara o hash do banco antes e depois de atualizar. `startup-error.log`, na raiz do diretório, guarda o último erro que impediu o app de abrir. `restore-undo.json` existe depois de uma restauração de backup que mudou alguma coisa e guarda o necessário para desfazê-la; desfazer apaga o arquivo.

## SQLite

Arquivo: `state.db`. Implementação em `internal/store/store.go`, driver SQLite sem CGO (`modernc.org/sqlite`). `PRAGMA user_version=1`; banco abre com WAL, busy timeout de cinco segundos e um único connection pool.

O esquema atual é pequeno e flexível:

| Tabela | Colunas relevantes | Papel |
|---|---|---|
| `records` | `bucket`, `key`, JSON `value`, `updated` | Preferências e registros duráveis, chaveados por grupo e identidade |
| `cache` | `key`, JSON `value`, `soft`, `hard`, `accessed` | Cache com janela de validade suave e limite rígido |

Buckets usados pelo código incluem `settings`, `watchlist`, `history`, `downloads`, `local`, `manga_history`, `activity_log`, `accounts`, `auth`, `legacy_config`, `migration` e `verified_updates`. Não são tabelas SQL separadas; são valores da coluna `records.bucket`. `auth` é somente origem legada de migração: tokens OAuth e Client Secret MAL novos ficam fora do SQLite, no cofre de credenciais do sistema. `activity_log` é o registro de episódios assistidos e capítulos lidos, um item por episódio ou capítulo por dia, gravado com `Store.PutIfAbsent` ([specs/activity-log.md](../specs/activity-log.md)).

`CacheGet` informa se o item existe e se passou do TTL suave; itens após o TTL rígido são considerados ausentes. `Prune` remove vencidos e limita o cache aos 5.000 mais recentemente acessados.

## Migração dos dados Python

`Store.Open` executa `ImportLegacy`. A migração `python-v1` é transacional e idempotente. Lê `config.json`, `watchlist.json`, `history.json` e `manga_history.json` em diretórios conhecidos; antes de importar, faz uma cópia de cada arquivo em `legacy-backup/`. Uma lista/histórico Python sem ID atual é mantida com `provider=legacy`; o importador não inventa a identidade de temporada/episódio.

`store.OpenMobile` prepara o mesmo esquema sem executar `ImportLegacy` nem procurar arquivos do desktop; é a entrada usada pelo host Android da branch `android-mobile`. O driver SQLite é escolhido por build tag: `modernc.org/sqlite` no desktop (`driver_desktop.go`) e `github.com/mattn/go-sqlite3` no Android (`driver_android.go`, compilado com CGO e NDK). `mobile_open_test.go` coloca um `config.json` legado no diretório e confirma que ele não é importado nem alterado. O esquema é criado com uma instrução por chamada `Exec`.

O cache de mídia tem marcador separado `python-cache-v2`. A leitura de `cache/api_cache.db` (formato antigo) e `cache/discover_cache.json` tenta enriquecer capas e aliases de biblioteca/histórico. Cache corrompido não bloqueia a abertura: o marcador fica sem concluir para uma tentativa futura e os originais permanecem. As capas antigas com hash da URL continuam acessíveis pelo resolvedor `Image`.

`legacy-backup/` é criado dentro do diretório de dados da versão Go. O importador não move o diretório de dados nem apaga os arquivos originais. A instalação Python em `Legacy/` é código de referência e é diferente dos arquivos de dados pessoais do usuário.

O histórico antigo de reprodução offline é consolidado sob a chave canônica do anime quando o caminho local corresponde a um download concluído ainda existente. A posição mais recente é mantida e o episódio continua marcado como local para retomar pelo arquivo; registros sem vínculo verificável permanecem independentes.

## Preferências e valores padrão

`Store.Defaults` usa tema `system`, escala 1, MPV, diretório `Downloads/AnimeCaos`, 2 downloads simultâneos, autoplay habilitado, aviso para pular abertura (`skipMode` `ask`) e geometria inicial 1280 × 820. Há opções de fechamento automático da fila e intervalo de 3.000 ms. `SaveSettings` valida tema (system/light/dark), escala 1–1,5, concorrência 1–5, modo de player (`mpv`, `custom`, `system`), caminho absoluto de downloads, intervalo 0–60.000 ms e `skipMode` (`ask`, `auto` ou `off`). Uma configuração salva sem `skipMode`, ou com um valor que o app não conhece, carrega como `ask`. Não confundir defaults de código com uma preferência já salva.

O token da sidebar fica em `localStorage`; preferências de tema também são refletidas nessa camada pelo frontend. A configuração de aplicação é persistida no bucket `settings` do SQLite.

## Backup e restauração

O backup leva as linhas dos buckets `watchlist`, `history`, `manga_history` e `activity_log` com o `updated` de cada uma, mais as preferências de `settings` que não dependem do computador. `Store.Records` lê essas linhas; `Store.Merge` as grava numa transação, mantendo o `updated` do backup, e entrega as mudanças (estado anterior de cada linha e o `updated` gravado) antes do commit, para que o app salve `restore-undo.json`; `Store.Undo` devolve o estado anterior das linhas que ainda têm o `updated` gravado pela restauração. A coluna `updated` passa assim a marcar também o que a restauração escreveu: qualquer gravação posterior usa o horário atual. O formato do arquivo, as regras de qual cópia fica e os limites estão em [specs/backup.md](../specs/backup.md).

## Credenciais de contas

`internal/securestore` usa o Credential Manager do Windows e o Secret Service no Linux. A primeira leitura de um token segue esta ordem: ler o valor antigo, gravar no cofre, confirmar a gravação e só então removê-lo do bucket `auth`. A remoção ativa `PRAGMA secure_delete`, faz checkpoint/truncamento do WAL e `VACUUM` para limpar páginas livres do banco ativo. Se a gravação no cofre falhar, o valor antigo fica preservado para permitir nova tentativa; não há fallback silencioso para credenciais em texto. O Client Secret MAL legado não é migrado: desde 05/12/2026, o login MAL o apaga do cofre e do bucket `auth`, com a mesma limpeza.

O frontend não recebe tokens nem segredos. Um Client Secret MAL salvo por versões anteriores não é mais usado e sai do cofre e do banco no próximo login MAL; desconectar remove o token OAuth. Backups anteriores, cópias de `state.db` e segredos já expostos fora desta instalação não podem ser revogados ou apagados pelo migrador. Linux precisa de um Secret Service ativo no usuário gráfico (por exemplo, GNOME Keyring ou KWallet); sem ele, conexão e atualização de perfil retornam erro.

## Arquivos baixados

- Anime: organização em pastas de título sob o diretório configurado, nomes sanitizados e metadados locais. O arquivo final só é publicado após conclusão.
- Mangá: `Manga/<título>/...cbz`, arquivo ZIP com páginas sequenciais.
- Perfil/resumo de conta e estado de biblioteca ficam no banco, não misturados com o executável. Tokens ficam no cofre do sistema operacional.

Use `platform.SafeName` para criar nomes e `platform.Within` para validar caminhos. Não apague manualmente dados do usuário para testar migração; use `ANIMECAOS_DATA_DIR` em testes isolados.
