// Package relay cola dois WebSockets e copia bytes entre eles, sem olhar o conteúdo.
package relay

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"
)

const (
	bufferBytes = 32 << 10

	// Quem não lê nada por este tempo perde a conexão, em vez de segurar a outra ponta para sempre.
	writeTimeout = 30 * time.Second

	// O DRAW manda um ping a cada 5 s; este silêncio só acontece se a ponta sumiu.
	silenceTimeout = 2 * time.Minute
)

var errNotBinary = errors.New("chegou texto no meio do repasse")

type Relay struct {
	Stopping context.Context // quando acaba, a despedida pede para reconectar
	Carried  atomic.Int64    // bytes entregues por todos os repasses
}

// Join copia nos dois sentidos até uma ponta sair e então fecha as duas. Devolve quantos bytes
// vieram de cada uma.
func (r *Relay) Join(ctx context.Context, a, b *websocket.Conn) (fromA, fromB int64) {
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
	Close(r.farewell(<-ended), a, b)
	<-ended
	return fromA, fromB
}

// Close se despede das duas pontas ao mesmo tempo, para uma lenta não atrasar a outra.
func Close(status websocket.StatusCode, a, b *websocket.Conn) {
	var both sync.WaitGroup
	both.Go(func() { a.Close(status, "") })
	both.Go(func() { b.Close(status, "") })
	both.Wait()
}

func (r *Relay) farewell(reason error) websocket.StatusCode {
	switch {
	case r.Stopping.Err() != nil:
		return websocket.StatusGoingAway
	case errors.Is(reason, errNotBinary):
		return websocket.StatusPolicyViolation
	}
	return websocket.StatusNormalClosure
}

// forward só lê o próximo pedaço depois de entregar o anterior. É isso que faz o TCP segurar quem
// envia quando quem recebe está lento, sem a memória crescer aqui.
func (r *Relay) forward(ctx context.Context, to, from *websocket.Conn) (total int64, err error) {
	buffer := make([]byte, bufferBytes)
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

	for {
		// Mensagem maior que o buffer sai em pedaços: no contrato, a divisão não significa nada.
		n, readErr := io.ReadFull(message, buffer)
		if n > 0 {
			if err := write(ctx, to, buffer[:n]); err != nil {
				return sent, err
			}
			sent += int64(n)
		}
		switch {
		case errors.Is(readErr, io.EOF), errors.Is(readErr, io.ErrUnexpectedEOF):
			return sent, nil
		case readErr != nil:
			return sent, fmt.Errorf("ler mensagem: %w", readErr)
		}
	}
}

func write(ctx context.Context, to *websocket.Conn, data []byte) error {
	ctx, cancel := context.WithTimeout(ctx, writeTimeout)
	defer cancel()
	if err := to.Write(ctx, websocket.MessageBinary, data); err != nil {
		return fmt.Errorf("entregar mensagem: %w", err)
	}
	return nil
}
