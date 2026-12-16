package main

import (
	"fmt"
)

func rank(points int) string {
	if points < 0 {
		return "invalid"
	}
	if points >= 10 {
		return "elite"
	}
	return "rookie"
}
func main() { fmt.Println(rank(-1), rank(10)) }
