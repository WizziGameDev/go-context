package go_context

import (
	"context"
	"fmt"
	"runtime"
	"testing"
	"time"
)

/*
	Context deadline memiliki acuan waktu tertentu namun juga memiliki function close()
	Jadi keduanya perlu di terapkan agar tidak ada goroutine yang leak
	Ketika melebihi deadline yang ditentukan akan otomatis melakukan close(),
	tidak ada masalah jika close() 2x (close signal cancel dan deadline)

	Untuk time paramnya menggunakan waktu yang telah di tentukan, misal jam 12 siang dll
*/

func LoopCounterDeadline(ctx context.Context) chan int {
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
				time.Sleep(1 * time.Second) // simulasi untuk 1 second
			}
		}
	}()

	return destination
}

func TestDeadline(t *testing.T) {
	fmt.Println("Total goroutine start: ", runtime.NumGoroutine())
	parrent := context.Background()

	deadlineContext, cancel := context.WithDeadline(parrent, time.Now().Add(5*time.Second))
	defer cancel()

	destination := LoopCounterDeadline(deadlineContext)
	fmt.Println("Total goroutine run	: ", runtime.NumGoroutine())

	for n := range destination {
		fmt.Println("Counter: ", n)
	}

	fmt.Println("Total goroutine end: ", runtime.NumGoroutine())
}
