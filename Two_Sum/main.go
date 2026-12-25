package main

import "fmt"

func twoSum(nums []int, target int) []int {
	checked := make(map[int]int, len(nums))
	for i, num := range nums {
		val, ok := checked[target-num]
		if ok {
			return []int{val, i}
		} else {
			checked[num] = i
		}
	}
	return nil
}

func main() {
	nums := []int{2, 4, 5, 6, 11, 24, 25}
	target := 13
	fmt.Println(twoSum(nums, target))
}
