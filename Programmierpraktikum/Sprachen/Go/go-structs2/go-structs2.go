package main

import (
	"fmt"
)

func testEmptyStruct() {
	s1 := struct{}{}
	s2 := struct{}{}
	s3 := struct{}{}

	fmt.Println(&s1)
	fmt.Println(&s2)
	fmt.Println(&s3)
}

func main() {
	testEmptyStruct()
}
