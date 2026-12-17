package goblin

type Goblin struct {
	hp int
}

func NewGoblin() Goblin {
	return Goblin{hp: 100}
}

func (g *Goblin) TakeDamage(d int) {
	if g.hp-d < 0 {
		g.hp = 0
	} else {
		g.hp -= d
	}
}

func (g Goblin) Attack() int {
	return 7
}

func (g Goblin) HP() int {
	return g.hp
}

func (g Goblin) IsAlive() bool {
	return g.hp > 0
}
