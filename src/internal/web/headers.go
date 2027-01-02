package web

import (
	"net/http"
	"strings"
)

// Um mês: protege quem volta, sem prender por um ano quem hospeda e desiste do HTTPS. O navegador
// ignora este cabeçalho quando a página veio por HTTP comum.
const strictTransport = "max-age=2592000"

func withSecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := w.Header()
		header.Set("Strict-Transport-Security", strictTransport)
		header.Set("X-Content-Type-Options", "nosniff")
		header.Set("X-Frame-Options", "DENY") // navegador antigo; os novos leem o frame-ancestors
		next.ServeHTTP(w, r)
	})
}

// fromInsecurePage reconhece uma página aberta por HTTP falando com um servidor que está em HTTPS:
// alguém no meio do caminho pode tê-la trocado. O DRAW não manda Origin, e sem intermediário com
// HTTPS, como no PC, nada muda.
func fromInsecurePage(r *http.Request) bool {
	origin := strings.ToLower(r.Header.Get("Origin"))
	return strings.HasPrefix(origin, "http://") && strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
}
