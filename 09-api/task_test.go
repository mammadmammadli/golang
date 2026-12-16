package dungeon

import (
	"encoding/json"
	"maps"
	"net/http/httptest"
	"testing"
)

func TestRoom(t *testing.T) {
	for _, c := range []struct {
		q              string
		code, hp, hits int
	}{{"", 400, 0, 0}, {"x", 400, 0, 0}, {"0", 400, 0, 0}, {"-2", 400, 0, 0}, {"10", 200, 3, 3}, {"5", 200, 0, 2}} {
		w := httptest.NewRecorder()
		Turn(w, httptest.NewRequest("GET", "/turn?hp="+c.q, nil))
		if w.Code != c.code {
			t.Errorf("hp=%q status %d want %d", c.q, w.Code, c.code)
			continue
		}
		if c.code == 200 {
			var got map[string]int
			if w.Header().Get("Content-Type") != "application/json" || json.Unmarshal(w.Body.Bytes(), &got) != nil || !maps.Equal(got, map[string]int{"hp": c.hp, "hits": c.hits}) {
				t.Errorf("hp=%s want JSON hp=%d hits=%d got %s", c.q, c.hp, c.hits, w.Body.String())
			}
		}
	}
}
