# Como contribuir com o AnimeCaos

Este guia descreve as branches, os commits, as pull requests, as issues e as releases do repositório. Vale para pessoas e para agentes (Codex, Claude e outros). As instruções de engenharia, documentação e validação ficam em [`AGENTS.md`](AGENTS.md).

## Branches

O repositório tem três branches de longa duração.

| Branch | Conteúdo | Como recebe mudanças |
|---|---|---|
| `main` | App desktop (Windows/Linux) estável e o core Go. É a branch padrão do GitHub e a origem das releases. | Só por PR vinda da `dev` ou de `hotfix/*`. |
| `dev` | Desenvolvimento do desktop e de todo o código compartilhado: `internal/`, `frontend/`, `cmd/`, `deploy/`, `.github/`, `docs/`. | PRs de branches de trabalho; commit direto é exceção para ajuste pequeno. |
| `android-mobile` | Tudo o que está na `dev` mais o app Android em `mobile/`. | PRs de branches `mobile/*` e merge de sincronização da `dev`. |

```text
feat/*, fix/*, docs/* ──PR──▶ dev ──PR (merge commit)──▶ main ──▶ tags vX.Y.Z
                               │
                               └── merge de sincronização (só nesse sentido)
                                   ▼
mobile/* ──PR─────────────▶ android-mobile
```

Regras que mantêm essa separação:

1. **Código fora de `mobile/` só entra pela `dev`.** Se o Android precisar de mudança em `internal/` ou em outro código compartilhado, faça a mudança numa branch saída da `dev`, abra PR para a `dev` e depois sincronize a `android-mobile`.
2. **`mobile/` só existe na `android-mobile`.** Nenhum arquivo em `mobile/` entra na `dev` ou na `main`.
3. **O fluxo tem sentido único:** `dev → main` e `dev → android-mobile`. Não faça merge da `android-mobile` na `dev` ou na `main`. A `main` só volta para a `dev` depois de um hotfix.
4. **Prefixo de ferramenta não vira branch de longa duração.** `codex/…` e `claude/…` são branches de trabalho e saem da `dev` ou da `android-mobile`. A antiga `codex/android-mobile` foi substituída pela `android-mobile` em 05/12/2026.

O core Go já separa o que é de cada plataforma por build tag (`*_android.go`, `//go:build !android`). Esses arquivos ficam na `dev` e na `main`, inertes no build desktop; o host Android que os usa fica em `mobile/`.

## Um worktree por tarefa

Duas sessões no mesmo checkout dividem a mesma branch: quando uma troca de branch ou commita, a outra é afetada sem perceber. Foi assim que o trabalho desktop da 3.0.6 acabou commitado na branch do Android em 05/12/2026. Cada tarefa, humana ou de agente, usa um worktree próprio criado a partir da branch base certa:

```powershell
git fetch origin
# desktop ou core: sai da dev
git worktree add --no-track -b fix/busca-aliases .claude/worktrees/fix-busca-aliases origin/dev
# Android: sai da android-mobile
git worktree add --no-track -b mobile/feat/player .claude/worktrees/mobile-player origin/android-mobile
cd .claude/worktrees/fix-busca-aliases
```

`--no-track` evita que a branch nova passe a acompanhar `origin/dev`; o primeiro `git push -u origin <branch>` define o upstream certo. A pasta `.claude/` já está no `.gitignore`. Depois do merge, volte ao checkout principal e remova o worktree:

```powershell
git worktree remove .claude/worktrees/fix-busca-aliases
git branch -d fix/busca-aliases
```

O checkout principal (a pasta clonada) fica na `dev` e serve para consulta e para criar worktrees.

## Nome das branches de trabalho

| Base | Formato | Exemplos |
|---|---|---|
| `dev` | `<tipo>/<assunto>` | `feat/fonte-animesfhd`, `fix/login-anilist`, `docs/fluxo-de-branches` |
| `android-mobile` | `mobile/<tipo>/<assunto>` | `mobile/feat/player`, `mobile/fix/insets` |
| `main` | `hotfix/<assunto>` | `hotfix/updater-windows` |

