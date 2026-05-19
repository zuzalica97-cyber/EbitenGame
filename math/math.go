package math

import (
	"math/rand"
	"my-ebiten-game/common"
)

var (
	DirUp    = Point{X: 0, Y: -1}
	DirDowm  = Point{X: 0, Y: 1}
	DirLeft  = Point{X: -1, Y: 0}
	DirRight = Point{X: 1, Y: 0}
)

type Point struct {
	X, Y int
}

func (p Point) Equals(other Point) bool {
	return p.X == other.X && p.Y == other.Y
}

func (p Point) Add(other Point) Point {
	return Point{
		X: p.X + other.X,
		Y: p.Y + other.Y,
	}
}

func GoodSpawn(snake *[]Point, stone *[]Point) Point {
	i := false
	var foodX int
	var foodY int
	for i == false {
		foodX = rand.Intn(common.ScreenWidth / common.GridSize)
		foodY = rand.Intn(common.ScreenHeight / common.GridSize)

		for _, sp := range *snake {
			if sp.X == foodX || sp.Y == foodY {
				i = false
			}
		}

		for _, st := range *stone {
			if st.X == foodX || st.Y == foodY {
				i = false
			}
		}

		i = true
	}
	return Point{
		X: foodX,
		Y: foodY,
	}
}

func (p Point) IsBadCollision(snakes []Point, stones []Point) bool {

	if p.X < 0 || p.Y < 0 ||
		p.X >= common.ScreenWidth/common.GridSize ||
		p.Y >= common.ScreenHeight/common.GridSize {
		return true
	}

	for _, sp := range snakes {
		if sp == p {
			return true
		}
	}

	for _, sp := range stones {
		if sp == p {
			return true
		}
	}

	return false
}

func RandomPostion() Point {
	return Point{
		X: rand.Intn(common.ScreenWidth / common.GridSize),
		Y: rand.Intn(common.ScreenHeight / common.GridSize),
	}
}
