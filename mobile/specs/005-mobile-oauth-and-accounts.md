# SPEC-005 — OAuth e contas no Android

**Estado:** composição Go e bridge ligados ao cofre/host; implementação validada com fixtures e build AAR. Login real e validação física adiados pelo usuário. Revisado em 24/10/2026; contrato AniList atualizado em 05/12/2026.

## Requisitos observáveis

- **AUTH-001:** AniList, MyAnimeList e Discord continuam usando `integrations.Accounts`; grants, parâmetros OAuth, PKCE e endpoints não são reimplementados em TypeScript.
- **AUTH-002:** AniList, MAL e Discord só podem abrir autorização HTTPS nos domínios exatos `anilist.co`, `myanimelist.net` e `discord.com`, via Custom Tabs Android. URLs com userinfo, subdomínio, esquema HTTP, fragmento ou porta fora de 443 são recusadas.
- **AUTH-003:** O evento `system.browser.open` só é consumido pelo `AnimeCaosApplication`; a WebView interna recebe apenas eventos públicos e não pode chamar métodos de cofre nem completar abertura externa.
- **AUTH-004:** Cada pedido de abertura tem ID correlacionado, timeout de 30 segundos, erro do host e descarte de conclusão atrasada/duplicada.
- **AUTH-005:** O retorno OAuth permanece nos listeners loopback já usados pelo desktop. Só após retorno aceito, troca de token e leitura do perfil, a página do navegador abre `animecaos://oauth/complete`; o deep link não carrega código, token, estado ou segredo.
- **AUTH-006:** Tokens usam `credentials.Broker` e Android Keystore. React recebe apenas perfis/status, nunca access token, refresh token ou Client Secret.
- **AUTH-007:** A UI permite conectar/desconectar AniList e Discord e mostra status/error. Não autenticar contas pessoais durante teste automático.
- **AUTH-008:** MAL continua disponível na lógica compartilhada, mas login Android permanece indisponível enquanto não houver configuração fornecida pelo usuário para o cliente OAuth; Client Secret nunca é embutido no APK. Conta MAL existente ainda pode ser desconectada.
- **AUTH-009:** Cancelamento da chamada bridge cancela o listener/timeouts do login; falhas de conta não encerram a Activity nem a aplicação.

## Contratos do bridge

| Método | Argumentos | Resultado |
|---|---|---|
| `accounts.profiles` | `{}` | Lista dos três perfis resumidos |
| `accounts.login` | `{ "provider": "anilist" | "discord" }` | Lista atualizada após login e busca do perfil |
| `accounts.logout` | `{ "provider": "anilist" | "mal" | "discord" }` | Lista atualizada após remoção de token/perfil |
| `accounts.profile` | `{ "provider": ... }` | Um perfil obtido pelo serviço Go |

O evento privado host→Android é `system.browser.open` com `{id,url}`. O host conclui pelo método AAR `CompleteExternalOpen(id, code)`; códigos permitidos são vazio e `open_failed`.

## Testes e limites

- Testes Go cobrem allowlist de origem, porta, HTTP, subdomínios, correlação, falha e conclusão atrasada.
- `accounts_test.go` mantém fixtures dos grants e verifica o retorno deep link fixo no callback Discord após perfil aceito; não houve tráfego OAuth real.
- Testes do Engine verificam métodos do bridge, status sem tokens e bloqueio de configuração MAL.
- Desde 05/12/2026, a autorização AniList leva só `client_id` e `response_type=token` (`docs/specs/oauth-account-login.md`). O teste do Engine falha se a URL trouxer `redirect_uri` ou `state` e lê o `state` da página do retorno local, como o navegador faria.
- Vitest verifica o fluxo UI fixture e o estado gated de MAL.
- Gradle compila AAR/Kotlin, executa lint e testes instrumentados existentes no AVD API 36.
- Login AniList/Discord com contas reais, retorno em aparelho físico e registro/configuração MAL seguem pendentes. Presença Discord Social SDK Android não está implementada por esta especificação.
