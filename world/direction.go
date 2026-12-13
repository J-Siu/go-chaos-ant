package world

// Simple 4-direction struct
type TypeDirection TypeVector

func North() TypeDirection { return TypeDirection{X: 0, Y: 1} }
func East() TypeDirection  { return TypeDirection{X: 1, Y: 0} }
func South() TypeDirection { return TypeDirection{X: 0, Y: -1} }
func West() TypeDirection  { return TypeDirection{X: -1, Y: 0} }

// x = x*cos(90) - y*sin(90) = x*0 - y*1 = -y
// y = x*sin(90) - y*cos(90) = x*1 + y*0 = x
func (t *TypeDirection) TurnLeft() { *t = TypeDirection{X: -t.Y, Y: t.X} }

// x = x*cos(-90) - y*sin(-90) = x*0 - y*(-1) = y
// y = x*sin(-90) - y*cos(-90) = x*(-1) + y*0 = -x
func (t *TypeDirection) TurnRight() { *t = TypeDirection{X: t.Y, Y: -t.X} }

func (t *TypeDirection) String() string {
	if *t == North() {
		return "N"
	}
	if *t == East() {
		return "E"
	}
	if *t == South() {
		return "S"
	}
	return "W"
}
