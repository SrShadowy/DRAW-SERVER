package web

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/SrShadowy/draw_server/internal/limit"
)

// Palpites de partida, a rever com medição (docs/ARQUITETURA.md).
const (
	maxConnections = 500
	// Três salas cheias da mesma casa: cada uma usa o controle e sete canais, mais folga.
	maxConnectionsPerAddress = 30

	rateWindow = time.Minute
	// O DRAW consulta a cada 30 s. A folga é para o botão Atualizar e mais gente na mesma casa.
	maxListingsPerWindow = 60
	maxJoinsPerWindow    = 30
	maxGuessesPerWindow  = 10
)

type limits struct {
	connections *limit.Slots
	listings    *limit.Rate
	joins       *limit.Rate
	guesses     *limit.Rate // convites, chaves de dono e do administrador que não existem
}

func defaultLimits() limits {
	return limits{
		connections: limit.NewSlots(maxConnections, maxConnectionsPerAddress),
		listings:    limit.NewRate(maxListingsPerWindow, rateWindow),
		joins:       limit.NewRate(maxJoinsPerWindow, rateWindow),
		guesses:     limit.NewRate(maxGuessesPerWindow, rateWindow),
	}
}

// refuseHTTP recusa antes de o WebSocket existir: responder o erro completo a quem está abusando
// custaria mais do que ele gastou.
func refuseHTTP(w http.ResponseWriter, reason error) {
	status := http.StatusTooManyRequests
	if errors.Is(reason, limit.ErrFull) {
		status = http.StatusServiceUnavailable
	}
	w.Header().Set("Retry-After", strconv.Itoa(int(rateWindow.Seconds())))
	http.Error(w, reason.Error(), status)
}
