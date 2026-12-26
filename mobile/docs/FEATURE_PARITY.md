# Paridade desktop / Android

Situação da 3.4.0 em 26/12/2026. "Emulador" é o AVD Android 15 x86_64; o registro está em [TESTING.md](TESTING.md).

| Área | Android | Verificação |
|---|---|---|
| Início, destaques e continuar assistindo | Igual ao desktop | Emulador |
| Catálogo com filtros | Só no Android | Emulador |
| Busca nas fontes, detalhes, temporadas | Igual | Emulador |
| Minha Lista e histórico | Igual | Testes; listas vazias e histórico no emulador |
| Player, próximo episódio, qualidade, fonte | Media3 no lugar do MPV | Emulador |
| Pular abertura e encerramento | Igual | Emulador (botão); automático só em testes |
| Janela flutuante | Só no Android | Emulador |
| Download de episódios e temporadas | Cache privado, sem pasta escolhida | Emulador, inclusive em modo avião |
| Mangás: descoberta, busca, idiomas, progresso | Igual | Emulador |
| Leitor: rolagem e páginas nos dois sentidos, zoom | Igual | Emulador |
| Download de capítulos | CBZ na área do app | Emulador, inclusive em modo avião |
| Backup, restauração e desfazer | Mesmo arquivo do desktop | Salvar e restaurar no emulador; desfazer em testes |
| AniList, MyAnimeList e Discord | Mesmo fluxo de login | A página de login abre; sem conta real |
| Importar lista | Igual | Testes |
| Temas e tamanho da interface | Igual | Emulador |
| Atualização | Avisa e abre o APK no navegador | "Já está atualizado" no emulador; aviso em testes |

## O que o Android não tem

- **Discord Rich Presence:** depende do IPC do Discord para computador.
- **Abrir arquivos de vídeo ou CBZ escolhidos pelo usuário.**
- **Fontes que exigem um navegador automatizado:** o desktop usa Firefox/GeckoDriver.
- **Escolha da pasta de downloads.**
