package web

import (
	"bytes"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/SrShadowy/draw_server/internal/limit"
	"github.com/SrShadowy/draw_server/internal/wire"
)

const testAdminKey = "chave de administrador dos testes!"

func withAdmin(s *Server) { s.options.AdminKey = testAdminKey }

func remove(t *testing.T, server testServer, key, id string) int {
	t.Helper()
	request, err := http.NewRequestWithContext(t.Context(), http.MethodPost, server.url+"/admin/remove",
		strings.NewReader(`{"id":"`+id+`"}`))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Authorization", "Bearer "+key)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	return response.StatusCode
}

func joinCode(t *testing.T, server testServer, id string) wire.Code {
	t.Helper()
	conn := server.dial(t, "/join")
	send(t, conn, `{"type":"join","version":1,"id":"`+id+`"}`)
	return receive[wire.ErrorMessage](t, conn).Code
}

func TestConnectionLimitSparesWhoIsInside(t *testing.T) {
	cases := []struct {
		name              string
		total, perAddress int
		status            int
	}{
		{"por endereço", 10, 3, http.StatusTooManyRequests},
		{"total", 3, 10, http.StatusServiceUnavailable},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			server := startServer(t, func(s *Server) { s.limits.connections = limit.NewSlots(c.total, c.perAddress) })
			host, created := openRoom(t, server, createRoom)
			guest, channel := pair(t, server, host, created.ID)

			_, response, err := websocket.Dial(t.Context(), server.url+"/join", nil)
			if err == nil || response == nil || response.StatusCode != c.status {
				t.Fatalf("a conexão a mais recebeu %v (%v), esperava %d", response, err, c.status)
			}
			if err := sendBytes(t.Context(), guest, []byte("oi")); err != nil {
				t.Fatal(err)
			}
			if _, err := receiveBytes(t.Context(), channel, 2); err != nil {
				t.Errorf("o limite derrubou quem já estava dentro: %v", err)
			}
		})
	}
}

func TestTooManyRoomsFromOneAddress(t *testing.T) {
	server := startServer(t)
	for range 3 {
		openRoom(t, server, createRoom)
	}
	conn := server.dial(t, "/host")
	send(t, conn, createRoom)
	expectRefusal(t, conn, wire.RateLimited)
	if len(server.listing(t)) != 3 {
		t.Error("a recusa mexeu nas salas abertas")
	}
}

func TestGuessingInvitesIsBlocked(t *testing.T) {
	server := startServer(t, func(s *Server) { s.limits.guesses = limit.NewRate(2, time.Hour) })
	_, created := openRoom(t, server, createRoom)
	for range 2 {
		if code := joinCode(t, server, "KXPT7M2Q"); code != wire.RoomNotFound {
			t.Fatalf("recusou com %s", code)
		}
	}
	// Até o convite certo: responder a ele diria a quem chuta que acertou.
	if code := joinCode(t, server, created.ID); code != wire.RateLimited {
		t.Errorf("deixou continuar chutando: %q", code)
	}
}

func TestKnockingTooMuchIsBlocked(t *testing.T) {
	server := startServer(t, func(s *Server) { s.limits.joins = limit.NewRate(1, time.Hour) })
	host, created := openRoom(t, server, createRoom)
	knockAt(t, server, host, created.ID)
	if code := joinCode(t, server, created.ID); code != wire.RateLimited {
		t.Errorf("deixou perturbar o anfitrião: %q", code)
	}
}

func TestGuessingOwnerKeyIsBlocked(t *testing.T) {
	server := startServer(t, func(s *Server) { s.limits.guesses = limit.NewRate(1, time.Hour) })
	for _, want := range []wire.Code{wire.OwnerKeyInvalid, wire.RateLimited} {
		conn := server.dial(t, "/host")
		send(t, conn, returning(wire.Created{ID: "KXPT7M2Q", OwnerKey: "chute"}))
		expectRefusal(t, conn, want)
	}
}

func TestHostingsIsLimited(t *testing.T) {
	server := startServer(t)
	server.limits.listings = limit.NewRate(1, time.Hour)
	for _, want := range []int{http.StatusOK, http.StatusTooManyRequests} {
		if status, _, _ := getHostings(t, server, ""); status != want {
			t.Errorf("respondeu %d, esperava %d", status, want)
		}
	}
}

func TestAdministratorRemovesRoom(t *testing.T) {
	server := startServer(t, withAdmin)
	host, created := openRoom(t, server, createRoom)
	guest, _ := pair(t, server, host, created.ID)

	if status := remove(t, server, testAdminKey, created.ID); status != http.StatusOK {
		t.Fatalf("respondeu %d", status)
	}
	expectRefusal(t, host, wire.RoomRemoved)
	expectClose(t, guest, websocket.StatusNormalClosure)

	back := server.dial(t, "/host")
	send(t, back, returning(created))
	expectRefusal(t, back, wire.RoomRemoved)
}

func TestOnlyAdministratorRemoves(t *testing.T) {
	server := startServer(t, withAdmin, func(s *Server) { s.limits.guesses = limit.NewRate(2, time.Hour) })
	_, created := openRoom(t, server, createRoom)
	for _, want := range []int{http.StatusUnauthorized, http.StatusUnauthorized, http.StatusTooManyRequests} {
		if status := remove(t, server, "chute", created.ID); status != want {
			t.Errorf("respondeu %d, esperava %d", status, want)
		}
	}
	if len(server.listing(t)) != 1 {
		t.Error("a sala saiu do ar sem a chave")
	}
}

func TestAdminRouteIsOffWithoutKey(t *testing.T) {
	if status := remove(t, startServer(t), "", "KXPT7M2Q"); status != http.StatusNotFound {
		t.Errorf("sem chave configurada, respondeu %d", status)
	}
}

func TestReportHasNoInviteAndStaysQuietWhenIdle(t *testing.T) {
	var log bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&log, nil)))
	defer slog.SetDefault(previous)

	server := startServer(t)
	server.report()
	if log.Len() != 0 {
		t.Errorf("escreveu sem movimento: %s", log.String())
	}

	host, created := openRoom(t, server, createRoom)
	lost := server.dial(t, "/join")
	send(t, lost, `{"type":"join","version":1,"id":"KXPT7M2Q"}`)
	expectRefusal(t, lost, wire.RoomNotFound)
	server.report()

	// Só dá para ler o log depois que ninguém mais escreve nele.
	server.stop()
	expectClose(t, host, websocket.StatusGoingAway)
	server.waitSockets(t)
	text := log.String()
	if !strings.Contains(text, "salas=1") || !strings.Contains(text, "recusas=1") {
		t.Errorf("faltou movimento no resumo: %s", text)
	}
	for _, secret := range []string{created.ID, created.OwnerKey, "127.0.0.1"} {
		if strings.Contains(text, secret) {
			t.Errorf("%q apareceu no log", secret)
		}
	}
}
