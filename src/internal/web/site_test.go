package web

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func getAsset(t *testing.T, server testServer, path string) (int, http.Header, string) {
	t.Helper()
	response, err := http.Get(server.url + path)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	return response.StatusCode, response.Header, string(body)
}

func TestPageIsServedAtRoot(t *testing.T) {
	server := startServer(t)
	status, header, body := getAsset(t, server, "/")
	if status != http.StatusOK {
		t.Fatalf("respondeu %d", status)
	}
	if got := header.Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Errorf("Content-Type %q", got)
	}
	if csp := header.Get("Content-Security-Policy"); !strings.Contains(csp, "script-src 'self'") {
		t.Errorf("Content-Security-Policy %q", csp)
	}
	for _, want := range []string{
		"draw_server",
		"docker compose up",
		"DRAW_SERVER_SECRET",
		"Considere doar",
		"livepix.gg/srshadowy",
		"buymeacoffee.com/srshadowy",
		"relay de comunicação",
		"não lê, não audita e não salva",
		"abrir outra com o mesmo nome",
		"metadados mínimos",
		"mostra só a contagem total",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("a página não fala em %q", want)
		}
	}
}

func TestPageDoesNotSwallowUnknownPaths(t *testing.T) {
	server := startServer(t)
	if status, _, _ := getAsset(t, server, "/nao-existe"); status != http.StatusNotFound {
		t.Errorf("respondeu %d, esperava 404", status)
	}
}

func TestSiteAssetsAreServed(t *testing.T) {
	server := startServer(t)
	for _, asset := range []struct {
		path        string
		contentType string
	}{
		{"/style.css", "text/css; charset=utf-8"},
		{"/theme.js", "text/javascript; charset=utf-8"},
		{"/favicon.svg", "image/svg+xml"},
		{"/papel-amassado.webp", "image/webp"},
		{"/fonts/comic-neue-400.woff2", "font/woff2"},
		{"/fonts/comic-neue-700.woff2", "font/woff2"},
		{"/fonts/OFL.txt", "text/plain; charset=utf-8"},
	} {
		status, header, body := getAsset(t, server, asset.path)
		if status != http.StatusOK || header.Get("Content-Type") != asset.contentType || body == "" {
			t.Errorf("%s respondeu %d, %q e %d bytes", asset.path, status, header.Get("Content-Type"), len(body))
		}
	}
}
