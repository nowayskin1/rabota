package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"time"
)

const size = 10

const (
	Empty = iota
	Ship
	Miss
	Hit
)

type Point struct {
	R, C int
}

type Board struct {
	Grid      [size][size]int
	ShipsLeft int
}

type AI struct {
	Targets []Point // Очередь клеток для добивания раненого корабля
}

func main() {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	reader := bufio.NewReader(os.Stdin)

	playerBoard := NewBoard()
	botBoard := NewBoard()

	playerBoard.PlaceFleet(rng)
	botBoard.PlaceFleet(rng)

	botAI := &AI{}

	fmt.Println("=== МОРСКОЙ БОЙ НА GO ===")
	fmt.Println("Формат выстрела: буква и цифра (например, A5 или c0). Для выхода введите exit.")

	for {
		printBoards(playerBoard, botBoard)

		// Ход игрока
		for {
			fmt.Print("\nВаш выстрел: ")
			input, _ := reader.ReadString('\n')
			input = strings.TrimSpace(strings.ToUpper(input))

			if input == "EXIT" {
				fmt.Println("Игра завершена.")
				return
			}

			r, c, err := parseCoord(input)
			if err != nil {
				fmt.Println("Ошибка:", err)
				continue
			}

			hit, sunk, alreadyShot := botBoard.Shoot(r, c)
			if alreadyShot {
				fmt.Println("Вы уже стреляли в эту клетку! Попробуйте другую.")
				continue
			}

			if hit {
				if sunk {
					fmt.Println("🔥 ПОПАЛ! Корабль противника потоплен!")
				} else {
					fmt.Println("💥 ПОПАЛ! Стреляйте еще раз.")
				}
				if botBoard.ShipsLeft == 0 {
					printBoards(playerBoard, botBoard)
					fmt.Println("\n🏆 ПОБЕДА! Вы уничтожили весь флот противника!")
					return
				}
				printBoards(playerBoard, botBoard)
				continue // При попадании игрок ходит снова
			} else {
				fmt.Println("💦 МИМО!")
				break
			}
		}

		// Ход компьютера
		fmt.Println("\nХод компьютера...")
		time.Sleep(700 * time.Millisecond)

		for {
			r, c := botAI.NextShot(playerBoard, rng)
			hit, sunk, _ := playerBoard.Shoot(r, c)
			coordStr := fmt.Sprintf("%c%d", 'A'+c, r)

			if hit {
				if sunk {
					fmt.Printf("💀 Компьютер выстрелил в %s и ПОТОПИЛ ваш корабль!\n", coordStr)
					botAI.Targets = nil // Сбрасываем очередь добивания
				} else {
					fmt.Printf("💢 Компьютер выстрелил в %s и РАНИЛ ваш корабль!\n", coordStr)
					botAI.AddNeighbors(r, c, playerBoard)
				}

				if playerBoard.ShipsLeft == 0 {
					printBoards(playerBoard, botBoard)
					fmt.Println("\n🏳️ ПОРАЖЕНИЕ! Компьютер потопил все ваши корабли.")
					return
				}
				time.Sleep(700 * time.Millisecond)
				continue // Бот ходит снова при попадании
			} else {
				fmt.Printf("🌊 Компьютер выстрелил в %s и промахнулся.\n", coordStr)
				break
			}
		}
	}
}

func NewBoard() *Board {
	return &Board{}
}

// PlaceFleet расставляет стандартный флот: 1x4, 2x3, 3x2, 4x1
func (b *Board) PlaceFleet(rng *rand.Rand) {
	fleet := []int{4, 3, 3, 2, 2, 2, 1, 1, 1, 1}
	for _, shipLen := range fleet {
		for {
			r := rng.Intn(size)
			c := rng.Intn(size)
			horizontal := rng.Intn(2) == 0
			if b.canPlace(r, c, shipLen, horizontal) {
				b.placeShip(r, c, shipLen, horizontal)
				b.ShipsLeft += shipLen
				break
			}
		}
	}
}

func (b *Board) canPlace(r, c, length int, horizontal bool) bool {
	for i := 0; i < length; i++ {
		nr, nc := r, c
		if horizontal {
			nc += i
		} else {
			nr += i
		}
		if nr >= size || nc >= size {
			return false
		}
		// Проверяем саму клетку и все 8 соседних вокруг нее
		for dr := -1; dr <= 1; dr++ {
			for dc := -1; dc <= 1; dc++ {
				checkR, checkC := nr+dr, nc+dc
				if checkR >= 0 && checkR < size && checkC >= 0 && checkC < size {
					if b.Grid[checkR][checkC] != Empty {
						return false
					}
				}
			}
		}
	}
	return true
}

func (b *Board) placeShip(r, c, length int, horizontal bool) {
	for i := 0; i < length; i++ {
		if horizontal {
			b.Grid[r][c+i] = Ship
		} else {
			b.Grid[r+i][c] = Ship
		}
	}
}

