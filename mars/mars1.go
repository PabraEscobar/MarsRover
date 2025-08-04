package mars

import "errors"

type Rover struct {
	x    int
	y    int
	face int
}

var direction = []string{"N", "E", "S", "W"}

func NewRover(x int, y int, orientation string) (*Rover, error) {
	if x < 0 || y < 0 {
		return nil, errors.New("negative coordinates cannot be allowed")
	}
	if orientation != "N" && orientation != "E" && orientation != "S" && orientation != "W" {
		return nil, errors.New("face direction other than north, east, south and west are not allowed")
	}
	face := -1
	for i := 0; i <= 3; i++ {
		if direction[i] == orientation {
			face = i
		}
	}
	return &Rover{x, y, face}, nil
}

func (r *Rover) FinalDirection(instruction string) *Rover {
	res := []rune(instruction)
	for i := 0; i < len(res); i++ {
		if res[i] == 'L' {
			r.face = (r.face + 3) % 4
		}
		if res[i] == 'R' {
			r.face = (r.face + 1) % 4
		}
		if res[i] == 'M' {
			d := r.face
			switch d {
			case 0:
				r.y = r.y + 1
			case 1:
				r.x = r.x + 1
			case 2:
				r.y = r.y - 1
			case 3:
				r.x = r.x - 1
			}
		}
	}
	return r
}
