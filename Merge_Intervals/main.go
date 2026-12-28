package main

import "fmt"

func merge(intervals [][]int) [][]int {
	if len(intervals) == 0 {
		return [][]int{}
	}

	container := mergeAll(intervals)

	delta := make(map[int]int, 2*len(intervals))
	for _, iv := range intervals {
		delta[iv[0]]++
		delta[iv[1]]--
	}

	result := [][]int{}
	balance := 0
	start := 0
	for i, v := range container {
		if i > 0 && container[i-1] == v {
			continue
		}
		if balance == 0 {
			start = v
		}
		balance += delta[v]
		if balance == 0 {
			result = append(result, []int{start, v})
		}
	}
	return result
}

func mergeArrays(nums1 []int, m int, nums2 []int, n int) {
	i := m - 1
	j := n - 1
	k := m + n - 1

	for j >= 0 {
		if i >= 0 && nums1[i] > nums2[j] {
			nums1[k] = nums1[i]
			i--
		} else {
			nums1[k] = nums2[j]
			j--
		}
		k--
	}
}

func mergeAll(intervals [][]int) []int {
	total := 2 * len(intervals)
	if total == 0 {
		return []int{}
	}

	src := make([]int, total)
	for i, iv := range intervals {
		src[2*i] = iv[0]
		src[2*i+1] = iv[1]
	}
	dst := make([]int, total)

	for width := 2; width < total; width *= 2 {
		for left := 0; left < total; left += 2 * width {
			mid := left + width
			if mid > total {
				mid = total
			}
			right := left + 2*width
			if right > total {
				right = total
			}
			copy(dst[left:mid], src[left:mid])
			mergeArrays(dst[left:right], mid-left, src[mid:right], right-mid)
		}
		src, dst = dst, src
	}
	return src
}

func main() {
	intervals := [][]int{[]int{1, 3}, []int{2, 6}, []int{8, 10}, []int{15, 18}}
	fmt.Println(merge(intervals))
}
