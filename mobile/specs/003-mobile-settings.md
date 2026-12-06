# SPEC-003 — preferências mobile

**Estado:** `settings.get/save` implementados. A interface expõe tema, escala, preferência de áudio, downloads simultâneos e autoplay, com autosave serializado, estado de salvamento e tentativa manual após falha. A interface foi verificada por Vitest; o APK atualizado ainda precisa ser validado no emulador e no aparelho físico.

## Requisitos observáveis

- **SET-001:** `settings.get` devolve preferências persistidas ou padrões compatíveis com o desktop.
- **SET-002:** O diretório inicial de downloads fica dentro do sandbox privado fornecido pelo host (`files/mobile/downloads`); payload do frontend não pode escolher caminho arbitrário.
- **SET-003:** `settings.save` valida tema, escala, concorrência, intervalo, áudio e modo de player antes de persistir.
- **SET-004:** Player personalizado e Discord retornam `unsupported_capability` até seus adaptadores Android existirem.
- **SET-005:** Caminho de executável customizado e geometria de janela do desktop não são persistidos no Android.
- **SET-006:** Chamadas concorrentes de leitura/gravação de preferências são serializadas; o evento `settings.updated` só é enviado após persistência bem-sucedida.
- **SET-007:** Cancelamento antes da gravação não altera o banco.
- **SET-008:** A interface salva cada edição por fila serial; respostas antigas não substituem o estado visual mais recente.
- **SET-009:** Falha de gravação fica visível e oferece ação de retry. O retry repete a última configuração escolhida.
- **SET-010:** O tema `system` acompanha `prefers-color-scheme` do WebView; tema explícito ignora alterações do sistema.
- **SET-011:** Controles de escala, áudio, concorrência e autoplay usam os limites e valores permitidos pelo contrato Go.

## Contrato

Métodos allowlisted na bridge Go: `settings.get` com `{}` e `settings.save` com o formato `domain.Settings`. Respostas usam o mesmo DTO JSON da aplicação desktop, com campos de geometria zerados e path privado fixado pelo core. Erros são `invalid_arguments`, `unsupported_capability`, `storage_error` ou `cancelled`.

## Testes

`TestMobileSettingsUsePrivateDownloadsAndPersistValidatedValues` verifica padrões, tentativa de caminho Windows, descarte de caminho de player, persistência e validação de tema inválido. `TestCancelledMobileSettingsSaveWaitingForSerialLockDoesNotWrite` verifica cancelamento antes da gravação. Vitest cobre tema, escala, áudio, concorrência, autoplay, fila de gravação, resposta atrasada e retry. O APK anterior salvou o tema escuro no emulador e restaurou após relançar o processo; esse smoke precede esta tela expandida.

## Limites

As configurações expostas são uma parte do conjunto desktop. Diretório de downloads compartilhado via SAF, player integrado/externo, Discord, manutenção de fila e demais opções dependentes de serviços ainda não têm implementação. Tema do sistema possui cobertura de lógica de interface, mas falta validar a mudança de tema do Android/WebView em aparelho.
