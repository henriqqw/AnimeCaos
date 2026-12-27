# AnimeCaos Go — preparação de release

O aplicativo usa Go, Wails 2, React e TypeScript. Os pacotes gerados por
`go run ./cmd/package` incluem MPV, FFmpeg/FFprobe, Firefox, GeckoDriver, DLLs
de runtime do MPV no Windows, ícones, documentação, avisos e manifesto SHA-256.
O build não inclui o código Python legado, yt-dlp ou ambientes Python.

## Execução

- Windows: o instalador e o ZIP portátil levam MPV, FFmpeg/FFprobe e
  Firefox/GeckoDriver em `bin/`; não exigem Firefox, MPV ou o navegador Edge
  instalados. A interface usa o Microsoft Edge WebView2 Runtime do sistema
  (Evergreen), que vem no Windows 11, está na grande maioria das máquinas com
  Windows 10 e é atualizado pela Microsoft. Quando ele falta, o instalador roda
  o bootstrapper da Microsoft em modo silencioso e, como o setup não pede
  elevação, o runtime é instalado para o usuário atual. O ZIP portátil, ou o app
  depois de um setup que não conseguiu instalar o runtime, pergunta antes de
  abrir a janela e baixa o mesmo bootstrapper. Nos dois casos é preciso internet
  uma vez. Até a v3.1.x o pacote levava o WebView2 Fixed Version 155.0.4283.62
  em `bin/webview2` (672 MB instalados, cerca de 308 MB no ZIP). O setup apaga
  essa pasta de instalações antigas, a manutenção do app apaga a que sobrar, e o
  app não a usa mais.
- Linux x86_64: o alvo definido para release é AppImage criado em Ubuntu 24.04
  LTS. O pacote inclui Firefox, GeckoDriver, MPV e FFmpeg/FFprobe e suas
  bibliotecas de execução; GTK/WebKitGTK e bibliotecas selecionadas também são
  incorporados pelo pipeline. O Linux ainda depende do kernel, do servidor
  gráfico e da compatibilidade glibc definida pelo AppImage. Flatpak não é
  distribuído.
- Terminal: `animecaos-cli doctor`, `search --query naruto`, `interactive`,
  `interactive --continue`. Use `details --id ID` para obter IDs dos episódios.

Dados: `%APPDATA%/AnimeCaos` no Windows e `~/.local/state/AnimeCaos` no Linux.
Os JSON antigos são preservados, copiados para `legacy-backup` e importados
uma vez em `state.db`. Use `ANIMECAOS_DATA_DIR` para uma instalação isolada.

## Build sem Python

Requer a versão do Go declarada em `go.mod` e Node.js/npm compatíveis com Vite/TypeScript travados no lockfile. No Windows, o empacotador executa a CLI Wails na mesma versão fixada em `go.mod`; isso gera os recursos PE de ícone, manifesto e versão antes de montar o ZIP e o instalador. O `go run` baixa a CLI se necessário. Na raiz:

```
go run ./cmd/package -version 3.0.4
```

Sem `-skip-ui`, o empacotador executa `npm ci` e `npm run build` antes de compilar o executável. `main.go` incorpora `frontend/dist` no app, incluindo a tela e as imagens da splash; portanto, o pacote padrão apresenta a splash ao abrir. `-skip-ui` reutiliza o diretório compilado existente e só deve ser usado quando ele já contém a versão desejada da interface.

O empacotador remove stages antigos da mesma plataforma antes de criar o novo
e substitui o ZIP/instalador ou AppImage de mesmo nome e versão. Entradas
anteriores desses nomes são removidas do manifesto SHA-256. Arquivos de outras
versões continuam preservados.

Antes do build, o pipeline baixa Firefox 157.0.1 e GeckoDriver 0.37.1 dos
fornecedores oficiais, valida hashes ou assinaturas digitais e instala os
runtimes em `bin/`. MPV, FFmpeg e FFprobe também são obtidos nas versões
fixadas da pipeline. O empacotador falha se qualquer runtime estiver ausente;
não usa PATH para preencher pacotes incompletos. `release-manifest.json`
registra o hash de cada arquivo distribuído. O stage não leva runtime WebView2:
`cmd/package` recusa qualquer `msedgewebview2.exe` ou arquivo em `bin/webview2/`,
e compila o executável Windows com `-webview2 download`, a estratégia do Wails
que baixa o bootstrapper quando o runtime falta.

Só o instalador leva o bootstrapper Evergreen do WebView2.
`download-webview2-bootstrapper.ps1` o baixa do link permanente da Microsoft
(`https://go.microsoft.com/fwlink/p/?LinkId=2124703`, o mesmo que o Wails usa)
para `bin/MicrosoftEdgeWebview2Setup.exe`. A Microsoft troca o arquivo por trás
do link, então não há hash a fixar: o script exige assinatura Authenticode
válida de `CN=Microsoft Corporation` e produto "Microsoft Edge…", e registra
versão e SHA-256 no log e no resumo do job. O `windows.iss` não compila sem o
arquivo, o embute sem instalá-lo e o extrai para a pasta temporária do setup só
quando o valor `pv` do runtime falta nas chaves por máquina e por usuário que a
Microsoft documenta.

No AppImage, o Firefox e o GeckoDriver são copiados com os bytes originais. O
`linuxdeploy` altera RPATH de executáveis durante a coleta; por isso o script
restaura os dois runtimes depois dessa etapa e gera a imagem final diretamente
com o `appimagetool` incluído na ferramenta. `verify-appimage.sh` abre o
AppImage, extrai e testa os próprios executáveis distribuídos e valida uma
atualização com preservação do banco. O workflow resolve o stage para caminho
absoluto antes de executar testes Go: `go test` muda o diretório de trabalho
para o diretório do pacote, portanto caminhos relativos ao repositório não
identificam corretamente os runtimes no stage.

