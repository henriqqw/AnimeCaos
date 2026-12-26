# AnimeCaos (Android)

Esta pasta é a área de desenvolvimento da versão Android do AnimeCaos, publicada como **AnimeCaos**. Código, configuração de plataforma e documentação próprios do mobile ficam aqui. O app desktop na raiz continua sendo a implementação de referência do comportamento de produto; regras compartilháveis serão reutilizadas por meio de fronteiras Go explícitas.

## Branch e fluxo de trabalho

Esta pasta só existe na branch `android-mobile`, que é a `dev` mais `mobile/`. Trabalho Android sai da `android-mobile` numa branch `mobile/<tipo>/<assunto>` e volta por PR. Commits nesta linha mexem só em `mobile/`.

O core Go vem da raiz: `mobile/core/go.mod` aponta para ela com `replace github.com/henriqqw/animecaos => ../..`. Mudança em `internal/` ou em outro código compartilhado vai primeiro para a `dev`, por PR; depois a `dev` é sincronizada aqui por merge (`dev → android-mobile`), nunca no sentido contrário. Até 05/12/2026 esta área ficava na `codex/android-mobile`. Detalhes em [`../CONTRIBUTING.md`](../CONTRIBUTING.md).

## Estado atual

Em 26/12/2026 o port 3.1.0 voltou a se chamar **AnimeCaos** (label, `<title>`, marca do topo, splash, Ajustes e mensagens de inicialização/erro; `applicationId` `com.animecaos.mobile`, scheme OAuth `animecaos://`, certificado e pacote Go mantidos), recebeu downloads offline de episódios/temporadas e correções para o player pausar ao sair do app (Home, bloqueio de tela ou troca de app), para o catálogo não repetir sozinho uma página que falhou e para o botão Voltar do Android fechar detalhes de anime, detalhes de mangá e leitor de mangá em vez de sair do app. O APK release assinado está em `mobile/artifacts/AnimeCaos-3.1.0.apk` (34.505.178 bytes, SHA-256 `61ACAAE21F80D3E6A196D9F6C614FE9152D2723BB7EBFEB4EC0148D6E9BD3D9E`, versão 3.1.0/code 3, assinatura v2 com a mesma chave própria fora do repositório; cópia também em `../AnimeCaos-3.1.0.apk` na raiz do projeto). O app tem seis abas (Início, Catálogo, Busca, Mangás, Biblioteca, Ajustes), catálogo online da AniList com busca/filtros/paginação, player nativo ExoPlayer/Media3 com fallback entre fontes, progresso e autoplay, downloads offline com reprodução pelo cache Media3 e autoplay offline, mangás MangaDex com leitor vertical e proxies de imagem no host, Minha Lista, Histórico com retomada e Ajustes. Passaram `tsc --noEmit`, Vitest 26/26 (21 em `App.test.tsx` + 5 em `bridge`), testes unitários Gradle 5/5, `lintRelease` (0 erros, 17 avisos), `assembleRelease`, `apksigner`, `zipalign` e `aapt2`; o Go e o AAR de 20.764.301 bytes não mudaram nesta rodada, e as validações anteriores de `gofmt -l .`, `go vet ./...`, `go test -count=1 ./...` e `gomobile bind` seguem registradas em `docs/TESTING.md`. O APK 3.0.2 foi instalado e usado em aparelho físico conforme relato do usuário de 25/12/2026 (abertura, Home/busca/detalhes, reprodução de vídeo, histórico/progresso e mangás funcionando); o APK 3.1.0 ainda não foi instalado nem exercitado em aparelho/emulador, então as correções desta rodada e os downloads offline estão cobertos por testes de UI/fixtures e compilação/lint, não por uso real. Login real, autoplay/fallback, download/reprodução offline em modo avião, atualização de versão e execução em emulador nesta máquina (sem hipervisor) não foram confirmados. O catálogo é online e limitado pela AniList (5.000 entradas por consulta) e a disponibilidade nos provedores só é verificada ao abrir o título/episódio. Arquivos locais, CBZ/offline de mangá, Diagnose completo e atualizador continuam pendentes. Confira [estado de execução](docs/EXECUTION_STATE.md), [testes](docs/TESTING.md), [paridade](docs/FEATURE_PARITY.md) e [Changelog Android](CHANGELOG.md).

