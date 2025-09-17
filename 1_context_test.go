package go_context

import (
	"context"
	"fmt"
	"testing"
)

func TestContext(t *testing.T) {

	// Inisiasi background langsung
	background := context.Background()
	fmt.Println("Background: ", background)

	// Tidak ada isi nya, buat kedepannya
	todo := context.TODO()
	fmt.Println("TODO: ", todo)
}
