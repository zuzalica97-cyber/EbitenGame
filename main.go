package main

import (
	"bytes"
	"fmt"
	"image/color"
	"log"
	"math/rand/v2"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/examples/resources/fonts"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

var (
	dirUp           = Point{X: 0, Y: -1}
	dirDowm         = Point{X: 0, Y: 1}
	dirLeft         = Point{X: -1, Y: 0}
	dirRight        = Point{X: 1, Y: 0}
	mplusFaceSource *text.GoTextFaceSource
)

const (
	screenWidth  = 640
	screenHeight = 480
	gridSize     = 20
	GameSpeed    = time.Second / 6
)

type Point struct {
	X, Y int
}

type Game struct {
	snake      []Point
	direction  Point
	lastUpdate time.Time
	food       Point
	gameOver   bool
}

func (g *Game) Update() error {
	if g.gameOver {
		return nil
	}

	g.MoweSnake()

	if time.Since(g.lastUpdate) < GameSpeed {
		return nil
	}
	g.lastUpdate = time.Now()

	g.UpdateSnake(&g.snake, g.direction)
	return nil
}

func (g *Game) MoweSnake() {
	if ebiten.IsKeyPressed(ebiten.KeyW) {
		g.direction = dirUp
	} else if ebiten.IsKeyPressed(ebiten.KeyS) {
		g.direction = dirDowm
	} else if ebiten.IsKeyPressed(ebiten.KeyA) {
		g.direction = dirLeft
	} else if ebiten.IsKeyPressed(ebiten.KeyD) {
		g.direction = dirRight
	}
}

func (g *Game) UpdateSnake(snake *[]Point, direction Point) {
	head := (*snake)[0]

	newHead := Point{
		X: head.X + direction.X,
		Y: head.Y + direction.Y,
	}

	if g.isBadCollision(direction, *snake) {
		g.gameOver = true
		return
	}

	if newHead == g.food {
		*snake = append(
			[]Point{newHead},
			*snake...,
		)
		g.spawnFood()
	} else {
		*snake = append(
			[]Point{newHead},
			(*snake)[:len(*snake)-1]...,
		)
	}
}

func (g *Game) isBadCollision(p Point, snake []Point) bool {

	if p.X < -1 || p.Y < -1 || p.X >= screenWidth/gridSize || p.Y >= screenWidth/gridSize {
		fmt.Println("trololo")
		return true
	}

	for _, sp := range snake {
		if sp == p {
			fmt.Println(sp)
			return true
		}
	}

	return false
}

func (g *Game) Draw(screen *ebiten.Image) {
	for _, p := range g.snake {
		vector.FillRect(screen,
			float32(p.X*gridSize),
			float32(p.Y*gridSize),
			gridSize,
			gridSize,
			color.White,
			true,
		)
	}

	vector.FillRect(
		screen,
		float32(g.food.X*gridSize),
		float32(g.food.Y*gridSize),
		gridSize,
		gridSize,
		color.RGBA{255, 0, 0, 255},
		true,
	)

	if g.gameOver {
		face := &text.GoTextFace{
			Source: mplusFaceSource,
			Size:   48,
		}

		t := "Game Over!"

		w, h := text.Measure(
			t,
			face,
			face.Size,
		)

		op := &text.DrawOptions{}

		op.GeoM.Translate(
			screenWidth/2-w/2, screenHeight/2-h/2,
		)

		op.ColorScale.ScaleWithColor(color.RGBA{145, 0, 0, 255})

		text.Draw(screen, t, face, op)

	}

}

func (g *Game) spawnFood() {
	g.food = Point{
		rand.IntN(screenWidth / gridSize),
		rand.IntN(screenHeight / gridSize),
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	s, err := text.NewGoTextFaceSource(
		bytes.NewReader(
			fonts.MPlus1pRegular_ttf,
		),
	)

	if err != nil {
		log.Fatal(err)
	}

	mplusFaceSource = s

	g := &Game{
		snake: []Point{{
			X: screenWidth / gridSize / 2,
			Y: screenHeight / gridSize / 2,
		}},
		direction: Point{X: 1, Y: 0},
	}

	g.spawnFood()

	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Snake")

	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}
