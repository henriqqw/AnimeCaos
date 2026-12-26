# AnimeCaos para Android

Esta pasta tem o app Android do AnimeCaos. Ela só existe na branch `android-mobile`, que é a `dev` mais `mobile/`. O fluxo de branches está em [`CONTRIBUTING.md`](../CONTRIBUTING.md).

A versão Android foi iniciada por [@Deathfindyou](https://github.com/Deathfindyou) (PR #56).

## Partes

| Pasta | Conteúdo |
|---|---|
| `frontend/` | Interface React/TypeScript |
| `android/` | Host Kotlin, player e downloads com Media3 |
| `core/` | Core Go do app, empacotado em AAR; usa `internal/` da raiz |
| `scripts/` | Conferência do ambiente, AAR e build de debug |
| `native/` | Receita de libmpv/FFmpeg, sem uso no app, e licenças do AAR |
| `specs/` | Especificações das primeiras etapas |

Mudança em `internal/` ou em outro arquivo compartilhado entra primeiro na `dev`.

## Compilar

São necessários Go, Node.js, JDK 21, Android SDK 36 e NDK. No PowerShell, a partir da raiz:

```powershell
mobile/scripts/check-environment.ps1
mobile/scripts/build-debug.ps1
```

O APK de release usa `gradlew :app:assembleRelease` com a chave indicada em `ANIMECAOS_KEYSTORE_PROPERTIES`, um arquivo fora do repositório.

## Documentação

- [Arquitetura](docs/ARCHITECTURE.md)
- [Mapa do código](docs/CODE_MAP.md)
- [Paridade com o desktop](docs/FEATURE_PARITY.md)
- [Testes e evidências](docs/TESTING.md)
- [Riscos e correções](docs/CODE_REVIEW.md)
- [Mudanças](CHANGELOG.md)

A fonte Inter é empacotada pela dependência `@fontsource-variable/inter`, sob a SIL Open Font License 1.1.
