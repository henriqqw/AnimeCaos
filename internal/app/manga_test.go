package app

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// O leitor pede a lista de páginas à API do MangaDex e busca cada página pelo
// gateway local. A borda do MangaDex responde com a página HTML do desafio
// anti-bot a pedidos com User-Agent de navegador ou sem User-Agent, então os
// dois pedidos precisam identificar o app.
func TestMangaReaderPagesWorkBehindMangaDexBotChallenge(t *testing.T) {
	var base string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if agent := r.Header.Get("User-Agent"); agent == "" || strings.HasPrefix(agent, "Mozilla/") {
			w.Header().Set("Content-Type", "text/html")
			io.WriteString(w, "<!doctype html><title>MangaDex</title>")
			return
		}
		switch r.URL.Path {
		case "/at-home/server/chapter":
			json.NewEncoder(w).Encode(map[string]any{"baseUrl": base, "chapter": map[string]any{"hash": "hash", "data": []string{"1.jpg"}}})
		case "/data/hash/1.jpg":
			io.WriteString(w, "jpeg-page")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	base = server.URL
	s, err := New(context.Background(), t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	s.manga.Base = server.URL
	s.manga.Gate.Interval = 0

	pages, err := s.Pages("reader", "chapter")
	if err != nil {
		t.Fatal(err)
	}
	response, err := http.Get(pages[0])
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if b, _ := io.ReadAll(response.Body); string(b) != "jpeg-page" {
		t.Fatalf("page = %q, want the image served to the app", b)
	}
}
