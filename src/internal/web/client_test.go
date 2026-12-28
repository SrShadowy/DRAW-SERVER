package web

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/SrShadowy/draw_server/internal/limit"
	"github.com/SrShadowy/draw_server/internal/room"
	"github.com/SrShadowy/draw_server/internal/usage"
	"github.com/SrShadowy/draw_server/internal/wire"
)

const (
	testPatience = 5 * time.Second
	createRoom   = `{"type":"create","version":1,"name":"Desenho livre","host":"Shadowy",
		"capacity":8,"locked":false,"listed":true,"protocol":15}`
)

var testSecret = []byte("um segredo só para os testes, ok?")

type testServer struct {
	*Server
	url  string
	stop context.CancelFunc
}

// startServer sobe um servidor de verdade nesta máquina. adjust mexe nos prazos antes de começar.
func startServer(t *testing.T, adjust ...func(*Server)) testServer {
	t.Helper()
	stopping, stop := context.WithCancel(context.Background())
	server := NewServer(stopping, room.NewRegistry(testSecret), usage.NewSampler(), Options{})
	// Os testes consultam a lista sem parar, esperando algo mudar.
	server.limits.listings = limit.NewRate(1_000_000, time.Hour)
	for _, change := range adjust {
		change(server)
	}
	listener := httptest.NewServer(server.Routes())
	started := testServer{Server: server, url: listener.URL, stop: stop}
	t.Cleanup(func() {
		stop()
		listener.Close()
		// Sem isto, a despedida de um teste escreveria no log do seguinte.
		started.waitSockets(t)
	})
	return started
}

func (s testServer) waitSockets(t *testing.T) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), testPatience)
	defer cancel()
	if err := s.Wait(ctx); err != nil {
		t.Errorf("sobrou conexão aberta: %v", err)
	}
}

func (s testServer) dial(t *testing.T, path string) *websocket.Conn {
	t.Helper()
	conn, _, err := websocket.Dial(t.Context(), s.url+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.CloseNow() })
	return conn
}

func (s testServer) listing(t *testing.T) []wire.Hosting {
	t.Helper()
	response, err := http.Get(s.url + "/hostings")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var list wire.Hostings
	if err := json.NewDecoder(response.Body).Decode(&list); err != nil {
		t.Fatal(err)
	}
	return list.Rooms
}

func send(t *testing.T, conn *websocket.Conn, text string) {
	t.Helper()
	if err := conn.Write(t.Context(), websocket.MessageText, []byte(text)); err != nil {
		t.Fatal(err)
	}
}

func receive[Message any](t *testing.T, conn *websocket.Conn) Message {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), testPatience)
	defer cancel()
	_, data, err := conn.Read(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var message Message
	if err := json.Unmarshal(data, &message); err != nil {
		t.Fatalf("resposta que não é JSON: %s", data)
	}
	return message
}

func expectClose(t *testing.T, conn *websocket.Conn, want websocket.StatusCode) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), testPatience)
	defer cancel()
	_, _, err := conn.Read(ctx)
	if got := websocket.CloseStatus(err); got != want {
		t.Errorf("fechou com %d (%v), esperava %d", got, err, want)
	}
}

func eventually(t *testing.T, what string, condition func() bool) {
	t.Helper()
	deadline := time.Now().Add(testPatience)
	for !condition() {
		if time.Now().After(deadline) {
			t.Fatalf("não aconteceu a tempo: %s", what)
		}
		time.Sleep(5 * time.Millisecond)
	}
}
