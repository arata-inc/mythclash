package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func mkGame(v string) []byte { return []byte("<title>MythClash</title><script>const VERSION='" + v + "',UPD={};</script>") }
func sum(b []byte) string  { s := sha256.Sum256(b); return hex.EncodeToString(s[:]) }

func serve(t *testing.T, v string, bad bool) *httptest.Server {
	g := mkGame(v)
	sh := sum(g)
	if bad {
		sh = sum([]byte("outro"))
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/version.json", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"version":%q,"file":"jogo.html","sha256":%q,"notes":["Novidade A","Novidade B"]}`, v, sh)
	})
	mux.HandleFunc("/jogo.html", func(w http.ResponseWriter, r *http.Request) { w.Write(g) })
	return httptest.NewServer(mux)
}

func TestCompare(t *testing.T) {
	for _, c := range []struct {
		a, b string
		w    bool
	}{{"3.10", "3.9", true}, {"3.5", "3.4", true}, {"3.4", "3.4", false}, {"3.3", "3.4", false}, {"4.0", "3.9", true}, {"3.4.1", "3.4", true}} {
		if newer(c.a, c.b) != c.w {
			t.Errorf("%s vs %s", c.a, c.b)
		}
	}
}

func TestUpdates(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "jogo.html")
	os.WriteFile(f, mkGame("3.4"), 0o644)

	s := serve(t, "3.5", false)
	defer s.Close()
	r, err := checkUpdate(newClient(), s.URL+"/version.json", f)
	if err != nil || r == nil || r.From != "3.4" || r.To != "3.5" || len(r.Notes) != 2 {
		t.Fatalf("esperava atualizar: %v %v", r, err)
	}
	if b, _ := os.ReadFile(f); gameVersion(b) != "3.5" {
		t.Fatal("ficheiro não foi substituído")
	}
	if r, err := checkUpdate(newClient(), s.URL+"/version.json", f); r != nil || err != nil {
		t.Fatalf("já está atualizado: %v %v", r, err)
	}

	b := serve(t, "3.6", true)
	defer b.Close()
	if r, err := checkUpdate(newClient(), b.URL+"/version.json", f); err == nil || r != nil || !strings.Contains(err.Error(), "assinatura") {
		t.Fatalf("assinatura falsa devia falhar: %v %v", r, err)
	}
	if x, _ := os.ReadFile(f); gameVersion(x) != "3.5" {
		t.Fatal("a versão guardada foi alterada por um ficheiro falso")
	}

	old := serve(t, "3.2", false)
	defer old.Close()
	if r, _ := checkUpdate(newClient(), old.URL+"/version.json", f); r != nil {
		t.Fatal("não deve voltar para versão antiga")
	}
	s.Close()
	if r, err := checkUpdate(newClient(), s.URL+"/version.json", f); r != nil || err == nil {
		t.Fatalf("sem ligação deve dar erro silencioso: %v %v", r, err)
	}
	if _, err := fetchURL("http://exemplo.com/x"); err == nil {
		t.Fatal("http externo devia ser recusado")
	}
}

func fetchURL(u string) ([]byte, error) { return fetch(newClient(), u, 10) }

func TestFirstLine(t *testing.T) {
	if firstLine("# comentário\n\n https://x.y/version.json \n") != "https://x.y/version.json" {
		t.Fatal("firstLine")
	}
	if firstLine("# so comentario\n") != "" {
		t.Fatal("vazio")
	}
}
