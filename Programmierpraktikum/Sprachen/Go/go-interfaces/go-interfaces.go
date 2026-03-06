package main

import "fmt"

// A1
type Speaker interface {
	Speak() string
}

type Cat struct{}

func (c Cat) Speak() string {
	return "Meow!"
}

type Dog struct{}

func (c Dog) Speak() string {
	return "Woof!"
}

// A2
type MyString struct {
	value        string
	lastByteRead int
}

func NewString(value string) *MyString {
	return &MyString{value: value, lastByteRead: 20}
}

func (mS *MyString) String() string {
	return mS.value
}

// A3
func (ms *MyString) Read(p []byte) (n int, err error) {

}

func main() {
	speakers := []Speaker{Cat{}, Dog{}}
	for _, speaker := range speakers {
		fmt.Println(speaker.Speak())
	}

	test := NewString("TEST")
	fmt.Println(test)

}
