package main

import (
	"fmt"
)

func testEmptyStruct() {
	es1 := struct{}{}
	es2 := struct{}{}
	es3 := struct{}{}

	fmt.Printf("Adresse von es1: %p\n", &es1)
	fmt.Printf("Adresse von es2: %p\n", &es2)
	fmt.Printf("Adresse von es3: %p\n", &es3)
}

func main() {
	testEmptyStruct()
}
