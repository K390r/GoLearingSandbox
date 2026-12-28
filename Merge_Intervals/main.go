package main

import "fmt"

type event struct {
	coord int
	delta int
}

func less(a, b event) bool {
	if a.coord != b.coord {
		return a.coord < b.coord
	}
	return a.delta > b.delta
}

func merge(intervals [][]int) [][]int {
	if len(intervals) == 0 {
		return [][]int{}
	}

	events := mergeAll(intervals)

	result := [][]int{}
	balance := 0
	start := 0

	for _, ev := range events {
		if balance == 0 {
			start = ev.coord
		}
		balance += ev.delta
		if balance == 0 {
			result = append(result, []int{start, ev.coord})
		}
	}
	return result
}

func mergeArrays(nums1 []event, m int, nums2 []event, n int) {
	i := m - 1
	j := n - 1
	k := m + n - 1

	for j >= 0 {
		if i >= 0 && !less(nums1[i], nums2[j]) {
			nums1[k] = nums1[i]
			i--
		} else {
			nums1[k] = nums2[j]
			j--
		}
		k--
	}
}

func mergeAll(intervals [][]int) []event {
	total := 2 * len(intervals)
	src := make([]event, total)

	for i, iv := range intervals {
		src[2*i] = event{coord: iv[0], delta: 1}
		src[2*i+1] = event{coord: iv[1], delta: -1}
	}
	dst := make([]event, total)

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
	intervals := [][]int{{1, 3}, {2, 6}, {8, 10}, {15, 18}, {18, 18}}
	fmt.Println(merge(intervals))
}
