package room

// Session é a posse de uma sala por uma conexão do anfitrião. Se ele voltar por outra, a sessão
// antiga perde o efeito e o que ela fizer depois é ignorado.
type Session struct {
	registry *Registry
	room     *room
	control  Control
}

func (s *Session) ID() string { return s.room.id }

// Number identifica a sala no log. Ao contrário do ID, não serve para entrar.
func (s *Session) Number() uint64 { return s.room.number }

func (s *Session) OwnerKey() string { return ownerKey(s.registry.secret, s.room.id) }

// Leave avisa que o anfitrião caiu. A sala some da lista e espera a volta dele.
func (s *Session) Leave() {
	s.registry.mu.Lock()
	defer s.registry.mu.Unlock()
	if s.room.owner == s {
		s.room.owner = nil
		s.room.lostAt = s.registry.now()
	}
}

// Close encerra a sala de vez.
func (s *Session) Close() {
	s.registry.mu.Lock()
	defer s.registry.mu.Unlock()
	if s.room.owner == s {
		s.room.owner = nil
		s.registry.remove(s.room)
	}
}
