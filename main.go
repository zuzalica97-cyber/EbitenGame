package main

import (
	"fmt"
	"log"

	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font/basicfont"
)

const (
	screenWidth  = 640
	screenHeight = 480
)

var paddleSpeed = 6
var ballSpeed = 3

type Object struct {
	X, Y, W, H int
}

type Paddle struct {
	Object
	pypt int
}

type Ball struct {
	Object
	dxdt int
	dydt int
}

type Game struct {
	pabble    Paddle
	ball      Ball
	score     int
	highScore int
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func (g *Game) Draw(scren *ebiten.Image) {
	vector.FillRect(
		scren,
		float32(g.pabble.X),
		float32(g.pabble.Y),
		float32(g.pabble.W),
		float32(g.pabble.H),
		color.White, false,
	)

	vector.FillRect(
		scren,
		float32(g.ball.X),
		float32(g.ball.Y),
		float32(g.ball.W),
		float32(g.ball.H),
		color.White, false,
	)

	scoreStr := "Score: " + fmt.Sprint(g.score)
	text.Draw(scren, scoreStr, basicfont.Face7x13, 10, 10, color.White)

	highScoreStr := "High Score: " + fmt.Sprint(g.highScore)
	text.Draw(scren, highScoreStr, basicfont.Face7x13, 10, 30, color.White)

}

func (g *Game) Update() error {
	g.pabble.MoveOnKeyPress()
	g.ball.Move()
	g.CollideWithWall()
	g.CollideWithPaddle()
	return nil
}

func (p *Paddle) MoveOnKeyPress() {
	if ebiten.IsKeyPressed(ebiten.KeyArrowDown) {
		p.Y += paddleSpeed
	}
	if ebiten.IsKeyPressed(ebiten.KeyArrowUp) {
		p.Y -= paddleSpeed
	}
}

func (b *Ball) Move() {
	b.X += b.dxdt
	b.Y += b.dydt
}

func (g *Game) Reset() {
	g.ball.X = 0
	g.ball.Y = 0
	ballSpeed = 3
	paddleSpeed = 6
	g.score = 0
}

func (g *Game) CollideWithWall() {

	if g.ball.X >= screenWidth {
		g.Reset()
	} else if g.ball.X <= 0 {
		g.ball.dxdt = ballSpeed
	} else if g.ball.Y <= 0 {
		g.ball.dydt = ballSpeed
	} else if g.ball.Y >= screenHeight {
		g.ball.dydt = -ballSpeed
	}
}

func (g *Game) CollideWithPaddle() {
	if g.ball.X >= g.pabble.X && g.ball.Y >= g.pabble.Y && g.ball.Y <= g.pabble.Y+g.pabble.H {
		g.ball.dxdt = -g.ball.dxdt
		g.score++
		g.Walwe()
		if g.score > g.highScore {
			g.highScore = g.score
		}
	}
}

func (g *Game) Walwe() {
	if g.score%2 == 0 {
		ballSpeed++
		paddleSpeed++
	} else {
		return
	}

}

func main() {
	ebiten.SetWindowTitle("Пинг понг твоей мамы")
	ebiten.SetWindowSize(screenWidth, screenHeight)
	paddle := Paddle{
		Object: Object{
			X: 600,
			Y: 200,
			W: 15,
			H: 100,
		},
		pypt: paddleSpeed,
	}
	ball := Ball{
		Object: Object{
			X: 0,
			Y: 0,
			W: 15,
			H: 15,
		},
		dxdt: ballSpeed,
		dydt: ballSpeed,
	}

	g := &Game{
		pabble: paddle,
		ball:   ball,
	}

	err := ebiten.RunGame(g)
	if err != nil {
		log.Fatal(err)
	}
}
