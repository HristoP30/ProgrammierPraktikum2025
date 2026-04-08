package main

import (
	"fmt"
)

// A1
func populateMap(m map[int]int) {

	for i := 0; i <= 4; i++ {
		m[i] = i
	}
}

// A2
func checkAnagram(w1, w2 string) bool {
	// Anker
	if len(w1) != len(w2) {
		return false
	}

	//init
	m := make(map[rune]int)

	//check w1
	for _, r := range w1 {
		m[r]++
	}

	//check w2
	for _, r := range w2 {
		// not in map
		if _, ok := m[r]; !ok {
			return false
		}

		// decrease counter
		m[r]--

		//remove letter
		if m[r] == 0 {
			delete(m, r)
		}
	}
	// if map empty, we have anagram
	return len(m) == 0

}

func testPopulateMap() {
	m := make(map[int]int)
	populateMap(m)
	fmt.Println(m)
}

func testMaps() {
	fmt.Println("testing positive cases...")
	positives := []struct {
		w1, w2 string
		result bool
	}{
		{"listen", "silent", true},
		{"anagram", "nagaram", true},
		{"rat", "tar", true},
		{"evil", "vile", true},
		{"aabbcc", "abcabc", true},
		{"", "", true},
	}

	for _, v := range positives {
		if checkAnagram(v.w1, v.w2) != v.result {
			fmt.Printf("%s %s %v failed\n", v.w1, v.w2, v.result)
			return
		}
	}

	fmt.Println("all positive cases passed!")

	fmt.Println("testing negative cases...")
	negatives := []struct {
		w1, w2 string
		result bool
	}{
		{"hello", "world", false},
		{"abcd", "abc", false},
		{"test", "ttew", false},
		{"abc", "abcc", false},
		{"abc", "def", false},
		{"go", "goo", false},
	}

	for _, v := range negatives {
		if checkAnagram(v.w1, v.w2) != v.result {
			fmt.Printf("%s %s %v failed\n", v.w1, v.w2, v.result)
			return
		}
	}

	fmt.Println("all negative cases passed!")
}

func main() {
	testPopulateMap()
	testMaps()
}
