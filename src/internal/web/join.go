package web

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/coder/websocket"

	"github.com/SrShadowy/draw_server/internal/relay"
	"github.com/SrShadowy/draw_server/internal/room"
	"github.com/SrShadowy/draw_server/internal/wire"
)

// join atende o convidado: acha a sala, chama o anfitrião e, quando ele abre o canal, repassa.
func (s *Server) join(w http.ResponseWriter, r *http.Request) {
	s.accept(w, r, func(ctx context.Context, conn *websocket.Conn, address string) {
		guest, err := s.enterRoom(ctx, conn, address)
		if err != nil {
			s.refuseIfCode(ctx, conn, err)
			return
		}
		defer guest.Leave()

		ticket, door := s.tickets.issue()
		defer close(door.done)
		defer s.tickets.revoke(ticket)

		channel, err := s.callHost(ctx, guest, ticket, address, door)
		if err != nil {
			s.refuseIfCode(ctx, conn, err)
			return
		}
		if err := writeJSON(ctx, conn, wire.NewReady()); err != nil {
			return
		}
		s.relay(ctx, guest, conn, channel)
	})
}

func (s *Server) enterRoom(ctx context.Context, conn *websocket.Conn, address string) (*room.Guest, error) {
	data, err := s.readFirst(ctx, conn)
	if err != nil {
		return nil, err
	}
	id, err := wire.DecodeJoin(data)
	if err != nil {
		return nil, err
	}

	// Antes de procurar: quem errou demais não pode continuar descobrindo quais salas existem.
	if s.limits.guesses.Exhausted(address) || !s.limits.joins.Allow(address) {
		return nil, wire.RateLimited
	}
	guest, err := s.rooms.Enter(id)
	switch {
	case errors.Is(err, room.ErrNotFound):
		s.limits.guesses.Allow(address)
		return nil, wire.RoomNotFound
	case errors.Is(err, room.ErrNoHost):
		return nil, wire.HostUnavailable
	case errors.Is(err, room.ErrFull):
		return nil, wire.RoomFull
	}
	return guest, err
}

// callHost devolve o canal que o anfitrião abriu, já avisado de que pode começar.
func (s *Server) callHost(ctx context.Context, guest *room.Guest, ticket, address string, door *doorway) (*websocket.Conn, error) {
	if err := guest.Knock(ticket, address); err != nil {
		return nil, wire.HostUnavailable
	}

	patience := time.NewTimer(s.channelTimeout)
	defer patience.Stop()
	select {
	case channel := <-door.channel:
		if err := writeJSON(ctx, channel, wire.NewReady()); err != nil {
			return nil, wire.HostUnavailable
		}
		return channel, nil
	case <-patience.C:
		return nil, wire.HostUnavailable
	case <-guest.RoomClosed().Done():
		return nil, wire.RoomNotFound
	case <-s.stopping.Done():
		return nil, s.stopping.Err()
	}
}

func (s *Server) relay(ctx context.Context, guest *room.Guest, conn, channel *websocket.Conn) {
	conn.SetReadLimit(wire.MaxDataBytes)
	channel.SetReadLimit(wire.MaxDataBytes)
	forget := context.AfterFunc(guest.RoomClosed(), func() {
		relay.Close(websocket.StatusNormalClosure, conn, channel)
	})
	defer forget()

	log := slog.With("sala", guest.RoomNumber())
	guest.Connected()
	log.Info("convidado entrou")
	fromGuest, fromHost := s.relays.Join(ctx, conn, channel)
	log.Info("convidado saiu", "bytes_do_convidado", fromGuest, "bytes_do_anfitrião", fromHost)
}
