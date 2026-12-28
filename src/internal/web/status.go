package web

import (
	"encoding/json"
	"log/slog"
	"math"
	"net/http"

	"github.com/SrShadowy/draw_server/internal/limit"
	"github.com/SrShadowy/draw_server/internal/usage"
)

const bytesPerMB = 1e6 // como a hospedagem conta o tráfego

type status struct {
	UptimeSeconds int64         `json:"uptime_seconds"`
	Rooms         roomStatus    `json:"rooms"`
	PeopleOnline  int           `json:"people_online"`
	Connections   int           `json:"connections"`
	Refused       int64         `json:"refused"`
	Traffic       trafficStatus `json:"traffic"`
	CPU           cpuStatus     `json:"cpu"`
	Memory        memoryStatus  `json:"memory"`
}

type roomStatus struct {
	Open        int `json:"open"`
	Listed      int `json:"listed"`
	Hidden      int `json:"hidden"`
	WaitingHost int `json:"waiting_host"`
}

type trafficStatus struct {
	RelayedMB float64 `json:"relayed_mb"`
}

// Em porcentagem de um núcleo. O limite some da resposta quando a hospedagem não o informa.
type cpuStatus struct {
	NowPercent     float64 `json:"now_percent"`
	AveragePercent float64 `json:"average_percent"`
	LimitPercent   float64 `json:"limit_percent,omitempty"`
}

type memoryStatus struct {
	NowMB   float64 `json:"now_mb"`
	PeakMB  float64 `json:"peak_mb"`
	LimitMB float64 `json:"limit_mb,omitempty"`
}

// status mostra como o servidor está. É aberto a todos: traz só totais, sem ID, nome nem endereço.
func (s *Server) status(w http.ResponseWriter, r *http.Request) {
	if wantsHTML(r) {
		serveHTML(w, statusPage, "no-store")
		return
	}
	if !s.limits.listings.Allow(clientAddress(r, s.options.AddressHeader)) {
		s.refused.Add(1)
		refuseHTTP(w, limit.ErrTooMany)
		return
	}

	used, err := s.usage.Read()
	if err != nil {
		slog.Error("medir o consumo", "erro", err)
		http.Error(w, "falha ao medir o consumo", http.StatusInternalServerError)
		return
	}
	body, err := json.MarshalIndent(s.currentStatus(used), "", "  ")
	if err != nil {
		slog.Error("montar o status", "erro", err)
		http.Error(w, "falha ao montar o status", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Write(append(body, '\n')) // se quem perguntou já foi embora, não há a quem avisar
}

func (s *Server) currentStatus(used usage.Snapshot) status {
	rooms := s.rooms.Stats()
	return status{
		UptimeSeconds: int64(used.Uptime.Seconds()),
		Rooms: roomStatus{
			Open:        rooms.Open,
			Listed:      rooms.Open - rooms.Hidden,
			Hidden:      rooms.Hidden,
			WaitingHost: rooms.WaitingHost,
		},
		PeopleOnline: rooms.People,
		Connections:  s.limits.connections.Used(),
		Refused:      s.refused.Load(),
		Traffic:      trafficStatus{RelayedMB: megabytes(s.relays.Carried.Load())},
		CPU: cpuStatus{
			NowPercent:     round(used.CPUNow),
			AveragePercent: round(used.CPUAverage),
			LimitPercent:   round(used.CPULimit),
		},
		Memory: memoryStatus{
			NowMB:   megabytes(used.MemoryBytes),
			PeakMB:  megabytes(used.MemoryPeakBytes),
			LimitMB: megabytes(used.MemoryLimitBytes),
		},
	}
}

func megabytes(bytes int64) float64 { return round(float64(bytes) / bytesPerMB) }

// round deixa duas casas: o suficiente para ver movimento sem virar ruído.
func round(value float64) float64 { return math.Round(value*100) / 100 }
