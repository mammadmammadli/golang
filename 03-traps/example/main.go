package main

import (
	"fmt"
)

func main() {
	energy := 10
	for _, cost := range []int{2, 3, 1} {
		energy -= cost
		fmt.Println(energy)
	}
}
