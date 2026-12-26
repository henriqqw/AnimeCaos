# Revisão técnica do app Android

Riscos abertos e defeitos corrigidos em `mobile/`. A revisão do desktop fica em [`docs/CODE_REVIEW.md`](../../docs/CODE_REVIEW.md). O texto anterior à 3.4.0 está no histórico do Git.

## Riscos abertos

- **[P2] Sem teste da 3.4.0 em aparelho físico.** A validação foi num emulador x86_64. ARM64, celulares com economia de bateria agressiva e Android 8 a 14 não foram exercitados.
- **[P2] Login com conta real não testado** no AniList, no MyAnimeList e no Discord.
- **[P2] Uma única chave de assinatura.** Sem ela, ninguém atualiza o app por cima do instalado. Ela fica fora do repositório e precisa de cópia de segurança.
- **[P3] Capítulos param com o processo.** O Android pode encerrar o app em segundo plano; a fila continua na abertura seguinte. Episódios usam serviço próprio.
- **[P3] Catálogo limitado a 5.000 títulos por consulta** pela AniList. A interface orienta a filtrar.
- **[P3] Receita de libmpv/FFmpeg em `native/` sem uso.** O player é o Media3. Falta decidir se a receita sai.

## Corrigidos na 3.4.0

| Defeito | Causa e correção |
|---|---|
| Abrir um episódio com outro na janela flutuante fechava o app | Duas `MediaSession` com o mesmo ID. O player anterior é liberado antes. |
| Capítulo baixava até o fim e falhava | O Android proíbe hard link. `platform.Publish` reserva o nome e renomeia. |
| Episódio da AnimesFHD dava HTTP 403 | A conferência e o player usavam `User-Agent` diferentes. O plano leva o da conferência. |
| Limpar cache, procurar atualização e abrir link não faziam nada | O dispatcher recusava nomes com maiúsculas, sem avisar. |
| Interface lenta durante um download | Tudo passava por uma thread só. |
| Erro mostrava `read tcp 10.0…` | `readableError` traduz falha de rede. |
| Resposta atrasada trocava o resultado da tela | `useRequest` só aceita a do último pedido. |
| Fila parava depois de uma falha ao pedir o próximo item | Nova tentativa em 5 s (ideia da PR #57). |
