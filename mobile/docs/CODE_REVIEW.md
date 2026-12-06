# Revisão técnica — app Android

Riscos confirmados e achados corrigidos do app Android em `mobile/`. Até 05/12/2026 estas seções ficavam em `docs/CODE_REVIEW.md` na raiz; foram movidas sem alteração de conteúdo. A revisão do desktop e do core Go compartilhado continua em [`../../docs/CODE_REVIEW.md`](../../docs/CODE_REVIEW.md).

## Riscos ainda abertos (24/10/2026)

### [P1] APK Android ainda não tem paridade de produto

- **Evidência:** o APK debug contém host Kotlin, WebView local, core Go, SQLite privado, health, preferências parciais, cofre Keystore ligado a `integrations.Accounts`, ações OAuth AniList/Discord com fixture, descoberta/busca e detalhes/episódios validados em uma jornada live no AVD. Ainda não há paridade dos fluxos de biblioteca, histórico, player, downloads e mangás. Consulte [`FEATURE_PARITY.md`](FEATURE_PARITY.md).
- **Impacto:** este artefato não substitui o aplicativo desktop para assistir, baixar ou ler conteúdo.
- **Mitigação:** manter versão e escopo identificados como desenvolvimento; avançar pelas etapas do [`ROADMAP.md`](ROADMAP.md) e não declarar paridade antes das respectivas jornadas.
- **Limite de validação:** testes e smoke até agora ocorreram em emulador API 36 x86_64; o Moto g06 físico não foi identificado nesta execução.

### [P2] APK disponível usa certificado Android Debug

- **Evidência:** `apksigner` confirmou signer `Android Debug` com fingerprint SHA-256 `254b17f279812ed7748e2b517c5cc234acc417d22eaf3d17506c3d5c7416be95`.
- **Impacto:** esse APK serve para desenvolvimento local e não deve ser tratado como release de distribuição nem como chave persistente de atualização.
- **Ação antes da entrega:** criar chave release persistente fora do repositório, assinar um APK release e validar atualização com certificado estável.

## Achados corrigidos

### [P2] Grid da Home excedia a viewport do Android — corrigido e validado no AVD

- **Evidência:** inspeção da captura do usuário e do DOM WebView em API 36 encontrou coluna de 2.644 px, `scrollX=710` e cards fora da área visível. Em inspeções posteriores, o texto do botão MAL na linha de conta também aumentou o scrollWidth para 351 px.
- **Correção:** grid principal com trilha shrinkable, largura mínima flexível no root, trilhos horizontais confinados e contas empilhadas em largura estreita.
- **Validação:** teste responsivo, build e instalação do APK; Home, busca e detalhes live mediram `innerWidth=clientWidth=scrollWidth=320`, `scrollX=0`. Detalhes Naruto abriu 220 episódios em quatro temporadas. Evidências em [`TESTING.md`](TESTING.md).

  - **Verificação de navegação Android (25/10):** a troca de aba partindo dos detalhes também foi exercitada após uma tentativa inicial preservar scroll vertical incorreto. O APK atual mostra “Animes salvos” e card abaixo da barra fixa; a captura do Histórico mostra título e estado vazio. Vitest cobre a rolagem ao trocar a seção. A medição do DOM usada como evidência registra largura 320 e `scrollX=0`; a geometria final deve continuar incluída nas jornadas futuras.

### [P2] Conteúdo WebView ficava sob as barras do sistema — corrigido e validado no AVD

- **Evidência:** captura enviada pelo usuário mostrou conteúdo da interface junto às barras do sistema. No AVD API 36, `SystemBarInsetsTest` inicialmente falhou porque a WebView ocupava todo o decor. Uma primeira tentativa aplicou padding, mas a captura seguinte ainda mostrou a barra de gesto sobre o conteúdo; o teste geométrico continuou falhando.
- **Causa:** targetSdk 36 executa edge-to-edge; aplicar padding ao WebView não reduziu a altura da área nativa que desenha a página.
- **Correção:** um `FrameLayout` consome atualizações de `systemBars` e `displayCutout` e ajusta as margens do próprio WebView. O teste verifica as coordenadas reais da view em relação aos insets.
- **Validação/limite:** após a mudança, os quatro testes instrumentados, Android lint e assemble passaram. Capturas de conteúdo inicial e rolado mostram a página fora das barras em Android 16/API36 x86_64. Moto g06, rotação e recortes físicos não foram validados.
