package limit

import (
	"sync"
	"time"
)

// Rate limita quantas vezes cada endereço faz algo por janela de tempo. A janela é a mesma para
// todos: quando vira, as contagens somem juntas, e não sobra endereço antigo para limpar. Em troca,
// quem age bem na virada consegue até o dobro.
type Rate struct {
	max    int
	window time.Duration
	now    func() time.Time

	mu      sync.Mutex
	started time.Time
	counts  map[string]int
}

func NewRate(max int, window time.Duration) *Rate {
	return &Rate{max: max, window: window, now: time.Now, counts: map[string]int{}}
}

// Allow conta mais uma vez e diz se ainda cabe.
func (r *Rate) Allow(address string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.turnWindow()
	if r.counts[address] >= r.max {
		return false
	}
	r.counts[address]++
	return true
}

// Exhausted diz se o endereço já gastou tudo, sem contar mais uma.
func (r *Rate) Exhausted(address string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.turnWindow()
	return r.counts[address] >= r.max
}

func (r *Rate) turnWindow() {
	if now := r.now(); now.Sub(r.started) >= r.window {
		r.started = now
		clear(r.counts)
	}
}
