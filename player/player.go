package player

type Player struct {
	name     string
	hp       int
	hpMax    int
	gold     int
	backpack []string
}

func NewPlayer(name string) Player {
	return Player{
		name:     name,
		hp:       100,
		hpMax:    100,
		gold:     50,
		backpack: []string{},
	}
}

func (p *Player) TakeDamage(d int) {
	if p.hp-d < 0 {
		p.hp = 0
	} else {
		p.hp -= d
	}
}

func (p Player) Attack() int {
	return 20
}

func (p *Player) Heal(amount int) {
	if p.hp+amount > p.hpMax {
		p.hp = p.hpMax
	} else {
		p.hp += amount
	}
}

func (p Player) IsAlive() bool {
	return p.hp > 0
}

func (p *Player) ReduceGold(count int) {
	p.gold -= count
}

func (p *Player) AddGold(count int) {
	p.gold += count
}

func (p *Player) AddToBackpack(element string) {
	p.backpack = append(p.backpack, element)
}

func (p Player) Name() string {
	return p.name
}

func (p Player) HP() int {
	return p.hp
}

func (p Player) HPMax() int {
	return p.hpMax
}

func (p Player) Gold() int {
	return p.gold
}

func (p Player) Backpack() []string {
	return p.backpack
}

func (p *Player) ThrowAwayFromBackpack(numberElement int) {
	if (numberElement-1 >= len(p.backpack)) || numberElement < 0 {
		return
	}
	p.backpack = append(p.backpack[:numberElement-1], p.backpack[numberElement:]...)
}
