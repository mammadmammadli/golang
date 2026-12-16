package main

import (
	"encoding/json"
	"fmt"
)

type Chest struct {
	Gold int `json:"gold"`
}

func main() {
	var c Chest
	err := json.Unmarshal([]byte(`{"gold":7}`), &c)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(c.Gold)
}
