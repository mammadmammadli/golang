package dungeon

import (
	"testing"
)

func TestRoom(t *testing.T) {
	for _, c := range []struct {
		hp      int
		hits    []int
		left, n int
	}{{5, []int{2, 4, 1}, 0, 2}, {3, []int{3, 1}, 0, 1}, {8, []int{0, 2}, 6, 2}, {4, nil, 4, 0}} {
		a, b := Survive(c.hp, c.hits)
		if a != c.left || b != c.n {
			t.Errorf("%+v got %d,%d", c, a, b)
		}
	}
}
