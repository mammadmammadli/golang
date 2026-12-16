package dungeon

import (
	"testing"
)

func TestRoom(t *testing.T) {
	h := Hero{4, 10}
	for _, c := range [][3]int{{-2, 0, 4}, {3, 3, 7}, {5, 3, 10}, {1, 0, 10}} {
		if n := h.Heal(c[0]); n != c[1] || h.HP != c[2] {
			t.Fatalf("Heal(%d) gave %d, HP %d, want %d and %d", c[0], n, h.HP, c[1], c[2])
		}
	}
}
