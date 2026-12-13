# MythClash

Jogo de luta 2D no navegador, com lendas, torre, chefes, modo Natal, contas, amigos e partida online.
Versão atual: ver `version.json`.

## Jogar
- **Navegador:** ative o GitHub Pages (Settings > Pages > Deploy from a branch > `main` / `(root)`) e abra `https://SEU-USUARIO.github.io/NOME-DO-REPOSITORIO/`.
- **Windows:** em *Actions > Gerar programa Windows > Run workflow*, descarregue o artefacto `MythClash-Windows`.
- **Android:** em *Actions > Gerar APK > Run workflow*, descarregue o artefacto `MythClash-APK` (APK de teste).
- **iPhone/iPad:** abra o endereço do GitHub Pages no Safari e use *Partilhar > Adicionar ao ecrã principal*.

## Estrutura
| Caminho | O que é |
|---|---|
| `index.html` | O jogo inteiro num só ficheiro (HTML, CSS e JavaScript). É este que se edita. |
| `jogo.html`, `version.json` | Cópia do jogo e manifesto que o programa de Windows usa para se atualizar sozinho. |
| `windows-app/` | Programa de Windows em Go (abre o jogo e atualiza-o). |
| `android/` | Projeto Android (WebView). |
| `.github/workflows/` | Compilam o `.exe` e o `.apk` no GitHub. |

## Atualizar o jogo
1. Edite `index.html` e copie-o também para `jogo.html`.
2. Atualize `version.json` (versão, `sha256` do `jogo.html` e notas). A ferramenta `Publicar-Atualizacao.html` gera este ficheiro.
3. Em `windows-app/atualizacao.txt`, ponha o endereço do `version.json` publicado, por exemplo `https://SEU-USUARIO.github.io/NOME-DO-REPOSITORIO/version.json`.

## Segurança
- A **chave privada do criador** nunca deve entrar neste repositório (`Painel-do-Criador.html` e `keys.json` estão no `.gitignore`). O jogo só leva a chave **pública**, que valida títulos, permissões e castigos.
- As contas e o progresso ficam no navegador de cada pessoa. O online usa PeerJS, sem servidor próprio.
- A verificação de imagens de perfil corre no aparelho (NSFWJS) e não é infalível.
