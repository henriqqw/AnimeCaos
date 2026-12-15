# Especificação — Backup e restauração

**Estado:** implementado em 14/12/2026 na PR #47. Os testes Go e Vitest cobrem as regras abaixo, e a tela passou por uma conferência num navegador com backend simulado. Os diálogos nativos de salvar e abrir e um backup real entre duas instalações ainda não foram exercitados no app compilado.

O backup guarda num arquivo JSON a Minha Lista, o histórico de animes, o progresso dos mangás, os episódios e capítulos concluídos e as preferências, para levar a outro computador ou recuperar depois de reinstalar. A restauração junta o arquivo ao que já existe na instalação e pode ser desfeita.

## O que o arquivo leva

| Leva | Origem no banco |
|---|---|
| Minha Lista | bucket `watchlist` |
| Histórico de animes | bucket `history`, menos as entradas de arquivos locais que não estão ligadas a um anime (`provider` igual a `local`) |
| Progresso dos mangás | bucket `manga_history` |
| Episódios e capítulos concluídos | bucket `activity_log`, o [registro de episódios e capítulos](activity-log.md), menos os episódios de arquivos locais sem anime |
| Preferências | tema, escala da interface, downloads simultâneos, fechar o painel ao concluir e o tempo de espera, próximo episódio automático, abertura e encerramento (avisar, pular sozinho ou não pular), áudio preferido e Discord Rich Presence |

Fica de fora o que é credencial, o que pertence ao computador e o que se reconstrói sozinho:

- contas conectadas e tokens (cofre do sistema e buckets `accounts` e `auth`);
- a fila e os arquivos baixados (`downloads` e `local`), a pasta de downloads, o modo e o executável do player, o tamanho e a posição da janela;
- o cache de metadados, as capas em `images/` e os marcadores do próprio app (`app_state`, `migration`, `legacy_config`, `verified_updates`).

As entradas de arquivos locais ficam de fora porque o ID delas é o caminho do arquivo neste computador. Em outra máquina, elas apareceriam em "Continuar assistindo" e falhariam ao abrir.

## Formato

```json
{
  "format": "animecaos-backup",
  "version": 1,
  "appVersion": "3.2.0",
  "createdAt": "2026-12-14T18:30:00Z",
  "preferences": { "uiScale": 1, "theme": "dark", "concurrent": 2, "autoClose": true, "autoCloseMs": 3000, "autoplay": true, "audio": "legendado", "discord": false },
  "records": [
    { "bucket": "history", "key": "animefire:frieren", "updated": 1765737000, "value": { "anime": {}, "episode": {}, "position": 812.4, "updated": 1765737000 } }
  ]
}
```

Cada item de `records` é uma linha da tabela `records` do SQLite, com o `updated` da linha (segundos Unix). `preferences` usa os nomes de `Settings`. O arquivo é JSON indentado, e os dois lados recusam arquivos acima de 64 MiB: a exportação não grava um backup que a restauração não aceitaria.

## Exportar

`Desktop.ExportBackup` abre o diálogo de salvar com o nome `animecaos-backup-AAAA-MM-DD.json` e o filtro `*.json`, e entrega o caminho escolhido a `app.ExportBackup`. Um nome sem extensão ganha `.json`. O arquivo é escrito num temporário da mesma pasta e renomeado no fim, então o destino fica com o conteúdo antigo ou com o backup inteiro. Cada registro passa pela mesma checagem da restauração; um registro que não passaria fica de fora e entra na contagem `skipped`.

## Restaurar

`Desktop.RestoreBackup` abre o diálogo de abrir e entrega o caminho a `app.RestoreBackup`.

