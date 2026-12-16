package main

import (
	"fmt"
)

func main() {
	scores := make(map[string]int)
	scores["red"] += 3
	fmt.Println(scores["red"], scores["blue"])
}
