# SPEC-010 — conteúdo fora das barras do sistema Android

Atualizada em 25/10/2026. A janela do Android pode desenhar edge-to-edge em target SDK 36. O conteúdo local da WebView deve permanecer na área segura em status bar, navigation bar e recorte de tela.

## Requisitos

- **INSET-001** — A WebView aplica os insets atuais de `systemBars` e `displayCutout` às áreas superior e inferior.
- **INSET-002** — Mudanças de insets durante rotação, modo imersivo ou alteração da navegação do sistema atualizam o padding sem recriar o Engine.
- **INSET-003** — O conteúdo CSS e controles interativos não ficam sob os ícones da status bar ou a navigation bar.
- **INSET-004** — Inset zero continua válido em modo imersivo; nenhum espaçamento fixo de sistema é presumido no frontend.

## Validação

`SystemBarInsetsTest` abre a Activity no dispositivo/emulador, lê os insets entregues pelo Android e comprova que o padding da WebView cobre as barras do sistema. O smoke visual valida a primeira aba e a área inferior após instalar o APK construído com o teste.
