package main

import (
	"fmt"
)

func divide(a, b float64) (result float64, err error) {
	if b == 0 {
		result = 0.0
		err = fmt.Errorf("division by zero")

		return
	} else {
		result = a / b
		err = nil
		return
	}

}

func reduce(initialValue int, operation func(int, int) int, xs ...int) int {
	acc := initialValue

	for _, x := range xs {
		acc = operation(acc, x)
	}
	return acc
}

func testFunctions() {
	fmt.Println(divide(5, 2))
	fmt.Println(divide(5, 0))
	fmt.Println(
		reduce(
			0,
			func(acc, arg int) int { return acc + arg*arg },
			2, 3, 5, 7, 11, 13, 17, 19,
		),
	)
}

func main() {
	testFunctions()
}
