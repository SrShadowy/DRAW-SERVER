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

func TestStatusAndHostingsHavePagesForBrowsers(t *testing.T) {
	server := startServer(t)
	for _, page := range []struct {
		path  string
		title string
	}{
		{"/status", "Status ao vivo"},
		{"/hostings", "Salas abertas"},
	} {
		request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, server.url+page.path, nil)
		if err != nil {
			t.Fatal(err)
		}
		request.Header.Set("Accept", "text/html,application/xhtml+xml")
		response, err := http.DefaultClient.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(response.Body)
		response.Body.Close()
		if err != nil {
			t.Fatal(err)
		}
		if response.StatusCode != http.StatusOK {
			t.Fatalf("%s respondeu %d", page.path, response.StatusCode)
		}
		if got := response.Header.Get("Content-Type"); got != "text/html; charset=utf-8" {
			t.Errorf("%s: Content-Type %q", page.path, got)
		}
		if csp := response.Header.Get("Content-Security-Policy"); !strings.Contains(csp, "connect-src 'self'") {
			t.Errorf("%s: Content-Security-Policy %q", page.path, csp)
		}
		for _, want := range []string{page.title, "data.js", page.path + "?format=json"} {
			if !strings.Contains(string(body), want) {
				t.Errorf("%s não contém %q", page.path, want)
			}
		}
	}
}

func TestFormatJSONForcesRawAPI(t *testing.T) {
	server := startServer(t)
	for _, path := range []string{"/status", "/hostings"} {
		request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, server.url+path+"?format=json", nil)
		if err != nil {
			t.Fatal(err)
		}
		request.Header.Set("Accept", "text/html")
		response, err := http.DefaultClient.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
		if got := response.Header.Get("Content-Type"); got != "application/json; charset=utf-8" {
			t.Errorf("%s?format=json: Content-Type %q", path, got)
		}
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
		{"/data.js", "text/javascript; charset=utf-8"},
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
