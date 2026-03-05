package main

import "fmt"

func printSlice(s string, x []int) {
	fmt.Printf("%s len=%d cap=%d %v\n",
		s, len(x), cap(x), x)
}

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

	// A4
	slice := make([]int, 5)
	for i := range slice {
		slice[i] = i
	}
	printSlice("slice", slice)

	// A5
	primes := []int{2, 3, 5, 7, 11}

	primesCopy := make([]int, 10)

	copy(primesCopy, primes)

	// Wenn man primesCopy mit make([]int, 10) erstellt und dann mit copy(primesCopy, primes) die 5 Primzahlen kopiert,
	// landen die Werte 2, 3, 5, 7 und 11 am Anfang (Index 0 bis 4). Die restlichen Plätze (Index 5 bis 9) bleiben 0,
	// weil copy nur so viele Elemente überträgt, wie die kleinere Länge erlaubt

	// A9
	testSlices()

}

// A6
func AddElement(slice []int, element, at int) []int {
	// am anfang
	if at < 0 {
		return append([]int{element}, slice...)
	}

	// am ende
	if at >= len(slice) {
		return append(slice, element)
	}

	// in der mitte
	slice = append(slice, 0)
	copy(slice[at+1:], slice[at:])
	slice[at] = element
	return slice
}

// A7
func RemoveElement(slice []int, at int) []int {
	// erse element nehmen
	if at < 0 {
		at = 0
	}

	//letzte element nehmen
	if at >= len(slice) {
		at = len(slice) - 1
	}

	copy(slice[at:], slice[at+1:])
	return slice[:len(slice)-1]

}

// A8
func testSlices() {
	fmt.Println("testing AddElement...")
	s := []int{1, 2, 3}
	for i := 0; i < len(s)+1; i++ {
		sc := make([]int, len(s))
		copy(sc, s)
		fmt.Println(AddElement(sc, 4, i))
	}

	fmt.Println("testing RemoveElement...")
	for i := 0; i < len(s)+1; i++ {
		sc := make([]int, len(s))
		copy(sc, s)
		fmt.Println(RemoveElement(sc, i))
	}
}
