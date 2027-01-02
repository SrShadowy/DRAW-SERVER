package web

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"

	"github.com/SrShadowy/draw_server/internal/wire"
)

// Curto: quem não está lendo não pode atrasar o fechamento por causa de uma gentileza.
const goodbyeTimeout = 2 * time.Second

// socket é um WebSocket que sabe se despedir. O intermediário do Render engole o Close do servidor e
// deixa o cliente esperando uns 20 s; texto ele entrega na hora. Por isso a despedida vai também em
// texto, mas só para quem avisou que a entende: o DRAW antigo a tomaria por erro.
type socket struct {
	*websocket.Conn
	wantsGoodbye atomic.Bool
	ending       sync.Once
}

// end se despede e fecha. Vale a primeira chamada; as outras esperam ela terminar.
func (s *socket) end(status websocket.StatusCode, reason string) {
	s.ending.Do(func() {
		if s.wantsGoodbye.Load() {
			ctx, cancel := context.WithTimeout(context.Background(), goodbyeTimeout)
			defer cancel()
			writeJSON(ctx, s, wire.NewGoodbye(int(status))) // se não chegar, resta o Close
		}
		s.Close(status, reason)
	})
}

// endBoth se despede das duas pontas ao mesmo tempo, para uma lenta não atrasar a outra.
func endBoth(status websocket.StatusCode, a, b *socket) {
	var both sync.WaitGroup
	both.Go(func() { a.end(status, "") })
	both.Go(func() { b.end(status, "") })
	both.Wait()
}

// refuse diz o motivo e fecha. O erro já é a despedida: outra só confundiria.
func refuse(ctx context.Context, conn *socket, code wire.Code) {
	writeJSON(ctx, conn, wire.NewErrorMessage(code))
	conn.wantsGoodbye.Store(false)
	conn.end(websocket.StatusPolicyViolation, string(code))
}
