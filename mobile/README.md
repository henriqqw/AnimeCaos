# AnimeCaos Mobile

Esta pasta é a área de desenvolvimento da versão Android do AnimeCaos. Código, configuração de plataforma e documentação próprios do mobile ficam aqui. O app desktop na raiz continua sendo a implementação de referência do comportamento de produto; regras compartilháveis serão reutilizadas por meio de fronteiras Go explícitas.

## Branch e fluxo de trabalho

Esta pasta só existe na branch `android-mobile`, que é a `dev` mais `mobile/`. Trabalho Android sai da `android-mobile` numa branch `mobile/<tipo>/<assunto>` e volta por PR. Commits nesta linha mexem só em `mobile/`.

O core Go vem da raiz: `mobile/core/go.mod` aponta para ela com `replace github.com/henriqqw/animecaos => ../..`. Mudança em `internal/` ou em outro código compartilhado vai primeiro para a `dev`, por PR; depois a `dev` é sincronizada aqui por merge (`dev → android-mobile`), nunca no sentido contrário. Até 05/12/2026 esta área ficava na `codex/android-mobile`. Detalhes em [`../CONTRIBUTING.md`](../CONTRIBUTING.md).

## Estado atual

Em 26/10/2026, a inicialização do Android mantém a tela de marca até a primeira pintura React, cobrindo a janela vazia da WebView. Falha no documento local oferece retry. Seis testes instrumentados, testes unitários, lint, bundle/AAR e build debug passaram no AVD API 36; capturas frias mostram o splash nos dois primeiros segundos e a interface iniciando no terceiro. O APK é debug, não release. A descoberta, busca/paginação, detalhes, Minha Lista e histórico seguem sendo as fatias conectadas ao Go; playback, downloads completos, mangá e paridade geral permanecem pendentes. O Moto g06 não estava conectado. Confira o [estado de execução](docs/EXECUTION_STATE.md) e o [Changelog Android](CHANGELOG.md).

## Base existente no repositório

- O app desktop usa Go 1.26, Wails 2.16, React 19 e TypeScript 5.8. A interface conversa com serviços por bindings do Wails, descritos em [`docs/architecture/FRONTEND.md`](../docs/architecture/FRONTEND.md).
- A interface já tem regras responsivas, mas ainda não foi validada em aparelho Android.
- A reprodução atual pode iniciar MPV como processo externo. A resolução de players dinâmicos usa uma sessão WebDriver própria com Firefox/GeckoDriver e tem um caminho alternativo com `chromedp`; veja `internal/player/` e `internal/providers/` na raiz.
- A estrutura do pacote desktop também pressupõe operações de sistema e distribuição específicas de Windows/Linux.

Esses itens descrevem o desktop atual; não confirmam compatibilidade Android.

## Arquitetura aprovada

Android usa host Kotlin, AAR Go, React/TypeScript e bridge local com origem restrita. O desktop permanece em Wails 2. A arquitetura tem os adaptadores nativos ainda pendentes descritos em [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md).

## Documentação

- [`docs/README.md`](docs/README.md): índice da documentação mobile.
- [`ONESHOT_PROMPT.md`](ONESHOT_PROMPT.md): escopo aprovado, requisitos e gates de conclusão.
- [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md): decisões, composição e pontos de compatibilidade a validar.
- [`docs/FEATURE_PARITY.md`](docs/FEATURE_PARITY.md): matriz desktop/Android.
- [`docs/ROADMAP.md`](docs/ROADMAP.md): etapas e critérios de saída.
- [`docs/TESTING.md`](docs/TESTING.md): comandos e evidências.
- [`docs/EXECUTION_STATE.md`](docs/EXECUTION_STATE.md): continuidade após troca de contexto.
- [`CHANGELOG.md`](CHANGELOG.md): mudanças mobile por marco.

## Estado de implementação

O próximo gate do plano é validar a receita nativa fixada de libmpv/FFmpeg para Android ARM64 e x86_64, antes de ligar reprodução. O histórico exibe apenas dados já existentes no store e não oferece retomada até que o player Android passe a registrar progresso real.