1. **Cabeçalho.** Um arquivo que não é JSON ou não tem `format` igual a `animecaos-backup` é recusado ("este arquivo não é um backup do AnimeCaos"). `version` maior que 1 pede para atualizar o app; `version` ausente ou um `records` que não é lista dão "o backup está corrompido". Uma marca de ordem de bytes no início é ignorada. Nada é escrito quando o cabeçalho falha.
2. **Registros.** Só entram os buckets da tabela acima. Cada valor precisa decodificar como o app o grava e estar na chave que o app daria a ele: `provider:id` do anime na Minha Lista e no histórico, o ID do mangá no progresso, o episódio ou capítulo e o dia no registro. Entradas de arquivo local, buckets desconhecidos ou proibidos e valores ilegíveis ficam de fora e entram na contagem `ignored`. Um `updated` no futuro vira o horário atual, para que um relógio adiantado no outro computador não prenda a entrada no topo da lista.
3. **Junção.** Uma entrada que não existe aqui é adicionada. Quando existe nos dois lados, fica a mais nova:
   - no histórico de animes e mangás, vale o horário do progresso (o campo `updated` da entrada). A linha também é regravada quando o app salva uma capa recuperada (`SaveHistoryCover`), o que não é progresso novo. Entradas sem esse horário, como as que vieram da versão Python, comparam o horário da linha;
   - na Minha Lista, vale o horário da linha, que é quando o anime foi salvo;
   - no registro de episódios e capítulos, vale o horário da linha. Como a chave inclui o dia, o mesmo episódio nos dois lados é o mesmo item;
   - no empate, fica a entrada daqui.

   Nada é apagado: um item removido aqui depois do backup volta. A entrada gravada mantém o `updated` do backup, e "Continuar assistindo" mantém a ordem que tinha.
4. **Preferências.** As do backup substituem as daqui; o player, a pasta de downloads e a janela continuam os deste computador. Se elas não passam nas regras de `SaveSettings` (tema, escala, downloads simultâneos, tempo de fechamento e a opção de abertura e encerramento) ou o áudio não é `legendado` nem `dublado`, nenhuma é aplicada e o resumo diz `preferences: "ignored"`. A restauração grava as preferências sem checar de novo o player e a pasta, que não mudaram. Um backup feito antes de uma preferência existir não a traz, e a daqui continua.
5. **Atomicidade.** As entradas são gravadas numa transação. O registro para desfazer é salvo antes do commit; se ele não puder ser salvo, a transação volta e nada muda. As preferências são aplicadas depois do commit.

O resumo devolvido (`RestoreSummary`) traz, por lista, quantas entradas foram adicionadas, atualizadas pelo backup e mantidas, quantas ficaram de fora, o que aconteceu com as preferências e as configurações em vigor depois da restauração.

## Desfazer

A restauração que muda alguma coisa grava `restore-undo.json` no diretório de dados. Para cada entrada que escreveu, o arquivo guarda o estado anterior (valor e `updated`, ou que ela não existia) e o `updated` que a restauração gravou. Ele guarda também as preferências de antes e de depois.

`Service.UndoRestore` percorre as mudanças da última para a primeira. Uma entrada que ainda tem o `updated` gravado pela restauração volta ao estado anterior, ou é apagada se não existia. Uma entrada que mudou ou foi removida depois fica como está: qualquer gravação do app usa o horário atual, que é diferente do horário que o backup trouxe. Cada preferência que ainda tem o valor do backup volta ao valor anterior; uma preferência mudada depois fica. Depois disso, o arquivo é apagado.

Regras que decorrem disso:

- só a última restauração que mudou alguma coisa pode ser desfeita. Uma restauração que não muda nada mantém o registro da anterior;
- desfazer pode ser repetido sem efeito novo, então uma falha ao apagar o registro não deixa dados errados;
- restaurar o mesmo backup outra vez refaz o que foi desfeito;
- `Service.LastRestore` diz se há o que desfazer e quando a restauração aconteceu; um registro ilegível conta como "nada a desfazer".

## Segurança

- **O caminho não vem da interface.** `app.ExportBackup` e `app.RestoreBackup` são funções, não métodos do `Service`, e o Wails expõe só métodos. Quem as chama é `Desktop`, com o caminho do diálogo nativo. Um script na WebView pode abrir o diálogo, mas não escolhe o arquivo.
- **Um backup pode ser editado.** A restauração nunca grava credenciais nem os marcadores do app, confere a chave de cada entrada e valida as preferências.
- **O arquivo tem o histórico pessoal.** No Linux ele é criado com permissão `0600`; no Windows herda as permissões da pasta escolhida.

## Interface

