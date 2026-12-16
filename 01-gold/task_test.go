package dungeon

import (
	"testing"
)

func TestRoom(t *testing.T) {
	for _, c := range [][4]int{{23, 5, 4, 3}, {12, 3, 4, 0}, {2, 5, 0, 2}, {0, 1, 0, 0}} {
		a, b := Split(c[0], c[1])
		if a != c[2] || b != c[3] {
			t.Errorf("Split(%d,%d) = (%d,%d), want (%d,%d)", c[0], c[1], a, b, c[2], c[3])
		}
	}
}
