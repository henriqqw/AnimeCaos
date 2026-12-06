# SPEC-007 — pesquisa de anime no Android

Atualizada em 24/10/2026. A primeira fatia oferece consulta paginada às mesmas fontes e regras de busca do desktop. Ela ainda não aprova disponibilidade de episódio nem inicia reprodução; essa limitação deve permanecer explícita até o resolvedor e o preflight Android existirem.

## Requisitos

- **SEARCH-001** — `catalog.search` recebe `{query,page,preferred?}` e responde com `domain.SearchResult`.
- **SEARCH-002** — O fluxo reutiliza a mesma orquestração desktop de aliases, intenção de temporada, identidade canônica e deduplicação; não pode criar uma interpretação mobile divergente.
- **SEARCH-003** — Valida consulta não vazia, comprimento máximo de 160 caracteres e página entre 1 e 100 antes de acessar provedores.
- **SEARCH-004** — Pesquisa usa o catálogo Go compartilhado e suporta os quatro provedores registrados, com cache e prazos do catálogo.
- **SEARCH-005** — `preferred` opcional é validado e ancora a consulta a um AniList ID apenas segundo as regras compartilhadas.
- **SEARCH-006** — Request cancelado retorna erro estruturado `cancelled`; deadline retorna `search_timeout` retryable; falha total retorna `search_unavailable` retryable.
- **SEARCH-007** — A UI permite enviar consulta e paginar, cancela a consulta anterior ao substituir/unmount e ignora respostas atrasadas.
- **SEARCH-008** — Enquanto o preflight de E1 Android não existir, a UI declara que a disponibilidade de reprodução não foi verificada. Resultados de busca não são mostrados como reproduzíveis.
- **SEARCH-009** — Campos vazios, nenhum resultado, advertências parciais e erro/retry têm estados acessíveis.

## Contrato e testes

Bridge version 1, método `catalog.search`, argumentos JSON `{query:string,page:number,preferred?:Anime}`; resposta `{items,page,hasNext,warnings}`. O core aplica limite de 35 s e a UI usa `AbortSignal`, que envia `system.cancel` pelo bridge.

Fixture Engine injeta um `AnimeProvider` determinístico e servidor GraphQL local sem correspondências; testes do pacote compartilhado e regressão desktop garantem a mesma regra de identidade. Vitest cobre envio, paginação, cancelamento e resposta obsoleta. A validação Android live do catálogo fica registrada separada de playback. A conclusão desta primeira fatia não implica preflight E1 nem paridade da busca desktop completa.
