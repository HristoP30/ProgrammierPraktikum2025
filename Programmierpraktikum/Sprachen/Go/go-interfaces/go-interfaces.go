package main

import (
	"fmt"
	"io"
)

// A1
type Speaker interface {
	Speak() string
}

type Cat struct{}

func (c Cat) Speak() string {
	return "Meow!"
}

type Dog struct{}

func (d Dog) Speak() string {
	return "Woof!"
}

// A2 & A3
type MyString struct {
	value        string
	lastByteRead int
}

func NewString(value string) *MyString {
	return &MyString{value: value, lastByteRead: 0}
}

func (mS *MyString) String() string {
	return mS.value
}

// A3
func (mS *MyString) Read(p []byte) (n int, err error) {

	if mS.lastByteRead >= len(mS.value) {
		return 0, io.EOF
	}

	n = copy(p, mS.value[mS.lastByteRead:])
	mS.lastByteRead += n

	if mS.lastByteRead >= len(mS.value) {
		err = io.EOF
	}

	return n, err
}

// A4

func (ms *MyString) Write(p []byte) (n int, err error) {
	ms.value += string(p)
	return len(p), nil
}

func main() {

	// A1
	speakers := []Speaker{Cat{}, Dog{}}
	for _, speaker := range speakers {
		fmt.Println(speaker.Speak())
	}

	// A2
	test := NewString("TEST")
	fmt.Println(test)

	// A3

	s := NewString("Hello Reader Test")
	buf := make([]byte, 4)

	for {
		n, err := s.Read(buf)
		if n > 0 {
			fmt.Printf("%q  (read %d bytes)\n", buf[:n], n)
		}

		if err != nil {
			if err == io.EOF {
				fmt.Println("reached end (EOF)")
			} else {
				fmt.Printf("unexpected error: %v\n", err)
			}
			break
		}
	}

	// A4
	sA4 := NewString("")
	s1 := []byte("Hello ")
	s2 := []byte("World ")
	s3 := []byte("!")
	sA4.Write(s1)
	sA4.Write(s2)
	sA4.Write(s3)
	fmt.Println(sA4.String())

}
