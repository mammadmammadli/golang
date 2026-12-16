# 07 · Merchant market

An interface describes required methods. Any type with those methods satisfies it automatically. A test can supply a small fake implementation to make results predictable.

## Try the [example](example/main.go)

```sh
go run ./07-shop/example
```

The owl prints hoot. Add a second type with Speak and pass it to greet without editing greet.

## Your challenge

Ask the supplied shop for each price, including repeated items. The bool indicates availability. Return (0,false) if anything is missing. Otherwise return the total and true. An empty cart succeeds.

Edit [task.go](task.go). Read [the tests](task_test.go) to see exactly what counts as a win.

```sh
go test -v ./07-shop
```
