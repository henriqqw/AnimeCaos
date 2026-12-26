# OneShotPrompt — Anime Caos Edition Mobile (AnimeCaos para Android)

Este arquivo conserva o escopo aprovado para o desenvolvimento Android. Deve ser lido junto com `mobile/AGENTS.md`, `mobile/docs/README.md` e o estado da execução. A definição de conclusão não pode ser reduzida a uma página de demonstração ou a um build bem-sucedido.

## Missão

Desenvolver e validar uma versão Android autônoma do AnimeCaos com paridade funcional ao desktop atual, usando os mesmos provedores, APIs, regras de identidade, catálogo, biblioteca, histórico, reprodução, downloads, mangás e integrações. Recursos específicos de desktop recebem equivalentes Android documentados. Não inventar capacidades ou resultados que não tenham sido observados.

## Decisões fixadas

- Go mantém regras de negócio e serviços; React/TypeScript reaproveita a interface desktop; Kotlin hospeda o aplicativo Android, com JNI/C/C++ onde bibliotecas nativas exigirem.
- O Go mobile é integrado como AAR por `gomobile bind`. Wails 2 continua no desktop e não entra no runtime Android.
- O celular funciona sem o desktop e consome diretamente os serviços existentes.
- Entrega local principal: APK ARM64 assinado para instalação direta. Não publicar em release pública ou Play Store nesta execução.
- Login real AniList, MyAnimeList e Discord fica para validação posterior pelo usuário. Implementar e testar fluxos com fixtures, sem autenticar ou alterar contas pessoais.
- Implementação, configuração, documentação, testes e scripts Android ficam em `mobile/`. Refatorações compartilhadas na raiz são permitidas com regressão desktop.
- A execução está autorizada a instalar ferramentas, preparar emuladores, compilar AAR e bibliotecas, gerar APKs de desenvolvimento e release, instalar/atualizar APKs do projeto no aparelho autorizado, usar ADB/scrcpy/Orca e realizar validação automatizada e visual. Preservar os dados e os aplicativos existentes no aparelho.

## Arquitetura exigida

Use `mobile/{core,frontend,android,native,specs,docs,scripts,tests,artifacts}`. O módulo Go deve estar no namespace `github.com/henriqqw/animecaos/mobile` e declarar explicitamente o módulo raiz local, para reutilizar os pacotes internos permitidos pelo Go sem uma segunda implementação de domínio.

Introduza portas para player/eventos, inspeção e HLS, resolução JavaScript, cofre, links/OAuth, arquivos SAF, notificações/background, presença Discord e atualização. Desktop conserva adaptadores existentes; Android recebe composição própria. O AAR não deve carregar Wails, D-Bus, Win32, bandeja ou pressupostos de executáveis no PATH.

O frontend empacotado deve ser servido por `WebViewAssetLoader` em origem HTTPS local controlada pelo app. Um bridge JSON versionado usa allowlist de métodos, IDs de operação, cancelamento, erros estruturados e eventos. Restringir chamadas ao frame principal e à origem local; páginas de provedores nunca recebem acesso ao bridge. Executar Go e I/O fora da UI thread. Restaurar estado após reconectar a WebView.

Integração de mídia: libmpv embutida como engine principal e FFmpeg/libavformat/libavcodec para inspeção e remux HLS. Construir bibliotecas a partir de fontes fixadas, com hashes, configuração, patches, licenças e validação de páginas de memória. Não iniciar `mpv`, `ffmpeg` ou `ffprobe` como processos Android. Controlar áudio em segundo plano por MediaSession e serviço Android adequado.

Preservar SQLite, SQL, esquema e transações. Configurar `database/sql` por driver: desktop mantém o seu; Android usa `mattn/go-sqlite3` com NDK. Armazenar dados no sandbox privado, cache separável, downloads próprios e SAF para escolher destino/importar/exportar. Tokens usam cofre cifrado com chave Android Keystore; nunca passam para React, logs ou SQLite em texto.

Resolver páginas com JavaScript por WebView Android dedicada e isolada, sem bridge, pop-ups, arquivos locais ou navegação indevida. Manter filtros de hosts/candidatos, cookies/headers apenas durante a sessão, timeout/cancelamento e resultados parciais aceitos. Retirar Selenium/Firefox/GeckoDriver e chromedp somente da composição Android; manter as fontes AnimeFire, AnimesOnlineCC, SushiAnimes e Otakulogia.

## SDD e TDD por funcionalidade

1. Identificar requisitos e critérios observáveis em uma especificação.
2. Definir interfaces, estados, erros e fluxos.
3. Escrever primeiro testes que expressem os requisitos e observar uma falha de comportamento, não uma falta de ferramenta.
4. Implementar a menor solução completa e repetir testes até passarem.
5. Refatorar com testes verdes; testar contrato Go/TypeScript/Kotlin.
6. Validar integração no emulador/aparelho, atualizar matriz e registrar evidências.
7. Atualizar documentação na mesma alteração.

Aplicar SOLID e clean code por composição, fronteiras explícitas e interfaces pequenas; evitar abstrações sem consumidor. Não esconder falhas ampliando timeouts ou removendo assertions.

## Etapas e saídas obrigatórias

