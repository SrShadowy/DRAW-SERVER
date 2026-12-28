package web

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/SrShadowy/draw_server/internal/wire"
)

func openRoom(t *testing.T, server testServer, message string) (*websocket.Conn, wire.Created) {
	t.Helper()
	conn := server.dial(t, "/host")
	send(t, conn, message)
	created := receive[wire.Created](t, conn)
	if created.Type != "created" || created.ID == "" || created.OwnerKey == "" {
		t.Fatalf("resposta inesperada: %+v", created)
	}
	return conn, created
}

func returning(created wire.Created) string {
	return strings.Replace(createRoom, `"type"`,
		fmt.Sprintf(`"id":%q,"owner_key":%q,"type"`, created.ID, created.OwnerKey), 1)
}

func TestCreatedRoomIsListedUntilClosed(t *testing.T) {
	server := startServer(t)
	conn, created := openRoom(t, server, createRoom)

	want := wire.Hosting{ID: created.ID, Name: "Desenho livre", Host: "Shadowy", People: 1, Capacity: 8, Protocol: 15}
	if rooms := server.listing(t); len(rooms) != 1 || rooms[0] != want {
		t.Errorf("lista %+v, esperava só %+v", rooms, want)
	}

	send(t, conn, `{"type":"alive"}`)
	send(t, conn, `{"type":"close"}`)
	expectClose(t, conn, websocket.StatusNormalClosure)
	if rooms := server.listing(t); len(rooms) != 0 {
		t.Errorf("a sala fechada continuou na lista: %+v", rooms)
	}
}

func TestHiddenRoomStaysOutOfHostings(t *testing.T) {
	server := startServer(t)
	openRoom(t, server, strings.Replace(createRoom, `"listed":true`, `"listed":false`, 1))
	if rooms := server.listing(t); len(rooms) != 0 {
		t.Errorf("a sala escondida apareceu: %+v", rooms)
	}
}

func TestHostReturnsWithSameID(t *testing.T) {
	server := startServer(t)
	conn, created := openRoom(t, server, createRoom)
	conn.CloseNow()
	eventually(t, "a sala sair da lista", func() bool { return len(server.listing(t)) == 0 })

	_, again := openRoom(t, server, returning(created))
	if again != created {
		t.Errorf("voltou como %+v, esperava %+v", again, created)
	}
	if len(server.listing(t)) != 1 {
		t.Error("a sala não voltou para a lista")
	}
}

func TestHostReturnsAfterServerRestart(t *testing.T) {
	first := startServer(t)
	_, created := openRoom(t, first, createRoom)
	first.stop()

	second := startServer(t)
	if _, again := openRoom(t, second, returning(created)); again.ID != created.ID {
		t.Errorf("voltou com o ID %s, esperava %s", again.ID, created.ID)
	}
}

func TestNewConnectionTakesOverTheOldOne(t *testing.T) {
	server := startServer(t)
	old, created := openRoom(t, server, createRoom)
	openRoom(t, server, returning(created))
	expectClose(t, old, websocket.StatusPolicyViolation)
	if len(server.listing(t)) != 1 {
		t.Error("a troca de conexão derrubou a sala")
	}
}

func TestHostRefusals(t *testing.T) {
	server := startServer(t)
	_, created := openRoom(t, server, createRoom)
	stolen := created
	stolen.OwnerKey = strings.Repeat("0", len(created.OwnerKey))

	cases := []struct {
		name, message string
		code          wire.Code
	}{
		{"não é JSON", "oi", wire.BadRequest},
		{"versão futura", strings.Replace(createRoom, `"version":1`, `"version":9`, 1), wire.UnsupportedVersion},
		{"chave falsa", returning(stolen), wire.OwnerKeyInvalid},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			conn := server.dial(t, "/host")
			send(t, conn, c.message)
			refusal := receive[wire.ErrorMessage](t, conn)
			if refusal.Type != "error" || refusal.Code != c.code || refusal.Message == "" {
				t.Errorf("recusou com %+v, esperava %s", refusal, c.code)
			}
			expectClose(t, conn, websocket.StatusPolicyViolation)
		})
	}
	if len(server.listing(t)) != 1 {
		t.Error("uma recusa mexeu nas salas dos outros")
	}
}

func TestBinaryBeforeRoomIsRefused(t *testing.T) {
	conn := startServer(t).dial(t, "/host")
	if err := conn.Write(t.Context(), websocket.MessageBinary, []byte(createRoom)); err != nil {
		t.Fatal(err)
	}
	if refusal := receive[wire.ErrorMessage](t, conn); refusal.Code != wire.BadRequest {
		t.Errorf("recusou com %s", refusal.Code)
	}
}

func TestOversizedMessageClosesConnection(t *testing.T) {
	conn := startServer(t).dial(t, "/host")
	send(t, conn, strings.Repeat(" ", wire.MaxTextBytes+1))
	expectClose(t, conn, websocket.StatusMessageTooBig)
}

func TestSilentConnectionIsDropped(t *testing.T) {
	server := startServer(t, func(s *Server) { s.firstMessageTimeout = 50 * time.Millisecond })
	conn := server.dial(t, "/host")
	ctx, cancel := context.WithTimeout(t.Context(), testPatience)
	defer cancel()
	if _, _, err := conn.Read(ctx); err == nil || ctx.Err() != nil {
		t.Errorf("quem não falou nada continuou conectado: %v", err)
	}
}

// O cliente só responde ao ping enquanto lê. Parar de ler imita um computador que sumiu da rede.
func TestVanishedHostLeavesTheList(t *testing.T) {
	server := startServer(t, func(s *Server) {
		s.pingInterval = 20 * time.Millisecond
		s.pingTimeout = 50 * time.Millisecond
	})
	openRoom(t, server, createRoom)
	eventually(t, "o anfitrião mudo sair da lista", func() bool { return len(server.listing(t)) == 0 })
}

func TestStoppingSaysGoodbye(t *testing.T) {
	server := startServer(t)
	conn, _ := openRoom(t, server, createRoom)
	server.stop()
	expectClose(t, conn, websocket.StatusGoingAway)
	server.waitSockets(t)
}
