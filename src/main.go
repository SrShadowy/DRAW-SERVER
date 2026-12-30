// O draw_server lista as salas online do DRAW e liga quem hospeda a quem entra.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/SrShadowy/draw_server/internal/room"
	"github.com/SrShadowy/draw_server/internal/usage"
	"github.com/SrShadowy/draw_server/internal/web"
)

const (
	headerTimeout = 10 * time.Second
	idleTimeout   = 2 * time.Minute

	// Menor que os 10 s que o Docker espera antes de matar o processo.
	shutdownTimeout = 8 * time.Second
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, os.Getenv); err != nil {
		slog.Error("o servidor parou", "erro", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, getenv func(string) string) error {
	cfg, err := loadConfig(getenv)
	if err != nil {
		return fmt.Errorf("ler a configuração: %w", err)
	}
	if cfg.temporarySecret {
		slog.Warn("sem DRAW_SERVER_SECRET: os convites deixam de valer se o servidor reiniciar")
	}

	listener, err := net.Listen("tcp", ":"+strconv.Itoa(cfg.port))
	if err != nil {
		return fmt.Errorf("abrir a porta %d: %w", cfg.port, err)
	}
	return serve(ctx, listener, cfg)
}

// serve atende até o ctx acabar e então espera quem ainda está conectado.
func serve(ctx context.Context, listener net.Listener, cfg config) error {
	rooms := room.NewRegistry(cfg.secret)
	go rooms.KeepClean(ctx)

	sampler := usage.NewSampler()
	go sampler.Watch(ctx)

	site := web.NewServer(ctx, rooms, sampler, cfg.site)
	go site.Report(ctx)
	server := &http.Server{
		Handler:           site.Routes(),
		ReadHeaderTimeout: headerTimeout,
		IdleTimeout:       idleTimeout,
	}

	failed := make(chan error, 1)
	go func() { failed <- server.Serve(listener) }()
	slog.Info("servidor no ar", "nome", cfg.site.Name, "endereço", listener.Addr().String())

	select {
	case err := <-failed:
		return fmt.Errorf("atender conexões: %w", err)
	case <-ctx.Done():
	}

	slog.Info("desligando")
	deadline, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := server.Shutdown(deadline); err != nil {
		return fmt.Errorf("desligar: %w", err)
	}
	if err := <-failed; !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("fechar a porta: %w", err)
	}
	if err := site.Wait(deadline); err != nil {
		slog.Warn("alguém não respondeu à despedida a tempo")
	}
	slog.Info("desligado")
	return nil
}
