package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Manifesto publicado pelo criador (version.json), ao lado do jogo.
type manifest struct {
	Version string   `json:"version"`
	File    string   `json:"file"`
	SHA256  string   `json:"sha256"`
	Notes   []string `json:"notes"`
}

type updateResult struct {
	From, To string
	Notes    []string
}

var versionRe = regexp.MustCompile(`const VERSION='([0-9]+(?:\.[0-9]+)*)'`)

const maxGame = 24 << 20

// gameVersion lê a versão escrita dentro do ficheiro do jogo.
func gameVersion(b []byte) string {
	m := versionRe.FindSubmatch(b)
	if m == nil {
		return ""
	}
	return string(m[1])
}

// newer diz se a versão a é mais recente do que b (3.10 > 3.9).
func newer(a, b string) bool {
	pa, pb := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(pa) || i < len(pb); i++ {
		var x, y int
		if i < len(pa) {
			x, _ = strconv.Atoi(pa[i])
		}
		if i < len(pb) {
			y, _ = strconv.Atoi(pb[i])
		}
		if x != y {
			return x > y
		}
	}
	return false
}

func allowedURL(u *url.URL) bool {
	if u.Scheme == "https" {
		return true
	}
	h := u.Hostname()
	return u.Scheme == "http" && (h == "127.0.0.1" || h == "localhost")
}

func fetch(c *http.Client, u string, limit int64) ([]byte, error) {
	pu, err := url.Parse(u)
	if err != nil || !allowedURL(pu) {
		return nil, errors.New("endereço não permitido (só https)")
	}
	req, _ := http.NewRequest("GET", u, nil)
	req.Header.Set("Cache-Control", "no-cache")
	resp, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("resposta %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > limit {
		return nil, errors.New("ficheiro demasiado grande")
	}
	return b, nil
}

// checkUpdate compara a versão guardada com a publicada; se houver uma
// nova, descarrega-a, confere a assinatura (sha256) e substitui o ficheiro.
// Qualquer falha deixa o jogo como estava.
func checkUpdate(c *http.Client, manifestURL, file string) (*updateResult, error) {
	cur, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	have := gameVersion(cur)
	raw, err := fetch(c, manifestURL, 64<<10)
	if err != nil {
		return nil, err
	}
	var m manifest
	if err := json.Unmarshal(raw, &m); err != nil || m.Version == "" {
		return nil, errors.New("manifesto inválido")
	}
	if have != "" && !newer(m.Version, have) {
		return nil, nil
	}
	base, _ := url.Parse(manifestURL)
	ref, err := url.Parse(m.File)
	if err != nil || m.File == "" {
		return nil, errors.New("manifesto sem ficheiro")
	}
	data, err := fetch(c, base.ResolveReference(ref).String(), maxGame)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(data)
	if !strings.EqualFold(hex.EncodeToString(sum[:]), strings.TrimSpace(m.SHA256)) {
		return nil, errors.New("assinatura do ficheiro não confere")
	}
	if gameVersion(data) != m.Version || !strings.Contains(string(data), "MythClash") {
		return nil, errors.New("o ficheiro não é a versão anunciada")
	}
	tmp := file + ".novo"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return nil, err
	}
	if err := os.Rename(tmp, file); err != nil {
		os.Remove(tmp)
		return nil, err
	}
	return &updateResult{From: have, To: m.Version, Notes: m.Notes}, nil
}

func newClient() *http.Client { return &http.Client{Timeout: 8 * time.Second} }

// updateURL: ficheiro atualizacao.txt ao lado do programa, senão o embutido.
func updateURL(embedded string) string {
	if exe, err := os.Executable(); err == nil {
		if b, err := os.ReadFile(filepath.Join(filepath.Dir(exe), "atualizacao.txt")); err == nil {
			if s := firstLine(string(b)); s != "" {
				return s
			}
		}
	}
	return firstLine(embedded)
}

func firstLine(s string) string {
	for _, l := range strings.Split(s, "\n") {
		l = strings.TrimSpace(strings.TrimPrefix(l, "\xef\xbb\xbf"))
		if l != "" && !strings.HasPrefix(l, "#") {
			return l
		}
	}
	return ""
}
