package main

import (
	"fmt"
	"strconv"
	"strings"
)

type Game struct {
	HasWinner bool
	Board []string
	Who string
	FieldSize int
	Combinations [][]int
}

func NewGame(fieldSize int) Game {
	return Game{
		HasWinner: false,
		Board: make([]string, fieldSize*fieldSize),
		Who: "X",
		FieldSize: fieldSize,
		Combinations: generateCombinations(fieldSize),
	}
}

func generateCombinations(size int) [][]int {
	var combinations [][]int
	for i := 0; i < size; i++ {
		row := make([]int, size)
		col := make([]int, size)
		for j := 0; j < size; j++ {
			row[j] = i*size + j
			col[j] = j*size + i
		}
		combinations = append(combinations, row, col)
	}
	diag1, diag2 := make([]int, size), make([]int, size)
	for i := 0; i < size; i++ {
		diag1[i] = i*size + i
		diag2[i] = i*size + (size-1-i)
	}
	combinations = append(combinations, diag1, diag2)
	return combinations
}


func (g *Game) Mark(turn string) error {
	intTurn, err := strconv.Atoi(turn)
	if err != nil {
		return fmt.Errorf("Invalid input: %w", err)
	}
	if intTurn <= 0 || intTurn > len(g.Board) {
		return fmt.Errorf("You selected wrong number, possible numbers are between 1 and %d", len(g.Board))
	}
	if g.Board[intTurn-1] != "" {
		return fmt.Errorf("This Point is already taken, Select another one!")
	}
	g.Board[intTurn-1] = g.Who
	return nil
}

func (g Game) Over() bool {
	for _, el := range g.Board {
		if el == "" {
			return false
		}
	}
	return true
}

func (g *Game) SetWinner() bool {
	for _, combination := range g.Combinations {
		allMatch := true
		for _, pos := range combination {
			if g.Board[pos] != g.Who {
				allMatch = false
				break
			}
		}
		if allMatch {
			g.HasWinner = true
			return true
		}
	}
	return false
}

func (g Game) PrintBoard() {
	for i, v := range g.Board {
		if i % g.FieldSize == 0 {
			fmt.Println(" " + strings.Repeat("-", g.FieldSize*4+1))
		}
		if v == "" {
			v = strconv.Itoa(i+1)
		}
		if (i+1) % g.FieldSize == 0 {
			fmt.Printf(" | %s |\n", v)
		} else {
			fmt.Printf(" | %s", v)
		}
		if i == len(g.Board)-1 {
			fmt.Println(" " + strings.Repeat("-", g.FieldSize*4+1))
		}
	}
}

func (g Game) PrintResult() {
	if g.HasWinner {
		fmt.Printf("Congratulations to %s, YOU WON!!!\n", g.Who)
	} else {
		fmt.Println("All cells taken YOU LOSE, try again!")
	}
}

func (g *Game) PlayTurn() error {
	var turn string
	fmt.Printf("Now turn: %s, Please write a cell number(from 1 to %d)\n", g.Who, len(g.Board))
	n, err := fmt.Scan(&turn)
	if err != nil {
		return fmt.Errorf("Failed to read input: %w", err)
	}
	if n != 1 {
		return fmt.Errorf("Expected exactly one input value, got %d", n)
	}
	return g.Mark(turn)
}

func (g *Game) SwitchPlayer() {
	if g.Who == "X" {
		g.Who = "O"
	} else {
		g.Who = "X"
	}
}

func main() {
	game := NewGame(3)

	for !game.HasWinner {
		game.PrintBoard()
		err := game.PlayTurn()
		if err != nil {
			fmt.Println(err)
		} else {
			if game.Over() {
				game.PrintResult()
				return
			}
			if game.SetWinner() {
				game.PrintResult()
				return
			}
			game.SwitchPlayer()
		}
	}
}
