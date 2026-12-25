package main

import "fmt"

func isAnagram(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}
	letterCount := make(map[rune]int, len(s))
	for _, letter := range s {
		letterCount[letter]++
	}
	for _, letter := range t {
		letterCount[letter]--
		if letterCount[letter] < 0 {
			return false
		}
	}
	return true
}

func main() {
	s := "anagram"
	t := "nagaram"
	fmt.Println(isAnagram(s, t))
}
