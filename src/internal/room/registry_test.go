package room

import (
	"errors"
	"strings"
	"testing"
	"time"
)

const home = "203.0.113.1"

var (
	testSecret = []byte("um segredo só para os testes, ok?")
	visible    = Details{Name: "Desenho livre", Host: "Shadowy", Capacity: 8, Listed: true, Protocol: 15}
)

// fakeControl faz o papel da conexão do anfitrião.
type fakeControl struct {
	replaced bool
	removed  bool
	visitors []string
}

func (f *fakeControl) Replaced() { f.replaced = true }
func (f *fakeControl) Removed()  { f.removed = true }

func (f *fakeControl) Knock(_, visitor string) error {
	f.visitors = append(f.visitors, visitor)
	return nil
}

// testRegistry usa um relógio que só anda quando o teste manda.
func testRegistry() (registry *Registry, advance func(time.Duration)) {
	now := time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)
	registry = NewRegistry(testSecret)
	registry.now = func() time.Time { return now }
	return registry, func(d time.Duration) { now = now.Add(d) }
}

func open(t *testing.T, registry *Registry, details Details, control Control) *Session {
	t.Helper()
	session, err := registry.Open(details, home, control)
	if err != nil {
		t.Fatal(err)
	}
	return session
}

func TestIDUsesOnlyClearCharacters(t *testing.T) {
	seen := map[string]bool{}
	for range 1000 {
		id := newID()
		if len(id) != idLength || strings.Trim(id, idAlphabet) != "" {
			t.Fatalf("ID fora do formato: %q", id)
		}
		if seen[id] {
			t.Fatalf("ID repetido em mil sorteios: %q", id)
		}
		seen[id] = true
	}
}

func TestListShowsOldestFirst(t *testing.T) {
	registry, _ := testRegistry()
	for _, name := range []string{"primeira", "segunda", "terceira"} {
		details := visible
		details.Name = name
		open(t, registry, details, &fakeControl{})
	}
	var names []string
	for _, entry := range registry.List() {
		names = append(names, entry.Name)
	}
	if got := strings.Join(names, " "); got != "primeira segunda terceira" {
		t.Errorf("ordem: %s", got)
	}
}

func TestHiddenRoomIsNotListed(t *testing.T) {
	registry, _ := testRegistry()
	hidden := visible
	hidden.Listed = false
	open(t, registry, hidden, &fakeControl{})
	if entries := registry.List(); len(entries) != 0 {
		t.Errorf("a sala escondida apareceu: %+v", entries)
	}
}

func TestRoomWithoutHostWaitsForReturn(t *testing.T) {
	registry, advance := testRegistry()
	session := open(t, registry, visible, &fakeControl{})
	number := session.Number()
	session.Leave()
	if len(registry.List()) != 0 {
		t.Error("a sala sem anfitrião continuou na lista")
	}

	advance(returnWindow - time.Second)
	registry.sweep()
	back, err := registry.Reopen(session.ID(), session.OwnerKey(), visible, home, &fakeControl{})
	if err != nil {
		t.Fatal(err)
	}
	if back.Number() != number {
		t.Error("a sala foi recriada antes do prazo")
	}
	if len(registry.List()) != 1 {
		t.Error("a sala não voltou para a lista")
	}
}

func TestAbandonedRoomIsForgotten(t *testing.T) {
	registry, advance := testRegistry()
	open(t, registry, visible, &fakeControl{}).Leave()
	kept := open(t, registry, visible, &fakeControl{})
	advance(returnWindow)
	registry.sweep()
	if len(registry.rooms) != 1 || registry.rooms[kept.ID()] == nil {
		t.Errorf("sobraram %d salas, esperava só a que tem anfitrião", len(registry.rooms))
	}
}

func TestOwnerRecoversRoomAfterServerRestart(t *testing.T) {
	before, _ := testRegistry()
	session := open(t, before, visible, &fakeControl{})

	after, _ := testRegistry()
	back, err := after.Reopen(session.ID(), session.OwnerKey(), visible, home, &fakeControl{})
	if err != nil {
		t.Fatal(err)
	}
	if back.ID() != session.ID() {
		t.Errorf("voltou com o ID %s, esperava %s", back.ID(), session.ID())
	}
}

func TestOnlyOwnerRecoversRoom(t *testing.T) {
	registry, _ := testRegistry()
	mine := open(t, registry, visible, &fakeControl{})
	other := open(t, registry, visible, &fakeControl{})
	for _, key := range []string{"", "chute", other.OwnerKey(), strings.ToUpper(mine.OwnerKey())} {
		if _, err := registry.Reopen(mine.ID(), key, visible, home, &fakeControl{}); !errors.Is(err, ErrNotOwner) {
			t.Errorf("aceitou a chave %q", key)
		}
	}

	otherServer := NewRegistry([]byte("outro segredo, de outro servidor!"))
	if _, err := otherServer.Reopen(mine.ID(), mine.OwnerKey(), visible, home, &fakeControl{}); !errors.Is(err, ErrNotOwner) {
		t.Error("aceitou a chave feita com outro segredo")
	}
}

func TestReplacedSessionLosesTheRoom(t *testing.T) {
	registry, _ := testRegistry()
	control := &fakeControl{}
	old := open(t, registry, visible, control)
	if _, err := registry.Reopen(old.ID(), old.OwnerKey(), visible, home, &fakeControl{}); err != nil {
		t.Fatal(err)
	}
	if !control.replaced {
		t.Error("a conexão antiga não foi avisada")
	}
	old.Leave()
	old.Close()
	if len(registry.List()) != 1 {
		t.Error("a sessão antiga derrubou a sala do dono")
	}
}

func TestClosedRoomIsForgottenAtOnce(t *testing.T) {
	registry, _ := testRegistry()
	open(t, registry, visible, &fakeControl{}).Close()
	if len(registry.rooms) != 0 {
		t.Error("a sala fechada continuou na memória")
	}
}
