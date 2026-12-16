package main

import (
	"fmt"
)

func pack(items, size int) (int, int) { return items / size, items % size }
func main()                           { boxes, loose := pack(14, 4); fmt.Println(boxes, loose) }
