package web

import (
	"crypto/hmac"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/SrShadowy/draw_server/internal/limit"
	"github.com/SrShadowy/draw_server/internal/wire"
)

// removeRoom tira uma sala do ar. O ID vem no corpo, e não no endereço, para não parar em log.
func (s *Server) removeRoom(w http.ResponseWriter, r *http.Request) {
	address := clientAddress(r, s.options.AddressHeader)
	if s.limits.guesses.Exhausted(address) {
		refuseHTTP(w, limit.ErrTooMany)
		return
	}
	key, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !hmac.Equal([]byte(key), []byte(s.options.AdminKey)) {
		s.limits.guesses.Allow(address)
		http.Error(w, "chave de administrador inválida", http.StatusUnauthorized)
		return
	}

	var request struct {
		ID string `json:"id"`
	}
	body := http.MaxBytesReader(w, r.Body, wire.MaxTextBytes)
	if json.NewDecoder(body).Decode(&request) != nil || request.ID == "" {
		http.Error(w, `mande {"id": "..."}`, http.StatusBadRequest)
		return
	}
	number, ok := s.rooms.Remove(request.ID)
	if !ok {
		http.Error(w, "essa sala não está aberta; o ID ficou bloqueado mesmo assim", http.StatusNotFound)
		return
	}
	slog.Info("sala removida pelo administrador", "sala", number)
	io.WriteString(w, "removida\n") // se quem pediu já foi embora, a sala saiu do ar do mesmo jeito
}
