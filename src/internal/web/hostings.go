package web

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/SrShadowy/draw_server/internal/limit"
	"github.com/SrShadowy/draw_server/internal/wire"
)

func (s *Server) hostings(w http.ResponseWriter, r *http.Request) {
	if wantsHTML(r) {
		serveHTML(w, hostingsPage, "no-store")
		return
	}
	if !s.limits.listings.Allow(clientAddress(r, s.options.AddressHeader)) {
		s.refused.Add(1)
		refuseHTTP(w, limit.ErrTooMany)
		return
	}

	entries := s.rooms.List()
	list := wire.Hostings{Version: wire.Version, Rooms: make([]wire.Hosting, len(entries))}
	for i, entry := range entries {
		list.Rooms[i] = wire.Hosting{
			ID:       entry.ID,
			Name:     entry.Name,
			Host:     entry.Host,
			People:   entry.People,
			Capacity: entry.Capacity,
			Locked:   entry.Locked,
			Protocol: entry.Protocol,
		}
	}

	body, err := json.Marshal(list)
	if err != nil {
		slog.Error("montar a lista de salas", "erro", err)
		http.Error(w, "falha ao montar a lista", http.StatusInternalServerError)
		return
	}

	header := w.Header()
	header.Set("Content-Type", "application/json; charset=utf-8")
	header.Set("Cache-Control", "no-cache") // pode guardar, desde que pergunte se mudou
	header.Set("ETag", fmt.Sprintf(`"%x"`, sha256.Sum256(body)))
	// O ServeContent compara o ETag e responde 304 sozinho.
	http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(body))
}
