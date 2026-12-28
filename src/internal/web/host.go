package web

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/coder/websocket"

	"github.com/SrShadowy/draw_server/internal/room"
	"github.com/SrShadowy/draw_server/internal/wire"
)

// hostControl leva os avisos da sala até o anfitrião. O ctx é o da conexão dele: com o do convidado,
// alguém que desistisse no meio do aviso derrubaria a sala.
type hostControl struct {
	ctx     context.Context
	conn    *websocket.Conn
	created chan struct{} // fecha quando o anfitrião já sabe qual é a sala
}

func (h *hostControl) Knock(ticket, visitor string) error {
	// A sala existe um instante antes de o anfitrião saber dela, e um convidado pode ser mais rápido.
	select {
	case <-h.created:
		return writeJSON(h.ctx, h.conn, wire.NewKnock(ticket, visitor))
	case <-h.ctx.Done():
		return h.ctx.Err()
	}
}

func (h *hostControl) Replaced() {
	// Em paralelo: a conexão antiga pode estar morta, e a nova não deve esperar por ela.
	go h.conn.Close(websocket.StatusPolicyViolation, "outra conexão assumiu a sala")
}

func (h *hostControl) Removed() {
	go refuse(h.ctx, h.conn, wire.RoomRemoved)
}

// host atende a conexão de controle: enquanto ela vive, a sala tem anfitrião.
func (s *Server) host(w http.ResponseWriter, r *http.Request) {
	s.accept(w, r, func(ctx context.Context, conn *websocket.Conn, address string) {
		session, err := s.openRoom(ctx, conn, address)
		if err != nil {
			s.refuseIfCode(ctx, conn, err)
			return
		}
		log := slog.With("sala", session.Number())
		log.Info("anfitrião entrou")

		go s.keepPinging(ctx, conn)
		if err := followHost(ctx, conn); err != nil {
			session.Leave()
			s.refuseIfCode(ctx, conn, err)
			log.Info("anfitrião saiu sem fechar a sala")
			return
		}
		session.Close()
		conn.Close(websocket.StatusNormalClosure, "")
		log.Info("sala fechada pelo anfitrião")
	})
}

func (s *Server) openRoom(ctx context.Context, conn *websocket.Conn, address string) (*room.Session, error) {
	data, err := s.readFirst(ctx, conn)
	if err != nil {
		return nil, err
	}
	create, err := wire.DecodeCreate(data)
	if err != nil {
		return nil, err
	}

	details := room.Details{
		Name:     create.Name,
		Host:     create.Host,
		Capacity: create.Capacity,
		Locked:   create.Locked,
		Listed:   create.Listed,
		Protocol: create.Protocol,
	}
	control := &hostControl{ctx: ctx, conn: conn, created: make(chan struct{})}

	var session *room.Session
	switch {
	case !create.Returning():
		session, err = s.rooms.Open(details, address, control)
	case s.limits.guesses.Exhausted(address):
		return nil, wire.RateLimited
	default:
		session, err = s.rooms.Reopen(create.ID, create.OwnerKey, details, address, control)
	}
	if err != nil {
		return nil, s.explainHost(err, address)
	}

	if err := writeJSON(ctx, conn, wire.NewCreated(session.ID(), session.OwnerKey())); err != nil {
		session.Leave()
		return nil, err
	}
	close(control.created)
	return session, nil
}

func (s *Server) explainHost(err error, address string) error {
	switch {
	case errors.Is(err, room.ErrNotOwner):
		s.limits.guesses.Allow(address)
		return wire.OwnerKeyInvalid
	case errors.Is(err, room.ErrRemoved):
		return wire.RoomRemoved
	case errors.Is(err, room.ErrTooManyYours):
		return wire.RateLimited
	case errors.Is(err, room.ErrTooManyRooms):
		return wire.ServerFull
	}
	return err
}

// followHost volta sem erro só quando o anfitrião pede para fechar a sala.
func followHost(ctx context.Context, conn *websocket.Conn) error {
	for {
		data, err := readText(ctx, conn)
		if err != nil {
			return err
		}
		message, err := wire.DecodeHostMessage(data)
		if err != nil {
			return err
		}
		if message == wire.Close {
			return nil
		}
	}
}
