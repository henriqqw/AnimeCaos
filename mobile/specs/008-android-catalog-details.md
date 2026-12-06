# SPEC-008 — detalhes, temporadas e episódios no Android

Atualizada em 24/10/2026. Esta fatia abre metadados de episódio por anime selecionado. Ela não inicia playback; a reprodução continua fora do escopo até existir resolução e engine Android comprovadas.

## Requisitos

- **DETAIL-001** — `catalog.details` recebe `{anime}` com os dados do card e responde com `domain.Detail` usando `providers.Catalog.Details`.
- **DETAIL-002** — A chamada preserva provider/id, aliases, variantes e IDs canônicos. Não volta a inferir identidade por posição, temporada desconhecida ou similaridade textual fora das regras compartilhadas.
- **DETAIL-003** — O Engine valida que `anime` tem ID, provider permitido e título; limita a operação a 35 s e converte cancelamento, timeout e indisponibilidade em erros de bridge estruturados.
- **DETAIL-004** — Cards de descoberta e de pesquisa podem ser ativados por toque/teclado; a interface cancela uma requisição substituída, ignora uma resposta atrasada e permite retornar à página anterior.
- **DETAIL-005** — A tela apresenta resumo e episódios agrupados pelo campo `season`. Temporada desconhecida fica sem número atribuído; não vira temporada 0.
- **DETAIL-006** — Quando a lista vier vazia, mostra estado vazio; erro permite retry. Selecionar episódio informa que reprodução ainda não está integrada e não simula progresso.
- **DETAIL-007** — Layout respeita viewport móvel, safe area e alvos de toque; nenhum controle depende de hover.

## Contrato e validação

Bridge v1, `catalog.details`, argumentos `{anime: domain.Anime}`, resposta `domain.Detail`. A fonte de episódios é `providers.Catalog.Details`, que mantém cache e seleção de variante existentes. Fixtures Engine e Vitest cobrem resposta, validação, concorrência, cancelamento, grupos de temporada e estado vazio; a verificação no AVD usa um provider real quando disponível e distingue indisponibilidade remota de falha de fixture.

O requisito de recorte da janela Android é detalhado e exercitado separadamente em [SPEC-010](010-android-system-bar-layout.md).
