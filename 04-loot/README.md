# 04 · Inventory

A map pairs unique keys with values. Reading a missing int gives zero, so incrementing a new key starts it at one. Initialize the map before writing. A nil map allows reads but panics on writes.

## Try the [example](example/main.go)

```sh
go run ./04-loot/example
```

Expect 3 and 0. Try value, ok := scores["blue"] and print both to distinguish a missing entry from a stored zero.

## Your challenge

Count each item by its exact name, skipping empty strings. Return an initialized empty map for no items. Do not merge different capitalizations.

Edit [task.go](task.go). Read [the tests](task_test.go) to see exactly what counts as a win.

```sh
go test -v ./04-loot
```
