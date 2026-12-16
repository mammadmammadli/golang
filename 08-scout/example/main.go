package main

import (
	"fmt"
)

func double(n int, out chan int) { out <- n * 2 }
func main()                      { out := make(chan int); go double(3, out); go double(5, out); fmt.Println(<-out, <-out) }
