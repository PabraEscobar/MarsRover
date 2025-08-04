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