O WebKitGTK de distribuição ignora `WEBKIT_EXEC_PATH` e inicia
`WebKitWebProcess`, `WebKitNetworkProcess` e `WebKitGPUProcess` a partir de um
diretório gravado na biblioteca (`/usr/lib/x86_64-linux-gnu/webkit2gtk-4.1` no
Ubuntu). Depois que o `linuxdeploy` copia `libwebkit2gtk-4.1.so.0`, o script
troca somente o prefixo `/usr` dessa string por `././`, sem mudar o tamanho do
arquivo, e falha se a troca não ocorrer. O hook do AppRun muda o diretório de
trabalho para `$APPDIR/usr` durante toda a sessão, e o caminho relativo resolve
para os auxiliares do próprio AppImage. Até a v3.0.6-rc3, essa troca rodava
antes da cópia da biblioteca e não tinha efeito: o app usava os auxiliares do
sistema e encerrava na abertura quando eles não existiam.

O AppImage inclui as bibliotecas do GStreamer exigidas pelo WebKitGTK, mas
nenhum plugin. O `libgstreamer` incluído se localiza por `dladdr()` e procura
plugins apenas em `$APPDIR/usr/lib/gstreamer-1.0`, sem consultar os do sistema.
Por isso o WebView do AppImage não reproduz áudio nem vídeo, e `canPlayType`
responde vazio. A interface não depende de mídia no WebView: episódios abrem no
MPV e a splash usa a pose estática da mascote. `verify-appimage.sh` exige um
`WebKitWebProcess` ativo, executado de dentro do AppImage, 14 s após a abertura.

## Dependências de terceiros

- Wails: https://github.com/wailsapp/wails (MIT).
- React: https://github.com/facebook/react (MIT).
- MPV: https://mpv.io/ e https://github.com/mpv-player/mpv (GPL/LGPL conforme build).
- FFmpeg: https://ffmpeg.org/ (GPL/LGPL conforme build). O build Windows usado
  nos testes veio de https://www.gyan.dev/ffmpeg/builds/, indicado pelo projeto
  FFmpeg. FFmpeg/FFprobe 9.0.2 essentials; SHA-256 do ZIP original:
  `60f467265b1e312373dbcd92200c2618a74850f98d3d078e94296bb3fa2047ba`.
- Microsoft Edge WebView2: o app usa o runtime Evergreen do sistema. O
  instalador Windows leva o bootstrapper Evergreen da Microsoft e só o executa
  quando o runtime falta; origem e verificação ficam em
  [`licenses/SOURCE-OFFERS.md`](../licenses/SOURCE-OFFERS.md). Até a v3.1.x o
  pacote levava o Fixed Version 155.0.4283.62 x64.
- Firefox 157.0.1 e GeckoDriver 0.37.1, com hashes e termos MPL em
  [`licenses/SOURCE-OFFERS.md`](../licenses/SOURCE-OFFERS.md).

O estágio exige `THIRD-PARTY-NOTICES.md` e `licenses/`. O pipeline recolhe
avisos de dependências Go/npm, metadados/licenças dos pacotes MPV/FFmpeg e a
configuração/hash de cada binário. A saída AppImage também carrega avisos dos
pacotes Debian que fornecem as bibliotecas empacotadas. As fontes e proveniência
de mídia estão em [`licenses/SOURCE-OFFERS.md`](../licenses/SOURCE-OFFERS.md).

## CI, assinatura e publicação

- `.github/workflows/ci.yml` roda em toda PR e em push para `main`, `dev` e
  `android-mobile`: `go test ./...`, `go test -race ./...` no Linux,
  TypeScript e Vitest em runners Windows e Ubuntu 24.04.
