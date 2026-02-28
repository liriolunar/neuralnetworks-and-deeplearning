package nn

type Vector2d struct {
	X, Y uint64
}

func NewVector2d(x, y uint64) *Vector2d {
	return &Vector2d{X: x, Y: y}
}
