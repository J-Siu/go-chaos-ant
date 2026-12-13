package world

// Black and White board
// map[x]map[y]
// uninitialize position is white
type TypeBoard map[int]map[int]bool

const (
	Black = true
	White = false
)

func (t *TypeBoard) Flip(pos TypeVector) {
	if _, ok := (*t)[pos.X][pos.Y]; ok {
		(*t)[pos.X][pos.Y] = !(*t)[pos.X][pos.Y]
		return
	}
	if (*t)[pos.X] == nil {
		// map[y] not exist, create it
		(*t)[pos.X] = make(map[int]bool)
	}
	(*t)[pos.X][pos.Y] = Black
}

// true = black
// false = white
func (t *TypeBoard) GetColor(pos TypeVector) bool {
	if _, ok := (*t)[pos.X][pos.Y]; ok {
		return (*t)[pos.X][pos.Y]
	}
	return White
}

// "B" = black
// "W" = White
func (t *TypeBoard) GetColorString(pos TypeVector) string {
	if t.GetColor(pos) == Black {
		return "B"
	}
	return "W"
}
