package go_context

import (
	"context"
	"fmt"
	"runtime"
	"testing"
	"time"
)

func LoopCounter(ctx context.Context) chan int {
	destination := make(chan int)

	go func() {
		defer close(destination)
		counter := 1

		for {
			select {
			case <-ctx.Done(): // signal close di trigger dan akan berhenti
				return
			default:
				destination <- counter
				counter++
			}
		}
	}()

	return destination
}

func TestContextWithCancel(t *testing.T) {
	parrent := context.Background()

	fmt.Println("Total goroutine start: ", runtime.NumGoroutine())
	ctx, cancel := context.WithCancel(parrent)

	destination := LoopCounter(ctx)
	for n := range destination {
		fmt.Println("Counter", n)
		if n == 10 {
			break
		}
	}

	cancel() // kirim sinyal cancel ke context child

	time.Sleep(3 * time.Second)
	fmt.Println("Total goroutine end: ", runtime.NumGoroutine())
}
