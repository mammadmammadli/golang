# 06 · Corrupt save

Go functions often return a result and an error. A nil error means success. json.Unmarshal takes bytes and a pointer to the destination. Only exported fields (capitalized names) are populated. Struct tags specify JSON keys.

## Try the [example](example/main.go)

```sh
go run ./06-save/example
```

Expect 7. Replace 7 with a quoted word and read the type error.

## Your challenge

Decode the bytes into Save. Return an error for malformed JSON, incompatible types, empty name or negative HP. Zero HP is valid. Use errors.New for invalid game data. Return the decoded save and nil on success.

Edit [task.go](task.go). Read [the tests](task_test.go) to see exactly what counts as a win.

```sh
go test -v ./06-save
```