Tipos: `feat`, `fix`, `docs`, `refactor`, `test`, `ci`, `build`, `chore`, `release`. Use minúsculas, sem acento, com hífen entre as palavras.

## Commits

Formato: `tipo(escopo opcional): descrição curta em português`, como já aparece no histórico:

```text
fix: AppImage Linux abria janela vazia (vídeo da splash e auxiliares WebKit)
feat: extrair lógica de busca de catálogo para catalogsearch
release: bump versão para 3.0.6 e aceitar tags rc no CI
```

- Um assunto por commit. O corpo explica o motivo e o que foi verificado.
- Nunca inclua tokens, cookies, segredos ou URLs assinadas.
- Agentes mantêm a linha `Co-Authored-By` da ferramenta.

Antes de cada commit, confira a branch e os arquivos:

```powershell
git branch --show-current
git diff --cached --name-only
```

| Branch atual | Arquivos permitidos no commit |
|---|---|
| `dev`, `main` e branches de trabalho saídas delas | qualquer caminho, **exceto** `mobile/` |
| `android-mobile` e `mobile/*` | só `mobile/`, salvo o merge de sincronização da `dev` |

Adicione arquivos pelo caminho (`git add internal/store/store.go docs/CODE_MAP.md`). Evite `git add -A` e `git add .`: num checkout com trabalho de outra sessão, eles levam junto arquivos que não são seus.

## Pull requests

| Mudança | Branch de trabalho sai de | PR para | Merge |
|---|---|---|---|
| Desktop, core Go, docs, CI | `dev` | `dev` | Squash |
| Android, só em `mobile/` | `android-mobile` | `android-mobile` | Squash |
| Release do desktop | a própria `dev` | `main` | Merge commit |
| Levar o core para o Android | a própria `dev` | `android-mobile` | Merge commit |
| Correção urgente da versão publicada | `main` (`hotfix/*`) | `main` | Merge commit; depois sincronize `main → dev` |

Squash é para branches de trabalho: a PR vira um commit limpo na base. Entre branches de longa duração use **merge commit**. Com squash, a `main` ganharia um commit que a `dev` não tem, e as duas passariam a divergir a cada release.

Abrindo a PR pelo terminal:

```powershell
git push -u origin fix/busca-aliases
gh pr create --base dev --title "fix: busca por alias não encontrava a temporada" --fill
```

Pelo site: depois do push, use **Compare & pull request** e confira o campo **base** antes de criar. O template de PR abre automaticamente; preencha o que mudou, o motivo, a issue (`Refs #N`), os comandos de teste com o resultado e os documentos atualizados.

Para fazer o merge:

```powershell
gh pr merge <número> --squash --delete-branch   # branch de trabalho
gh pr merge <número> --merge                    # dev → main ou dev → android-mobile; nunca --delete-branch
```

PR de colaborador externo deve apontar para a `dev`. Se chegar apontando para a `main`, quem mantém o projeto troca a base com `gh pr edit <número> --base dev`.

### Sincronizar o core no Android

Quando a `dev` receber mudanças no código compartilhado, leve-as para a `android-mobile`:

```powershell
gh pr create --base android-mobile --head dev --title "chore: sincronizar dev em android-mobile" --body "Merge de sincronização do core."
```

Se houver conflito, resolva localmente num worktree da `android-mobile`: `git merge --no-ff origin/dev`, ajuste os arquivos, `git commit` e `git push`. O código fora de `mobile/` fica como está na `dev`; o que está em `mobile/` fica como está na `android-mobile`.

## Releases do desktop

