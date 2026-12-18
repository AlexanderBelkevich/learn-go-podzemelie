package main

import (
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"podzemelie/goblin"
	"podzemelie/player"
	"sync"
	"time"
)

const GameTitle = "Подземелье"
const Version = "0.1"

type Fighter interface {
	Attack() int
	TakeDamage(d int)
	HP() int
	IsAlive() bool
}

func createHero() *player.Player {
	playerName := ""
	fmt.Println("Как зовут твоего героя, воин?")

	fmt.Scanln(&playerName)
	hero := player.NewPlayer(playerName)

	fmt.Println("Добавь элементы в инвентарь!")
	fmt.Println("Если больше нечего добавлять - просто нажми Enter")

	for {
		newElementInBackpack := ""
		fmt.Scanln(&newElementInBackpack)
		if newElementInBackpack == "" {
			break
		} else {
			hero.AddToBackpack(newElementInBackpack)
		}
	}

	return &hero

}

func preparationForBattle(hero *player.Player) {
	hero.Heal(30)

	s := fmt.Sprintf("Здоровье: %.1f%%", float64(hero.HP())/float64(hero.HPMax())*100)
	fmt.Println(s)
	fmt.Println("Золото:", hero.Gold())

	if hero.Gold() >= 10 {
		hero.ReduceGold(10)
		fmt.Println("Куплено зелье", hero.Gold())
	} else {
		fmt.Println("Приходи с деньгами")
	}

	if hero.IsAlive() && hero.Gold() > 0 {
		fmt.Println("Жив и при деньгах")
	}
}

func goByDoors(hero *player.Player) ([]string, bool) {
	doors := map[int]string{
		1: "Главная комната",
		2: "Комната с боссом",
		3: "Комната с сундуком",
		4: "Пополнение здоровья",
	}
	wasInDoors := map[int]bool{}
	visited := []string{}
	gameOver := false
	for {
		var choice int
		fmt.Println("Что делаешь? (1 — идти, 2 — осмотреться, 3 - открыть дверь, 0 — выйти)")
		_, err := fmt.Scanln(&choice)
		if errors.Is(err, io.EOF) {
			gameOver = true
			break
		}
		if err != nil {
			fmt.Println("Не понимаю, попробуй ещё раз")
			continue
		}

		if choice == 0 {
			fmt.Println("Ты вышел из подземелья")
			gameOver = true
			break
		} else if choice == 1 {
			fmt.Println("Ты идёшь вперёд...")
		} else if choice == 2 {
			fmt.Println("Ты осматриваешься.")
			var wg sync.WaitGroup
			wg.Add(2)

			go torchIsFading(&wg)
			go examinesTheRoom(&wg)

			wg.Wait()
			fmt.Println("Комната осмотрена, факел почти догорел")
		} else if choice == 3 {
			fmt.Println("В какую комнату хочешь зайти? Выбери номер:")
			for num, value := range doors {
				fmt.Println(num, "-", value)
			}
			var selectedDoor int
			fmt.Scanln(&selectedDoor)

			door, ok := doors[selectedDoor]
			if ok {
				if selectedDoor == 3 {
					countGold := 50
					hero.AddGold(countGold)
					delete(doors, selectedDoor)
				}
				if !wasInDoors[selectedDoor] {
					wasInDoors[selectedDoor] = true
					visited = append(visited, door)
				}
			} else {
				fmt.Println("Такой двери нет")
			}
		} else {
			fmt.Println("Не понимаю, что ты хочешь.")
		}

	}
	return visited, gameOver
}

func battle(hero, monster Fighter) bool {
	round := 0
	monsterIsWin := false
	for monster.HP() > 0 {
		round += 1
		hero.TakeDamage(monster.Attack())

		fmt.Println("Раунд:", round)

		if !hero.IsAlive() {
			fmt.Println("Ты погиб")
			monsterIsWin = true
			break
		} else if hero.HP() < 30 {
			fmt.Println("Ты ранен. Осторожнее.")
		} else {
			fmt.Println("Ты в форме!")
		}

		if round%3 == 0 {
			fmt.Println("Промах!")
			continue
		} else {
			monster.TakeDamage(hero.Attack())
			fmt.Println("Осталось здоровья у монстра:", monster.HP())
		}
	}
	return monsterIsWin
}

func finishGame(hero *player.Player, kills int, visited []string) {
	if hero.IsAlive() {
		max := 35
		min := 20
		gold := rand.IntN(max-min+1) + min
		hero.AddGold(gold)
		result := fmt.Sprintf("Награда: %d золота", gold)
		if kills > 0 {
			fmt.Println("Гоблин повержен!")
		}

		monsterEquipment := "Посох"
		fmt.Println("Вы получили " + monsterEquipment)
		hero.AddToBackpack(monsterEquipment)
		countsInBackpack := map[string]int{}
		for _, item := range hero.Backpack() {
			countsInBackpack[item]++
		}
		fmt.Println("Ваш рюкзак:")
		if len(hero.Backpack()) > 0 {
			for index, item := range hero.Backpack() {
				fmt.Println(index+1, " - ", item)
			}
			for index, count := range countsInBackpack {
				fmt.Println(index, " - ", count)
			}

			var throwElement int
			fmt.Println("Хотите выкинуть что-то из рюкзака? Если да - введите номер предмета")
			fmt.Scanln(&throwElement)
			if throwElement > 0 {
				hero.ThrowAwayFromBackpack(throwElement)
			}
		} else {
			fmt.Println("Рюкзак пуст")
		}

		fmt.Println("Побед: ", kills)
		fmt.Println("Вы посетили следующие комнаты: ")
		for _, room := range visited {
			fmt.Println(room)
		}
		if kills > 0 {
			fmt.Println(result)
		}
	}
}

func runGoblin(n int, wg *sync.WaitGroup) {
	defer wg.Done()
	time.Sleep(time.Second)
	fmt.Println("Гоблин", n, "добежал")
}

func torchIsFading(wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 0; i < 5; i++ {
		time.Sleep(time.Second)
		fmt.Println("Факел тускнеет")
	}

}

func examinesTheRoom(wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 0; i < 5; i++ {
		time.Sleep(time.Second)
		fmt.Println("Ты осматриваешь комнату")
	}

}

func main() {
	fmt.Println("===" + GameTitle + " v" + Version + "===")
	fmt.Println("Игра скоро начнется...")
	hero := createHero()
	monster := goblin.NewGoblin()
	monster2 := goblin.NewGoblin()
	fighters := []Fighter{&monster, &monster2}

	var wg sync.WaitGroup
	wg.Add(5)
	for i := 1; i <= 5; i++ {
		go runGoblin(i, &wg)
	}
	wg.Wait()

	defer fmt.Println("Спасибо за игру, " + hero.Name() + "!")
	defer fmt.Println("Записал победу в дневник")
	defer fmt.Println("Сосчитал золото")
	defer fmt.Println("Сложил меч")

	kills := 0
	nextKill := func() int {
		kills++
		return kills
	}

	preparationForBattle(hero)

	visited, endGameFromDoors := goByDoors(hero)

	if !endGameFromDoors {
		for _, f := range fighters {
			monsterIsWin := battle(hero, f)
			if monsterIsWin {
				fmt.Println("Вы проиграли! :(")
				break
			} else {
				fmt.Println("Вы победили в этом бою!")
				nextKill()
			}
		}
	}

	finishGame(hero, kills, visited)

}
