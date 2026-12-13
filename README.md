# MythClash

Jogo de luta 2D no navegador, com lendas, torre, chefes, modo Natal, contas, amigos e partida online.
Versão atual: ver `version.json`.

## Jogar
- **Telemóvel (e navegador):** ative o GitHub Pages (Settings > Pages > Deploy from a branch > `main` / `(root)`) e abra `https://SEU-USUARIO.github.io/NOME-DO-REPOSITORIO/`.
- **Windows:** em *Actions > Gerar programa Windows > Run workflow*, descarregue o artefacto `MythClash-Windows`.
- **Android:** em *Actions > Gerar APK > Run workflow*, descarregue o artefacto `MythClash-APK` (APK de teste).
- **iPhone/iPad:** abra o endereço do GitHub Pages no Safari e use *Partilhar > Adicionar ao ecrã principal*. No **Android**, o Chrome oferece *Instalar app*.

## Estrutura
| Caminho | O que é |
|---|---|
| `jogo.html` | O jogo inteiro num só ficheiro (HTML, CSS e JavaScript). **É este que se edita.** |
| `index.html`, `manifest.webmanifest`, `sw.js`, `icon-*.png` | A versão para telemóvel (app instalável/PWA): o mesmo jogo com o cabeçalho de app. É o que o GitHub Pages serve. |
| `version.json` | Manifesto que o programa de Windows usa para se atualizar sozinho (aponta para o `jogo.html`). |
| `windows-app/` | Programa de Windows em Go (abre o jogo e atualiza-o). |
| `android/` | Projeto Android (WebView). |
| `.github/workflows/` | Compilam o `.exe` e o `.apk` no GitHub. |

## Atualizar o jogo
1. Edite `jogo.html`. Para a versão de telemóvel, `index.html` é o `jogo.html` com o cabeçalho de app à frente (veja o início do `index.html`) e a linha do `sw.js` no fim.
2. Atualize `version.json` (versão, `sha256` do `jogo.html` e notas). A ferramenta `Publicar-Atualizacao.html` gera este ficheiro.
3. Em `windows-app/atualizacao.txt`, ponha o endereço do `version.json` publicado, por exemplo `https://SEU-USUARIO.github.io/NOME-DO-REPOSITORIO/version.json`.

## Segurança
- A **chave privada do criador** nunca deve entrar neste repositório (`Painel-do-Criador.html` e `keys.json` estão no `.gitignore`). O jogo só leva a chave **pública**, que valida títulos, permissões e castigos.
- As contas e o progresso ficam no navegador de cada pessoa. O online usa PeerJS, sem servidor próprio.
- A verificação de imagens de perfil corre no aparelho (NSFWJS) e não é infalível.
