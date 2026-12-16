package dungeon

import (
	"maps"
	"testing"
)

func TestRoom(t *testing.T) {
	for _, items := range [][]string{nil, {"gem", "", "gem", "Gem"}} {
		want := map[string]int{}
		if len(items) > 0 {
			want = map[string]int{"gem": 2, "Gem": 1}
		}
		got := Inventory(items)
		if got == nil || !maps.Equal(got, want) {
			t.Errorf("%q got %#v want %#v", items, got, want)
		}
	}
}
