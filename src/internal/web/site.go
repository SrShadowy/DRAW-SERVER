package web

import (
	_ "embed"
	"net/http"
)

// Os arquivos da página inicial vão embutidos no binário: a imagem final não tem disco para ler
// em tempo de execução.
//
//go:embed site/index.html
var indexPage []byte

//go:embed site/style.css
var styleSheet []byte

//go:embed site/theme.js
var themeScript []byte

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

// page serve a página inicial, que apresenta o serviço e ensina a hospedá-lo.
func page(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'self'; img-src 'self'; font-src 'self'; script-src 'self'")
	w.Header().Set("Referrer-Policy", "no-referrer")
	writeAsset(w, "text/html; charset=utf-8", indexPage)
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