## Base existente no repositório

- O app desktop usa Go 1.26, Wails 2.16, React 19 e TypeScript 5.8. A interface conversa com serviços por bindings do Wails, descritos em [`docs/architecture/FRONTEND.md`](../docs/architecture/FRONTEND.md).
- A interface já tem regras responsivas, mas ainda não foi validada em aparelho Android.
- A reprodução atual pode iniciar MPV como processo externo. A resolução de players dinâmicos usa uma sessão WebDriver própria com Firefox/GeckoDriver e tem um caminho alternativo com `chromedp`; veja `internal/player/` e `internal/providers/` na raiz.
- A estrutura do pacote desktop também pressupõe operações de sistema e distribuição específicas de Windows/Linux.

Esses itens descrevem o desktop atual; não confirmam compatibilidade Android.

## Arquitetura aprovada

Android usa host Kotlin, AAR Go, React/TypeScript e bridge local com origem restrita. O desktop permanece em Wails 2. A arquitetura tem os adaptadores nativos ainda pendentes descritos em [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md).

## Documentação

- [`docs/README.md`](docs/README.md): índice da documentação mobile.
- [`ONESHOT_PROMPT.md`](ONESHOT_PROMPT.md): escopo aprovado, requisitos e gates de conclusão.
- [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md): decisões, composição e pontos de compatibilidade a validar.
- [`docs/FEATURE_PARITY.md`](docs/FEATURE_PARITY.md): matriz desktop/Android.
- [`docs/ROADMAP.md`](docs/ROADMAP.md): etapas e critérios de saída.
- [`docs/TESTING.md`](docs/TESTING.md): comandos e evidências.
- [`docs/EXECUTION_STATE.md`](docs/EXECUTION_STATE.md): continuidade após troca de contexto.
- [`CHANGELOG.md`](CHANGELOG.md): mudanças mobile por marco.

## Estado de implementação

O player Android usa ExoPlayer/Media3 em `PlayerActivity` (decisão diferente do libmpv previsto na Etapa 3); a receita nativa de libmpv/FFmpeg continua sem bibliotecas validadas e não é usada pelo APK 3.1.0. A aba Catálogo consulta o índice online da AniList via `catalog.browse` e reutiliza os detalhes/player; a AniList limita cada consulta a 5.000 entradas (página 166 com 30 itens) e a disponibilidade nos provedores só é verificada ao abrir o título/episódio. Os downloads offline usam registros no SQLite privado (Go), cache `SimpleCache`/`DefaultDownloadIndex` do Media3 e `DownloadService` em primeiro plano (Kotlin), com um download ativo por vez e reprodução pelo cache sem fallback para a rede; detalhes e limites estão em [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md). O release 3.0.2 foi instalado e usado em aparelho físico conforme relato do usuário em 25/12/2026 (abertura, Home/busca/detalhes, reprodução, histórico/progresso e mangás); o 3.1.0 ainda não foi validado em aparelho. Para continuar, faltam instalar a 3.1.0 e confirmar em aparelho download real, reprodução offline/em modo avião, autoplay offline, login real, autoplay, fallback entre fontes, a aba Catálogo, temporadas grandes sob as restrições de serviço em primeiro plano do Android 15/16 e a atualização de versão assinada com o mesmo keystore de `C:\Users\SnyX\.animecaos\android-release\`; guarde essa pasta para conseguir atualizar o app depois. O roteiro está em [`docs/EXECUTION_STATE.md`](docs/EXECUTION_STATE.md).
