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
)

const (
	firstMessageTimeout = 10 * time.Second
	channelTimeout      = 10 * time.Second // para o anfitrião abrir o canal de quem chegou
	pingInterval        = 30 * time.Second
	pingTimeout         = 10 * time.Second
	writeTimeout        = 10 * time.Second
)

type Options struct {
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
		relays:              relay.Relay{Stopping: stopping},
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
	mux.HandleFunc("GET /health", health)
	mux.HandleFunc("GET /status", s.status)
	mux.HandleFunc("GET /hostings", s.hostings)
	mux.HandleFunc("GET /host", s.host)
	mux.HandleFunc("GET /join", s.join)
	mux.HandleFunc("GET /channel", s.channel)
	if s.options.AdminKey != "" {
		mux.HandleFunc("POST /admin/remove", s.removeRoom)
	}
	return mux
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

func health(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	io.WriteString(w, "ok\n") // se quem perguntou já foi embora, não há a quem avisar
}
