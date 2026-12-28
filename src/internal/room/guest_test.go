package room

import (
	"errors"
	"testing"
)

func enter(t *testing.T, registry *Registry, id string) *Guest {
	t.Helper()
	guest, err := registry.Enter(id)
	if err != nil {
		t.Fatal(err)
	}
	return guest
}

func TestListCountsConnectedPeople(t *testing.T) {
	registry, _ := testRegistry()
	details := visible
	details.Capacity = 3
	session := open(t, registry, details, &fakeControl{})
	expect := func(want int) {
		t.Helper()
		if got := registry.List()[0].People; got != want {
			t.Errorf("a lista mostra %d pessoas, esperava %d", got, want)
		}
	}

	guests := []*Guest{enter(t, registry, session.ID()), enter(t, registry, session.ID()), enter(t, registry, session.ID())}
	expect(1) // ninguém passou da porta ainda
	guests[0].Connected()
	expect(2)
	guests[1].Connected()
	guests[2].Connected()
	expect(3) // o canal a mais é de alguém voltando, e não a quarta pessoa de três

	for _, guest := range guests {
		guest.Leave()
		guest.Leave() // sair duas vezes não pode descontar duas
	}
	expect(1)
}

func TestRoomHasRoomForMaxGuests(t *testing.T) {
	registry, _ := testRegistry()
	session := open(t, registry, visible, &fakeControl{})
	var last *Guest
	for range maxGuests {
		last = enter(t, registry, session.ID())
	}
	if _, err := registry.Enter(session.ID()); !errors.Is(err, ErrFull) {
		t.Errorf("deixou entrar além do limite: %v", err)
	}
	last.Leave()
	enter(t, registry, session.ID())
}

func TestEnterNeedsRoomWithHost(t *testing.T) {
	registry, _ := testRegistry()
	if _, err := registry.Enter("KXPT7M2Q"); !errors.Is(err, ErrNotFound) {
		t.Errorf("sala inexistente: %v", err)
	}
	session := open(t, registry, visible, &fakeControl{})
	session.Leave()
	if _, err := registry.Enter(session.ID()); !errors.Is(err, ErrNoHost) {
		t.Errorf("sala sem anfitrião: %v", err)
	}
}

func TestVisitorIsStableInsideRoomOnly(t *testing.T) {
	const ana, leo = "203.0.113.7", "203.0.113.8"
	registry, _ := testRegistry()
	first, second := &fakeControl{}, &fakeControl{}
	firstID := open(t, registry, visible, first).ID()
	secondID := open(t, registry, visible, second).ID()

	enter(t, registry, firstID).Knock("", ana)
	enter(t, registry, firstID).Knock("", ana)
	enter(t, registry, firstID).Knock("", leo)
	enter(t, registry, secondID).Knock("", ana)

	if first.visitors[0] != first.visitors[1] {
		t.Error("a mesma internet ganhou códigos diferentes na mesma sala")
	}
	if first.visitors[0] == first.visitors[2] {
		t.Error("internets diferentes ganharam o mesmo código")
	}
	if first.visitors[0] == second.visitors[0] {
		t.Error("o código permite reconhecer a pessoa em outra sala")
	}
}

func TestRoomClosedEndsOnlyWhenRoomIsGone(t *testing.T) {
	registry, advance := testRegistry()
	session := open(t, registry, visible, &fakeControl{})
	guest := enter(t, registry, session.ID())
	session.Leave()
	if guest.RoomClosed().Err() != nil {
		t.Error("a queda do anfitrião fechou a sala na hora")
	}
	advance(returnWindow)
	registry.sweep()
	if guest.RoomClosed().Err() == nil {
		t.Error("a sala foi esquecida e o convidado não soube")
	}
}
