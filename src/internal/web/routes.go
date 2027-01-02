// Package web atende as rotas HTTP e WebSocket do contrato.
package web

import (
	"context"
	"io"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/SrShadowy/draw_server/internal/relay"
	"github.com/SrShadowy/draw_server/internal/room"
	"github.com/SrShadowy/draw_server/internal/usage"
	"github.com/SrShadowy/draw_server/internal/wire"
)

const (
	firstMessageTimeout = 10 * time.Second
	channelTimeout      = 10 * time.Second // para o anfitrião abrir o canal de quem chegou
	pingInterval        = 30 * time.Second
	pingTimeout         = 10 * time.Second
	writeTimeout        = 10 * time.Second
)

type Options struct {
	// Como o servidor se apresenta no /health. Vem limpo, numa linha só.
	Name string
	// Header em que o intermediário escreve o endereço de quem conecta. Vazio: conexão direta.
	AddressHeader string
	// Vazia desliga a rota do administrador.
	AdminKey string
}

type Server struct {
	options  Options
	rooms    *room.Registry
	limits   limits
	relays   relay.Relay
	usage    *usage.Sampler
	refused  atomic.Int64
	reported reported
	tickets  *tickets
	stopping context.Context
	sockets  sync.WaitGroup

	// Campos, e não as constantes, para os testes não esperarem dezenas de segundos.
	firstMessageTimeout time.Duration
	channelTimeout      time.Duration
	pingInterval        time.Duration
	pingTimeout         time.Duration
}

// NewServer atende até stopping acabar; aí se despede de cada WebSocket.
func NewServer(stopping context.Context, rooms *room.Registry, sampler *usage.Sampler, options Options) *Server {
	return &Server{
		options:             options,
		limits:              defaultLimits(),
		usage:               sampler,
		relays:              relay.Relay{Stopping: stopping, MaxMessageBytes: wire.MaxDataBytes},
		rooms:               rooms,
		tickets:             newTickets(),
		stopping:            stopping,
		firstMessageTimeout: firstMessageTimeout,
		channelTimeout:      channelTimeout,
		pingInterval:        pingInterval,
		pingTimeout:         pingTimeout,
	}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", page)
	mux.Handle("GET /style.css", asset("text/css; charset=utf-8", styleSheet))
	mux.Handle("GET /theme.js", asset("text/javascript; charset=utf-8", themeScript))
	mux.Handle("GET /data.js", asset("text/javascript; charset=utf-8", dataScript))
	mux.Handle("GET /favicon.svg", asset("image/svg+xml", favicon))
	mux.Handle("GET /papel-amassado.webp", asset("image/webp", paperTexture))
	mux.Handle("GET /fonts/comic-neue-400.woff2", asset("font/woff2", comicNeueRegular))
	mux.Handle("GET /fonts/comic-neue-700.woff2", asset("font/woff2", comicNeueBold))
	mux.Handle("GET /fonts/OFL.txt", asset("text/plain; charset=utf-8", fontLicense))

	// rotas da API
	mux.HandleFunc("GET /health", s.health)
	mux.HandleFunc("GET /status", s.status)
	mux.HandleFunc("GET /hostings", s.hostings)
	mux.HandleFunc("GET /host", s.host)
	mux.HandleFunc("GET /join", s.join)
	mux.HandleFunc("GET /channel", s.channel)
	if s.options.AdminKey != "" {
		mux.HandleFunc("POST /admin/remove", s.removeRoom)
	}
	return withSecurityHeaders(mux)
}

// Wait espera os WebSockets terminarem. O http.Server deixa de cuidar deles depois do aperto de mão.
func (s *Server) Wait(ctx context.Context) error {
	done := make(chan struct{})
	go func() {
		s.sockets.Wait()
		close(done)
	}()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// health diz quem é e que está vivo. O DRAW e a hospedagem só olham o 200; o texto é para gente.
func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	io.WriteString(w, "SERVER: "+s.options.Name+"\nHEALTH: OK\n") // se quem perguntou já foi embora, não há a quem avisar
}
