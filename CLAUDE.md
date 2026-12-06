# CLAUDE.md

As instruções deste repositório ficam em `AGENTS.md`, importado abaixo. O fluxo de branches, commits, PRs, issues e releases está em `CONTRIBUTING.md`.

@AGENTS.md

## Lembrete antes de commitar

- Branches de longa duração: `main` (desktop estável, sem commit direto), `dev` (desktop e core Go) e `android-mobile` (`dev` + `mobile/`).
- Trabalhe num worktree próprio em `.claude/worktrees/`, criado com `--no-track` a partir de `origin/dev` ou `origin/android-mobile`.
- Confira `git branch --show-current` e `git diff --cached --name-only`: nada de `mobile/` na linha desktop; só `mobile/` na `android-mobile`.
- Adicione arquivos pelo caminho; não use `git add -A` nem `git add .`.
- Sem push na `main`, sem tag e sem release quando o pedido não for explícito.
