package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/coder/websocket"

	"github.com/SrShadowy/draw_server/internal/wire"
)

// accept abre o WebSocket e cuida do que vale para todos: limite de conexões, despedida ao desligar
// e limpeza. O serve roda até a conversa acabar.
func (s *Server) accept(w http.ResponseWriter, r *http.Request, serve func(ctx context.Context, conn *websocket.Conn, address string)) {
	address := clientAddress(r, s.options.AddressHeader)
	release, err := s.limits.connections.Take(address)
	if err != nil {
		s.refused.Add(1)
		refuseHTTP(w, err)
		return
	}
	defer release()
	s.sockets.Add(1)
	defer s.sockets.Done()

	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		return // a biblioteca já respondeu com a recusa
	}
	defer conn.CloseNow()
	conn.SetReadLimit(wire.MaxTextBytes)

	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	forget := context.AfterFunc(s.stopping, func() {
		conn.Close(websocket.StatusGoingAway, "servidor reiniciando")
	})
	defer forget()

	serve(ctx, conn, address)
}

func (s *Server) readFirst(ctx context.Context, conn *websocket.Conn) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, s.firstMessageTimeout)
	defer cancel()
	return readText(ctx, conn)
}

func readText(ctx context.Context, conn *websocket.Conn) ([]byte, error) {
	kind, data, err := conn.Read(ctx)
	if err != nil {
		return nil, fmt.Errorf("ler mensagem: %w", err)
	}
	if kind != websocket.MessageText {
		return nil, wire.BadRequest
	}
	return data, nil
}

func writeJSON(ctx context.Context, conn *websocket.Conn, message any) error {
	data, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("montar mensagem: %w", err)
	}
	ctx, cancel := context.WithTimeout(ctx, writeTimeout)
	defer cancel()
	if err := conn.Write(ctx, websocket.MessageText, data); err != nil {
		return fmt.Errorf("enviar mensagem: %w", err)
	}
	return nil
}

// refuse diz o motivo e fecha. Se a mensagem não chegar, resta fechar do mesmo jeito.
func refuse(ctx context.Context, conn *websocket.Conn, code wire.Code) {
	writeJSON(ctx, conn, wire.NewErrorMessage(code))
	conn.Close(websocket.StatusPolicyViolation, string(code))
}

// keepPinging derruba a conexão de quem sumiu sem se despedir. Só funciona com alguém lendo a
// conexão ao mesmo tempo, porque é a leitura que recebe a resposta.
func (s *Server) keepPinging(ctx context.Context, conn *websocket.Conn) {
	ticker := time.NewTicker(s.pingInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		if err := s.ping(ctx, conn); err != nil {
			conn.CloseNow()
			return
		}
	}
}

func (s *Server) ping(ctx context.Context, conn *websocket.Conn) error {
	ctx, cancel := context.WithTimeout(ctx, s.pingTimeout)
	defer cancel()
	return conn.Ping(ctx)
}

// refuseIfCode explica a recusa quando o erro é do contrato. Nos outros a conexão já se foi.
func (s *Server) refuseIfCode(ctx context.Context, conn *websocket.Conn, err error) {
	var code wire.Code
	if errors.As(err, &code) {
		s.refused.Add(1)
		refuse(ctx, conn, code)
	}
}
