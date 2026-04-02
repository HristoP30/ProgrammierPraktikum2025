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

func NewString() *MyString {
	return &MyString{value: "", lastByteRead: 0}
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

// A5

type HTTPError struct {
	statusCode int
}

func (e HTTPError) Error() string {
	return fmt.Sprintf("HTTP error with status Code %d", e.statusCode)
}

type FileError struct {
	reason string
}

func (e FileError) Error() string {
	return fmt.Sprintf("File Error: %s", e.reason)
}

// A6

func HandleSpeaker(s Speaker) {
	switch speaker := s.(type) {
	case Cat:
		fmt.Println("it's a cat", speaker.Speak())
	case Dog:
		fmt.Println("it's a dog", speaker.Speak())
	default:
		fmt.Println("it's unknown", speaker.Speak())
	}
}

func main() {
	testCatsAndDogs()
	testReadWrite()
	testStringer()
	testError()
	testSpeaker()
}

func testCatsAndDogs() {
	speakers := []Speaker{Cat{}, Dog{}}

	for _, speaker := range speakers {
		fmt.Println(speaker.Speak())
	}
}

func testReadWrite() {
	s := NewString()
	fmt.Printf("created empty string: %v\n", s.value == "")
	fmt.Println("writing 'hi there'...")
	_, _ = s.Write([]byte("hi "))
	_, _ = s.Write([]byte("there"))
	fmt.Printf("'hi there' has been written: %v\n", s.value == "hi there")
}

func testStringer() {
	testString := "hello there"
	s := NewString()
	_, _ = s.Write([]byte(testString))
	fmt.Printf("string produced via .String() is correct: %v\n", fmt.Sprintf(s.String()) == testString)
}

func testError() {
	errors := []error{
		FileError{},
		HTTPError{},
		fmt.Errorf("I am a custom error"),
	}

	messages := make(map[string]bool)

	for _, err := range errors {
		messages[err.Error()] = true
	}

	fmt.Printf("every error got a unique message: %v\n", len(messages) == len(errors))
}

type Cow struct{}

func (c Cow) Speak() string {
	return "Moo!"
}

func testSpeaker() {
	speakers := []Speaker{Cat{}, Dog{}, Cow{}}

	for _, err := range speakers {
		HandleSpeaker(err)
	}
}
