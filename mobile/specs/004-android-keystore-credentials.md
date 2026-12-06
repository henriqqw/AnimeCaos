# SPEC-004 — cofre de credenciais Android

**Estado:** broker Go e cofre Android implementados; round-trip instrumentado via AAR/Keystore passou no AVD API 36 em 23/10/2026. `integrations.Accounts` foi composto com o broker no Android em 24/10/2026; autenticação real continua adiada.

## Requisitos observáveis

- **KEY-001:** Access tokens, refresh tokens e secrets não são gravados em SQLite, preferências React, DOM, logs ou eventos públicos da interface.
- **KEY-002:** O processo Go solicita `get`, `set` e `delete` ao host por ID correlacionado; resposta atrasada ou desconhecida não conclui outra chamada.
- **KEY-003:** O host cifra os valores com AES-GCM usando chave AES protegida pelo Android Keystore. O valor salvo não pode ser encontrado como texto UTF-8 no arquivo privado.
- **KEY-004:** Arquivos de credencial ficam em `noBackupFilesDir`, são gravados com `AtomicFile` e nome de arquivo baseado em SHA-256 da chave lógica.
- **KEY-005:** Evento `credentials.request` é privado ao host: `AnimeCaosApplication` o consome, executa a operação de Keystore e não o encaminha aos listeners da WebView.
- **KEY-006:** Chaves vazias, com CR/LF/NUL ou maiores que 256 caracteres são recusadas; valores acima de 48 KiB são recusados antes de persistir.
- **KEY-007:** Ausência de credencial mapeia para `securestore.ErrNotFound`; erro de Keystore/arquivo falha fechado, sem fallback em texto claro.
- **KEY-008:** Ao fechar o broker, operações pendentes são liberadas. Requisição nativa expira após 30 segundos.
- **KEY-009:** O build Android não importa keyring de desktop. `securestore.System` Android retorna `ErrUnavailable`; composição Android precisa injetar o broker.

## Contrato nativo

O pacote `mobile/core/credentials` implementa `securestore.Store`. Uma operação emite `credentials.request` com `{id, operation, key, value?}` e espera `CompleteCredentialRequest(id,value,code)`. Códigos nativos atualmente aceitos: vazio (sucesso) e `not_found`; outros são tratados como falha genérica de armazenamento. Esse método AAR é chamado exclusivamente pelo host Kotlin, nunca pelo dispatcher JS/WebView.

O host usa formato `ACV\x01 || IV(12 bytes) || AES-GCM ciphertext+tag`, nonce novo gerado pelo provider a cada gravação e alias `com.animecaos.mobile.credentials.v1`. A identidade lógica da conta é guardada apenas no nome SHA-256 do arquivo; o conteúdo criptografado não tem JSON nem metadados de conta.

## Testes

- `mobile/core/credentials/broker_test.go`: correlação, operações CRUD, completion incorreto, not-found, limite, timeout e fechamento.
- `mobile/core/engine_test.go`: round-trip do método de cofre pelo canal nativo e verificação de que `credentials.get` não é permitido pelo dispatcher Web.
- `AndroidCredentialVaultTest`: instrumentado no AVD; cifragem no Keystore, leitura, substituição, exclusão, ausência de texto claro e limites.
- `goAarCredentialCallsUseKeystoreWithoutForwardingPrivateEventsToWebListeners`: exercício Go→AAR→Kotlin/Keystore→AAR→Go e inspeção de listeners no processo Android.

## Limites

O broker está conectado ao serviço de contas mobile. O contrato de OAuth, Custom Tabs e retorno ao app está em [SPEC-005](005-mobile-oauth-and-accounts.md). Os testes usam fixtures; nenhuma conta real foi autenticada. Renovação/sincronização em jornadas Android e Rich Presence continuam sem validação.
