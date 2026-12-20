// MythClash: guarda o jogo no computador, atualiza-o sozinho e abre-o numa janela própria.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	_ "embed"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

//go:embed jogo.html
var gameHTML []byte

//go:embed atualizacao.txt
var embeddedURL string

func say(msg string, icon uintptr) {
	text, _ := syscall.UTF16PtrFromString(msg)
	title, _ := syscall.UTF16PtrFromString("MythClash")
	syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(text)), uintptr(unsafe.Pointer(title)), icon)
}

func main() {
	base, err := os.UserCacheDir() // %LOCALAPPDATA%
	if err != nil {
		base = os.TempDir()
	}
	dir := filepath.Join(base, "MythClash")
	file := filepath.Join(dir, "jogo.html")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		say("Não foi possível guardar o jogo: "+err.Error(), 0x30)
		return
	}
	// o jogo guardado é trocado pelo do programa quando este tem uma versão mais recente
	// ou a mesma versão com conteúdo diferente (correções); nunca por um mais antigo
	if cur, rerr := os.ReadFile(file); rerr != nil || (!newer(gameVersion(cur), gameVersion(gameHTML)) && !bytes.Equal(cur, gameHTML)) {
		if err := os.WriteFile(file, gameHTML, 0o644); err != nil {
			say("Não foi possível guardar o jogo: "+err.Error(), 0x30)
			return
		}
	}
	if u := updateURL(embeddedURL); u != "" {
		if r, err := checkUpdate(newClient(), u, file); err == nil && r != nil {
			msg := "MythClash foi atualizado.\n\nVersão " + r.To
			if r.From != "" {
				msg += " (antes: " + r.From + ")"
			}
			if len(r.Notes) > 0 {
				msg += "\n\nNovidades:\n- " + strings.Join(r.Notes, "\n- ")
			}
			say(msg, 0x40)
		}
	}
	// a marca da versão no endereço faz o Edge/Chrome abrir sempre o jogo novo,
	// em vez de reaproveitar uma janela antiga com a versão anterior
	mark := ""
	if cur, err := os.ReadFile(file); err == nil {
		sum := sha256.Sum256(cur)
		mark = hex.EncodeToString(sum[:6])
	}
	address := (&url.URL{Scheme: "file", Path: "/" + filepath.ToSlash(file), RawQuery: "v=" + mark}).String()
	for _, root := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles"), os.Getenv("LOCALAPPDATA")} {
		for _, rel := range []string{`Microsoft\Edge\Application\msedge.exe`, `Google\Chrome\Application\chrome.exe`} {
			browser := filepath.Join(root, rel)
			if _, err := os.Stat(browser); root != "" && err == nil {
				if exec.Command(browser, "--app="+address, "--start-maximized").Start() == nil {
					return
				}
			}
		}
	}
	// sem Edge nem Chrome: abre no navegador predefinido
	if err := exec.Command("rundll32", "url.dll,FileProtocolHandler", file).Start(); err != nil {
		say("Não foi possível abrir o jogo. Instale o Microsoft Edge ou o Google Chrome.", 0x30)
	}
}
