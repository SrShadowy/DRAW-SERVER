package limit

import (
	"errors"
	"testing"
	"time"
)

func TestSlotsLimitEachAddressAndTheTotal(t *testing.T) {
	slots := NewSlots(3, 2)
	take := func(address string, want error) func() {
		t.Helper()
		release, err := slots.Take(address)
		if !errors.Is(err, want) {
			t.Fatalf("%s: %v, esperava %v", address, err, want)
		}
		return release
	}

	leave := take("ana", nil)
	take("ana", nil)
	take("ana", ErrTooMany)
	take("leo", nil)
	take("bia", ErrFull)

	leave()
	take("bia", nil)
	if slots.Used() != 3 {
		t.Errorf("%d lugares ocupados, esperava 3", slots.Used())
	}
}

func TestSlotsForgetWhoLeft(t *testing.T) {
	slots := NewSlots(10, 10)
	release, _ := slots.Take("ana")
	release()
	if len(slots.by) != 0 {
		t.Error("guardou o endereço de quem já saiu")
	}
}

func TestRateBlocksUntilTheWindowTurns(t *testing.T) {
	now := time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)
	rate := NewRate(2, time.Minute)
	rate.now = func() time.Time { return now }

	if !rate.Allow("ana") || rate.Exhausted("ana") || !rate.Allow("ana") {
		t.Error("bloqueou antes do limite")
	}
	if rate.Allow("ana") || !rate.Exhausted("ana") {
		t.Error("passou do limite")
	}
	if !rate.Allow("leo") {
		t.Error("o excesso de um bloqueou o outro")
	}
	now = now.Add(time.Minute)
	if !rate.Allow("ana") {
		t.Error("continuou bloqueado depois da janela")
	}
	if len(rate.counts) != 1 {
		t.Error("guardou endereços da janela passada")
	}
}
