# Plano de desenvolvimento Android

As etapas e condições abaixo são gates de saída, não estimativas. A especificação completa está no [OneShotPrompt](../ONESHOT_PROMPT.md); a execução atual está em [EXECUTION_STATE.md](EXECUTION_STATE.md).

| Etapa | Escopo | Saída para avançar |
|---|---|---|
| 0. Baseline e SDD | Git, toolchain, contratos desktop, paridade, baseline | Inventário rastreável e baseline atual registrada |
| 1. Host/bridge/AAR | Kotlin, WebViewAssetLoader, React local, Go AAR, chamada real | APK instalado e bridge/evento/cancelamento observados em Android identificado |
| 2. Core/dados | Composição mobile, driver SQLite, Keystore, bridge completo | Persistência/reconexão/cancelamento validados e regressão desktop verde |
| 3. Mídia nativa | Libmpv + FFmpeg fixados, ABI, páginas de memória, fixture | Reprodução real, seek/áudio e HLS offline no Android |
| 4. Fontes/resolver | Quatro provedores, APIs, WebView de resolução isolada | Testes por fixture e sondagens live individuais com reprodução aprovada |
| 5. Catálogo/UI | Home, pesquisa, detalhes, temporadas, lista, histórico | Fluxos de catálogo operam contra serviços Go e cobrem estado/erro/retry |
| 6. Playback | Sessão, progresso, autoplay, PiP, background, media controls | Jornada busca→reprodução→seek→saída→retomada e regras determinísticas verdes |
| 7. Downloads | Direto, HLS, fila persistente, SAF, interrupção, offline | Arquivos reais reproduzidos sem rede e integridade/falhas cobertas |
| 8. Mangás | MangaDex, capítulos, leitor, progresso, CBZ/offline | Jornada real de leitura, retomada e CBZ offline |
| 9. Contas/Discord | OAuth fixtures, Keystore, sincronização, SDK Rich Presence se disponível | Contratos fixtures verdes; contas reais ficam adiadas; bloqueios SDK explicitados |
| 10. Configuração/manutenção | Configurações, diagnóstico, atualização mobile | Atualização fixture valida hash, certificado, ABI, recusa e dados preservados |
| 11. Regressão e aparelho | APIs, tamanho de página, estabilidade, jornada e amostra live | Evidência datada de cada critério local ou bloqueio individualizado |
| 12. Assinatura/entrega | APK ARM64 assinado, hash, docs, smoke do pacote final | APK final instalado/exercitado, relatórios e pendências exatas entregues |

Uma etapa pode continuar parcialmente em paralelo com tarefas independentes, mas não pode ser rotulada concluída se seu critério não tiver evidência. Os estados distintos estão definidos na matriz e no OneShotPrompt.
