// Package room guarda as salas abertas, só na memória.
package room

import (
	"context"
	"errors"
	"slices"
	"sync"
	"time"
)

const (
	// Quanto o convite continua valendo depois de o anfitrião cair.
	returnWindow  = 2 * time.Minute
	sweepInterval = 15 * time.Second

	// Sete convidados e folga para quem caiu e volta antes de o canal antigo morrer. Quem recusa o
	// oitavo é o anfitrião, que sabe distinguir os dois casos.
	maxGuests = 12

	maxRooms           = 50
	maxRoomsPerAddress = 3
)

var (
	ErrNotOwner = errors.New("a chave não é a do dono da sala")
	ErrNotFound = errors.New("a sala não existe")
	ErrNoHost   = errors.New("a sala está sem anfitrião")
	ErrFull     = errors.New("a sala está cheia")
	ErrRemoved  = errors.New("a sala foi removida pela administração")

	ErrTooManyRooms = errors.New("salas demais no servidor")
	ErrTooManyYours = errors.New("salas demais deste endereço")
)

type Details struct {
	Name     string
	Host     string
	Capacity int
	Locked   bool
	Listed   bool
	Protocol int
}

// Entry é uma sala como aparece na lista.
type Entry struct {
	ID     string
	People int
	Details
}

// Control é a conexão de controle do anfitrião.
type Control interface {
	// Knock avisa que alguém chegou. Pode demorar: é chamado sem nada travado.
	Knock(ticket, visitor string) error
	// Replaced avisa que o dono voltou por outra conexão. Não pode demorar.
	Replaced()
	// Removed avisa que a administração tirou a sala do ar. Também não pode demorar.
	Removed()
}

type room struct {
	id      string
	number  uint64
	address string // de quem criou
	details Details
	owner   *Session // nil enquanto o anfitrião está fora
	lostAt  time.Time

	guests    int // quem ocupa um lugar, inclusive os que ainda esperam o anfitrião
	connected int

	closed    context.Context // acaba quando a sala deixa de existir
	markClose context.CancelFunc
}

type Registry struct {
	secret []byte
	now    func() time.Time

	mu         sync.Mutex
	rooms      map[string]*room
	removed    map[string]bool // só cresce a pedido do administrador, e some ao reiniciar
	lastNumber uint64
}

func NewRegistry(secret []byte) *Registry {
	return &Registry{secret: secret, now: time.Now, rooms: map[string]*room{}, removed: map[string]bool{}}
}

func (r *Registry) Open(details Details, address string, control Control) (*Session, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.checkRoom(address); err != nil {
		return nil, err
	}

	id := newID()
	for r.rooms[id] != nil {
		id = newID()
	}
	return r.occupy(r.add(id, address), details, control), nil
}

// Reopen devolve a sala ao dono, recriando-a se já tiver sido esquecida.
func (r *Registry) Reopen(id, key string, details Details, address string, control Control) (*Session, error) {
	if !isOwner(r.secret, id, key) {
		return nil, ErrNotOwner
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	if r.removed[id] {
		return nil, ErrRemoved
	}
	current := r.rooms[id]
	if current == nil {
		if err := r.checkRoom(address); err != nil {
			return nil, err
		}
		current = r.add(id, address)
	}
	if current.owner != nil {
		current.owner.control.Replaced()
	}
	return r.occupy(current, details, control), nil
}

// Remove tira a sala do ar e impede o dono de trazê-la de volta. Falso se ela não estava aberta.
func (r *Registry) Remove(id string) (number uint64, ok bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.removed[id] = true
	room := r.rooms[id]
	if room == nil {
		return 0, false
	}
	if room.owner != nil {
		room.owner.control.Removed()
		room.owner = nil
	}
	r.remove(room)
	return room.number, true
}

// Stats conta todas as salas, inclusive as escondidas, sem dizer quais são.
type Stats struct {
	Open        int
	Listed      int // as que o List devolve
	Hidden      int
	WaitingHost int
	People      int
}

func (r *Registry) Stats() Stats {
	r.mu.Lock()
	defer r.mu.Unlock()
	stats := Stats{Open: len(r.rooms)}
	for _, room := range r.rooms {
		stats.People += room.connected
		if room.owner != nil {
			stats.People++
		} else {
			stats.WaitingHost++
		}
		if !room.details.Listed {
			stats.Hidden++
		} else if room.owner != nil {
			stats.Listed++
		}
	}
	return stats
}

// List devolve as salas visíveis e com anfitrião, da mais antiga para a mais nova.
func (r *Registry) List() []Entry {
	r.mu.Lock()
	defer r.mu.Unlock()

	visible := make([]*room, 0, len(r.rooms))
	for _, room := range r.rooms {
		if room.details.Listed && room.owner != nil {
			visible = append(visible, room)
		}
	}
	slices.SortFunc(visible, func(a, b *room) int { return int(a.number) - int(b.number) })

	entries := make([]Entry, len(visible))
	for i, room := range visible {
		people := min(1+room.connected, room.details.Capacity)
		entries[i] = Entry{ID: room.id, People: people, Details: room.details}
	}
	return entries
}

// KeepClean esquece as salas abandonadas até o ctx acabar.
func (r *Registry) KeepClean(ctx context.Context) {
	ticker := time.NewTicker(sweepInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			r.sweep()
		}
	}
}

func (r *Registry) sweep() {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, room := range r.rooms {
		if room.owner == nil && r.now().Sub(room.lostAt) >= returnWindow {
			r.remove(room)
		}
	}
}

// Daqui para baixo, quem chama precisa ter travado r.mu.

// checkRoom conta também as salas que esperam o dono voltar. Sem isso, criar e cair em seguida
// renderia salas sem fim.
func (r *Registry) checkRoom(address string) error {
	yours := 0
	for _, room := range r.rooms {
		if room.address == address {
			yours++
		}
	}
	switch {
	case yours >= maxRoomsPerAddress:
		return ErrTooManyYours
	case len(r.rooms) >= maxRooms:
		return ErrTooManyRooms
	}
	return nil
}

func (r *Registry) add(id, address string) *room {
	r.lastNumber++
	created := &room{id: id, number: r.lastNumber, address: address}
	created.closed, created.markClose = context.WithCancel(context.Background())
	r.rooms[id] = created
	return created
}

func (r *Registry) remove(room *room) {
	delete(r.rooms, room.id)
	room.markClose()
}

func (r *Registry) occupy(room *room, details Details, control Control) *Session {
	session := &Session{registry: r, room: room, control: control}
	room.details = details
	room.owner = session
	return session
}
