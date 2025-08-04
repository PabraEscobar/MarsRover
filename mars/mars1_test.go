package mars

import "testing"

func TestNewRover(t *testing.T) {
	_, err := NewRover(1, 2, "N")
	if err != nil {
		t.Errorf("New Rover should be created with (1,2) as a coordinates")
	}
}

func TestNewRoverWithNegativeCoordinates(t *testing.T) {
	_, err := NewRover(-1, -2, "E")
	if err == nil {
		t.Errorf("New rover should not be created with negative coordinates")
	}
}

func TestNewRoverWithDirectionOtherThanNESW(t *testing.T) {
	_, err := NewRover(1, 2, "X")
	if err == nil {
		t.Errorf("New rover should not be created with orientation other than N, S, E, W")
	}
}

func TestFinalDirection(t *testing.T) {
	r, _ := NewRover(1, 2, "N")
	res := r.FinalDirection("LMLMLMLMM")
	if direction[res.face] != "N" {
		t.Errorf("direction should be North")
	}
	if res.x != 1 {
		t.Errorf("final x coordinate should be equals to 1")
	}
	if res.y != 3 {
		t.Errorf("final y coordinate should be equal to 3")
	}
}

func TestFinalDirectionWithCoordinates33E(t *testing.T) {
	r, _ := NewRover(3, 3, "E")
	res := r.FinalDirection("MMRMMRMRRM")
	if direction[res.face] != "E" {
		t.Errorf("direction should be North")
	}
	if res.x != 5 {
		t.Errorf("final x coordinate should be equals to 1")
	}
	if res.y != 1 {
		t.Errorf("final y coordinate should be equal to 3")
	}
}
