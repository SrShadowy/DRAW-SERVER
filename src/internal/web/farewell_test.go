package web

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/SrShadowy/draw_server/internal/limit"
	"github.com/SrShadowy/draw_server/internal/wire"
)

// asking acrescenta a uma primeira mensagem o pedido de despedida em texto.
func asking(message string) string { return strings.Replace(message, "{", `{"goodbye":true,`, 1) }

func expectGoodbye(t *testing.T, conn *websocket.Conn, want websocket.StatusCode) {
	t.Helper()
	if got := receive[wire.Goodbye](t, conn); got.Type != "goodbye" || got.Code != int(want) {
		t.Errorf("despedida %+v, esperava %d", got, want)
	}
	expectClose(t, conn, want)
}

// pairAsking é o pair com as duas pontas pedindo a despedida.
func pairAsking(t *testing.T, server testServer, host *websocket.Conn, id string) (guest, channel *websocket.Conn) {
	t.Helper()
	guest = server.dial(t, "/join")
	send(t, guest, asking(`{"type":"join","version":1,"id":"`+id+`"}`))
	knock := receive[wire.Knock](t, host)
	channel = server.dial(t, "/channel")
	send(t, channel, asking(`{"type":"channel","ticket":"`+knock.Ticket+`"}`))
	receive[wire.Ready](t, channel)
	receive[wire.Ready](t, guest)
	return guest, channel
}

func TestWhoAsksHearsTheGoodbyeInText(t *testing.T) {
	server := startServer(t)
	host, created := openRoom(t, server, asking(createRoom))

	guest, channel := pairAsking(t, server, host, created.ID)
	send(t, guest, "texto fora de hora")
	expectGoodbye(t, guest, websocket.StatusPolicyViolation)
	expectGoodbye(t, channel, websocket.StatusPolicyViolation)

	again, _ := openRoom(t, server, asking(returning(created)))
	expectGoodbye(t, host, websocket.StatusPolicyViolation)

	guest, channel = pairAsking(t, server, again, created.ID)
	send(t, again, `{"type":"close"}`)
	for _, conn := range []*websocket.Conn{again, guest, channel} {
		expectGoodbye(t, conn, websocket.StatusNormalClosure)
	}
}

func TestRestartIsAnnouncedInText(t *testing.T) {
	server := startServer(t)
	host, created := openRoom(t, server, asking(createRoom))
	guest, channel := pairAsking(t, server, host, created.ID)
	server.stop()
	for _, conn := range []*websocket.Conn{host, guest, channel} {
		expectGoodbye(t, conn, websocket.StatusGoingAway)
	}
}

func TestRefusalIsTheOnlyGoodbye(t *testing.T) {
	conn := startServer(t).dial(t, "/join")
	send(t, conn, asking(`{"type":"join","version":1,"id":"KXPT7M2Q"}`))
	expectRefusal(t, conn, wire.RoomNotFound)
}

func TestRelayMessageLimitIsExact(t *testing.T) {
	server := startServer(t)
	host, created := openRoom(t, server, createRoom)

	guest, channel := pair(t, server, host, created.ID)
	if err := guest.Write(t.Context(), websocket.MessageBinary, randomBytes(wire.MaxDataBytes)); err != nil {
		t.Fatal(err)
	}
	if got, err := receiveBytes(t.Context(), channel, wire.MaxDataBytes); err != nil {
		t.Fatalf("a maior permitida não passou: %d bytes (%v)", len(got), err)
	}

	for _, size := range []int{wire.MaxDataBytes + 1, wire.MaxDataBytes + 5000} {
		guest, channel := pair(t, server, host, created.ID)
		if err := guest.Write(t.Context(), websocket.MessageBinary, randomBytes(size)); err != nil {
			t.Fatal(err)
		}
		// Ler o fechamento logo de cara prova que nenhum pedaço foi entregue.
		expectClose(t, channel, websocket.StatusMessageTooBig)
		expectClose(t, guest, websocket.StatusMessageTooBig)
	}
}

func TestInsecureOriginIsRefusedBehindHTTPS(t *testing.T) {
	server := startServer(t)
	host := strings.TrimPrefix(server.url, "http://")
	for _, c := range []struct {
		origin, proto string
		accepted      bool
	}{
		{"", "https", true}, // o DRAW
		{"https://" + host, "https", true},
		{"http://" + host, "https", false},
		{"http://" + host, "", true}, // no PC não há HTTPS
	} {
		header := http.Header{}
		if c.origin != "" {
			header.Set("Origin", c.origin)
		}
		if c.proto != "" {
			header.Set("X-Forwarded-Proto", c.proto)
		}
		conn, _, err := websocket.Dial(context.Background(), server.url+"/host", &websocket.DialOptions{HTTPHeader: header})
		if (err == nil) != c.accepted {
			t.Errorf("Origin %q com proto %q: aceitou=%v, esperava %v", c.origin, c.proto, err == nil, c.accepted)
		}
		if conn != nil {
			conn.CloseNow()
		}
	}
}

func TestEveryAnswerHasSecurityHeaders(t *testing.T) {
	server := startServer(t)
	for _, path := range []string{"/", "/health", "/hostings", "/status", "/style.css", "/nao-existe"} {
		_, header, _ := getAsset(t, server, path)
		for name, want := range map[string]string{
			"Strict-Transport-Security": strictTransport,
			"X-Content-Type-Options":    "nosniff",
			"X-Frame-Options":           "DENY",
		} {
			if got := header.Get(name); got != want {
				t.Errorf("%s: %s %q, esperava %q", path, name, got, want)
			}
		}
	}
	if _, header, _ := getAsset(t, server, "/"); !strings.Contains(header.Get("Content-Security-Policy"), "frame-ancestors 'none'") {
		t.Error("a página inicial pode ser embutida em outro site")
	}
}

func TestListedCountsOnlyWhatTheListShows(t *testing.T) {
	server := startServer(t)
	host, _ := openRoom(t, server, createRoom)
	host.CloseNow()
	want := roomStatus{Open: 1, WaitingHost: 1}
	eventually(t, "a sala sem anfitrião deixar de contar como listada", func() bool {
		_, current := getStatus(t, server)
		return current.Rooms == want
	})
}

func TestRateLimitSaysWhenToRetry(t *testing.T) {
	server := startServer(t)
	server.limits.listings = limit.NewRate(0, time.Hour)
	status, header, _ := getAsset(t, server, "/hostings")
	if status != http.StatusTooManyRequests || header.Get("Retry-After") != "60" {
		t.Errorf("respondeu %d com Retry-After %q", status, header.Get("Retry-After"))
	}
}
