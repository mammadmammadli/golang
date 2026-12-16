package dungeon

import (
	"testing"
)

func TestRoom(t *testing.T) {
	s := fake{"a": 3, "b": 1}
	for _, c := range []struct {
		items []string
		n     int
		ok    bool
	}{{nil, 0, true}, {[]string{"a", "b", "a"}, 7, true}, {[]string{"a", "x"}, 0, false}} {
		if n, ok := Total(s, c.items); n != c.n || ok != c.ok {
			t.Errorf("%+v got %d %v", c, n, ok)
		}
	}
}

type fake map[string]int

func (f fake) Price(item string) (int, bool) {
	n, ok := f[item]
	return n, ok
}
