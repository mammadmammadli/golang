package dungeon

import (
	"fmt"
	"testing"
)

func TestRoom(t *testing.T) {
	for _, s := range []string{`{`, `{}`, `{"name":"A","hp":-1}`, `{"name":"A","hp":"1"}`} {
		if _, err := Load([]byte(s)); err == nil {
			t.Errorf("accepted %s", s)
		}
	}
	for _, hp := range []int{0, 7} {
		v, e := Load([]byte(fmt.Sprintf(`{"name":"A","hp":%d}`, hp)))
		if e != nil || v != (Save{"A", hp}) {
			t.Errorf("hp %d got %+v %v", hp, v, e)
		}
	}
}
