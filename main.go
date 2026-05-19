package main

import (
	"bytes"
	"errors"
	"fmt"
	"image/color"
	"log"
	"my-ebiten-game/common"
	"my-ebiten-game/entity"
	"my-ebiten-game/game"
	"my-ebiten-game/math"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/examples/resources/fonts"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

var (
	mplusFaceSource *text.GoTextFaceSource
)

type Game struct {
	world      *game.World
	lastUpdate time.Time
	gameOver   bool
	score      int
}

func (g *Game) Update() error {
	if g.gameOver {
		return nil
	}

	playerRaw, ok := g.world.FirstEntity("player")

	if !ok {
		return errors.New("entity player was not found")
	}
	player := playerRaw.(*entity.Player)

	scoreRaw, ok := g.world.FirstEntity("score")

	if !ok {
		return errors.New("entity player was not found")
	}

	scoreR := scoreRaw.(*entity.Score)

	g.score = scoreR.Peredacha()

	g.MoweSnake(player)

	if time.Since(g.lastUpdate) < common.GameSpeed {
		return nil
	}
	g.lastUpdate = time.Now()

	for _, entity := range g.world.Entities() {
		if entity.Update(g.world) {
			g.gameOver = true
			return nil
		}
	}

	return nil
}

func (g *Game) MoweSnake(player *entity.Player) {
	if ebiten.IsKeyPressed(ebiten.KeyW) {
		player.SetDirection(math.DirUp)
	} else if ebiten.IsKeyPressed(ebiten.KeyS) {
		player.SetDirection(math.DirDowm)
	} else if ebiten.IsKeyPressed(ebiten.KeyA) {
		player.SetDirection(math.DirLeft)
	} else if ebiten.IsKeyPressed(ebiten.KeyD) {
		player.SetDirection(math.DirRight)
	}
}

func (g *Game) Draw(screen *ebiten.Image) {

	for _, entity := range g.world.Entities() {
		entity.Draw(screen)
	}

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
			common.ScreenWidth/2-w/2, common.ScreenHeight/2-h/2,
		)

		op.ColorScale.ScaleWithColor(color.RGBA{145, 0, 0, 255})

		text.Draw(screen, t, face, op)

	}

	faceScore := &text.GoTextFace{
		Source: mplusFaceSource,
		Size:   25,
	}

	opS := &text.DrawOptions{}

	opS.GeoM.Translate(10, 10)

	opS.ColorScale.ScaleWithColor(color.RGBA{0, 180, 150, 255})

	scoreStr := "Score: " + fmt.Sprint(g.score)
	text.Draw(screen, scoreStr, faceScore, opS)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return common.ScreenWidth, common.ScreenHeight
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

	world := game.NewWorld()

	world.AddEntity(
		entity.NewPlayer(
			math.Point{
				X: common.ScreenWidth / common.GridSize / 2,
				Y: common.ScreenHeight / common.GridSize / 2,
			},
			math.DirRight,
		),
	)

	world.AddEntity(
		entity.NewFood(),
	)

	world.AddEntity(
		entity.NewStone(),
	)

	world.AddEntity(
		entity.NewScore(),
	)

	g := &Game{
		world: world,
	}

	ebiten.SetWindowSize(common.ScreenWidth, common.ScreenHeight)
	ebiten.SetWindowTitle("Snake")

	fmt.Println("goool")

	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}
