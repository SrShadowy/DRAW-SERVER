package web

import (
	"context"
	"log/slog"
	"time"
)

const reportInterval = 5 * time.Minute

// Report resume o movimento no log. Na hospedagem não há terminal, então é o que resta para
// entender um problema. Sem movimento, não escreve nada.
func (s *Server) Report(ctx context.Context) {
	ticker := time.NewTicker(reportInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.report()
		}
	}
}

// reported guarda os totais do último resumo, para o próximo mostrar só a diferença.
type reported struct {
	refused, carried int64
}

func (s *Server) report() {
	rooms, connections := s.rooms.Stats().Open, s.limits.connections.Used()
	total := reported{refused: s.refused.Load(), carried: s.relays.Carried.Load()}
	refused, carried := total.refused-s.reported.refused, total.carried-s.reported.carried
	s.reported = total
	if rooms == 0 && connections == 0 && refused == 0 && carried == 0 {
		return
	}
	slog.Info("movimento", "salas", rooms, "conexões", connections, "recusas", refused,
		"MB_repassados", megabytes(carried))
}
