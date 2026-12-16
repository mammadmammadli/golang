# 05 · Healing potion

A struct groups related fields. A method has a receiver before its name. A value receiver gets a copy. A pointer receiver like *Wallet can update the original struct. Go automatically takes the address when calling a pointer method on a local variable.

## Try the [example](example/main.go)

```sh
go run ./05-hero/example
```

Expect 5. Remove the star in the receiver and see why the balance stays at 2.

## Your challenge

Implement Heal on a hero whose HP starts between zero and Max. Ignore nonpositive amounts. Cap HP at Max, update the original hero and return the actual gain. Healing 8/10 by 5 grants 2.

Edit [task.go](task.go). Read [the tests](task_test.go) to see exactly what counts as a win.

```sh
go test -v ./05-hero
```
