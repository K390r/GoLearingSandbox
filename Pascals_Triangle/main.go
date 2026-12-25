package main

import "fmt"

func generate(numRows int) [][]int {
	arr := make([][]int, numRows)
	for i := range arr {
		arr[i] = make([]int, i+1)
		arr[i][0], arr[i][i] = 1, 1
		for j := 1; j < i; j++ {
			arr[i][j] = arr[i-1][j-1] + arr[i-1][j]
		}
	}
	return arr
}

func main() {
	fmt.Println(generate(5))
}
