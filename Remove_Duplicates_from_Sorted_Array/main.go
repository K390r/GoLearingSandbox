package main

import "fmt"

func removeDuplicates(nums []int) int {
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
	if k != len(expectedNums) {
		fmt.Println(k, nums, expectedNums)
		panic("Неверный результат")
	}
	flag := true
	for i := 0; i < k; i++ {
		if nums[i] != expectedNums[i] {
			flag = false
			break
		}
	}
	if !flag {
		fmt.Println(k, nums, expectedNums)
		panic("Неверный результат")
	} else {
		fmt.Println("Верно")
	}
}
