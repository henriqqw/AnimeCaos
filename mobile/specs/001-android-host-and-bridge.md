# SPEC-001 — host Android e bridge local Go/React

**Estado:** host e bridge mínimos implementados; aceite parcial. O emulador API 36 mostra health real, evento assíncrono e SQLite inicializado. Erro/cancelamento pela fronteira Android e aparelho físico seguem pendentes.

## Requisitos

- **MOB-001:** O app inicia uma instância do engine Go fora da thread principal e disponibiliza uma versão do contrato.
- **MOB-002:** O frontend React local invoca apenas métodos allowlisted por envelope versionado `{version,id,method,args}`.
- **MOB-003:** O host devolve resposta correlacionada `{version,id,result}` ou erro estruturado `{version,id,error:{code,message,retryable}}`.
- **MOB-004:** Uma chamada cancelável pode ser cancelada por ID; respostas atrasadas não substituem estado de operação mais novo.
- **MOB-005:** Eventos assíncronos possuem versão e sequência; UI reconectada consulta o estado atual em vez de depender de eventos perdidos.
- **MOB-006:** Apenas o frame principal servido por `WebViewAssetLoader` na origem local pode usar o bridge. Navegações remotas não possuem binding nativo.
- **MOB-007:** JSON é limitado por tamanho e validado antes de chegar ao código de domínio. Erros não contêm tokens, cookies, headers de mídia ou paths internos indevidos.
- **MOB-008:** Rotação/recriação da Activity/WebView não cria uma segunda fila de downloads, player ou banco; o ciclo de vida do engine segue componentes Android persistentes apropriados.
- **MOB-009:** Fechamento explícito encerra operações, listeners e recursos do engine sem bloquear a UI thread.

## Contrato inicial da prova de conceito

O contrato mínimo de diagnóstico deverá ter `system.health` (versão do bridge e disponibilidade do core), `system.capabilities` e `system.echo` somente em build de desenvolvimento/teste. O echo aceita payload pequeno e será retirado ou protegido do produto. O primeiro método de produto deve inicializar e consultar o estado real do núcleo Go, não retornar dados mockados.

Envelope de chamada: `{"version":1,"id":"<id> traço simples","method":"system.health","args":{}}`. Os IDs são opacos, limitados em tamanho e únicos entre operações em andamento. Lista permitida e esquema são definidos no mesmo módulo compartilhado por Go/Kotlin/TypeScript.

## Cenários de teste de aceitação

1. Go unit: método válido, método desconhecido, JSON inválido, versão não suportada, payload acima do limite, ID vazio/duplicado, cancelamento antes/depois da conclusão e erro sem dado sensível.
2. Contract: fixtures JSON são aceitas pelo parser Go e pelo TypeScript e geram campos equivalentes; evento fora de ordem não sobrescreve resposta mais recente.
3. Host: inicialização e chamada real de saúde via AAR; chamada inválida gera erro controlado; cancelamento conclui; evento nativo chega à UI.
4. Segurança de origem: frame local permitido chama o método; iframe externo, navegação HTTP(S) remota e nova janela não conseguem invocar o bridge.
5. Ciclo de vida: destruir/recriar Activity/WebView durante uma chamada não cria outra instância de engine nem perde fila/estado persistido.
6. Aparelho/emulador: registrar ABI, API, versão WebView, viewport/insets e logs filtrados; executar sem rede quando o teste não exigir provedor.

## Critério de aceite

Um APK debug instalado em alvo Android identificado executa chamada real de Go pelo bridge restrito, trata erro e cancelamento e entrega evento, com estado e resultados persistidos conforme o caso. Compilação isolada do AAR ou uma página estática não satisfaz este critério.
