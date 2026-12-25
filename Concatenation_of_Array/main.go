package main

import "fmt"

func getConcatenation(nums []int) []int {
	n := len(nums)
	newArr := make([]int, n*2)
	for i, num := range nums {
		newArr[i] = num
		newArr[i+n] = num
	}
	return newArr
}

func main() {
	fmt.Println(getConcatenation([]int{1, 2, 3}))
}
