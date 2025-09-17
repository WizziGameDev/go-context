package go_context

import (
	"context"
	"fmt"
	"testing"
)

func TestContextGetValue(t *testing.T) {
	contextA := context.Background()

	// Context A
	contextB := context.WithValue(contextA, "b", "B")
	contextC := context.WithValue(contextA, "c", "C")

	// Context B
	contextD := context.WithValue(contextB, "d", "D")
	contextE := context.WithValue(contextB, "e", "E")

	// Context C
	contextF := context.WithValue(contextC, "f", "F")
	contextG := context.WithValue(contextC, "g", "G")

	fmt.Println("Context: ", contextA)
	fmt.Println("Context: ", contextB)
	fmt.Println("Context: ", contextC)
	fmt.Println("Context: ", contextD)
	fmt.Println("Context: ", contextE)
	fmt.Println("Context: ", contextF)
	fmt.Println("Context: ", contextG)

	fmt.Println(contextF.Value("f")) // dapat
	fmt.Println(contextF.Value("c")) // dapat milik parrent
	fmt.Println(contextF.Value("b")) // tidak dapat, beda parrent -> nil
	fmt.Println(contextA.Value("b")) // tidak bisa mengambil data child -> nil
}
