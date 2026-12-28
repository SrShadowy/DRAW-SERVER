package main

import (
	"context"
	"io"
	"net"
	"net/http"
	"testing"
	"time"
)

func TestServesHealthAndStopsCleanly(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	done := make(chan error, 1)
	go func() { done <- serve(ctx, listener, config{secret: make([]byte, minSecretBytes)}) }()

	response, err := http.Get("http://" + listener.Addr().String() + "/health")
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(response.Body)
	response.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusOK || string(body) != "ok\n" {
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
