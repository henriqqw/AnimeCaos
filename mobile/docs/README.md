# Documentação mobile

Esta documentação acompanha o projeto Android em `mobile/`, que só existe na branch `android-mobile`. Ela separa fatos observados no app desktop, decisões fixadas e validações que só poderão ser confirmadas durante a implementação.

| Assunto | Documento |
|---|---|
| Branch, commits, PRs e sincronização do core | [Como contribuir](../../CONTRIBUTING.md) e [instruções da área](../AGENTS.md) |
| Riscos confirmados e achados corrigidos | [Revisão técnica Android](CODE_REVIEW.md) |
| Prompt de execução aprovado | [OneShotPrompt](../ONESHOT_PROMPT.md) |
| Estado, baseline, decisões e próxima ação | [Execução persistente](EXECUTION_STATE.md) |
| Paridade por fluxo e método desktop | [Matriz de paridade](FEATURE_PARITY.md) |
| Contrato inicial testável | [SPEC-001 host e bridge](../specs/001-android-host-and-bridge.md) |
| Banco privado e ciclo de vida do Engine | [SPEC-002 store mobile](../specs/002-private-store-and-engine-lifecycle.md) |
| Preferências móveis | [SPEC-003 configurações](../specs/003-mobile-settings.md) |
| Cofre de credenciais | [SPEC-004 Android Keystore](../specs/004-android-keystore-credentials.md) |
| OAuth e contas mobile | [SPEC-005 contas Android](../specs/005-mobile-oauth-and-accounts.md) |
| Prateleiras iniciais de anime | [SPEC-006 descoberta Android](../specs/006-android-discovery.md) |
| Pesquisa global e paginação | [SPEC-007 pesquisa Android](../specs/007-android-catalog-search.md) |
| Detalhes, temporadas e episódios | [SPEC-008 detalhes Android](../specs/008-android-catalog-details.md) |
| Minha Lista e histórico | [SPEC-009 biblioteca e histórico Android](../specs/009-mobile-library-and-history.md) |
| Área segura nas barras do Android | [SPEC-010 insets da janela](../specs/010-android-system-bar-layout.md) |
| Primeira pintura e tela de retry | [SPEC-012 inicialização da interface](../specs/012-android-startup-rendering.md) |
| Receita de mídia nativa (Etapa 3) | [SPEC-011 libmpv/FFmpeg](../specs/011-android-native-media-build.md) e inventário/licenças em `../native/DEPENDENCIES.md` |
| Localização dos módulos e scripts | [Mapa do código mobile](CODE_MAP.md) |
| Rede compartilhada e fronteiras Android | [Arquitetura](ARCHITECTURE.md) e [provedores desktop](../../docs/architecture/NETWORK_AND_PROVIDERS.md) |
| Arquitetura, fronteiras e decisões | [Arquitetura](ARCHITECTURE.md) |
| Etapas e critérios de saída | [Roadmap](ROADMAP.md) |
| Resultados atuais de validação | [Testes e evidências](TESTING.md) |
| APK release entregue | [`artifacts/AnimeCaosEditionMobile-3.1.0.apk`](../artifacts/AnimeCaosEditionMobile-3.1.0.apk) — SHA-256 e validação em [Testes](TESTING.md); os APKs 3.0.2 e `AnimeCaos-3.1.0.apk` (anterior à renomeação) foram removidos em 25/12/2026 |
