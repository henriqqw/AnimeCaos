# SPEC-012 — primeira pintura e recuperação da interface Android

Atualizada em 26/10/2026. O host Android pode desenhar a Activity antes de a WebView concluir o bundle React local. O intervalo não deve expor uma tela vazia ou preta.

## Requisitos

- **STARTUP-001** — A Activity cobre a WebView com uma tela de carregamento da identidade AnimeCaos desde a primeira composição visível.
- **STARTUP-002** — A tela de carregamento permanece até a marca principal React estar no DOM e a WebView confirmar a próxima atualização visual.
- **STARTUP-003** — A remoção da tela de carregamento não depende de uma resposta de rede ou da Home terminar de buscar catálogo.
- **STARTUP-004** — Falha na navegação do documento local mantém uma mensagem e uma ação para tentar carregar novamente; falha de imagem remota não bloqueia a interface.
- **STARTUP-005** — A tela de carregamento respeita os mesmos insets de barras e recortes da WebView e não altera a política de origem/bridge.

## Contratos e estados

`carregando` cobre a WebView. Quando `.brand-mark` é renderizada, a Activity aguarda `WebView.postVisualStateCallback` e então oculta a cobertura com fade curto. Após 15 segundos sem a marca, ou erro no documento local principal, o estado muda para `erro`, mostra texto e botão `Tentar novamente`. O retry restaura `carregando` e recarrega a origem local controlada.

## Validação TDD

`StartupRenderingTest` primeiro falha porque a Activity não possui a cobertura nativa. Depois verifica que ela está visível na abertura, some após o primeiro quadro React e que a marca existe na DOM WebView. A inspeção visual da inicialização fria deve mostrar a cobertura durante o intervalo em que a WebView ainda não desenhou a Home.

## Limites

O teste instrumentado cobre sucesso de renderização no AVD API 36. A tela de erro/retry é coberta pelo fluxo da Activity, mas ainda não foi exercitada com assets locais deliberadamente removidos. Validação em aparelho físico continua pendente.
