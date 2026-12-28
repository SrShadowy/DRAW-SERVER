package web

import (
	"bytes"
	"context"
	"crypto/rand"
	"runtime"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/SrShadowy/draw_server/internal/wire"
)

const (
	bulkBytes = 20 << 20

	// Folga para os buffers de rede do sistema, que ficam cheios antes de o servidor parar de ler.
	stalledAllowance = 32 << 20

	// Todos cabem na sala ao mesmo tempo: o lugar de quem sai só é liberado um pouco depois.
	passingGuests = 10

	// Cabe a pilha de todas as goroutines de um teste.
	stackDumpBytes = 1 << 20
)

func sendBytes(ctx context.Context, conn *websocket.Conn, data []byte) error {
	for len(data) > 0 {
		n := min(len(data), wire.MaxDataBytes)
		if err := conn.Write(ctx, websocket.MessageBinary, data[:n]); err != nil {
			return err
		}
		data = data[n:]
	}
	return nil
}

func receiveBytes(ctx context.Context, conn *websocket.Conn, total int) ([]byte, error) {
	conn.SetReadLimit(wire.MaxDataBytes)
	received := make([]byte, 0, total)
	for len(received) < total {
		_, data, err := conn.Read(ctx)
		if err != nil {
			return received, err
		}
		received = append(received, data...)
	}
	return received, nil
}

func randomBytes(n int) []byte {
	data := make([]byte, n)
	rand.Read(data)
	return data
}

func TestBytesArriveIdenticalBothWays(t *testing.T) {
	server := startServer(t)
	host, created := openRoom(t, server, createRoom)
	guest, channel := pair(t, server, host, created.ID)
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()

	done := make(chan struct{}, 2)
	carry := func(name string, from, to *websocket.Conn) {
		defer func() { done <- struct{}{} }()
		sent := randomBytes(bulkBytes)
		go sendBytes(ctx, from, sent)
		received, err := receiveBytes(ctx, to, len(sent))
		if err != nil || !bytes.Equal(sent, received) {
			t.Errorf("%s: chegaram %d de %d bytes, iguais=%v (%v)", name, len(received), len(sent), bytes.Equal(sent, received), err)
		}
	}
	go carry("convidado para anfitrião", guest, channel)
	go carry("anfitrião para convidado", channel, guest)
	<-done
	<-done
}

func TestStalledGuestHoldsOnlyItsOwnChannel(t *testing.T) {
	server := startServer(t)
	host, created := openRoom(t, server, createRoom)
	_, stalled := pair(t, server, host, created.ID)
	guest, channel := pair(t, server, host, created.ID)

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var accepted atomic.Int64
	go func() {
		piece := randomBytes(wire.MaxDataBytes)
		for stalled.Write(ctx, websocket.MessageBinary, piece) == nil {
			accepted.Add(int64(len(piece)))
		}
	}()
	// Parou quando o total fica igual por um tempo: é o servidor segurando quem envia.
	last := int64(-1)
	for last != accepted.Load() {
		last = accepted.Load()
		time.Sleep(200 * time.Millisecond)
	}
	if last == 0 || last > stalledAllowance {
		t.Errorf("o canal parado aceitou %d bytes, esperava no máximo %d", last, stalledAllowance)
	}

	quick, cancelQuick := context.WithTimeout(t.Context(), testPatience)
	defer cancelQuick()
	message := []byte("traço")
	if err := sendBytes(quick, channel, message); err != nil {
		t.Fatal(err)
	}
	if got, err := receiveBytes(quick, guest, len(message)); err != nil || !bytes.Equal(got, message) {
		t.Errorf("o outro convidado não recebeu: %q (%v)", got, err)
	}
}

func TestLastBytesArriveBeforeTheGoodbye(t *testing.T) {
	server := startServer(t)
	host, created := openRoom(t, server, createRoom)
	guest, channel := pair(t, server, host, created.ID)
	ctx, cancel := context.WithTimeout(t.Context(), testPatience)
	defer cancel()

	last := randomBytes(200 << 10)
	go func() {
		sendBytes(ctx, channel, last)
		channel.Close(websocket.StatusNormalClosure, "")
	}()
	if got, err := receiveBytes(ctx, guest, len(last)); err != nil || !bytes.Equal(got, last) {
		t.Errorf("perdeu o fim: %d de %d bytes (%v)", len(got), len(last), err)
	}
	expectClose(t, guest, websocket.StatusNormalClosure)
}

func TestTextInsideRelayIsRefused(t *testing.T) {
	server := startServer(t)
	host, created := openRoom(t, server, createRoom)
	guest, channel := pair(t, server, host, created.ID)
	send(t, guest, `{"type":"close"}`)
	expectClose(t, guest, websocket.StatusPolicyViolation)
	expectClose(t, channel, websocket.StatusPolicyViolation)
}

func TestChannelSurvivesHostControlDrop(t *testing.T) {
	server := startServer(t)
	host, created := openRoom(t, server, createRoom)
	guest, channel := pair(t, server, host, created.ID)
	host.CloseNow()
	eventually(t, "a sala sair da lista", func() bool { return len(server.listing(t)) == 0 })

	ctx, cancel := context.WithTimeout(t.Context(), testPatience)
	defer cancel()
	if err := sendBytes(ctx, guest, []byte("ainda aqui")); err != nil {
		t.Fatal(err)
	}
	if got, err := receiveBytes(ctx, channel, len("ainda aqui")); err != nil {
		t.Errorf("a queda do controle derrubou o canal: %q (%v)", got, err)
	}
}

// isRunning diz se alguma goroutine está dentro da função com esse nome.
func isRunning(function string) bool {
	stacks := make([]byte, stackDumpBytes)
	return bytes.Contains(stacks[:runtime.Stack(stacks, true)], []byte(function))
}

func TestNothingIsLeftRunning(t *testing.T) {
	server := startServer(t)
	host, created := openRoom(t, server, createRoom)
	// A sala é confirmada antes de o servidor começar os pings do anfitrião. Contar antes disso faria
	// essa goroutine parecer sobra de um convidado.
	eventually(t, "os pings do anfitrião começarem", func() bool { return isRunning("keepPinging") })
	before := runtime.NumGoroutine()
	for range passingGuests {
		guest, channel := pair(t, server, host, created.ID)
		guest.CloseNow()
		channel.CloseNow()
	}
	eventually(t, "as goroutines dos convidados acabarem", func() bool { return runtime.NumGoroutine() <= before })
}
