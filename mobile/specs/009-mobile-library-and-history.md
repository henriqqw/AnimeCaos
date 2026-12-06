# SPEC-009 — Minha Lista e histórico no Android

Atualizada em 25/10/2026. Esta fatia conecta a Minha Lista e a leitura/remoção do histórico ao mesmo SQLite privado já usado pelo desktop. Ela não cria histórico de reprodução enquanto não existir uma sessão player Android real.

## Requisitos

- **STATE-001** — `library.get` retorna o bucket compartilhado `watchlist` em ordem do store.
- **STATE-002** — `library.favorite` recebe `{anime,enabled}`, usa a chave canônica `provider:id`, remove a disponibilidade temporária antes de persistir e retorna a lista atualizada.
- **STATE-003** — Remover um favorito exclui somente a chave daquele anime; a operação sobrevive a reiniciar o Engine.
- **STATE-004** — `history.get` lê os registros existentes sem inventar posição, episódio ou progresso. Sem player Android, a interface mostra um estado vazio explícito.
- **STATE-005** — `history.remove` valida uma chave e apaga somente aquele registro.
- **STATE-006** — Respostas de store são executadas no bridge assíncrono e erros retornam códigos estruturados; inputs inválidos não alteram SQLite.
- **STATE-007** — A UI oferece abas táteis para descoberta, Minha Lista e histórico. Cards salvos continuam abrindo detalhes; ações de adicionar/remover são acessíveis sem hover.
- **STATE-008** — Histórico não oferece retomada até que o player e a captura real de progresso sejam implementados.

## Contratos e testes

Bridge v1: `library.get → Anime[]`; `library.favorite({anime,enabled}) → Anime[]`; `history.get → {key,anime,episode,position,updated}[]`; `history.remove({key}) → History[]`. A chave do histórico é criada na resposta usando a chave persistida do anime; não é inserida no modelo salvo. Fixtures Go cobrem ida/volta, limpeza do resumo temporário, ausência de lista, exclusão e reabertura do Engine. Vitest cobre as abas, estados vazios, ações dos cards e rolagem ao trocar de tela após abrir detalhes.

## Limites validados nesta rodada

- `position` é exibida como posição salva, sem afirmar que equivale à duração assistida ou ao percentual visto. Nenhum registro novo é escrito pelo mobile sem player.
- Testes live no AVD exercitaram inclusão e remoção de um favorito de catálogo. O Histórico live ficou vazio; a remoção de item não foi exercitada pelo APK, mas tem fixture Go/React.
- O estado da tela após trocar aba deve manter cabeçalho e conteúdo visíveis sob a navegação fixa. O AVD foi usado porque o Moto g06 não permaneceu conectado.
