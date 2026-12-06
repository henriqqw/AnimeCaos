# Arquitetura Android

**Estado:** shell, preferências, contas básicas, handoff OAuth e persistência privada compilam; compatibilidade e paridade de produto ainda não comprovadas. Revisto em 24/10/2026 com testes Go/TS, build AAR/APK e inspeção do emulador API 36.

## Decisões

| Tema | Decisão | Evidência/estado |
|---|---|---|
| Host | Aplicativo Android nativo Kotlin | Gradle/Activity inicial compilados e instalados no emulador API 36 |
| Regras e serviços | Go exposto por AAR `gomobile bind` | Engine compõe health, settings, contas, descoberta, pesquisa e detalhes por serviços compartilhados; demais domínios não ligados |
| Interface | React/TypeScript servido via WebViewAssetLoader e bridge de origem restrita | Home exibe prateleiras, pesquisa paginada e detalhes/episódios; layout limita largura; reprodução e demais telas desktop ainda não portadas |
| Mídia | libmpv embutida; FFmpeg/libav para inspeção e remux; MediaSession Android | Fontes/build/configuração e licenças ainda não auditadas nesta execução |
| Banco | Mesmo esquema/regras, driver selecionado por build tag; Android com `mattn/go-sqlite3` + NDK | `store.OpenMobile` não importa dados legado; AAR compila o driver e o emulador confirmou `state.db` privado criado pelo Engine |
| Credenciais | Cofre Android cifrado com chave Keystore, solicitado pelo broker Go via evento nativo privado | Broker/AES-GCM/Keystore passou no AVD e `integrations.Accounts` foi composto com o broker no AAR; login real ainda não testado |
| Web dinâmico | WebView Android separada da UI, sem bridge | Desktop usa Selenium/Firefox/GeckoDriver e chromedp |
| Arquivos | Sandbox para dados + SAF para seleção/compartilhamento | Desktop usa paths e abertura de pasta |
| Identidade | `com.animecaos.mobile`; debug com sufixo `.debug` | Configuração Gradle criada e debug instalado |
| SDK | `compileSdk=36`, `targetSdk=36`, `minSdk=26` | APK debug ARM64/x86_64 compilado e instalado no AVD API 36; Moto g06 físico ainda não validado |
| Toolchain | Gradle 8.13, AGP 8.13.2, Kotlin 2.3.21, JDK 21; NDK r29 fixado no patch estável `29.0.14206865` | Seleção inicial usando matriz oficial; validar ao compilar o host e gomobile. SDK local já inclui JDK 21 Temurin 21.0.12. |
| ABIs | ARM64 para dispositivo, x86_64 para emulador | AAR e APK debug incluem ambas; page-size 16 KB segue sem validação |

