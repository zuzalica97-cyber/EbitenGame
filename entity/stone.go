package entity

import (
	"image/color"
	"my-ebiten-game/common"
	"my-ebiten-game/math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

var _ Entity = (*Stone)(nil)

type Stone struct {
	positions []math.Point
}

func NewStone() *Stone {
	return &Stone{
		positions: []math.Point{},
	}
}

func (s *Stone) Update(world WorldView) bool {
	return false
}

func (s *Stone) Draw(screen *ebiten.Image) {
	for _, st := range s.positions {
		vector.FillRect(
			screen,
			float32(st.X*common.GridSize),
			float32(st.Y*common.GridSize),
			common.GridSize,
			common.GridSize,
			color.RGBA{128, 128, 128, 255},
			true,
		)
	}
}

func (s *Stone) Respawn(worldView WorldView, snake *[]math.Point) {
	for _, entity := range worldView.SearchEntities("score") {
		score := entity.(*Score)

		if score.scoreBoard%5 == 0 {
			Nstone := math.GoodSpawn(snake, &s.positions)
			s.positions = append(
				[]math.Point{Nstone},
				s.positions...,
			)
		}
	}
}

func (s Stone) Tag() string {
	return "stone"
}