- `.github/workflows/release.yml` só inicia em uma tag `v*`, repete as
  validações, gera portátil/instalador Windows e AppImage, executa os smoke
  tests de instalação/update e publica checksums assinados com Sigstore.
  As tags saem da `main`, depois do merge da PR `dev → main`
  ([CONTRIBUTING](../CONTRIBUTING.md#releases-do-desktop)). Tags com `-rc`,
  `-beta` ou `-alpha` viram pré-release no GitHub. As notas começam pelo
  arquivo `docs/release-notes/<tag>.md` (uma tag `-rc` usa o da versão base),
  seguem com a lista gerada pelo GitHub desde a última release final e
  terminam com os avisos fixos de atualização e assinatura. Releases finais
  são publicadas com `--latest`.
- O APK Android não sai desse workflow: `mobile/` só existe na `android-mobile`,
  e a tag `v*` aponta para a `main`. A partir da v3.4.0, o APK de mesma versão é
  gerado localmente na `android-mobile`, assinado com a chave oficial (fora do
  repositório) e anexado à release depois da publicação, com um arquivo
  `.apk.sha256` próprio. `SHA256SUMS` e a assinatura Sigstore cobrem só os
  pacotes desktop. O atualizador do desktop escolhe o arquivo pelo nome e ignora
  o APK.
- `download-browser-runtime.ps1` e `download-browser-runtime-linux.sh` fixam
  versão e hash de Firefox e GeckoDriver e, antes do download, conferem o
  digest do GeckoDriver na API do GitHub. No workflow, essa consulta leva o
  `GITHUB_TOKEN` do job. Anônima, ela dividia com outros runners a cota de 60
  pedidos por hora do IP, e um 403 dessa cota derrubou o job Linux da primeira
  execução da tag `v3.0.6`.
- Com os secrets `WINDOWS_CERTIFICATE_PFX_BASE64` e
  `WINDOWS_CERTIFICATE_PASSWORD`, o workflow assina EXE e instalador com
  Authenticode e verifica as assinaturas. Sem os dois secrets, publica os
  pacotes Windows sem Authenticode e registra essa condição nas notas e num
  arquivo da release. A assinatura Sigstore de `SHA256SUMS` continua ativa;
  ela não substitui o certificado Authenticode nem elimina o aviso de editor
  desconhecido do Windows.
- A versão da tag deve coincidir com `wails.json` e com o `-version` do pacote.
  Sem `-version`, `cmd/package` e `build-appimage.sh` usam o
  `info.productVersion` do `wails.json` (3.4.4); o teste
  `TestVersionDefaultsMatchWailsJSON` exige que `update.Version`,
  `frontend/package.json` e o padrão do `windows.iss` acompanhem esse valor.
  O atualizador verifica a release no começo
  da splash, usa um limite de 8 s para a consulta, baixa o pacote com limite de
  30 min, confere `SHA256SUMS` e aplica ZIP Windows/AppImage antes de liberar a
  interface. O fluxo não vale para `wails dev` ou Flatpak. Com a janela
  fechada pelo X, o app fica na bandeja do Windows; reabrir pelo atalho ou
  pela bandeja repete a checagem, no máximo uma vez por hora quando a anterior
  não achou versão nova. Dois minutos depois de abrir, o app apaga a instalação
  anterior que a troca deixou ao lado da pasta, o pacote baixado e as cópias do
  helper.
- A release histórica `v2.0.0` para Windows tem um atualizador Python que
  consulta a mesma API e escolhe o ZIP Windows. Na primeira versão 3.x, ela
  detecta a versão nova e pede confirmação para copiar o ZIP. Depois da
  migração, as próximas versões 3.x são aplicadas automaticamente. O atualizador
  legado não valida SHA-256; releases precisam ser servidas pela API oficial do
  GitHub via HTTPS. A linha Go/Wails valida SHA-256 antes de substituir os
  arquivos. A antiga edição Flatpak não sabe instalar o AppImage e exige
  migração manual para esse formato.

## Release v3.0.0 publicada — 21/10/2026

A release [v3.0.0](https://github.com/henriqqw/AnimeCaos/releases/tag/v3.0.0)
foi publicada pelo workflow
[39538571500](https://github.com/henriqqw/AnimeCaos/actions/runs/39538571500),
com os testes Windows e Ubuntu, o smoke do AppImage e a jornada Windows de
instalação, update, reinício, desinstalação e preservação do banco aprovados.
O workflow criou `SHA256SUMS` e a assinatura Sigstore keyless; o manifesto e
seu bundle estão anexados à release. O endpoint `/releases/latest` retorna
`v3.0.0`, que passa a ser a versão consultada pelo atualizador.

Os três arquivos de distribuição e seus hashes publicados são:

| Arquivo | Tamanho | SHA-256 |
|---|---:|---|
| `AnimeCaos-3.0.0-windows-amd64.zip` | 669.956.620 bytes | `ffe5763dc1ff627b69dd5953741db1f19f2c2100547ccda64723ed38823a4f0b` |
| `AnimeCaos-3.0.0-windows-setup.exe` | 489.729.270 bytes | `0ff74ab5b19b6698a52b813a5121975af31d48a01e25cb3fbf613e50224a15dc` |
| `AnimeCaos-3.0.0-x86_64.AppImage` | 342.960.632 bytes | `a73c2ed323eaf1c0cd0396c0e16ed1054cb8973a92053ea545540e0ca42450da` |

Os hashes do manifesto correspondem aos digests SHA-256 dos três assets no
GitHub. A publicação também contém `SHA256SUMS.sigstore.json` e
`WINDOWS-AUTHENTICODE-STATUS.txt`. Sem os secrets de certificado, o ZIP e o
instalador Windows não têm Authenticode; o Windows pode exibir aviso de editor
desconhecido. A assinatura Sigstore comprova a origem/integridade do manifesto,
mas não substitui Authenticode.

O smoke da release foi executado em runners GitHub, não em VMs limpas. Naquela
execução, a checagem e a aplicação do update foram exercitadas com os pacotes
da própria versão `3.0.0`. A atualização real de `3.0.0` para `3.0.1` ainda
não foi observada ponta a ponta. O fluxo de primeira conexão MAL também
permanece sem validação com conta real.

## Release v3.0.1 publicada — 21/10/2026

A [release v3.0.1](https://github.com/henriqqw/AnimeCaos/releases/tag/v3.0.1)
foi publicada pelo
[workflow `39681768142`](https://github.com/henriqqw/AnimeCaos/actions/runs/39681768142)
às 22:05 UTC. Os testes Windows/Ubuntu, o smoke do AppImage e a jornada
Windows de instalação, atualização, reinício, desinstalação e preservação do
banco passaram. Naquela publicação, `/releases/latest` passou a apontar para
`v3.0.1`.

| Arquivo | Tamanho | SHA-256 |
|---|---:|---|
| `AnimeCaos-3.0.1-windows-amd64.zip` | 669.959.943 bytes | `8538edfef6a990e02c7de4851689924e49a639f0005a1a29cccd1823c37fe844` |
| `AnimeCaos-3.0.1-windows-setup.exe` | 489.733.176 bytes | `8641e6ec7cb00d5ab5f0b73094a7e6337051273b7750959097941209d067d677` |
| `AnimeCaos-3.0.1-x86_64.AppImage` | 342.968.824 bytes | `1ee00afb2347c27f101e5f3fce9342673b6b99e48c03706710a40ef989752f70` |

`SHA256SUMS` e `SHA256SUMS.sigstore.json` foram publicados. Os binários
Windows não têm Authenticode; essa condição está nas notas da release e em
`WINDOWS-AUTHENTICODE-STATUS.txt`. Os hashes foram conferidos com o manifesto
baixado e os digests dos assets da API do GitHub.

O smoke de atualização aplica o pacote da própria release numa instalação
descartável. A atualização de uma instalação real `v3.0.0` para `v3.0.1` e a
visibilidade gráfica da janela MPV numa sessão interativa empacotada ainda
precisam de validação manual.

## Release v3.0.2 publicada — 21/10/2026

A [release v3.0.2](https://github.com/henriqqw/AnimeCaos/releases/tag/v3.0.2)
foi publicada pelo [workflow `39685413215`](https://github.com/henriqqw/AnimeCaos/actions/runs/39685413215)
às 22:35 UTC. A pipeline concluiu os testes Windows/Ubuntu, smoke do AppImage,
instalação/update/reinício/desinstalação Windows, preservação do banco,
checksums SHA-256 e assinatura Sigstore. `/releases/latest` aponta para
`v3.0.2`.

| Arquivo | Tamanho | SHA-256 |
|---|---:|---|
| `AnimeCaos-3.0.2-windows-amd64.zip` | 669.960.399 bytes | `8a3e948378343501d2a6f3cf23cfdbd402d6e63c827c34f19f7c949b1482bc48` |
| `AnimeCaos-3.0.2-windows-setup.exe` | 489.772.650 bytes | `82196f34be01004d2d630fdba92d84f83672eb78afae32214bdbc29f9f724ad2` |
| `AnimeCaos-3.0.2-x86_64.AppImage` | 342.968.824 bytes | `9f66f1f99525f2197e440c2add1ce2911d56ea9f18d86dcae1d652caaa382b0e` |

Os binários Windows continuam sem Authenticode; `SHA256SUMS` tem assinatura
Sigstore. O helper antigo da v3.0.1 é o que realiza o primeiro relançamento,
por isso quem ficou com a janela oculta deve encerrar o grupo AnimeCaos e
instalar o setup v3.0.2 manualmente. O smoke de update usa a própria versão
numa instalação descartável e não substitui essa validação real N→N+1.

## Release v3.0.3 publicada — 21/10/2026

A [release v3.0.3](https://github.com/henriqqw/AnimeCaos/releases/tag/v3.0.3)
foi publicada pelo [workflow `39689059968`](https://github.com/henriqqw/AnimeCaos/actions/runs/39689059968)
às 23:03 UTC. Os testes Windows/Ubuntu, o smoke AppImage, a instalação/update/
reinício/desinstalação Windows, a preservação do banco, a assinatura Sigstore e
a publicação passaram. `/releases/latest` aponta para `v3.0.3`.

| Arquivo | Tamanho | SHA-256 |
|---|---:|---|
| `AnimeCaos-3.0.3-windows-amd64.zip` | 669.961.338 bytes | `251644bd8ff488b645b68ea70b32d07a52b8eeb3574f6f8ff0e515332c7fc5f0` |
| `AnimeCaos-3.0.3-windows-setup.exe` | 489.817.595 bytes | `4279ffd6c54e4b99aecc554dc570e421aebce31c8002de030f472468df5aa8ef` |
| `AnimeCaos-3.0.3-x86_64.AppImage` | 342.964.728 bytes | `3989275697541679bd1c4e7c40c53fde7c76bbfc877c5f834b01b6d73acd8c8f` |

Instalações até a `v3.0.2` precisam rodar o [setup Windows v3.0.3](https://github.com/henriqqw/AnimeCaos/releases/download/v3.0.3/AnimeCaos-3.0.3-windows-setup.exe)
uma vez, pois o helper antigo não contém a correção para substituir a pasta
da instalação. O setup preserva os dados do usuário em `%APPDATA%`. Depois
dessa instalação, o auto-update passa a usar o helper corrigido.

Na instalação local `D:\AnimeCaosApp`, o manifesto e o registro do Windows
continuaram em `3.0.0` depois que a splash mostrou 100% e “iniciando”. A
migração pelo setup real segue pendente; essa evidência confirma que o progresso
da splash, sozinho, não comprova que a instalação foi aplicada.

Os hashes acima vieram de `SHA256SUMS`, baixado da release, e foram conferidos
contra os digests SHA-256 informados pela API do GitHub. O arquivo
`SHA256SUMS.sigstore.json` assina o manifesto. Os executáveis Windows continuam
sem Authenticode.

## Release v3.0.4 publicada — 21/10/2026

A [release v3.0.4](https://github.com/henriqqw/AnimeCaos/releases/tag/v3.0.4)
foi publicada pelo [workflow `39693016202`](https://github.com/henriqqw/AnimeCaos/actions/runs/39693016202)
às 23:36 UTC. Testes Windows/Ubuntu, smoke AppImage, instalação/update/
reinício/desinstalação Windows, preservação do banco, assinatura Sigstore e
publicação passaram. `/releases/latest` aponta para `v3.0.4`.

| Arquivo | Tamanho | SHA-256 |
|---|---:|---|
| `AnimeCaos-3.0.4-windows-amd64.zip` | 669.962.141 bytes | `059b436d5652639cfea325cdb41443e350a40acd485bde109eb6e301f69e9812` |
| `AnimeCaos-3.0.4-windows-setup.exe` | 489.708.620 bytes | `014cad5b0ed7c3ad6add11835e02137571dfe35e0ecdc7982576772aa5eec43e` |
| `AnimeCaos-3.0.4-x86_64.AppImage` | 342.972.920 bytes | `bf51130911e813695ac0fda1750655c76d3fa70105539d94d5120f8c49936e80` |

As instalações Windows até a `v3.0.4` precisam executar o setup da v3.0.5
manualmente uma vez. A investigação da instalação local mostrou que a v3.0.4
baixava e validava o ZIP, mas o helper falhava ao renomear a pasta ainda em uso.
O log não identificou o processo responsável; o WebView2 empacotado é o
candidato mais provável, pois o smoke Windows encerra esse runtime antes da
troca. O helper da v3.0.5 aguarda processos dentro da instalação e encerra
apenas o WebView2 fixo empacotado. Os executáveis Windows continuam sem
Authenticode; `WINDOWS-AUTHENTICODE-STATUS.txt` registra isso, e `SHA256SUMS`
tem assinatura Sigstore.

Os hashes acima foram lidos do `SHA256SUMS` baixado da release e conferidos
contra os digests SHA-256 dos assets informados pela API do GitHub.

## Correção do auto-update Windows — v3.0.5

O helper agora espera processos que ainda executam arquivos da instalação. Se
o runtime WebView2 empacotado continuar aberto três segundos após a saída do
AnimeCaos, o helper encerra apenas os processos `msedgewebview2.exe` dentro de
`bin/webview2` e aguarda o restante da instalação liberar a pasta. Se ainda
houver bloqueio, `updater-error.log` registra nome e PID dos processos
detectados executando a partir da instalação. Testes Windows cobrem a espera de
um processo filho e o encerramento do WebView2 empacotado.

Como o helper antigo não contém essa correção, a migração para a v3.0.5 exige
uma execução manual do [setup Windows](https://github.com/henriqqw/AnimeCaos/releases/download/v3.0.5/AnimeCaos-3.0.5-windows-setup.exe).
A release foi publicada em 21/10/2026 às 21:37 (horário de Brasília) pelo
[workflow `39699014182`](https://github.com/henriqqw/AnimeCaos/actions/runs/39699014182).
Os testes dos dois sistemas, os smokes Windows/AppImage, a assinatura Sigstore
e a publicação passaram. O endpoint `/releases/latest` aponta para `v3.0.5`.

| Arquivo | Tamanho | SHA-256 |
|---|---:|---|
| `AnimeCaos-3.0.5-windows-amd64.zip` | 669.971.759 bytes | `68133988e204719e3c3a2459ae0aa5f2ebbf86bac8a5ead9e7aa831fd3bfaaeb` |
| `AnimeCaos-3.0.5-windows-setup.exe` | 489.709.126 bytes | `26f58fbe2c356d0a3eab870a4f1de984769c9479f26c7455243db36277475cb7` |
| `AnimeCaos-3.0.5-x86_64.AppImage` | 342.972.920 bytes | `028bbb0336868eb02e13dc28ba9e4cf9dc559f931aee2a3b19d1e2384fa5c995` |

Os hashes de `SHA256SUMS` conferem com os digests SHA-256 dos três assets
informados pela API do GitHub. O manifesto de checksums também tem assinatura
Sigstore. O smoke Windows instala e atualiza uma cópia descartável e encerra o
WebView2 antes da troca; ele não simula uma migração real de `v3.0.3` para
`v3.0.5` com processos residuais. Os testes unitários Windows cobrem a espera
por um processo filho no diretório instalado e o encerramento do WebView2
empacotado.

## Release v3.0.6 publicada — 06/12/2026

A [v3.0.6](https://github.com/henriqqw/AnimeCaos/releases/tag/v3.0.6) foi
publicada em 06/12/2026 às 01:17 (horário de Brasília) pela segunda tentativa
do [workflow `47605523915`](https://github.com/henriqqw/AnimeCaos/actions/runs/47605523915).
Na primeira, o job Linux recebeu 403 da API do GitHub ao conferir o digest do
GeckoDriver ([CODE_REVIEW](CODE_REVIEW.md)), e a publicação não rodou.
`gh run rerun --failed` repetiu o job Linux e a publicação no commit da tag,
`8ec881d`, o mesmo que a `v3.0.6-rc5` tinha ensaiado. Os testes dos dois
sistemas, os smokes Windows/AppImage, a assinatura Sigstore e a publicação
passaram. O endpoint `/releases/latest` aponta para `v3.0.6`.

| Arquivo | Tamanho | SHA-256 |
|---|---:|---|
| `AnimeCaos-3.0.6-windows-amd64.zip` | 670.022.122 bytes | `6dc3199e86c641dfbf45caecf192091eafc4b35d0c396a638cdd53582ea72bcc` |
| `AnimeCaos-3.0.6-windows-setup.exe` | 489.801.987 bytes | `548477b5cd91bfc69d40ee6ad9736753dfca39081364689503c771538cd6f5a7` |
| `AnimeCaos-3.0.6-x86_64.AppImage` | 342.989.304 bytes | `93a7d78f227e878adc69bc76ba10a40f7d4d41201e52666c7594ab197c8a7725` |

Os hashes de `SHA256SUMS` conferem com os digests SHA-256 dos três pacotes
informados pela API do GitHub, e o manifesto tem assinatura Sigstore. Os
pacotes Windows continuam sem Authenticode, como registra
`WINDOWS-AUTHENTICODE-STATUS.txt`. Instalações v3.0.5 e v3.0.6-rc recebem a
versão pelo atualizador; instalações Windows até a v3.0.4 precisam executar o
setup uma vez, como dizem as notas da release.

## Release v3.4.4 publicada — 27/12/2026

A [v3.4.4](https://github.com/henriqqw/AnimeCaos/releases/tag/v3.4.4) foi publicada em 27/12/2026 às 17:00
(horário de Brasília) pelo [workflow `52161832197`](https://github.com/henriqqw/AnimeCaos/actions/runs/52161832197).
A tag aponta para `f96ae0e`, o merge da PR #79 na `main`. O workflow não mudou desde a
v3.4.3, por isso não houve ensaio. O endpoint `/releases/latest` aponta para `v3.4.4`.

| Arquivo | Tamanho | SHA-256 |
|---|---:|---|
| `AnimeCaos-3.4.4-windows-amd64.zip` | 291.927.999 bytes | `9880108ce31a2a26442aeedc5b32456efe66f1fd2ba53494082445a9592ec204` |
| `AnimeCaos-3.4.4-windows-setup.exe` | 209.290.681 bytes | `1086f5fe5e524dd097ff3e73c11ec394fd2b21782fbb0d7c69404e88ed6f1f89` |
| `AnimeCaos-3.4.4-x86_64.AppImage` | 286.493.176 bytes | `9816cb7cd52437c67fb1fc7c0a1497d7638387aa103a6d4f3a6187981422ddbe` |
| `AnimeCaos-3.4.4-android.apk` | 35.882.038 bytes | `52d23ef57411fcc1c647b2590b2fd13827c87f00441f60e19b932b0352b8eed8` |

Os hashes de `SHA256SUMS` conferem com os digests da API do GitHub. O APK foi compilado e
assinado localmente a partir da `android-mobile` (PR #81), com o mesmo certificado da v3.4.3.
Num emulador Android 15, ele foi instalado por cima da v3.4.3 e abriu. Os pacotes Windows
continuam sem Authenticode.

## Release v3.4.3 publicada — 26/12/2026

A [v3.4.3](https://github.com/henriqqw/AnimeCaos/releases/tag/v3.4.3) foi publicada em 26/12/2026 às 18:54
(horário de Brasília) pelo [workflow `52012767491`](https://github.com/henriqqw/AnimeCaos/actions/runs/52012767491).
A tag aponta para `070ac38`, o merge da PR #75 na `main`. O workflow não mudou desde a
v3.4.1, por isso não houve ensaio. O endpoint `/releases/latest` aponta para `v3.4.3`.

| Arquivo | Tamanho | SHA-256 |
|---|---:|---|
| `AnimeCaos-3.4.3-windows-amd64.zip` | 291.927.640 bytes | `61f978a690a0a0e1df544b1d55f627b46520a4f8111823e508ed3a78a4476bbb` |
| `AnimeCaos-3.4.3-windows-setup.exe` | 209.296.418 bytes | `08c28bf4af1e3630a8fcf471a2e32dd63da1af213128b5cdd0fb0266f11974fb` |
| `AnimeCaos-3.4.3-x86_64.AppImage` | 286.484.984 bytes | `9df8c88a9b829de6be26c5ad9821aad8bf9ce197d2f04b739aec38dd2b04ccc3` |
| `AnimeCaos-3.4.3-android.apk` | 35.882.038 bytes | `4c2cf4514adb9c31b226c4eee26fff84910deb2533209d84836af19b506f8983` |

Os hashes de `SHA256SUMS` conferem com os digests da API do GitHub. O APK foi compilado e
assinado localmente a partir da `android-mobile` (PR #76), com o mesmo certificado da v3.4.1.
Num emulador Android 15, ele foi instalado por cima da v3.4.1 e abriu. Os pacotes Windows
continuam sem Authenticode.

## Release v3.4.1 publicada — 26/12/2026

A [v3.4.1](https://github.com/henriqqw/AnimeCaos/releases/tag/v3.4.1) foi publicada em 26/12/2026 às 16:33
(horário de Brasília) pelo [workflow `51996269990`](https://github.com/henriqqw/AnimeCaos/actions/runs/51996269990).
A tag aponta para `412c8c2`, o merge da PR #66 na `main`. O workflow não mudou desde a
v3.4.0, por isso não houve ensaio. O endpoint `/releases/latest` aponta para `v3.4.1`.

| Arquivo | Tamanho | SHA-256 |
|---|---:|---|
| `AnimeCaos-3.4.1-windows-amd64.zip` | 291.913.105 bytes | `794bf5609d27baa1c1fb1c0355220b811ec85c8591ed54cb24935b2d3c975f6e` |
| `AnimeCaos-3.4.1-windows-setup.exe` | 209.285.176 bytes | `a6f08ccdcc276d1dc6d5e2f7e88ca7429e45fdd75206c9f3e4aa5513e13357d1` |
| `AnimeCaos-3.4.1-x86_64.AppImage` | 286.476.792 bytes | `937ea5470087e296d164808419d462e14ee7ddc2f7d56e7b6155f481545919b1` |
| `AnimeCaos-3.4.1-android.apk` | 35.882.038 bytes | `d01b797448fcec234bef0c315c10a17c9e009b2a784697ff2b1149d949570ee4` |

Os hashes de `SHA256SUMS` conferem com os digests da API do GitHub. O APK foi compilado e
assinado localmente a partir da `android-mobile` (PR #67), com o mesmo certificado da v3.4.0.
Num emulador Android 15, ele foi instalado por cima da v3.4.0 publicada e abriu. Os pacotes
Windows continuam sem Authenticode.

## Release v3.4.0 publicada — 26/12/2026

A [v3.4.0](https://github.com/henriqqw/AnimeCaos/releases/tag/v3.4.0) foi publicada em 26/12/2026 às 03:30
(horário de Brasília) pelo [workflow `51908015117`](https://github.com/henriqqw/AnimeCaos/actions/runs/51908015117).
A tag aponta para `49fbccc`, o merge da PR #61 na `main`. O workflow não mudou desde a
v3.3.0, por isso não houve ensaio. O endpoint `/releases/latest` aponta para `v3.4.0`.

| Arquivo | Tamanho | SHA-256 |
|---|---:|---|
| `AnimeCaos-3.4.0-windows-amd64.zip` | 291.905.463 bytes | `7b7f5949f067c112cc6ecb574f03ee1161b2e433535e4462dd88a291fbbc11d1` |
| `AnimeCaos-3.4.0-windows-setup.exe` | 209.278.618 bytes | `f5957590a358e5153c37ed3bcdfd5e20c71ff749a5dbe6424fee8657dbedc097` |
| `AnimeCaos-3.4.0-x86_64.AppImage` | 286.464.504 bytes | `bdeb2973cf5be106ef64aaecff98aeb899125ff58a7960c96a2aca7147645040` |
| `AnimeCaos-3.4.0-android.apk` | 35.812.890 bytes | `76944dbd997b9e5cc9cd7ec0a3b027e798bda3b4f50719a418cac3d8d83e05c1` |

Os hashes de `SHA256SUMS` conferem com os digests da API do GitHub, e o manifesto tem
assinatura Sigstore. O APK não entra nesse manifesto: foi compilado e assinado
localmente a partir da `android-mobile` (PR #60) e anexado depois, com o próprio `.sha256`. O certificado
tem SHA-256 `861055b3c74ae168065d1c6207597467424f1ac22ea27083409e4bd4ed12f209`. Os pacotes
Windows continuam sem Authenticode.

## Release v3.3.0 publicada — 15/12/2026

A [v3.3.0](https://github.com/henriqqw/AnimeCaos/releases/tag/v3.3.0) foi publicada em 15/12/2026 às 03:12
(horário de Brasília) pelo [workflow `49475584156`](https://github.com/henriqqw/AnimeCaos/actions/runs/49475584156).
A tag aponta para `d9da531`, o merge da PR #54 na `main`. Como o DES-16 mudou o
empacotamento e os scripts de verificação, a tag `v3.3.0-rc1`, no mesmo commit, ensaiou
o pipeline antes ([workflow `49473858332`](https://github.com/henriqqw/AnimeCaos/actions/runs/49473858332),
os cinco jobs passaram e a pré-release saiu com os seis arquivos). O endpoint
`/releases/latest` aponta para `v3.3.0`.

| Arquivo | Tamanho | SHA-256 |
|---|---:|---|
| `AnimeCaos-3.3.0-windows-amd64.zip` | 291.764.737 bytes | `f2b28bdd4539ae5f69ea310e97f07f93f0975b479c513ada5d5a473cee14b94a` |
| `AnimeCaos-3.3.0-windows-setup.exe` | 209.125.704 bytes | `eaca720014016946b5b6be925fb6eacfd1664c7a17254d15f63b0e025a040304` |
| `AnimeCaos-3.3.0-x86_64.AppImage` | 286.321.144 bytes | `c727f6ce30353ec4c4ff9d2d1e094c9c0fcdfb796405d2f570b9944583b3deae` |

Os hashes de `SHA256SUMS` conferem com os digests SHA-256 dos três pacotes
informados pela API do GitHub, e o manifesto tem assinatura Sigstore. Os
pacotes Windows continuam sem Authenticode. Sem o WebView2 fixo, o ZIP ficou
com 48% do tamanho da v3.2.0 e o instalador, com 48%. Instalações v3.0.5 a v3.2.0
recebem a versão pelo atualizador, ainda pelo helper da versão instalada.

## Release v3.2.0 publicada — 07/12/2026

A [v3.2.0](https://github.com/henriqqw/AnimeCaos/releases/tag/v3.2.0) foi publicada em 07/12/2026 às 13:48
(horário de Brasília) pelo [workflow `47867387378`](https://github.com/henriqqw/AnimeCaos/actions/runs/47867387378).
A tag aponta para `3fdaa7b`, o merge da PR #45 na `main`. O workflow de release
não mudou desde a v3.1.1, então não houve ensaio `-rc`; os scripts de verificação
compararam o `state.db` com a gravação nova da versão vista, feita só na primeira abertura.
O endpoint `/releases/latest` aponta para `v3.2.0`.

| Arquivo | Tamanho | SHA-256 |
|---|---:|---|
| `AnimeCaos-3.2.0-windows-amd64.zip` | 612.481.668 bytes | `bc547c7fdc4ac9332534b82b71a9e64e15e61128be81b3bfb012b0524e802be4` |
| `AnimeCaos-3.2.0-windows-setup.exe` | 435.996.045 bytes | `271f208aa50521335f8a13dd058382912297a5ce7895eca8a82f83b13157c489` |
| `AnimeCaos-3.2.0-x86_64.AppImage` | 286.243.320 bytes | `2d68c5685b6459ddc0e22570f55aade9e680fb040ae1cac7cf304836549e2aa3` |

Os hashes de `SHA256SUMS` conferem com os digests SHA-256 dos três pacotes
informados pela API do GitHub, e o manifesto tem assinatura Sigstore. Os
pacotes Windows continuam sem Authenticode. Instalações v3.0.5 a v3.1.1 recebem
a versão pelo atualizador.

## Release v3.1.1 publicada — 07/12/2026

A [v3.1.1](https://github.com/henriqqw/AnimeCaos/releases/tag/v3.1.1) foi publicada em 07/12/2026 às 08:52
(horário de Brasília) pelo [workflow `47811827547`](https://github.com/henriqqw/AnimeCaos/actions/runs/47811827547).
A tag aponta para `f8ec6ba`, o merge da PR #38 na `main`, o mesmo commit
que a `v3.1.1-rc1` ensaiou no [workflow `47809194801`](https://github.com/henriqqw/AnimeCaos/actions/runs/47809194801).
O ensaio era obrigatório porque o workflow mudou: o teste de fumaça do Firefox
empacotado ganhou prazo de um minuto (PR #33), e os jobs Windows e Linux passaram
a baixar um HLS gerado pela fila e pelo gateway com o FFmpeg empacotado (PR #34). No ensaio, o teste de download passou no Windows (FFmpeg 9.0.2) em 0,89 s e no Linux (FFmpeg 6.1.1) em 0,70 s; na publicação, em 0,94 s e 0,59 s. O teste de fumaça do Firefox levou 10,4 s e 6,4 s no Windows e 2,7 s e 2,4 s no Linux, com um minuto de prazo, e os cinco jobs passaram na primeira tentativa nas duas execuções.
O endpoint `/releases/latest` aponta para `v3.1.1`.

| Arquivo | Tamanho | SHA-256 |
|---|---:|---|
| `AnimeCaos-3.1.1-windows-amd64.zip` | 612.459.793 bytes | `43d4f0f642d9cf32d42e56b10df92a3f5ccd9714114258006d474dbe889b4948` |
| `AnimeCaos-3.1.1-windows-setup.exe` | 435.945.109 bytes | `d3c43fabea19dec57217e980d3fe4be42311d56e0636a1c4b9bc6f3e7ae24ee3` |
| `AnimeCaos-3.1.1-x86_64.AppImage` | 286.231.032 bytes | `32b399371c571689106875e2d5b7172ec8656d03f7f3fe072307f31d27abd7cc` |

Os hashes de `SHA256SUMS` conferem com os digests SHA-256 dos três pacotes
informados pela API do GitHub, e o manifesto tem assinatura Sigstore. Os
pacotes Windows continuam sem Authenticode. Instalações v3.0.5 a v3.1.0 recebem
a versão pelo atualizador.

## Release v3.1.0 publicada — 06/12/2026

A [v3.1.0](https://github.com/henriqqw/AnimeCaos/releases/tag/v3.1.0) foi publicada em 06/12/2026 às 04:38
(horário de Brasília) pela segunda tentativa do [workflow `47621661271`](https://github.com/henriqqw/AnimeCaos/actions/runs/47621661271).
A tag aponta para `7f81694`, o merge da PR #28 na `main`, o mesmo commit
que a `v3.1.0-rc2` ensaiou. A `v3.1.0-rc1`, no commit anterior (`e73e6bb`),
também tinha passado; a correção do catálogo de mangás (PR #27) entrou
depois dela e pediu o segundo ensaio. Foi a primeira publicação com a
consulta do digest do GeckoDriver autenticada pelo `GITHUB_TOKEN` do job
(PR #13). O endpoint `/releases/latest` aponta para `v3.1.0`. No segundo
ensaio e na publicação, o job Windows só passou na repetição: na primeira
tentativa de cada um, o Firefox empacotado estourou o prazo de 12 s do smoke
test ([Testes](TESTING.md), [Revisão técnica](CODE_REVIEW.md)).

| Arquivo | Tamanho | SHA-256 |
|---|---:|---|
| `AnimeCaos-3.1.0-windows-amd64.zip` | 612.445.748 bytes | `59267d2adffc1d9b470d02a5763295781154927d7e0a2950d7291570530999db` |
| `AnimeCaos-3.1.0-windows-setup.exe` | 435.964.615 bytes | `52aea79dfcb18aeac2b3906c3f32dc5379cdca0856144f5e544e05ae64c43eb5` |
| `AnimeCaos-3.1.0-x86_64.AppImage` | 286.210.552 bytes | `05b3b3dce848e0ecadb0409e8161359d016c4c6a2900bd5e8a8b1490ca268efb` |

Os hashes de `SHA256SUMS` conferem com os digests SHA-256 dos três pacotes
informados pela API do GitHub, e o manifesto tem assinatura Sigstore. Os
pacotes Windows continuam sem Authenticode, como registra
`WINDOWS-AUTHENTICODE-STATUS.txt`. Cada pacote ficou 51 a 55 MB menor que
o da v3.0.6, perto dos 58 MB que o executável perdeu com os assets (PR #18).
O resto do tamanho é WebView2 fixo, Firefox, MPV e ffmpeg, os itens da fase 2
em `docs/specs/performance.md`. Instalações v3.0.5 e v3.0.6 recebem a versão
pelo atualizador.

## Validação manual ainda exigida

O script Windows instala o setup sobre uma pasta com `bin/webview2` de versão
antiga, que precisa sumir, e confere que o WebView2 Runtime existe depois do
setup. Em cada abertura, exige que o processo WebView2 filho do app venha do
runtime do sistema, fora do pacote. Também testa a troca da pasta pelo helper
com o WebView2 do sistema ainda fechando, o reinício, a desinstalação (que
preserva dados e runtime), o portátil sem runtime WebView2, GeckoDriver/Firefox
empacotados, MPV e banco de dados. Se o runner já tiver o runtime, o
bootstrapper do setup não roda; o log do job diz qual dos casos aconteceu.

Uma VM limpa sem WebView2 ainda é necessária para ver o bootstrapper do setup e
o diálogo do Wails instalando o runtime de fato, e o comportamento sem internet
nesses dois caminhos. Em uma futura versão, validar atualização de N para N+1,
recuperação depois de download corrompido e dados antigos reais em cópia
descartável.

O alvo Linux da release é Ubuntu 24.04 LTS x86_64. O AppImage passou no runner
24.04; deve ser repetido numa instalação limpa de Ubuntu 24.04. Compatibilidade
com outras distribuições ainda não é declarada.

## Contas

MyAnimeList usa o Client ID interno da aplicação e PKCE, sem pedir credenciais de desenvolvedor ao usuário nem embutir Client Secret no pacote. Desde 05/12/2026, o cliente usado é do tipo `other` (público, PKCE `plain`, sem segredo). O cliente anterior, do tipo `web`, continua cadastrado porque as versões publicadas usam o ID dele.
Antes de outra release, resolva a validação do login real. Callback cadastrado:
`http://localhost:9743/`.
AniList usa o fluxo implícito para cliente público. A autorização não envia
`redirect_uri`; o Redirect URL cadastrado no cliente AniList é
`http://localhost:9742`. O app Discord `1578955469748183052` precisa do Redirect
`http://127.0.0.1:9744/`, de Public Client habilitado, do nome `AnimeCaos` e da
arte Rich Presence `logo`. Tokens ficam no cofre de credenciais do
sistema operacional; as instalações antigas migram os valores do SQLite para
esse cofre na primeira execução.

## Validação disponível

```
go test ./...
go test -race ./internal/...
cd frontend
npm ci
npm test
npm run build
```

Testes externos são opt-in: `ANIMECAOS_LIVE=1` para as fontes e MangaDex,
`ANIMECAOS_BROWSER_TEST=1` para iframe JavaScript em Firefox/GeckoDriver,
`ANIMECAOS_PLAYER_TEST=1` para decodificação/seek MPV com mídia gerada pelo
FFmpeg e `ANIMECAOS_DOWNLOAD_TEST=1` para um download HLS pela fila e pelo
gateway com o FFmpeg empacotado. Nos testes do pacote, os caminhos apontam
para os runtimes dentro do stage; o usuário final não precisa de versões
previamente instaladas no PATH.
