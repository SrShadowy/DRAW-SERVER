package web

import (
	"crypto/rand"
	"sync"

	"github.com/coder/websocket"
)

// doorway é onde o convidado espera o canal que o anfitrião vai abrir para ele.
type doorway struct {
	channel chan *websocket.Conn // cabe um: quem entrega nunca espera
	done    chan struct{}        // fecha quando o convidado não precisa mais do canal
}

// tickets guarda os ingressos emitidos e ainda não usados.
type tickets struct {
	mu      sync.Mutex
	waiting map[string]*doorway
}

func newTickets() *tickets { return &tickets{waiting: map[string]*doorway{}} }

func (t *tickets) issue() (string, *doorway) {
	ticket := rand.Text()
	door := &doorway{channel: make(chan *websocket.Conn, 1), done: make(chan struct{})}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.waiting[ticket] = door
	return ticket, door
}

// redeem gasta o ingresso: a segunda tentativa com o mesmo não encontra nada.
func (t *tickets) redeem(ticket string) (*doorway, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	door, ok := t.waiting[ticket]
	delete(t.waiting, ticket)
	return door, ok
}

func (t *tickets) revoke(ticket string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.waiting, ticket)
}