1. Na `dev`, atualize `info.productVersion` em `wails.json` e os padrões que o acompanham: `internal/update.Version`, `frontend/package.json` e `package-lock.json` e `AppVersion` em `deploy/go/windows.iss`. O teste `TestVersionDefaultsMatchWailsJSON` falha se algum ficar para trás, e o workflow de release recusa tag que não corresponda ao `wails.json` (foi isso que derrubou a `v3.0.6-rc2`). Escreva as notas da versão em `docs/release-notes/vX.Y.Z.md`; o workflow as coloca no topo da release. Escreva também a entrada da versão em `frontend/src/whatsNew.ts`, que o app mostra uma vez depois da atualização: uma frase de título, três ou quatro destaques de uma frase e as correções que valem citar, para quem usa o app; `TestWhatsNewCoversTheCurrentVersion` falha sem ela.
2. Abra a PR `dev → main` e faça merge commit depois do CI verde. Liste `Closes #N` na descrição para as issues resolvidas.
3. Crie a tag no commit da `main` e envie:

   ```powershell
   git fetch origin
   git tag -a v3.0.6 -m "AnimeCaos v3.0.6" origin/main
   git push origin v3.0.6
   ```

4. Tags com `-rc`, `-beta` ou `-alpha` (por exemplo `v3.0.6-rc5`) viram pré-release no GitHub; as demais viram release normal. Acompanhe o workflow **Release** em Actions.
5. Não mova nem reutilize uma tag já enviada. Se um job falhar por causa externa (rede, cota de API), repita na mesma execução só o que falhou, com `gh run rerun <id> --failed`: o commit continua o da tag, os jobs que passaram não rodam de novo e a publicação vem em seguida. Se a falha estiver no código, corrija na `dev` e crie a próxima tag (`-rc6`, `v3.0.7`).
6. Se a mudança mexer no próprio workflow de release, envie antes uma tag `-rcN` no mesmo commit para ensaiar o pipeline. Ela usa as notas da versão base e não vira Latest.

Agentes só criam tag ou release quando o pedido for explícito. O app Android ainda não tem pipeline de release: o APK é gerado localmente na `android-mobile` e anexado à release do desktop de mesma versão ([distribuição](docs/DISTRIBUTION.md#ci-assinatura-e-publicação)). Quando houver pipeline próprio, as tags serão `mobile-vX.Y.Z` na `android-mobile`, que não disparam o workflow do desktop (ele só reage a tags `v*`).

## Issues

Abra em [Issues](https://github.com/henriqqw/AnimeCaos/issues/new/choose) e escolha o modelo:

| Modelo | Use para | Labels |
|---|---|---|
| Bug no desktop | Falha no app Windows/Linux | `bug`, `desktop` |
| Bug no Android | Falha no APK de desenvolvimento | `bug`, `mobile` |
| Sugestão | Nova função ou melhoria | `enhancement` |

Dúvidas de uso vão para o [Q&A do Discussions](https://github.com/henriqqw/AnimeCaos/discussions/categories/q-a). Um bom relato traz a versão (aparece na barra lateral do app), o sistema, os passos para reproduzir, o que era esperado, o que aconteceu e o log, sem tokens, cookies ou URLs assinadas.

O GitHub só fecha issues automaticamente quando a PR com `Closes #N` entra na branch padrão (`main`). Em PRs para a `dev`, use `Refs #N`; a PR de release `dev → main` lista os `Closes #N`.

## Commit na branch errada

Se o commit **ainda não foi enviado**, leve-o para a branch certa e tire-o da errada:

```powershell
git log --oneline -3          # anote o hash
# no worktree da branch certa
git cherry-pick <hash>
# no worktree da branch errada
git reset --keep HEAD~1
```

`--keep` aborta se algum arquivo envolvido tiver alteração local, em vez de apagá-la.

Se **já foi enviado**, não reescreva o histórico remoto. Leve o commit para a branch certa com `cherry-pick` (ou PR) e desfaça na branch errada com `git revert <hash>`. Quando o erro envolver a `main` ou uma tag, avise quem mantém o projeto antes de agir.

## Para agentes

O resumo obrigatório está em [`AGENTS.md`](AGENTS.md#branches-e-commits): worktree próprio, base certa, conferência antes do commit, nada de push na `main` e nada de tag sem pedido explícito.
