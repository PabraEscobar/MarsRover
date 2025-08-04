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
