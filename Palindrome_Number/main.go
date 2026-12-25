package main

import (
	"fmt"
	"strconv"
)

func isPalindrome(x int) bool {
	if x < 0 {
		return false
	}
	num := strconv.Itoa(x)
	n := len(num)
	for i, el := range num[:n/2] {
		if el != rune(num[n-i-1]) {
			return false
		}
	}
	return true
}

func main() {
	fmt.Println(isPalindrome(123321))
	fmt.Println(isPalindrome(-123321))
	fmt.Println(isPalindrome(223321))
}
