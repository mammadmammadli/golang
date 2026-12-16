package dungeon

import (
	"testing"
)

func TestRoom(t *testing.T) {
	for _, c := range []struct {
		hp, level int
		k         bool
		want      string
	}{{0, 6, true, "fallen"}, {-1, 1, false, "fallen"}, {1, 5, false, "open"}, {1, 4, true, "open"}, {1, 4, false, "locked"}} {
		if got := Gate(c.hp, c.level, c.k); got != c.want {
			t.Errorf("%+v got %q", c, got)
		}
	}
}
