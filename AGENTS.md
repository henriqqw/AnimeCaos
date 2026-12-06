# Instruções de trabalho do AnimeCaos

Este arquivo orienta futuras sessões de desenvolvimento neste repositório. O fluxo completo de branches, commits, PRs, issues e releases está em `CONTRIBUTING.md`; o resumo abaixo vale antes de qualquer commit.

## Branches e commits

- O repositório tem três branches de longa duração:
  - `main`: desktop estável e origem das releases. Ninguém commita nem faz push direto nela; ela só recebe PR da `dev` ou de `hotfix/*`.
  - `dev`: desktop e todo o código compartilhado (`internal/`, `frontend/`, `cmd/`, `deploy/`, `.github/`, `docs/`). Trabalho desktop e de core sai daqui e volta por PR.
  - `android-mobile`: a `dev` mais o app Android em `mobile/`. Trabalho Android sai daqui e volta por PR.
- Trabalhe num worktree próprio, criado a partir da base certa: `git worktree add --no-track -b <tipo>/<assunto> .claude/worktrees/<assunto> origin/dev`. Para Android, use `mobile/<tipo>/<assunto>` a partir de `origin/android-mobile`. Não troque a branch de um checkout que outra sessão possa estar usando.
- Antes de cada commit, rode `git branch --show-current` e `git diff --cached --name-only`. Na `dev`, na `main` e nas branches saídas delas, nenhum arquivo em `mobile/`. Na `android-mobile` e nas branches `mobile/*`, só arquivos em `mobile/`, exceto no merge de sincronização da `dev`. Se a branch ou os arquivos não baterem, pare e corrija antes de commitar.
- Adicione arquivos pelo caminho. Não use `git add -A` nem `git add .`.
- Mudança em código compartilhado pedida pelo Android vai primeiro para a `dev`, por PR; depois a `dev` é sincronizada na `android-mobile` por merge. O fluxo nunca volta da `android-mobile` para a `dev` ou para a `main`.
- Não crie nem mova tags, não publique release e não faça push na `main` sem pedido explícito.
- Não crie branch de longa duração com prefixo de ferramenta (`codex/`, `claude/`). A `codex/android-mobile` foi substituída pela `android-mobile` em 05/12/2026.

## Antes de alterar o projeto

- Leia `docs/README.md` e a documentação da área que será modificada.
- Confira a implementação atual antes de confiar em descrições, screenshots ou notas antigas. O código é a referência para o comportamento vigente.
- Não transforme uma hipótese em fato. Quando não houver evidência no código, nos testes ou numa validação registrada, descreva como pendente ou não verificado.
- Mantenha credenciais, tokens, cookies e URLs temporárias fora do código e da documentação. IDs públicos de clientes não são segredos, mas devem ter configuração e contexto documentados.
- O código Python em `Legacy/` é histórico e não deve entrar no runtime, nos scripts Go de distribuição ou em novos caminhos de execução.
- Ao trabalhar no app Android (branch `android-mobile`), leia também `mobile/README.md` e `mobile/docs/README.md`; mantenha código e configuração específicos de Android em `mobile/`.
- A compatibilidade Android de código desktop é pendente até ser compilada e exercitada em um alvo Android identificado.

## Ao concluir uma mudança

Atualize a documentação junto com o código. No mínimo:

1. Registre o comportamento e as regras afetadas em `docs/architecture/` ou `docs/PRODUCT_FLOWS.md`.
2. Atualize `docs/CODE_MAP.md` se arquivos, telas, métodos ou scripts forem adicionados, removidos ou mudarem de responsabilidade.
3. Atualize `docs/TESTING.md` e `docs/GO_MIGRATION_MATRIX.md` quando cobertura ou paridade mudar.
4. Atualize `CHANGELOG.md` para mudanças perceptíveis ou decisões relevantes.
5. Registre riscos confirmados em `docs/CODE_REVIEW.md`; remova ou reclassifique itens que deixaram de ser verdade.

No app Android, os equivalentes ficam em `mobile/docs/` e `mobile/CHANGELOG.md`. Abra a PR para a base indicada em `CONTRIBUTING.md` e preencha o template.

Escreva em português claro e direto, com o vocabulário normal de documentação de engenharia. Evite texto promocional, conclusões genéricas e frases que pareçam preenchimento. Use tabelas quando ajudarem a localizar informação; prefira explicar o motivo e o fluxo em prosa curta.

## Validação

- Interface: `cd frontend; npm exec -- tsc --noEmit; npm test -- --run`.
- Go: `go test ./...` e, quando CGO estiver disponível, `go test -race ./...`.
- Não execute build, empacotamento ou instalador sem solicitação explícita. `go test`, checagem de tipos e testes de interface não são builds do produto.
- Documente exatamente os comandos executados e seus resultados; não copie resultados antigos como se fossem atuais.

## Fonte de verdade e manutenção

- Índice da documentação: `docs/README.md`.
- Branches, commits, PRs, issues e releases: `CONTRIBUTING.md`.
- Visão da arquitetura e mapa de arquivos: `docs/architecture/OVERVIEW.md` e `docs/CODE_MAP.md`.
- Interfaces Wails: código Go exportado em `internal/app/service.go`, `main.go` e tipos em `internal/domain/models.go`; a lista do frontend fica em `docs/architecture/FRONTEND.md`.
- Endpoints externos: código dos adaptadores e `docs/architecture/NETWORK_AND_PROVIDERS.md`.
- Este arquivo não substitui uma revisão do código. Atualize instruções e documentos se a estrutura mudar.
