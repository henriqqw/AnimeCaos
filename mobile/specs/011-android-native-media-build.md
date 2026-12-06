# SPEC-011 — receita nativa Android para mídia

Atualizada em 26/10/2026. Esta especificação abre o gate de mídia da Etapa 3. Nenhuma implementação de player é considerada concluída enquanto as bibliotecas e jornadas reais não forem exercitadas no Android.

## Contexto verificado

- O desktop inicia executáveis externos MPV/FFmpeg/FFprobe; eles não são uma fronteira válida para Android.
- A build upstream de `mpv-android` é separada do Gradle e declara suporte a Linux/macOS, não Windows/WSL. O repositório é referência de integração, não um AAR pronto.
- No checkout upstream examinado em `73a7c69e5f3d9a7e9b3a27e38ca5a8ed702cf866`, os scripts usam NDK r30 e FFmpeg `n9.0.2`, mas a configuração FFmpeg habilita `gpl` e `version3`; outros repositórios são clonados sem commit fixado. Essa receita não atende diretamente à política deste app.
- No FFmpeg `n9.0.2` fixado nesta receita, `configure` inclui `mbedtls` em `EXTERNAL_LIBRARY_VERSION3_LIST`. Com `--enable-version3` e GPL desligado, o próprio `configure` seleciona `LGPL version 3 or later`; sem a flag, ele aborta antes da compilação. A escolha fica explícita no lock e nos avisos: esta build é LGPL-3.0-or-later, sem componentes GPL ou nonfree. Isso implementa o requisito do OneShot de evitar componentes exclusivamente GPL quando compatível; não promete compatibilidade com projetos que aceitem somente LGPL 2.1.
- O source tag candidato de MPV é `v0.41.0` (`41f6a645068483470267271e1d09966ca3b9f413`) e o candidato FFmpeg é `n9.0.2` (`946fcce07b6dcd0331c8cc609192aeff5e1924f8`). São pins de investigação até concluir compatibilidade e inventário de todas as dependências.
- O ambiente atual consegue executar containers: Docker Desktop respondeu a `docker info`; `docker run --rm hello-world` passou. A imagem de build candidata Ubuntu 24.04 tem digest `sha256:68ee22004a9109b44973313b02ff7b1de250f1de0f5ecb628d73f579aaff33ac`.
- Android NDK r29 `29.0.14206865` está no SDK Windows. O container precisará obter e validar a instalação Linux correspondente; o NDK Windows não pode ser presumido executável em Linux.

## Requisitos

- **MEDIA-BUILD-001** — Gerar `libmpv.so` e bibliotecas FFmpeg para `arm64-v8a` e `x86_64`, a partir de fontes, toolchain, imagem e patches imutavelmente fixados.
- **MEDIA-BUILD-002** — O APK não executa binários `mpv`, `ffmpeg` ou `ffprobe` externos. A integração é por bibliotecas compartilhadas e chamadas nativas do host.
- **MEDIA-BUILD-003** — Não habilitar `--enable-gpl`, `--enable-nonfree` ou componentes GPL-only do mpv. A combinação FFmpeg/mbedTLS desta receita usa LGPL-3.0-or-later porque o FFmpeg fixado exige `--enable-version3` para mbedTLS 3. A licença declarada e a rationale ficam na lockfile; cada output ainda deve ser auditado a partir das configurações efetivamente usadas.
- **MEDIA-BUILD-004** — FFmpeg deve incluir os demuxers/protocolos de rede e os muxers necessários para inspeção/remux de HLS, além dos decoders exigidos pelas fixtures. Bibliotecas são compartilhadas para que alterações LGPL possam ser substituídas no pacote conforme aplicável.
- **MEDIA-BUILD-005** — Fixar hashes/commits de todos os componentes transitivos, NDK, ferramentas e patches. Não usar branches `master`, referências `latest` nem baixar streams sem verificar hash.
- **MEDIA-BUILD-006** — Compilar os segmentos ELF para páginas de 16 KB; validar `PT_LOAD` e alinhamento do APK para ambas as ABIs. O aparelho atual de 4 KB não comprova execução em dispositivo 16 KB.
- **MEDIA-BUILD-007** — Scripts de build falham com mensagem identificável em fonte ausente, pin divergente, hash incorreto, licença não permitida, ABI faltante ou alinhamento incompatível.
- **MEDIA-BUILD-008** — A fase de integração produz uma fixture de MP4 tocável, HLS MPEG-TS e HLS fMP4 remuxados para offline; áudio/vídeo, posição, pausa, seek, EOF e cancelamento são observados no Android. Compilar `.so` sem playback não conclui este gate.
- **MEDIA-BUILD-009** — A imagem deve fornecer Meson >=1.11.0 para a fonte Fontconfig 2.18.3 fixada. A versão é instalada de wheel PyPI com URL/SHA-256 registrada e validada no lock; a imagem verifica `meson --version` durante o build.
- **MEDIA-BUILD-010** — Ao copiar checkouts Git do Windows para o staging Linux, a receita normaliza CRLF nos scripts, fontes/configurações e nos metadados/tabelas textuais que ferramentas Autotools/C leem. Inclui `VERSION`, `RELEASE`, `RELEASEVERSION`, `bootstrap`, `Makefile.am`, `ArabicShaping.txt`, `UnicodeData.txt`, `BidiMirroring.txt` e `BidiBrackets.txt`. Testes devem cobrir a normalização dos arquivos que geram cabeçalhos ou são lidos por parsers sensíveis a linhas vazias.
- **MEDIA-BUILD-011** — A saída em falha da configuração Autotools deve preservar diagnóstico de `config.log`, para identificar se um erro de compilador vem do toolchain ou de dados/configuração gerados.

## Plano de validação SDD/TDD

1. Concluir o inventário das dependências e fontes da receita upstream; a lockfile declara LGPL-3.0-or-later para FFmpeg com mbedTLS 3 e conserva GPL/nonfree desativados.
2. Criar testes para validação da lockfile e dos manifests ELF/APK; observar as falhas antes de implementar os verificadores.
3. Implementar container e scripts idempotentes, aplicar apenas patches versionados e reproduzir as duas ABIs.
4. Auditar símbolos, `PT_LOAD`, dependências dinâmicas, opções FFmpeg/mpv e avisos de copyright/licença.
5. Gerar fixtures determinísticas e validar a chamada nativa no host Android, depois áudio/vídeo e HLS offline.
6. Instalar no AVD e, quando disponível, no Moto g06. Registrar arquitetura, codecs, progresso, seek, EOF e captura de sinal de áudio. Só então liberar o gate de player.

## Referências primárias consultadas

- [Build scripts mpv-android](https://github.com/mpv-android/mpv-android/blob/73a7c69e5f3d9a7e9b3a27e38ca5a8ed702cf866/buildscripts/README.md)
- [Configuração FFmpeg do checkout mpv-android auditado](https://github.com/mpv-android/mpv-android/blob/73a7c69e5f3d9a7e9b3a27e38ca5a8ed702cf866/buildscripts/scripts/ffmpeg.sh)
- [Copyright e observações de licença do mpv](https://github.com/mpv-player/mpv/blob/41f6a645068483470267271e1d09966ca3b9f413/Copyright)
- [Licença e considerações legais FFmpeg](https://ffmpeg.org/legal.html)
- [FFmpeg `configure` fixado, lista version3 e seleção de LGPLv3](https://github.com/FFmpeg/FFmpeg/blob/946fcce07b6dcd0331c8cc609192aeff5e1924f8/configure)
- [Compatibilidade Android com páginas de 16 KB](https://developer.android.com/guide/practices/page-sizes)
