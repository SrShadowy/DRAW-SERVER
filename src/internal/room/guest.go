package room

import "context"

// Guest é o lugar de um convidado na sala, do momento em que bate na porta até sair.
type Guest struct {
	registry  *Registry
	room      *room
	control   Control
	connected bool
	left      bool
}

// Enter reserva um lugar na sala. Quem recebe o Guest precisa chamar Leave.
func (r *Registry) Enter(id string) (*Guest, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	room := r.rooms[id]
	switch {
	case room == nil:
		return nil, ErrNotFound
	case room.owner == nil:
		return nil, ErrNoHost
	case room.guests >= maxGuests:
		return nil, ErrFull
	}
	room.guests++
	return &Guest{registry: r, room: room, control: room.owner.control}, nil
}

func (g *Guest) RoomNumber() uint64 { return g.room.number }

// RoomClosed acaba quando a sala deixa de existir, e não quando o anfitrião só caiu.
func (g *Guest) RoomClosed() context.Context { return g.room.closed }

// Knock avisa o anfitrião, que usa o ingresso para abrir o canal deste convidado.
func (g *Guest) Knock(ticket, address string) error {
	return g.control.Knock(ticket, visitorCode(g.registry.secret, g.room.id, address))
}

// Connected passa a contar o convidado na lista de salas.
func (g *Guest) Connected() {
	g.registry.mu.Lock()
	defer g.registry.mu.Unlock()
	if !g.connected && !g.left {
		g.connected = true
		g.room.connected++
	}
}

func (g *Guest) Leave() {
	g.registry.mu.Lock()
	defer g.registry.mu.Unlock()
	if g.left {
		return
	}
	g.left = true
	g.room.guests--
	if g.connected {
		g.room.connected--
	}
}
