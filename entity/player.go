package entity

import (
	"image/color"
	"my-ebiten-game/common"
	"my-ebiten-game/math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

var _ Entity = (*Player)(nil)

type Player struct {
	body       []math.Point
	direcction math.Point
}

func NewPlayer(start, dir math.Point) *Player {
	return &Player{
		body:       []math.Point{start},
		direcction: dir,
	}
}

func (p *Player) Update(worldView WorldView) bool {
	newHead := p.body[0].Add(p.direcction)

	for _, entity := range worldView.SearchEntities("stone") {
		stone := entity.(*Stone)
		if newHead.IsBadCollision(p.body, stone.positions) {
			return true
		}
	}

	grow := false

	for _, entity := range worldView.SearchEntities("food") {
		food := entity.(*Food)
		if newHead.Equals(food.position) {
			for _, entitySc := range worldView.SearchEntities("score") {
				score := entitySc.(*Score)
				score.AddInSore()
			}
			for _, enentitySt := range worldView.SearchEntities("stone") {
				stone := enentitySt.(*Stone)
				stone.Respawn(worldView, &p.body)
				grow = true
				food.Respawn(&p.body, &stone.positions)
				break
			}
		}
	}

	if grow {
		p.body = append(
			[]math.Point{newHead},
			p.body...,
		)
	} else {
		p.body = append(
			[]math.Point{newHead},
			p.body[:len(p.body)-1]...,
		)
	}

	return false
}

func (p *Player) Draw(screen *ebiten.Image) {
	for _, pt := range p.body {
		vector.FillRect(screen,
			float32(pt.X*common.GridSize),
			float32(pt.Y*common.GridSize),
			common.GridSize,
			common.GridSize,
			color.White,
			true,
		)
	}
}

func (p *Player) SetDirection(dir math.Point) {
	p.direcction = dir
}

func (p Player) Tag() string {
	return "player"
}
