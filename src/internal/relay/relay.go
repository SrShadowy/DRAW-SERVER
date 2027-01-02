// Package relay cola dois WebSockets e copia bytes entre eles, sem olhar o conteúdo.
package relay

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"
)

const (
	// Quem não lê nada por este tempo perde a conexão, em vez de segurar a outra ponta para sempre.
	writeTimeout = 30 * time.Second

	// O DRAW manda um ping a cada 5 s; este silêncio só acontece se a ponta sumiu.
	silenceTimeout = 2 * time.Minute
)

var (
	errNotBinary = errors.New("chegou texto no meio do repasse")
	errTooBig    = errors.New("mensagem maior que o teto do repasse")
)

type Relay struct {
	Stopping context.Context // quando acaba, a despedida pede para reconectar
	Carried  atomic.Int64    // bytes entregues por todos os repasses

	// O SetReadLimit das pontas precisa ser pelo menos este.
	MaxMessageBytes int
}

// Join copia nos dois sentidos até uma ponta sair e então chama end, que precisa fechar as duas. Devolve
// quantos bytes vieram de cada uma.
func (r *Relay) Join(ctx context.Context, a, b *websocket.Conn, end func(websocket.StatusCode)) (fromA, fromB int64) {
	ended := make(chan error, 2)
	go func() {
		var err error
		fromA, err = r.forward(ctx, b, a)
		ended <- err
	}()
	go func() {
		var err error
		fromB, err = r.forward(ctx, a, b)
		ended <- err
	}()

	// Fechar antes de esperar o segundo: ele pode estar parado escrevendo para quem não lê.
	end(r.farewell(<-ended))
	<-ended
	return fromA, fromB
}

func (r *Relay) farewell(reason error) websocket.StatusCode {
	switch {
	case r.Stopping.Err() != nil:
		return websocket.StatusGoingAway
	case errors.Is(reason, errNotBinary):
		return websocket.StatusPolicyViolation
	case errors.Is(reason, errTooBig):
		return websocket.StatusMessageTooBig
	}
	return websocket.StatusNormalClosure
}

// forward só lê o próximo pedaço depois de entregar o anterior. É isso que faz o TCP segurar quem
// envia quando quem recebe está lento, sem a memória crescer aqui.
func (r *Relay) forward(ctx context.Context, to, from *websocket.Conn) (total int64, err error) {
	buffer := make([]byte, r.MaxMessageBytes+1) // o byte a mais denuncia quem passou do teto
	for {
		sent, err := forwardMessage(ctx, to, from, buffer)
		total += sent
		r.Carried.Add(sent)
		if err != nil {
			return total, err
		}
	}
}

func forwardMessage(ctx context.Context, to, from *websocket.Conn, buffer []byte) (sent int64, err error) {
	readCtx, cancel := context.WithTimeout(ctx, silenceTimeout)
	defer cancel()
	kind, message, err := from.Reader(readCtx)
	if err != nil {
		return 0, fmt.Errorf("esperar mensagem: %w", err)
	}
	if kind != websocket.MessageBinary {
		return 0, errNotBinary
	}

	// Inteira antes de repassar: a que passa do teto não pode chegar pela metade do outro lado.
	n, err := io.ReadFull(message, buffer)
	switch {
	case err == nil: // encheu até o byte a mais
		return 0, errTooBig
	case errors.Is(err, io.EOF): // vazia
		return 0, nil
	case !errors.Is(err, io.ErrUnexpectedEOF):
		return 0, fmt.Errorf("ler mensagem: %w", err)
	}
	if err := write(ctx, to, buffer[:n]); err != nil {
		return 0, err
	}
	return int64(n), nil
}

func write(ctx context.Context, to *websocket.Conn, data []byte) error {
	ctx, cancel := context.WithTimeout(ctx, writeTimeout)
	defer cancel()
	if err := to.Write(ctx, websocket.MessageBinary, data); err != nil {
		return fmt.Errorf("entregar mensagem: %w", err)
	}
	return nil
}
