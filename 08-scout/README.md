# 08 · Parallel scouts

The go keyword starts a function concurrently. A channel transfers typed values. An unbuffered send waits for a receiver. Launch all workers before receiving, then collect one result per worker. Have only the collector update the total.

## Try the [example](example/main.go)

```sh
go run ./08-scout/example
```

Both 6 and 10 arrive. Either can arrive first. Why would calling double directly block?

## Your challenge

Run each supplied function once in its own goroutine. Sum the returned integers through a channel. No jobs means zero. Run go test -race ./08-scout too. The test holds both scouts at a barrier until they have both started.

Edit [task.go](task.go). Read [the tests](task_test.go) to see exactly what counts as a win.

```sh
go test -v ./08-scout
```
