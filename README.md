# Dungeon Run • Learn Go by building a game

Your adventurer has one goal. Get out with the loot. Each room teaches one part of the game engine. The last room connects your work to a web server.

| Room | Learn | Build |
|---|---|---|
| [01](01-gold) | Types, expressions, functions | Split the treasure |
| [02](02-gate) | Conditions and early returns | Guard a locked gate |
| [03](03-traps) | Slices, loops and state | Survive a corridor |
| [04](04-loot) | Maps and zero values | Count inventory |
| [05](05-hero) | Structs, methods and pointers | Heal a hero |
| [06](06-save) | JSON and errors | Load a save file |
| [07](07-shop) | Interfaces and test doubles | Price a shopping cart |
| [08](08-scout) | Goroutines and channels | Scout rooms concurrently |
| [09](09-api) | Packages, HTTP and testing | Serve a playable turn |

## Start here

Open a terminal in this repository. Run these commands one at a time.

```sh
go version
go run ./01-gold/example
go test -v ./01-gold
```

The first test should fail. Read [room 01](01-gold/README.md), edit only its task.go, then repeat the test. Replace the folder name for each new room. Examples are separate programs, so you can experiment freely.

**Sprint plan** • Try rooms 1–3 on day one, 4–6 on day two, then one advanced room per day. Before moving on, predict the example output, pass the tests, add one case of your own and explain the result aloud. If stuck, share your attempt and the first failing test for a hint.

## Keep your progress

After a room passes, format and save it. Substitute your room number and name.

```sh
go fmt ./01-gold/...
git add 01-gold
git commit -m "Solve room 01 and test an extra case"
git push
```

Run `go test ./...` for the full scoreboard. Unsolved rooms will fail until you implement them. The final room also needs room 03.
