# Revisão técnica do app Android

Riscos abertos e defeitos corrigidos em `mobile/`. A revisão do desktop fica em [`docs/CODE_REVIEW.md`](../../docs/CODE_REVIEW.md). O texto anterior à 3.4.0 está no histórico do Git.

## Riscos abertos

- **[P2] Sem teste da 3.4.0 em aparelho físico.** A validação foi num emulador x86_64. ARM64, celulares com economia de bateria agressiva e Android 8 a 14 não foram exercitados.
- **[P2] Login com conta real não testado** no AniList, no MyAnimeList e no Discord. A troca do código com o app em segundo plano foi conferida no emulador com um código falso.
- **[P3] Página de erro do login.** O texto técnico do erro aparece no navegador e não há botão para voltar ao app. A página é do código compartilhado (`internal/integrations`), então a mudança sai da `dev`.
- **[P3] Limite de 6 horas.** O Android 15 encerra o serviço em segundo plano depois de 6 horas em um dia. O que restar da fila sem rede pode falhar até o app voltar à tela.
- **[P2] Uma única chave de assinatura.** Sem ela, ninguém atualiza o app por cima do instalado. Ela fica fora do repositório e precisa de cópia de segurança.
- **[P3] Capítulos param com o processo.** Se o usuário ou o sistema encerrar o app, a fila continua na abertura seguinte.
- **[P3] Catálogo limitado a 5.000 títulos por consulta** pela AniList. A interface orienta a filtrar.
- **[P3] Receita de libmpv/FFmpeg em `native/` sem uso.** O player é o Media3. Falta decidir se a receita sai.

## Corrigidos depois da 3.4.0

| Defeito | Causa e correção |
|---|---|
| Login falhava com `lookup discord.com: no such host` | O Android corta a rede de um app segundos depois que ele sai da tela, e a troca do token acontece com o navegador na frente. `BackgroundWorkService` mantém a rede durante o trabalho. |
| Fila de capítulos virava "falhou" ao sair do app | Mesma causa: só os episódios já entregues ao Media3 tinham serviço em primeiro plano. |
| Episódio em preparação falhava ao sair do app | Mesma causa, enquanto as fontes eram consultadas. |
| O app podia fechar com erro ao sair da tela (`RejectedExecutionException`) | A página entregava uma mensagem depois do `onDestroy`, com os executores já encerrados. `MainActivity` ignora essas mensagens. |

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
| Fila parava depois de uma falha ao pedir o próximo item | Nova tentativa em 5 s (PR #57). |
