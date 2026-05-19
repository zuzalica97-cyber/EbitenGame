package common

import (
	"time"
)

const (
	ScreenWidth  = 640
	ScreenHeight = 480
	GridSize     = 20
	GameSpeed    = time.Second / 6
)

type Point struct {
	X, Y int
}
