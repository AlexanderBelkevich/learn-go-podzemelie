package goblin

import "testing"

func TestTakeDamage(t *testing.T) {
	goblin := NewGoblin()
	before := goblin.HP()
	goblin.TakeDamage(15)
	got := before - goblin.HP()
	want := 15

	if got != want {
		t.Errorf("goblin.TakeDamage(15): хотели %v, получили %v", want, got)
	}
}

func TestIsAliveIfDamageLow(t *testing.T) {
	goblin := NewGoblin()
	goblin.TakeDamage(15)
	got := goblin.IsAlive()
	want := true

	if got != want {
		t.Errorf("goblin.TakeDamage(15): хотели %v, получили %v", want, got)
	}
}

func TestIsAliveIfDamageHigh(t *testing.T) {
	goblin := NewGoblin()
	goblin.TakeDamage(goblin.HP() + 1)
	got := goblin.IsAlive()
	want := false

	if got != want {
		t.Errorf("goblin.TakeDamage(goblin.HP() + 1): хотели %v, получили %v", want, got)
	}
}

func TestTakeDamageMin(t *testing.T) {
	goblin := NewGoblin()
	goblin.TakeDamage(500)
	want := 0
	got := goblin.HP()

	if got != want {
		t.Errorf("Здоровье упало ниже нуля: %v", got)
	}
}
