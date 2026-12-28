package web

import (
	"context"
	"net/http"

	"github.com/coder/websocket"

	"github.com/SrShadowy/draw_server/internal/wire"
)

// channel recebe a conexão que o anfitrião abre para um convidado e a entrega a quem atende ele.
func (s *Server) channel(w http.ResponseWriter, r *http.Request) {
	s.accept(w, r, func(ctx context.Context, conn *websocket.Conn, _ string) {
		door, err := s.redeemTicket(ctx, conn)
		if err != nil {
			s.refuseIfCode(ctx, conn, err)
			return
		}
		door.channel <- conn
		<-door.done // sair daqui fecharia a conexão que o convidado está usando
	})
}

func (s *Server) redeemTicket(ctx context.Context, conn *websocket.Conn) (*doorway, error) {
	data, err := s.readFirst(ctx, conn)
	if err != nil {
		return nil, err
	}
	ticket, err := wire.DecodeChannel(data)
	if err != nil {
		return nil, err
	}
	door, ok := s.tickets.redeem(ticket)
	if !ok {
		return nil, wire.TicketInvalid
	}
	return door, nil
}
