package main

import (
	"fmt"
	"slices"
)

func removeDuplicates(nums []int) int {
	if len(nums) == 0 {
		return 0
	}
	j := 1
	last := nums[0]
	for i := 1; i < len(nums); i++ {
		if last != nums[i] {
			last = nums[i]
			nums[j] = nums[i]
			j++
		}
	}
	return j
}

func main() {
	nums := []int{0, 0, 1, 1, 1, 2, 2, 3, 3, 4}
	expectedNums := []int{0, 1, 2, 3, 4}

	k := removeDuplicates(nums)

	if k != len(expectedNums) || !slices.Equal(nums[:k], expectedNums) {
		fmt.Println("Ошибка:", k, nums[:k], expectedNums)
		panic("Неверный результат")
	}
	fmt.Println("Верно")
}
