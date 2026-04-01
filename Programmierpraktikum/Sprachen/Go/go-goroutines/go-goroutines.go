package main

import (
	"fmt"
	"time"
)

// A1
func delayedGreeting(msg string) {
	time.Sleep(2 * time.Second)
	fmt.Println(msg)
}

// A2

func testGo() {
	go delayedGreeting("Hello world delay")
	fmt.Println("Hello world")
}

// A4
func testGoAnonymous() {
	go func() {
		time.Sleep(2 * time.Second)
		fmt.Println("Hello world delay")
	}()

	fmt.Println("Hello world")
}

func main() {
	testGo()
	testGoAnonymous()

	// A3
	for {
	}

}
