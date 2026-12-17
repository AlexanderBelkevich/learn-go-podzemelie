package player

import "testing"

func TestTakeDamage(t *testing.T) {
	hero := NewPlayer("Александр")
	before := hero.HP()
	hero.TakeDamage(15)
	got := before - hero.HP()
	want := 15

	if got != want {
		t.Errorf("hero.TakeDamage(15): хотели %v, получили %v", want, got)
	}
}

func TestIsAliveIfDamageLow(t *testing.T) {
	hero := NewPlayer("Александр")
	hero.TakeDamage(15)
	got := hero.IsAlive()
	want := true

	if got != want {
		t.Errorf("hero.TakeDamage(15): хотели %v, получили %v", want, got)
	}
}

func TestIsAliveIfDamageHigh(t *testing.T) {
	hero := NewPlayer("Александр")
	hero.TakeDamage(hero.HP() + 1)
	got := hero.IsAlive()
	want := false

	if got != want {
		t.Errorf("hero.TakeDamage(hero.HP() + 1): хотели %v, получили %v", want, got)
	}
}

func TestTakeDamageMin(t *testing.T) {
	hero := NewPlayer("Александр")
	hero.TakeDamage(500)
	want := 0
	got := hero.HP()

	if got != want {
		t.Errorf("Здоровье упало ниже нуля: %v", got)
	}
}

func TestHealNotAboveMax(t *testing.T) {
	hero := NewPlayer("Александр")
	hero.TakeDamage(30)
	hero.Heal(500)

	want := hero.HPMax()

	got := hero.HP()

	if got != want {
		t.Errorf("Функция Heal лечит выше максимума. хотели %v, получили %v", want, got)
	}
}
