package main

import "fmt"

func reverseString(s []byte) {
	n := len(s)
	for i := 0; i < n/2; i++ {
		s[i], s[n-i-1] = s[n-i-1], s[i]
	}
}

func main() {
	s := []byte("qweasdzxc")
	reverseString(s)
	fmt.Println(string(s))
	s = []byte("qweasdzx")
	reverseString(s)
	fmt.Println(string(s))
	s = []byte("")
	reverseString(s)
	fmt.Println(string(s))
	s = []byte("a")
	reverseString(s)
	fmt.Println(string(s))
}
