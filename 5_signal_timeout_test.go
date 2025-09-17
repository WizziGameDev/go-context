package go_context

import (
	"context"
	"fmt"
	"runtime"
	"testing"
	"time"
)

/*
	Context timeout memiliki batas waktu proses namun juga memiliki function close()
	Jadi keduanya perlu di terapkan agar tidak ada goroutine yang leak
	Ketika elebihi timeout yang ditentukan akan otomatis melakukan close(),
	tidak ada masalah jika close() 2x (close signal cancel dan timeout)

	Untuk time paramnya menggunakan waktu dari sekarang
*/

func LoopCounterTimeOut(ctx context.Context) chan int {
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

func TestTimeOut(t *testing.T) {
	fmt.Println("Total goroutine start: ", runtime.NumGoroutine())
	parrent := context.Background()

	timeoutContext, cancel := context.WithTimeout(parrent, 5*time.Second)
	defer cancel()

	destination := LoopCounterTimeOut(timeoutContext)
	fmt.Println("Total goroutine run	: ", runtime.NumGoroutine())

	for n := range destination {
		fmt.Println("Counter: ", n)
	}

	fmt.Println("Total goroutine end: ", runtime.NumGoroutine())
}
