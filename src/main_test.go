package main

import (
	"context"
	"io"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/SrShadowy/draw_server/internal/web"
)

func TestServesHealthAndStopsCleanly(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	done := make(chan error, 1)
	cfg := config{secret: make([]byte, minSecretBytes), site: web.Options{Name: "Clube de ilustração"}}
	go func() { done <- serve(ctx, listener, cfg) }()

	response, err := http.Get("http://" + listener.Addr().String() + "/health")
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(response.Body)
	response.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusOK || string(body) != "SERVER: Clube de ilustração\nHEALTH: OK\n" {
		t.Errorf("respondeu %d %q", response.StatusCode, body)
	}

	stop()
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("não desligou limpo: %v", err)
		}
	case <-time.After(shutdownTimeout):
		t.Fatal("não desligou no prazo")
	}
}
