# 09 · Escape the dungeon

An HTTP handler reads a request and writes a response. httptest lets you exercise it in memory. Import a package by its module path plus folder. Capitalized functions are visible outside their package.

## Try the [example](example/main.go)

```sh
go run ./09-api/example
```

Expect 200 Ada. Try omitting the query parameter. A missing value reads as an empty string.

## Your challenge

Implement Turn for GET /turn?hp=10. Parse hp with strconv.Atoi. Use http.Error with status 400 for missing, noninteger or nonpositive HP. Import traps "github.com/mammadmammadli/golang/03-traps" and call traps.Survive with hits [2,4,1]. Write JSON with numeric hp and hits fields using json.NewEncoder(w).Encode. Set Content-Type to application/json before writing. With 10 HP expect {"hp":3,"hits":3}.

Bonus: create cmd/server/main.go, import this room as api and register api.Turn with http.HandleFunc. Listen on 127.0.0.1:8080 and try the URL in your browser.

Edit [task.go](task.go). Read [the tests](task_test.go) to see exactly what counts as a win.

```sh
go test -v ./09-api
```