// Shoot обрабатывает выстрел и возвращает (попадание, потопление, повторный_выстрел)
func (b *Board) Shoot(r, c int) (bool, bool, bool) {
	cell := b.Grid[r][c]
	if cell == Miss || cell == Hit {
		return false, false, true
	}
	if cell == Ship {
		b.Grid[r][c] = Hit
		b.ShipsLeft--
		sunk := b.isShipSunk(r, c)
		if sunk {
			b.markAroundSunk(r, c)
		}
		return true, sunk, false
	}
	b.Grid[r][c] = Miss
	return false, false, false
}

// isShipSunk проверяет, остались ли целые палубы у подбитого корабля
func (b *Board) isShipSunk(r, c int) bool {
	visited := make(map[Point]bool)
	var stack []Point
	stack = append(stack, Point{r, c})

	for len(stack) > 0 {
		curr := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if visited[curr] {
			continue
		}
		visited[curr] = true

		dirs := []Point{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
		for _, d := range dirs {
			nr, nc := curr.R+d.R, curr.C+d.C
			if nr >= 0 && nr < size && nc >= 0 && nc < size {
				if b.Grid[nr][nc] == Ship {
					return false // Найдена живая палуба
				}
				if b.Grid[nr][nc] == Hit && !visited[Point{nr, nc}] {
					stack = append(stack, Point{nr, nc})
				}
			}
		}
	}
	return true
}

// markAroundSunk автоматически помечает клетки вокруг потопленного корабля как промахи
func (b *Board) markAroundSunk(r, c int) {
	visited := make(map[Point]bool)
	var stack []Point
	stack = append(stack, Point{r, c})

	for len(stack) > 0 {
		curr := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if visited[curr] {
			continue
		}
		visited[curr] = true

		for dr := -1; dr <= 1; dr++ {
			for dc := -1; dc <= 1; dc++ {
				nr, nc := curr.R+dr, curr.C+dc
				if nr >= 0 && nr < size && nc >= 0 && nc < size {
					if b.Grid[nr][nc] == Empty {
						b.Grid[nr][nc] = Miss
					} else if b.Grid[nr][nc] == Hit && !visited[Point{nr, nc}] {
						stack = append(stack, Point{nr, nc})
					}
				}
			}
		}
	}
}

// Логика выстрелов бота
func (ai *AI) NextShot(b *Board, rng *rand.Rand) (int, int) {
	for len(ai.Targets) > 0 {
		p := ai.Targets[0]
		ai.Targets = ai.Targets[1:]
		if b.Grid[p.R][p.C] == Empty || b.Grid[p.R][p.C] == Ship {
			return p.R, p.C
		}
	}
	for {
		r := rng.Intn(size)
		c := rng.Intn(size)
		if b.Grid[r][c] == Empty || b.Grid[r][c] == Ship {
			return r, c
		}
	}
}

func (ai *AI) AddNeighbors(r, c int, b *Board) {
	dirs := []Point{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
	for _, d := range dirs {
		nr, nc := r+d.R, c+d.C
		if nr >= 0 && nr < size && nc >= 0 && nc < size {
			if b.Grid[nr][nc] == Empty || b.Grid[nr][nc] == Ship {
				ai.Targets = append(ai.Targets, Point{nr, nc})
			}
		}
	}
}

func parseCoord(input string) (int, int, error) {
	if len(input) < 2 || len(input) > 3 {
		return 0, 0, fmt.Errorf("неверный формат (пример: B4)")
	}
	colChar := input[0]
	if colChar < 'A' || colChar > 'J' {
		return 0, 0, fmt.Errorf("буква должна быть от A до J")
	}
	row, err := strconv.Atoi(input[1:])
	if err != nil || row < 0 || row >= size {
		return 0, 0, fmt.Errorf("цифра должна быть от 0 до 9")
	}
	return row, int(colChar - 'A'), nil
}

func printBoards(player, bot *Board) {
	fmt.Println("\n      ВАШ ФЛОТ                       ФЛОТ ПРОТИВНИКА")
	fmt.Println("   A B C D E F G H I J            A B C D E F G H I J")
	for r := 0; r < size; r++ {
		// Поле игрока
		fmt.Printf("%d  ", r)
		for c := 0; c < size; c++ {
			fmt.Print(renderCell(player.Grid[r][c], true) + " ")
		}

		fmt.Print("        ")

		// Поле бота (скрываем неподбитые корабли)
		fmt.Printf("%d  ", r)
		for c := 0; c < size; c++ {
			fmt.Print(renderCell(bot.Grid[r][c], false) + " ")
		}
		fmt.Println()
	}
}

func renderCell(state int, showShips bool) string {
	switch state {
	case Empty:
		return "."
	case Ship:
		if showShips {
			return "■"
		}
		return "."
	case Miss:
		return "•"
	case Hit:
		return "X"
	default:
		return "?"
	}
}
