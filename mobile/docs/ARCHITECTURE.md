# Arquitetura Android

Vale para a 3.4.4. O desktop está em [`docs/architecture/`](../../docs/architecture/OVERVIEW.md).

## Camadas

```text
React/TypeScript (mobile/frontend)      telas; não vê URL de vídeo nem credencial
        │  JSON pelo bridge, só da origem local
Host Kotlin (mobile/android)            WebView, player, downloads, arquivos, cofre
        │  Engine.Call (WebView) · Engine.CallHost (só Kotlin)
Core Go (mobile/core, AAR gomobile)     regras do app Android, SQLite privado
        │  replace => ../..
Core compartilhado (internal/)          fontes, mangás, contas, tracking, backup
```

| Tema | Decisão |
|---|---|
| Interface | WebView local em `https://appassets.androidplatform.net`. O CSP só aceita recursos do próprio pacote e imagens HTTPS. |
| Bridge | `Call` atende a WebView e recusa os métodos do host; `CallHost` devolve URLs e cabeçalhos assinados e só é chamado pelo Kotlin. Registrar um método com nome inválido derruba os testes, em vez de falhar em silêncio. |
| Dados | SQLite em área privada (`store.OpenMobile`). As preferências só da interface (modo do leitor, buscas recentes) ficam no `localStorage`. |
| Credenciais | AES-GCM com chave do Android Keystore. O Go pede e recebe pelo broker; a WebView não tem acesso. |
| Trabalho | O bridge usa seis threads, e o cancelamento tem uma própria. Resolver episódios e downloads usa outro grupo, para não atrasar a interface. |
| Erros | `readableError` (`core/errors.go`) troca falha de rede do Go por texto que o usuário entende. |

## Interface

`App.tsx` monta a barra com a marca, cinco abas (Início, Catálogo, Mangás, Biblioteca, Ajustes) e uma pilha de telas (busca, anime, mangá, leitor). A pilha usa o histórico do navegador, e por isso o Voltar do Android fecha a tela de cima. A aba continua montada ao trocar, com rolagem e dados.

- `lib/useAppData.ts` guarda os dados do usuário e escuta os eventos do core. As telas usam `useApp()`.
- `lib/useRequest.ts` só entrega a resposta do pedido mais novo.
- `style.css` repete as cores, a fonte (Inter, empacotada) e os raios do desktop. As mascotes e a logo vêm de `frontend/public`, que o Vite copia para o APK.
- Os tamanhos estão em px porque "Tamanho da interface" aplica `zoom` na raiz.

A abertura é preta: ícone adaptativo, depois a logo (`StartupOverlay`), depois a splash da interface com a mascote e o progresso real das cargas.

## Player

`PlayerActivity` coordena; `PlayerScreen` desenha; `PlaybackPlan` interpreta o plano do Go; `PlayerSources` cria a fonte do Media3.

1. A interface chama `player.prepare`. O Go confere os endereços e manda `player.open` ao host, com fontes, cabeçalhos, episódios vizinhos e posição.
2. O plano leva o `User-Agent` usado na conferência (`netx.UserAgent`). A AnimesFHD responde 403 a outro.
3. Uma fonte que falha passa para a seguinte. Se o vídeo já tocava, o endereço expirou: o host pede outro plano e continua do mesmo ponto.
4. Home leva o vídeo para a janela flutuante. Bloquear a tela pausa. Abrir outro episódio libera antes o player que flutuava, porque só pode haver uma `MediaSession`.
5. Abertura e encerramento vêm do AniSkip: botão, automático ou desligado.

Um episódio conta como visto ao terminar ou a partir de 80% da duração; o registro e o envio às contas usam `internal/tracking`.

## Downloads

- **Rede fora da tela:** o Android corta a rede de um app segundos depois que ele deixa a tela. O Go marca o que está em curso (`beginWork`) e o evento `host.work` faz o host consultar `BackgroundWork()`. Enquanto houver algo, `BackgroundWorkService` fica em primeiro plano. Ele é pedido antes de abrir o navegador, porque o Android não deixa iniciá-lo depois.
- **Episódios:** o Go guarda a fila e o estado; o Media3 baixa para um cache privado, num serviço em primeiro plano. São de um a cinco ao mesmo tempo. Se o Android bloquear o serviço em segundo plano, o item volta para a fila. Falha ao pedir o próximo item é repetida em 5 s.
- **Offline:** `player.plan` prefere o arquivo baixado e não usa a rede. Sem fonte online, o arquivo do outro áudio serve.
- **Capítulos:** o Go baixa um CBZ por capítulo com `internal/manga`. Só anda enquanto o processo existe; o que faltar volta na próxima abertura.

## Backup, contas e atualização

- O backup usa `internal/backup`, no mesmo formato do desktop. O usuário escolhe o arquivo pelo seletor do Android. A última restauração pode ser desfeita.
- O login abre o navegador e volta por `127.0.0.1`. `ExternalUrlPolicy` e `core/nativeactions` limitam os endereços que o app abre.
- A verificação de atualização lê a release mais recente e abre o APK no navegador. O app não instala nada.
