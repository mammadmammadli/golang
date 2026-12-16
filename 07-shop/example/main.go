package main

import (
	"fmt"
)

type Speaker interface{ Speak() string }
type Owl struct{}

func (Owl) Speak() string { return "hoot" }
func greet(s Speaker)     { fmt.Println(s.Speak()) }
func main()               { greet(Owl{}) }
