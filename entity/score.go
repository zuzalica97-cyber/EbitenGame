package entity

import (
	"github.com/hajimehoshi/ebiten/v2"
)

var _ Entity = (*Score)(nil)

type Score struct {
	scoreBoard int
}

func NewScore() *Score {
	return &Score{scoreBoard: 0}
}

func (s *Score) AddInSore() {
	s.scoreBoard++
}

func (s Score) Peredacha() int {
	return s.scoreBoard
}

func (s *Score) Update(world WorldView) bool {
	return false
}

func (s *Score) Draw(screen *ebiten.Image) {
}

func (s *Score) Tag() string {
	return "score"
}
