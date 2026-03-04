package main

import "fmt"

func main() {

	// A1
	names := []string{"Alice", "Bob", "Eva"}
	fmt.Println("Names:", names)

	// A2
	evenNumbers := [6]int{2, 4, 6, 8, 10, 12}
	evenNumbersSlice := evenNumbers[0:4]
	fmt.Println("evenNumbersSlice:", evenNumbersSlice)

	// A3
	evenNumbersSliceShort := evenNumbers[:4]
	fmt.Println("evenNumbersSliceShort:", evenNumbersSliceShort)

}
