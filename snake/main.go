package main

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type Direction int

const (
	Up Direction = iota
	Down
	Left
	Right
)

const (
	Width  = 50
	Height = 50
	Speed  = 150 * time.Millisecond
)

type Position struct {
	X, Y int
}

type Game struct {
	*tview.Box
	snake     []Position
	food      Position
	direction Direction
	score     int
	gameOver  bool
}

func NewGame() *Game {
	rand.Seed(time.Now().UnixNano())

	game := &Game{
		Box:       tview.NewBox().SetBorder(true).SetTitle("Snake"),
		snake:     []Position{{X: Width / 2, Y: Height / 2}},
		direction: Right,
		score:     0,
		gameOver:  false,
	}
	game.spawnFood()
	return game
}

func (g *Game) Draw(screen tcell.Screen) {
	g.Box.DrawForSubclass(screen, g)
	x, y, w, h := g.GetInnerRect()

	for row := 0; row < h; row++ {
		for col := 0; col < w; col++ {
			screen.SetContent(x+col, y+row, ' ', nil, tcell.StyleDefault)
		}
	}

	if g.gameOver {
		g.drawGameOver(screen, x, y, w, h)
		return
	}

	screen.SetContent(x+g.food.X, y+g.food.Y, '◆', nil,
		tcell.StyleDefault.Foreground(tcell.ColorRed))

	for i, segment := range g.snake {
		char := '●'
		color := tcell.ColorGreen
		if i == 0 {
			char = '◉'
			color = tcell.ColorYellow
		}
		screen.SetContent(x+segment.X, y+segment.Y, char, nil,
			tcell.StyleDefault.Foreground(color))
	}

	scoreText := tview.Escape(fmt.Sprintf("Score: %d", g.score))
	tview.Print(screen, scoreText, x, y-1, w, tview.AlignLeft, tcell.ColorWhite)
}

func (g *Game) Update() {
	if g.gameOver {
		return
	}

	for i := len(g.snake) - 1; i > 0; i-- {
		g.snake[i] = g.snake[i-1]
	}

	head := &g.snake[0]
	switch g.direction {
	case Up:
		head.Y--
		if head.Y < 0 {
			head.Y = Height - 1
		}
	case Down:
		head.Y++
		if head.Y >= Height {
			head.Y = 0
		}
	case Left:
		head.X--
		if head.X < 0 {
			head.X = Width - 1
		}
	case Right:
		head.X++
		if head.X >= Width {
			head.X = 0
		}
	}

	for i := 1; i < len(g.snake); i++ {
		if g.snake[0].X == g.snake[i].X && g.snake[0].Y == g.snake[i].Y {
			g.gameOver = true
			return
		}
	}

	if g.snake[0].X == g.food.X && g.snake[0].Y == g.food.Y {
		g.score += 10
		g.grow()
		g.spawnFood()
	}
}

func (g *Game) SetDirection(newDir Direction) {
	if len(g.snake) <= 1 {
		g.direction = newDir
		return
	}

	opposites := map[Direction]Direction{
		Up: Down, Down: Up, Left: Right, Right: Left,
	}
	if opposites[g.direction] != newDir {
		g.direction = newDir
	}
}

func (g *Game) Reset() {
	g.snake = []Position{{X: Width / 2, Y: Height / 2}}
	g.direction = Right
	g.score = 0
	g.gameOver = false
	g.spawnFood()
}

func (g *Game) grow() {
	tail := g.snake[len(g.snake)-1]
	g.snake = append(g.snake, tail)
}

func (g *Game) spawnFood() {
	for {
		g.food = Position{
			X: rand.Intn(Width),
			Y: rand.Intn(Height),
		}
		valid := true
		for _, segment := range g.snake {
			if g.food.X == segment.X && g.food.Y == segment.Y {
				valid = false
				break
			}
		}
		if valid {
			break
		}
	}
}

func (g *Game) drawGameOver(screen tcell.Screen, x, y, w, h int) {
	centerX, centerY := x+w/2, y+h/2

	msg := "GAME OVER!"
	tview.Print(screen, msg, centerX-len(msg)/2, centerY-1, w,
		tview.AlignCenter, tcell.ColorRed)

	scoreMsg := fmt.Sprintf("Score: %d", g.score)
	tview.Print(screen, scoreMsg, centerX-len(scoreMsg)/2, centerY, w,
		tview.AlignCenter, tcell.ColorWhite)

	restartMsg := "Press R to restart, Q to quit"
	tview.Print(screen, restartMsg, centerX-len(restartMsg)/2, centerY+2, w,
		tview.AlignCenter, tcell.ColorGray)
}

func main() {
	app := tview.NewApplication()
	game := NewGame()

	app.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyUp:
			game.SetDirection(Up)
		case tcell.KeyDown:
			game.SetDirection(Down)
		case tcell.KeyLeft:
			game.SetDirection(Left)
		case tcell.KeyRight:
			game.SetDirection(Right)
		case tcell.KeyRune:
			switch event.Rune() {
			case 'q', 'Q':
				app.Stop()
			case 'r', 'R':
				game.Reset()
			}
		case tcell.KeyEscape:
			app.Stop()
		}
		return event
	})

	go func() {
		ticker := time.NewTicker(Speed)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				game.Update()
				app.QueueUpdateDraw(func() {})
			}
		}
	}()

	if err := app.SetRoot(game, true).Run(); err != nil {
		panic(err)
	}
}
