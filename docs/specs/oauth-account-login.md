# Especificação — Login OAuth de AniList, MyAnimeList e Discord

**Estado:** AniList corrigido no código e coberto por fixtures, com o Redirect URL do cliente conferido; Discord trocado para um app novo, que depende de configuração no Developer Portal; MyAnimeList trocado para um cliente público (tipo `other`), que dispensa Client Secret. Nenhum login com conta real foi feito nesta revisão. Revisado em 05/12/2026.

Esta especificação vale para `integrations.Accounts`, usado pelo desktop e pelo core Android. Ela responde à [issue #4](https://github.com/henriqqw/AnimeCaos/issues/4), aberta em 01/12/2026 com dois prints: o Discord recusando o `redirect_uri` e um JSON `unsupported_grant_type`.

## Evidência

| Fonte | O que mostra | Data |
|---|---|---|
| `POST https://anilist.co/api/v2/oauth/token` sem `grant_type` | Devolve o mesmo JSON do print, com a dica "Check that all required parameters have been provided". O MAL devolve o mesmo erro com a dica "Check the `grant_type` parameter". O segundo print é do AniList. | 05/12/2026 |
| Guia de fluxo implícito em [AniList/docs](https://github.com/AniList/docs/blob/master/docs/guide/auth/implicit.md) | A autorização usa apenas `client_id` e `response_type=token`; o AniList redireciona para o Redirect URL cadastrado no cliente. | Última alteração em 28/09/2024 |
| [izumi PR #114](https://github.com/nickEatsBread/izumi/pull/114) | Com `redirect_uri` a autorização devolve o JSON do print; sem ele aparece a tela de aprovação. Teste manual dos dois casos. | 24/09/2026 |
| `AniListOAuth.kt` do AniSequel e [AnymeX #650](https://github.com/RyanYuuki/AnymeX/issues/650) | O primeiro registra que `redirect_uri` ou `state` provocam `unsupported_grant_type`; o segundo relata o mesmo JSON no Windows 11. | 02/10/2026 e 21/11/2026 |
| Página `oauthRedirect` do bundle de `anilist.co/login` | Depois do login, o AniList repassa todos os parâmetros recebidos ao `/authorize`; a página de login não descarta `response_type`. | 05/12/2026 |
| [Documentação OAuth2 do Discord](https://docs.discord.com/developers/topics/oauth2) | O `redirect_uri` precisa ser igual a um Redirect cadastrado, inclusive na barra final. As respostas trazem `iss=https://discord.com` desde 14/10/2026. A troca do código sem segredo é aceita para qualquer app quando há `code_verifier` S256; a renovação sem segredo exige app marcado como Public Client. | 05/12/2026 |
| `POST https://myanimelist.net/v1/oauth2/token` com código falso | `invalid_client` com e sem o cabeçalho `Authorization: Basic client_id:`. O cadastro atual exige Client Secret; o cabeçalho não é a causa. | 05/12/2026 |
| Configurações do cliente AniList `39400`, informadas pelo mantenedor | Redirect URL `http://localhost:9742`, o valor exigido em AL-2. | 05/12/2026 |
| Configurações do cliente MAL, informadas pelo mantenedor, e [documentação de autorização do MAL](https://myanimelist.net/apiconfig/references/authorization) | O cliente anterior tem App Type `web`, o único tipo confidencial; Android, iOS e Other são públicos, usam PKCE `plain` e não enviam `client_secret`. O tipo aparece fixo na página de edição. | 05/12/2026 |
| Cliente MAL novo, informado pelo mantenedor: autorização e `POST https://myanimelist.net/v1/oauth2/token` com código falso, sem `client_secret` e sem `Authorization` | A autorização redirecionou para o login (HTTP 303). A troca devolveu `invalid_request` com a dica "Cannot decrypt the authorization code": o cliente passou na autenticação sem segredo e só o código foi recusado. | 05/12/2026 |
| API pública do app Discord (`/applications/{id}/rpc` e `/oauth2/applications/{id}/assets`) | Nome `AnimeCaos`, ícone e descrição configurados. A lista de assets de Rich Presence veio vazia às 23:3x, então a arte `logo` de DC-4 ainda não aparecia. Redirect e Public Client não são públicos e não foram conferidos. | 05/12/2026 |

## Requisitos observáveis

### AniList

- **AL-1:** A URL aberta no navegador é exatamente `https://anilist.co/api/v2/oauth/authorize?client_id=39400&response_type=token`, sem `redirect_uri` e sem `state`.
- **AL-2:** O AniList entrega o token ao Redirect URL cadastrado no cliente `39400`. O retorno local escuta em `127.0.0.1:9742` e responde no caminho `/`; por isso o cadastro precisa ser `http://localhost:9742`, valor conferido nas configurações do cliente em 05/12/2026. O app não envia nem consegue verificar esse valor.
- **AL-3:** A página servida em `/` lê o token do fragmento e envia `POST /token` com o `state` desta tentativa, embutido pela própria página. `/token` responde 400 a um POST sem esse valor ou com valor diferente.
- **AL-4:** A página de retorno envia `Content-Security-Policy: frame-ancestors 'none'` e não pode ser carregada em um iframe.
- **AL-5:** O token aceito é salvo no cofre com validade de um ano, conforme a documentação do AniList, e o perfil é lido pela consulta `Viewer`.

**Limite conhecido:** sem `state` devolvido pelo AniList, uma página que navegue a janela principal do navegador para `http://localhost:9742/#access_token=...` durante os dois minutos do login consegue entregar outro token. AL-3 bloqueia o POST direto vindo de outra origem, AL-4 bloqueia o carregamento escondido em iframe e OA-1 impede a leitura da página por DNS rebinding. O nome e o avatar da conta conectada aparecem na tela Contas.

### Discord

- **DC-1:** A autorização envia `redirect_uri=http://127.0.0.1:9744/`. Esse valor exato, com a barra final, precisa estar em OAuth2 → Redirects do app `1578955469748183052`, que substituiu o app `1494706525426421760` em 05/12/2026. O erro "redirect_uri de OAuth2 inválido" da issue #4 corresponde à falta desse cadastro no app anterior.
- **DC-2:** O app precisa estar marcado como Public Client. Sem isso, a primeira troca funciona, mas a renovação feita perto da expiração do token falha.
- **DC-3:** O retorno continua validando `state`, `iss=https://discord.com` e PKCE S256. Esta especificação não muda o fluxo do Discord, só o ID do app.
- **DC-4:** O handshake IPC do Rich Presence usa o mesmo `DiscordClientID`. O app precisa se chamar `AnimeCaos`, nome que o Discord mostra como atividade, e ter uma arte Rich Presence com a chave `logo`, enviada como `large_image`. As versões publicadas até a v3.0.6-rc3 enviam o ID anterior; manter o app anterior evita quebrar a presença delas.

### MyAnimeList

- **MAL-1:** `MALClientID` aponta para um cliente do tipo `other` (público). O login abre a autorização com `response_type=code`, PKCE `plain`, `state` e `redirect_uri=http://localhost:9743/`, sem exigir Client Secret. A porta vem de `MALListenAddr` (padrão `127.0.0.1:9743`); os testes usam uma porta livre.
- **MAL-2:** A troca do código e a renovação do token enviam `client_id` no corpo, sem `client_secret` e sem cabeçalho `Authorization`, como a documentação do MAL pede para clientes públicos.
- **MAL-3:** Um Client Secret salvo por versões anteriores deixa de ser usado. O login MAL o apaga do cofre e da cópia antiga no SQLite. A limpeza não bloqueia o login se o cofre recusar a remoção.

O cliente anterior, do tipo `web`, continua cadastrado no MAL: as versões publicadas usam o ID dele no login e no catálogo público da Home. O app não embute segredo.

### Retorno local (os três provedores)

- **OA-1:** O retorno local só responde a pedidos cujo `Host` seja `127.0.0.1:<porta>` ou `localhost:<porta>` do próprio listener. Outro `Host` recebe 400, sem a página e sem o `state`; um nome de domínio religado a 127.0.0.1 (DNS rebinding) não lê a página do AniList.
- **OA-2:** Uma recusa do provedor (`error`, como `access_denied`) que chega com o `state` desta tentativa encerra o login na hora, com "login do AniList cancelado pelo usuário" ou o equivalente do MyAnimeList; o Discord já fazia isso. No AniList, a página repassa ao `POST /token` os parâmetros da query, além dos do fragmento.
- **OA-3:** A página de conclusão só informa sucesso quando o login terminou bem. Se a troca, o cofre ou o perfil falharem, ela responde 400 com o motivo e não redireciona ao app.
- **OA-4:** Se o perfil não puder ser lido depois da troca, o token salvo é apagado e a conta não aparece como conectada.

## Testes

| Requisito | Teste |
|---|---|
| AL-1 | `TestAniListLoginOpensDocumentedImplicitGrantURL` |
| AL-3, AL-4, AL-5 | `TestAniListLoginAcceptsTokenOnlyFromItsOwnCallbackPage` |
| AL-1, AL-3 no core Android | `TestAniListLoginTraversesEngineHostCallbackKeystoreAndProfileFixtures`, na branch `android-mobile` (entra com a sincronização da `dev`) |
| MAL-1 | `TestMALLoginOpensPublicClientAuthorization` |
| MAL-2 | `TestMALTokenExchangeSendsPublicClientWithoutSecret`, `TestMALRefreshSendsPublicClientAndPreservesRefreshToken` |
| MAL-3 | `TestMALLoginRemovesObsoleteClientSecret`, `TestMALLoginContinuesWhenObsoleteSecretCannotBeRemoved` |
| OA-1 | `TestLoginCallbackRejectsForeignHost` |
| OA-2 | `TestAniListLoginEndsPromptlyWhenUserDenies`, `TestMALLoginEndsPromptlyWhenUserDenies` |
| OA-3 | `TestDiscordFailedExchangePageDoesNotClaimSuccess` |
| OA-4 | `TestLoginRemovesCredentialWhenProfileFails` |
| DC-3 | `TestDiscordLoginUsesPKCEAndStoresProfile`, `TestDiscordLoginReturnsPromptlyWhenUserDenies` |
| DC-1, DC-2, DC-4 | Sem teste automatizado: dependem da configuração do Developer Portal |

## Pendências

- Enviar a arte `logo` ao app Discord `1578955469748183052` (DC-4); a lista pública de assets estava vazia em 05/12/2026. Depois, testar login e presença com uma conta real.
- Testar o login AniList e o login MAL com contas reais depois destas correções.
- Retirar o bloqueio de MAL no Engine Android (`external_configuration_required`), na branch `android-mobile`, depois da sincronização com a `dev`.
- Não foi testado se o AniList aceita `state` sem `redirect_uri`. A correção segue a combinação que tem evidência de funcionamento.
