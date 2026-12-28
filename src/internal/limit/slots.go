// Package limit impede que uma pessoa gaste o que é de todos.
package limit

import (
	"errors"
	"sync"
)

var (
	ErrFull    = errors.New("limite total atingido")
	ErrTooMany = errors.New("limite deste endereço atingido")
)

// Slots limita quantas coisas existem ao mesmo tempo: no total e por endereço.
type Slots struct {
	total      int
	perAddress int

	mu   sync.Mutex
	used int
	by   map[string]int
}

func NewSlots(total, perAddress int) *Slots {
	return &Slots{total: total, perAddress: perAddress, by: map[string]int{}}
}

// Take ocupa um lugar. Sem erro, quem chamou precisa chamar release uma vez.
func (s *Slots) Take(address string) (release func(), err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.by[address] >= s.perAddress {
		return nil, ErrTooMany
	}
	if s.used >= s.total {
		return nil, ErrFull
	}
	s.used++
	s.by[address]++
	return func() { s.release(address) }, nil
}

func (s *Slots) Used() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.used
}

func (s *Slots) release(address string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.used--
	s.by[address]--
	if s.by[address] == 0 {
		delete(s.by, address)
	}
}
