package world

import (
	"fmt"
	"math"
)

// ant position and direction
type TypeAnt struct {
	Board     TypeBoard
	Direction TypeDirection // facing direction
	Position  TypeVector    // position on the board
}

func (t *TypeAnt) New(board TypeBoard, direction TypeDirection) *TypeAnt {
	t.Board = board
	t.Direction = direction
	return t
}

// color: or current position
func (t *TypeAnt) Move() {
	// turn
	if t.Board.GetColor(t.Position) == Black {
		t.Direction.TurnLeft()
	} else {
		t.Direction.TurnRight()
	}
	// flip board
	t.Board.Flip(t.Position)
	// move
	t.Position.X += t.Direction.X
	t.Position.Y += t.Direction.Y
}

func (t *TypeAnt) DistanceFromOrigin() float64 {
	return math.Sqrt(math.Pow(float64(t.Position.X), 2) + math.Pow(float64(t.Position.Y), 2))
}

// x,y,direction,color,distance
func (t *TypeAnt) String() string {
	return fmt.Sprintf("%d,%d,%s,%s,%.2f",
		t.Position.X,
		t.Position.Y,
		t.Direction.String(),
		t.Board.GetColorString(t.Position),
		t.DistanceFromOrigin(),
	)
}
