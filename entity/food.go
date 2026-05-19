package entity

import (
	"image/color"
	"my-ebiten-game/common"
	"my-ebiten-game/math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

var _ Entity = (*Food)(nil)

type Food struct {
	position math.Point
}

func NewFood() *Food {
	return &Food{position: math.RandomPostion()}
}

func (f *Food) Update(world WorldView) bool {
	return false
}

func (f *Food) Draw(screen *ebiten.Image) {
	vector.FillRect(
		screen,
		float32(f.position.X*common.GridSize),
		float32(f.position.Y*common.GridSize),
		common.GridSize,
		common.GridSize,
		color.RGBA{0, 180, 0, 255},
		true,
	)
}

func (f *Food) Respawn(snake *[]math.Point, stone *[]math.Point) {
	f.position = math.GoodSpawn(snake, stone)
}

func (f Food) Tag() string {
	return "food"
}