Configurações › Backup fica entre Integrações e Manutenção e tem "Exportar backup", "Restaurar backup" e, quando há o que desfazer, "Desfazer restauração". Uma nota explica o que o arquivo leva e como a junção funciona e, quando há o que desfazer, diz a data da restauração. O resultado aparece junto aos botões:

| Ação | Mensagem |
|---|---|
| Exportar | "Backup salvo em `<caminho>`, com 3 animes da Minha Lista, 40 entradas do histórico, 1 mangá em leitura, 120 episódios e capítulos concluídos e as preferências." |
| Restaurar | "Backup de 10/12/2026 restaurado. Novos: … Atualizados pelo backup: … Já em dia: 4 itens. Preferências aplicadas." Sem mudanças: "Backup de 10/12/2026 lido: nada mudou." |
| Desfazer | "Restauração desfeita. 7 itens voltaram ao que eram antes. 1 item mudou depois da restauração e ficou como está. As preferências que vieram do backup voltaram ao que eram." |
| Erro | A mensagem do backend, com `role="alert"` |

Cancelar o diálogo não mostra nada. Depois de restaurar ou desfazer, `App` aplica na hora as configurações devolvidas (tema, escala, áudio), descarta uma alteração de preferência que ainda esperava o salvamento automático, porque ela guardava os valores de antes, e recarrega a Minha Lista. Histórico e Mangás buscam os dados quando são abertos.

## Testes

| Teste | O que cobre |
|---|---|
| `internal/store/backup_test.go` | `Records` por bucket; `Merge` mantém a cópia mais nova e o `updated` dela; `save` com erro desfaz a transação; `Undo` respeita o que mudou depois e desfaz uma chave gravada duas vezes |
| `TestBackupMovesListsAndPreferencesToAnotherInstall` | Exportar e restaurar entre duas instalações: contagens, ordem do histórico, preferências aplicadas sem trocar player, pasta e janela, credenciais e caminhos fora do arquivo, segunda restauração sem mudanças |
| `TestBackupCarriesTheActivityLog` | O registro de episódios e capítulos vai e volta com as contagens; itens de arquivo local, sem data, de tipo desconhecido ou com chave trocada ficam de fora |
| `TestRestoreKeepsWhatIsNewerHere` e `TestRestoreComparesHistoryByProgress` | A entrada mais nova vence; o histórico compara o progresso, e entradas sem progresso comparam a linha |
| `TestRestoreRefusesFilesThatAreNotBackups` | Arquivo ausente, binário, de outro app, de versão mais nova, sem versão, com `records` inválido e acima de 64 MiB |
| `TestRestoreLeavesOutWhatABackupMustNotCarry` | Credenciais, marcadores, bucket desconhecido, chave trocada, valor ilegível, arquivo local, chave vazia, data no futuro e preferências inválidas |
| `TestUndoRestoreReturnsToTheStateBefore` e `TestRestoreThatChangesNothingKeepsTheLastUndo` | Desfazer mantém o que mudou depois, inclusive uma preferência, e uma restauração sem mudanças preserva o registro anterior |
| `TestRestoreWritesNothingWhenTheUndoJournalCannotBeSaved` | Falha ao salvar o registro para desfazer não grava nada |
| `TestExportBackupPathAndOverwrite`, `TestPreferencesCoverEverySetting` e `TestPreferencesUndoKeepsWhatChangedSince` | Caminho relativo recusado, extensão escolhida mantida, troca do arquivo sem temporários; toda configuração classificada como preferência ou dado do computador |
| `App.test.tsx`, "backup e restauração" | Exportar pelo diálogo e cancelar; restaurar aplica o tema na hora sem salvar por cima a alteração pendente e mostra "Desfazer restauração"; desfazer; erro como alerta |

Os comandos executados e os resultados estão em [Testes](../TESTING.md).

## Pendências

- Os diálogos nativos do Windows e do Linux não foram abertos; o caminho devolvido por eles só foi exercitado pelos testes, com caminhos montados à mão.
- Nenhum backup real foi levado entre duas instalações com dados de uso.
- O app Android não tem o objeto `Desktop`; backup no Android depende de outra forma de escolher o arquivo e não foi feito.
- Como a restauração não apaga nada, não há como levar para outra instalação a remoção de um item.
