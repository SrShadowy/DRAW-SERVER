package web

import (
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/SrShadowy/draw_server/internal/wire"
)

func knockAt(t *testing.T, server testServer, host *websocket.Conn, id string) (guest *websocket.Conn, knock wire.Knock) {
	t.Helper()
	guest = server.dial(t, "/join")
	send(t, guest, `{"type":"join","version":1,"id":"`+id+`"}`)
	knock = receive[wire.Knock](t, host)
	if knock.Type != "knock" || knock.Ticket == "" || knock.Visitor == "" {
		t.Fatalf("aviso inesperado: %+v", knock)
	}
	return guest, knock
}

func openChannel(t *testing.T, server testServer, ticket string) *websocket.Conn {
	t.Helper()
	channel := server.dial(t, "/channel")
	send(t, channel, `{"type":"channel","ticket":"`+ticket+`"}`)
	return channel
}

// pair devolve um convidado e o canal dele, prontos para trocar bytes.
func pair(t *testing.T, server testServer, host *websocket.Conn, id string) (guest, channel *websocket.Conn) {
	t.Helper()
	guest, knock := knockAt(t, server, host, id)
	channel = openChannel(t, server, knock.Ticket)
	for _, conn := range []*websocket.Conn{channel, guest} {
		if ready := receive[wire.Ready](t, conn); ready.Type != "ready" {
			t.Fatalf("esperava ready, veio %+v", ready)
		}
	}
	return guest, channel
}

func expectRefusal(t *testing.T, conn *websocket.Conn, code wire.Code) {
	t.Helper()
	if refusal := receive[wire.ErrorMessage](t, conn); refusal.Code != code {
		t.Errorf("recusou com %q, esperava %q", refusal.Code, code)
	}
	expectClose(t, conn, websocket.StatusPolicyViolation)
}

func TestJoinRefusals(t *testing.T) {
	server := startServer(t)
	cases := []struct {
		name, message string
		code          wire.Code
	}{
		{"não é JSON", "oi", wire.BadRequest},
		{"sem ID", `{"type":"join","version":1}`, wire.BadRequest},
		{"versão futura", `{"type":"join","version":9,"id":"KXPT7M2Q"}`, wire.UnsupportedVersion},
		{"convite errado", `{"type":"join","version":1,"id":"KXPT7M2Q"}`, wire.RoomNotFound},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			conn := server.dial(t, "/join")
			send(t, conn, c.message)
			expectRefusal(t, conn, c.code)
		})
	}
}

func TestGuestLearnsWhenHostDoesNotAnswer(t *testing.T) {
	server := startServer(t, func(s *Server) { s.channelTimeout = 50 * time.Millisecond })
	host, created := openRoom(t, server, createRoom)
	guest, knock := knockAt(t, server, host, created.ID)
	expectRefusal(t, guest, wire.HostUnavailable)
	expectRefusal(t, openChannel(t, server, knock.Ticket), wire.TicketInvalid)
}

func TestTicketWorksOnce(t *testing.T) {
	server := startServer(t)
	host, created := openRoom(t, server, createRoom)
	guest, knock := knockAt(t, server, host, created.ID)
	openChannel(t, server, knock.Ticket)
	receive[wire.Ready](t, guest)
	expectRefusal(t, openChannel(t, server, knock.Ticket), wire.TicketInvalid)
}

func TestConnectedGuestIsCounted(t *testing.T) {
	server := startServer(t)
	host, created := openRoom(t, server, createRoom)
	guest, channel := pair(t, server, host, created.ID)
	go channel.Read(t.Context()) // como o DRAW: sempre lendo, para a despedida não esperar o prazo
	eventually(t, "a lista mostrar duas pessoas", func() bool { return server.listing(t)[0].People == 2 })
	guest.CloseNow()
	eventually(t, "a lista voltar a uma pessoa", func() bool { return server.listing(t)[0].People == 1 })
}

func TestClosingRoomDisconnectsGuests(t *testing.T) {
	server := startServer(t)
	host, created := openRoom(t, server, createRoom)
	guest, channel := pair(t, server, host, created.ID)
	send(t, host, `{"type":"close"}`)
	expectClose(t, guest, websocket.StatusNormalClosure)
	expectClose(t, channel, websocket.StatusNormalClosure)
}

func TestStoppingTellsBothEndsToReconnect(t *testing.T) {
	server := startServer(t)
	host, created := openRoom(t, server, createRoom)
	guest, channel := pair(t, server, host, created.ID)
	server.stop()
	for _, conn := range []*websocket.Conn{guest, channel, host} {
		expectClose(t, conn, websocket.StatusGoingAway)
	}
}
