# 02 · The locked gate

An if condition must be a bool. Use == for equality, && for both conditions and || for either. A return exits immediately, so put the rule with highest priority first.

## Try the [example](example/main.go)

```sh
go run ./02-gate/example
```

Expect invalid and elite. Change >= to > and watch the boundary at 10.

## Your challenge

Return "fallen" when hp is zero or lower, even with a key. Otherwise return "open" if the hero has a key or is level 5 or higher. Return "locked" in all other cases.

Edit [task.go](task.go). Read [the tests](task_test.go) to see exactly what counts as a win.

```sh
go test -v ./02-gate
```
