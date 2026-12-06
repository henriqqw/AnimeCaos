# SPEC-006 — descoberta inicial de anime no Android

Atualizada em 24/10/2026. Esta especificação cobre somente as prateleiras de descoberta inicial; não cobre busca, detalhes ou reprodução.

## Requisitos

- **DISC-001** — A Home solicita `catalog.discover` ao abrir e novamente quando o usuário escolhe tentar de novo após falha.
- **DISC-002** — O Android chama `integrations.Metadata.Discover` compartilhado, preservando a seleção AniList → catálogo público MAL → cache já existente.
- **DISC-003** — A resposta mantém `trending`, `seasonal` e `warning`; a UI não inventa itens quando as listas estão vazias.
- **DISC-004** — A interface apresenta estados de carregamento, falha recuperável, aviso de fallback e lista vazia.
- **DISC-005** — Cada card mostra os metadados devolvidos pelo serviço: título, capa opcional, ano/formato e nota opcional.
- **DISC-006** — Cancelamento da chamada pelo contexto Go resulta em erro `cancelled`; falhas do serviço são `catalog_unavailable` e retryable.

## Contrato

Request: `{version: 1, id, method: "catalog.discover", args: {}}`.

Response de sucesso: objeto `Discovery` compartilhado, com `trending`, `seasonal` e `warning`. Não há paginação nesta operação. Nenhum ID do catálogo de provedores é convertido em identidade canônica por semelhança.

## Validação e limites

`mobile/core/engine_test.go` usa servidor GraphQL local para comprovar mapeamento do serviço compartilhado. `mobile/frontend/src/App.test.tsx` verifica a renderização dos dados. Testes Go e Vitest passaram em 24/10/2026. Consulta pública real e validação visual do APK com resposta live ainda pendentes. Os cards não abrem detalhes e não iniciam reprodução; portanto esta spec não representa Home completa.
