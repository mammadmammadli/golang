package main

import (
	"fmt"
)

type Wallet struct{ Coins int }

func (w *Wallet) Deposit(n int) { w.Coins += n }
func main()                     { w := Wallet{Coins: 2}; w.Deposit(3); fmt.Println(w.Coins) }
