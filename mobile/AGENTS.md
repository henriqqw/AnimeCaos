# Instruções da área mobile

As instruções da raiz `AGENTS.md` continuam valendo, inclusive a seção de branches e commits. Antes de alterar esta área, leia também `mobile/README.md` e os documentos listados em `mobile/docs/README.md`.

## Branch

- `mobile/` só existe na branch `android-mobile`. Trabalhe num worktree próprio criado a partir dela: `git worktree add --no-track -b mobile/<tipo>/<assunto> .claude/worktrees/<assunto> origin/android-mobile`.
- Antes de cada commit, confirme `git branch --show-current` e `git diff --cached --name-only`: só arquivos em `mobile/`. A exceção é o merge de sincronização `dev → android-mobile`.
- Se a tarefa exigir mudança em `internal/`, `frontend/`, `go.mod` ou outro arquivo fora de `mobile/`, pare: essa parte vai numa branch saída da `dev`, com PR para a `dev`, e chega aqui pela sincronização.
- Não faça merge da `android-mobile` na `dev` ou na `main`. A antiga `codex/android-mobile` foi substituída por esta branch em 05/12/2026.

## Trabalho na área

- Mantenha código, configuração, recursos e documentação específicos do Android dentro de `mobile/`.
- Não trate o comportamento do app desktop como evidência de compatibilidade Android. Registre verificações pendentes até que build e execução em Android sejam observados.
- Compartilhe ou mova código do desktop somente quando a fronteira e os impactos forem claros; mantenha as duas plataformas compiláveis conforme cada etapa for implementada.
- Atualize a documentação mobile (`mobile/docs/`, `mobile/CHANGELOG.md`) junto com mudanças de comportamento, configuração ou cobertura. Mudanças de estrutura ou de decisão do repositório vão para a doc da raiz pela `dev`.
- Não gere pacote de produto, APK de release ou publicação sem solicitação explícita. Uma prova de conceito e validações locais seguem as regras gerais de validação da raiz.
