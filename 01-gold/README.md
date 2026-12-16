# 01 · Split the treasure

A Go program starts in function main of package main. An import lets you call another package, such as fmt for printing. Inside a function, `:=` creates a variable and infers its type. Use `=` to change it later.

In `func pack(items, size int) (int, int)`, both inputs are whole numbers and the two results are whole numbers too. Integer division drops the fraction. The remainder operator % tells you what is left.

## Try the [example](example/main.go)

```sh
go run ./01-gold/example
```

Four items fit in each box. The output is `3 2` because 3 × 4 + 2 = 14. Change 14 to 16 and predict both values before running again.

## Your challenge

Implement Split. Return the gold **per player** first and the coins left in the chest second. Gold is nonnegative and players is always positive. For 23 coins and 5 players, each gets 4 and 3 stay behind. Try writing the return expression from memory. How can you check that no gold disappeared?

Edit [task.go](task.go). Read [the tests](task_test.go) to see exactly what counts as a win.

```sh
go test -v ./01-gold
```

## Read your first failure

The starter returns two zeros. Look for this line in the test output.

```text
Split(23,5) = (0,0), want (4,3)
```

Read it from left to right. The test called your function with 23 coins and 5 players. Your function returned 0 coins each and 0 left over. The test expected 4 each and 3 left over.

If you get `(3,4)`, check the order of the return values. If you get a compiler error, start with the first file and line number it prints. The tests can only run once the code compiles.

### Add your own case

Open task_test.go and find the four-number groups. Each group records gold, players, expected share and expected remainder, in that order. Add a case for 17 coins and 3 players. Calculate the expected pair on paper first.

### Check your understanding

1. Why can the remainder never be as large as the player count?
2. What happens when the party has more players than coins?
3. How could you change the function signature to handle zero players? Revisit this after room 06.
