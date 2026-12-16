package dungeon

import (
	"testing"
	"time"
)

func TestRoom(t *testing.T) {
	if Scout(nil) != 0 {
		t.Fatal("empty should return zero")
	}
	started := make(chan bool, 2)
	release := make(chan struct{})
	defer func() {
		select {
		case <-release:
		default:
			close(release)
		}
	}()
	job := func() int { started <- true; <-release; return 4 }
	done := make(chan int, 1)
	go func() { done <- Scout([]func() int{job, job}) }()
	timer := time.After(2 * time.Second)
	for i := 0; i < 2; i++ {
		select {
		case <-started:
		case <-done:
			t.Fatal("returned before both scouts started")
		case <-timer:
			t.Fatal("launch both scouts concurrently")
		}
	}
	close(release)
	select {
	case n := <-done:
		if n != 8 {
			t.Errorf("got %d want 8", n)
		}
	case <-timer:
		t.Fatal("scouts stalled")
	}
}
