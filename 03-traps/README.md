# 03 · Trap corridor

A slice like []int holds an ordered sequence. In a range loop the first value is the index and the second is the element. The blank identifier _ discards a value. Keep a running total outside the loop.

## Try the [example](example/main.go)

```sh
go run ./03-traps/example
```

The running totals are 8, 5, 4. Move the print after the loop to see only the final state.

## Your challenge

Start with positive hp. Subtract each nonnegative hit in order. Return remaining HP and the number of hits taken. Stop immediately at zero or below and clamp HP to zero. For 5 HP and [2,4,1] return (0,2). An empty corridor costs nothing.

Edit [task.go](task.go). Read [the tests](task_test.go) to see exactly what counts as a win.

```sh
go test -v ./03-traps
```