0. Registrar estado Git, preservar mudanças locais, trabalhar a partir da branch `android-mobile` (até 05/12/2026 era a `codex/android-mobile`; veja `CONTRIBUTING.md` na raiz), ler docs/código, inventariar todos os métodos/telas/configurações e executar baseline desktop. Saída: matriz rastreável, baseline e especificações das fronteiras.
1. Fixar toolchain Go, Node/lockfile, JDK 21, SDK/target 36, minSdk 26, NDK r29, Gradle/AGP/Kotlin/AndroidX compatíveis, ABIs ARM64 e x86_64, IDs `com.animecaos.mobile` e `.debug`; criar scripts reproduzíveis. Criar host, AAR e UI mínima com chamada Go real, inicialização, erro, cancelamento e evento; instalar no aparelho identificado. Saída: app real comunicando com Go no Android.
2. Separar composição Go, SQLite Android, migrações/config/cache/biblioteca/histórico, Keystore, bridge/eventos e capacidades. Testar transações, reinício, cache, erro de cofre, cancelamento/resposta tardia, reconexão e isolamento de origem. Saída: serviços persistentes e regressão desktop verde.
3. Construir libmpv e FFmpeg de fontes fixadas para ARM64/x86_64, inspecionar alinhamento de páginas nativas e testar vídeo/áudio/seek/pausa/EOF/HLS direto e offline, incluindo rotação e recriação de Surface. Saída: reprodução e remux reais no Android.
4. Adaptar os quatro provedores e APIs atuais. Implementar resolver JavaScript isolado em WebView Android e fixtures para iframe, redirects, anúncios, timeout/cancelamento e mídia ausente; sondar live por fonte sem confundir indisponibilidade externa com regressão. Saída: estado live individual e reprodução validada por fonte, sem alegar que “sem crash” comprova mídia.
5. Reusar a interface React existente: splash, home, prateleiras, fallback AniList→MAL público→cache, busca, agrupamento, detalhes, temporadas/episódios, Minha Lista e histórico. Preservar identidade canônica, ID de episódio, temporadas desconhecidas, selo E1 e não persistir URL/header temporário. Adaptar toque, Back, teclado, áreas seguras e acessibilidade. Saída: fluxos principais com serviços reais.
6. Player integrado: online/local, posição, áudio/legendas, anterior/seguinte, autoplay, progresso, fallback antes de progresso, PiP, mídia em background, áudio interrompido e player externo Android. Assistido só em EOF natural ou ≥80% de duração conhecida; não reduzir progresso remoto. Saída: jornada busca→episódio→reprodução→seek→saída→retomada e testes determinísticos.
7. Download direto e HLS, lote, fila Go única, progresso, cancelamento, retomada segura, SAF, staging/publicação atômica, metadados e offline. Testar concorrência, falta de espaço, encerramento e integridade. Saída: downloads diretos/HLS reais reproduzidos sem rede.
8. Paridade MangaDex: descoberta, busca, capítulos/idioma/grupo/créditos, leitor contínuo/paginado RTL/LTR, progresso, retry/reatribuição, CBZ e leitura offline. Saída: jornada real de leitura/retomada/CBZ offline.
9. AniList, MAL e Discord com fixtures, fluxos OAuth específicos, navegador externo, callback/erro/recusa/timeout, Keystore e sync idempotente; contas reais não são usadas. Rich Presence Android usa Discord Social SDK oficial apenas se acesso/configuração forem comprovados; caso contrário registrar bloqueio, sem handler vazio. Não incluir Client Secret no APK e manter pendência MAL explícita. Saída: fixtures aprovadas e checklist para validação futura pelo usuário.
10. Configurações, diagnóstico, links, manutenção e equivalentes Android. Atualizador mobile separado por tags `mobile-v*`, ABI, versionCode, hash, pacote/certificado, PackageInstaller, cancelamento e dados preservados. Testar com fixtures sem publicar release.
11. Regressão em Go/TS/Kotlin, bridge/AAR/WebView/libs, API mínima, API 36 e ambiente 16 KB; testes instrumentados e jornadas no aparelho. Registrar evidência de rede, áudio/vídeo e duração. Cobrir cold/warm start, rotação, offline, rede lenta, interrupções, processos, permissões, concorrência e estabilidade prolongada. Saída: todos requisitos locais testados ou pendências externas individualizadas.
12. Documentar arquitetura, código, contratos, fluxos, provedores, mídia, segurança, dados, desenvolvimento, testes/evidências, paridade, revisão, distribuição/atualização e changelog. Produzir APK ARM64 assinado, SHA-256, fingerprint pública, commit/versão, relatórios, dependências/licenças, instruções e checklist de contas. Instalar e fazer smoke do artefato final assinado. Saída: entrega local reproduzível e pendências exatas.

## Validação e verdade dos resultados

Manter separados: não implementado; implementado; fixture; aparelho; serviço real; bloqueio externo; validação real adiada; equivalente Android documentado. Registrar comando, data, ambiente, duração, resultado e artefato. `go test ./...`, `go test -race ./...` quando suportado, `cd frontend; npm exec -- tsc --noEmit; npm test -- --run`, testes Kotlin, lint, instrumentação, contratos, inspeção nativa e jornadas aplicáveis. Não gerar pacote ou instalador sem autorização: esta execução já contém autorização explícita para builds, instalação e testes locais. Não publicar release pública.

Não afirmar 100% sem evidência de cada critério. Se houver bloqueio externo, registrar requisito, evidência, trabalho já validado, ação externa e módulos independentes que continuam. Manter `mobile/docs/EXECUTION_STATE.md` com etapa, conclusões, falhas, decisões, comandos recentes e próxima ação concreta; atualizá-lo em cada marco e antes de mudar de contexto.
