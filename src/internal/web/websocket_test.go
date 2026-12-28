package web

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/coder/websocket"
)

// O contrato conta com isto da biblioteca: o DRAW não manda Origin e precisa entrar; uma página
// qualquer, aberta no navegador de alguém, manda e precisa ficar de fora.
func TestWebSocketOrigin(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			return // a biblioteca já respondeu com a recusa
		}
		conn.Close(websocket.StatusNormalClosure, "")
	}))
	defer server.Close()

	cases := []struct {
		name   string
		origin string
		status int
	}{
		{"programa sem Origin", "", http.StatusSwitchingProtocols},
		{"página de outro site", "https://exemplo.com", http.StatusForbidden},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			header := http.Header{}
			if c.origin != "" {
				header.Set("Origin", c.origin)
			}
			conn, response, err := websocket.Dial(t.Context(), server.URL, &websocket.DialOptions{HTTPHeader: header})
			if conn != nil {
				defer conn.CloseNow()
			}
			if response == nil {
				t.Fatalf("sem resposta: %v", err)
			}
			if response.StatusCode != c.status {
				t.Errorf("respondeu %d, esperava %d", response.StatusCode, c.status)
			}
		})
	}
}
