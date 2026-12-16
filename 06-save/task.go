package dungeon

import "errors"

type Save struct {
	Name string `json:"name"`
	HP   int    `json:"hp"`
}

func Load(data []byte) (Save, error) { return Save{}, errors.New("TODO") }
