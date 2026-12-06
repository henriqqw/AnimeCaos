# SPEC-002 — banco privado mobile e ciclo de vida do Engine

**Estado:** fatia de infraestrutura implementada e testada; serviços de domínio ainda não usam esse store pelo bridge.

## Objetivo

Abrir o esquema SQLite compartilhado no diretório privado entregue pelo host Android sem procurar nem importar configuração, banco ou cache legado do desktop. O Engine é dono da conexão durante a vida do processo e fecha operações e banco em ordem segura.

## Requisitos

- **DATA-001:** O host escolhe o diretório privado Android e o fornece ao `Engine.Start`; o core não deriva caminhos Windows nem procura pastas vizinhas.
- **DATA-002:** `store.OpenMobile` cria/reabre `state.db` com o esquema e versão compartilhados, WAL, `busy_timeout=5000` e um pool de conexão.
- **DATA-003:** A abertura mobile nunca executa `ImportLegacy`, lê `config.json` desktop nem importa cache Python. Os arquivos de origem permanecem intactos.
- **DATA-004:** O build Android usa `mattn/go-sqlite3` via CGO/NDK; o build desktop continua usando `modernc.org/sqlite`.
- **DATA-005:** Reiniciar o Engine com o mesmo diretório preserva registros; fechar cancela operações em andamento, aguarda que terminem e fecha a conexão.
- **DATA-006:** Falha ao criar diretório, abrir banco ou aplicar schema impede o Engine de anunciar `system.ready`.

## Contratos e erros

- `Engine.Start(dataDir)` exige caminho não vazio. O host Android passa `$filesDir/mobile`.
- `store.Open(dir)` continua sendo a abertura desktop com importação legada. `store.OpenMobile(dir)` é explícita e isolada.
- `Engine.Close()` é idempotente. Chamadas após encerramento recebem `engine_unavailable`.
- Operações futuras que acessem o DB devem respeitar o contexto cancelável da chamada e não guardar conexão própria.

## Testes e evidências

- `internal/store.TestOpenMobileDoesNotImportDesktopLegacyFiles`: grava configuração fixture, abre mobile, confirma que ela não virou registro e que o arquivo continua presente.
- `mobile/core.TestEngineStartAndHealthCall`: escreve um registro no store do Engine, fecha e reabre no mesmo diretório, confirma persistência.
- `mobile/core.TestEngineCancelIsAvailableThroughBridgeMethod`: cancela uma operação ativa por `system.cancel` e observa `cancelled` na resposta da operação original.
- `scripts/build-aar.ps1`: compila a dependência CGo Android para ARM64/x86_64.
- Emulador API 36, APK debug: `adb shell run-as com.animecaos.mobile.debug ls -l files/mobile` mostrou banco/WAL/SHM no sandbox privado.

## Limites conhecidos

O bridge ainda não expõe preferências, biblioteca, histórico, cache ou credenciais. A observação do arquivo no aparelho comprova abertura do banco, não um fluxo de produto nem sobrevivência de dados de produto após reinício do processo. Faltam teste instrumentado de lifecycle Android e exercício de cancelamento UI→host→Go.