AGP 8.13 documenta suporte até API 36.1 e requer Gradle 8.13/JDK 17; Kotlin 2.3.20–2.3.21 documenta compatibilidade com AGP até 9.0. Assim, o par estável fixado aqui fica dentro das faixas publicadas. Revalidar matriz oficial se os plugins forem atualizados. ([AGP 8.13](https://developer.android.com/build/releases/agp-8-13-0-release-notes), [compatibilidade Kotlin/Gradle](https://kotlinlang.org/docs/gradle-configure-project.html)).

`gomobile bind -target android` gera um AAR com stubs Java e bibliotecas nativas. O AAR não é por si só a aplicação Android e não comprova que os serviços do desktop sejam compiláveis no alvo. ([documentação gomobile](https://pkg.go.dev/golang.org/x/mobile/cmd/gomobile)).

## Composição alvo

```mermaid
flowchart LR
  UI[React / TypeScript existente] <-->|JSON versionado, origem local restrita| HOST[Kotlin Activity / WebView]
  HOST <-->|AAR, chamadas serializadas| CORE[Fachada Go mobile]
  CORE --> DOMAIN[domain e regras Go compartilhadas]
  CORE --> CATALOG[provedores e integrações Go]
  CORE --> STORE[SQLite selecionado para Android]
  CORE --> PORTS[interfaces player / mídia / browser / arquivos / cofre]
  HOST --> RESOLVER[WebView de resolução isolada]
  HOST --> MPV[libmpv nativa / Surface]
  HOST --> MEDIA3[MediaSession e serviço de reprodução]
  HOST --> SAF[Storage Access Framework]
  HOST --> KEYSTORE[Android Keystore]
```

Não inicializar Wails, `internal/platform` desktop, tray, dependências D-Bus/Win32 ou executáveis MPV/FFmpeg/FFprobe no core mobile. Manter a WebView de UI e a WebView usada para executar provedores em instâncias e políticas separadas.

## Contratos e ciclo de vida

- `mobile/specs/001-android-host-and-bridge.md` especifica envelopes, requisitos e critérios de teste do primeiro bridge.
- O bridge usa allowlist, versão, ID de operação, validação de tamanho/tipos, cancelamento e erros estruturados. Resultado e eventos trazem IDs/sequence para descartar callbacks antigos.
- Chamadas Go e I/O rodam em executor fora da main thread. Não bloquear WebView/JNI esperando callback que dependa da main thread.
- Activity e WebView podem recriar; engine, fila, banco e sessão devem pertencer ao ciclo de vida Android adequado. Reabrir a interface consulta snapshot atual.
- Páginas externas nunca recebem interfaces `JavascriptInterface`/WebMessageListener do bridge interno.
- Eventos `credentials.request` seguem pela fila Go→Application somente para alcançar o cofre nativo. O host os consome antes de notificar listeners da Activity/WebView. Apenas `CompleteCredentialRequest` conclui uma operação correlacionada; o dispatcher React não permite métodos de cofre.
- `system.browser.open` usa uma allowlist de três origens OAuth HTTPS, é consumido pelo `Application` e abre Custom Tabs. Os callbacks continuam nos listeners loopback existentes; após retorno aceito e perfil obtido, a página abre `animecaos://oauth/complete`, sem transportar código ou token.

## Preferências Android atualmente ligadas

`settings.get/save` reaproveita o DTO Go de `domain.Settings`, mantendo regras e persistência no core. O core força `DownloadsDir` para a pasta privada do aplicativo e zera caminho de executável e geometria de janela. A UI grava tema, escala, áudio preferido, concorrência e autoplay numa fila serial; erro oferece nova tentativa. Tema `system` acompanha `prefers-color-scheme`. O seletor de pasta SAF, escolha de player, Discord, diagnóstico completo e limpeza de cache ainda não estão disponíveis; a lista de capacidades não deve sugerir esses comportamentos antes de haver adaptador.

Credenciais usam `mobile/core/credentials.Broker` como implementação de `securestore.Store`; o armazenamento Android grava ciphertext AES-GCM em `noBackupFilesDir` e guarda a chave AES no Android Keystore. `integrations.Accounts` usa o broker, enquanto a abertura de navegador é injetada pelo host. Contas AniList/Discord têm ações iniciais; teste de fixture não equivale a login validado. MyAnimeList segue bloqueado até existir configuração segura fornecida pelo usuário; nenhum Client Secret é embutido.

## Adaptação progressiva

`internal/app.New` atualmente constrói todos os backends concretamente. Não é possível declarar esse serviço mobile por simples cross-compile. Extrair composição e portas gradualmente, sem alterar regras desktop, começando por player, operações de mídia, store/driver, secure store, resolução dinâmica, arquivos, OAuth e atualização. Cada extração exige testes de regressão da raiz e atualização das matrizes desktop.

O primeiro core AAR pode provar a fronteira de transporte. Só se chamará paridade de um fluxo depois que a implementação Go real desse fluxo for ligada ao mesmo domínio desktop e passar testes; métodos ainda não ligados devem retornar erro tipado de indisponibilidade e a matriz deve marcá-los como não implementados.
