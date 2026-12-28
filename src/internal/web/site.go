package web

import (
	_ "embed"
	"net/http"
	"strings"
)

// Os arquivos do site vão embutidos no binário: a imagem final não tem disco para ler em tempo de
// execução.
//
//go:embed site/index.html
var indexPage []byte

//go:embed site/status.html
var statusPage []byte

//go:embed site/hostings.html
var hostingsPage []byte

//go:embed site/style.css
var styleSheet []byte

//go:embed site/theme.js
var themeScript []byte

//go:embed site/data.js
var dataScript []byte

//go:embed site/favicon.svg
var favicon []byte

//go:embed site/papel-amassado.webp
var paperTexture []byte

//go:embed site/fonts/comic-neue-400.woff2
var comicNeueRegular []byte

//go:embed site/fonts/comic-neue-700.woff2
var comicNeueBold []byte

//go:embed site/fonts/OFL.txt
var fontLicense []byte

// As páginas buscam o JSON em /status e /hostings para desenhar os dados.
const siteCSP = "default-src 'none'; style-src 'self'; img-src 'self'; font-src 'self'; script-src 'self'; connect-src 'self'"

// page serve a página inicial, que apresenta o serviço e ensina a hospedá-lo.
func page(w http.ResponseWriter, _ *http.Request) {
	serveHTML(w, indexPage, "public, max-age=300")
}

// wantsHTML separa o navegador (página) da API (JSON). ?format=json força o JSON no navegador.
func wantsHTML(r *http.Request) bool {
	if r.URL.Query().Get("format") == "json" {
		return false
	}
	return strings.Contains(strings.ToLower(r.Header.Get("Accept")), "text/html")
}

func serveHTML(w http.ResponseWriter, body []byte, cacheControl string) {
	w.Header().Set("Content-Security-Policy", siteCSP)
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", cacheControl)
	w.Write(body) // se quem perguntou já foi embora, não há a quem avisar
}

// asset devolve um arquivo embutido com o tipo e o cache comuns ao site.
func asset(contentType string, body []byte) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeAsset(w, contentType, body)
	})
}

func writeAsset(w http.ResponseWriter, contentType string, body []byte) {
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "public, max-age=300")
	w.Write(body) // se quem perguntou já foi embora, não há a quem avisar
}
