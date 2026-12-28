package room

import (
	"errors"
	"fmt"
	"testing"
)

func TestRoomsPerAddressCountAbandonedOnes(t *testing.T) {
	registry, advance := testRegistry()
	for range maxRoomsPerAddress {
		open(t, registry, visible, &fakeControl{}).Leave()
	}
	if _, err := registry.Open(visible, home, &fakeControl{}); !errors.Is(err, ErrTooManyYours) {
		t.Errorf("criar e cair rendeu uma sala a mais: %v", err)
	}
	if _, err := registry.Open(visible, "203.0.113.99", &fakeControl{}); err != nil {
		t.Errorf("o limite de um atingiu o outro: %v", err)
	}
	advance(returnWindow)
	registry.sweep()
	open(t, registry, visible, &fakeControl{})
}

func TestTotalRooms(t *testing.T) {
	registry, _ := testRegistry()
	var last *Session
	for i := range maxRooms {
		session, err := registry.Open(visible, fmt.Sprint("casa ", i), &fakeControl{})
		if err != nil {
			t.Fatal(err)
		}
		last = session
	}
	if _, err := registry.Open(visible, home, &fakeControl{}); !errors.Is(err, ErrTooManyRooms) {
		t.Errorf("passou do total: %v", err)
	}
	last.Leave()
	if _, err := registry.Reopen(last.ID(), last.OwnerKey(), visible, home, &fakeControl{}); err != nil {
		t.Errorf("com o servidor cheio, o dono não conseguiu voltar para a própria sala: %v", err)
	}
}

func TestRemovedRoomDoesNotComeBack(t *testing.T) {
	registry, _ := testRegistry()
	control := &fakeControl{}
	session := open(t, registry, visible, control)
	guest := enter(t, registry, session.ID())

	if _, ok := registry.Remove(session.ID()); !ok {
		t.Fatal("não achou a sala")
	}
	if !control.removed || guest.RoomClosed().Err() == nil {
		t.Error("alguém ficou sem saber que a sala saiu do ar")
	}
	if len(registry.List()) != 0 {
		t.Error("a sala removida continuou na lista")
	}
	if _, err := registry.Reopen(session.ID(), session.OwnerKey(), visible, home, &fakeControl{}); !errors.Is(err, ErrRemoved) {
		t.Errorf("o dono trouxe a sala de volta: %v", err)
	}
}
