package main

import "fmt"

type KthLargest struct {
	k    int
	heap []int
}

func Constructor(k int, nums []int) KthLargest {
	kl := KthLargest{
		k:    k,
		heap: make([]int, 0, k+1),
	}
	for _, num := range nums {
		kl.Add(num)
	}
	return kl
}

func (this *KthLargest) Add(val int) int {
	if len(this.heap) < this.k {
		this.heap = append(this.heap, val)
		this.siftUp(len(this.heap) - 1)
	} else if val > this.heap[0] {
		this.heap[0] = val
		this.siftDown(0)
	}
	return this.heap[0]
}

func (this *KthLargest) siftUp(i int) {
	for i > 0 {
		parent := (i - 1) / 2
		if this.heap[i] >= this.heap[parent] {
			break
		}
		this.heap[i], this.heap[parent] = this.heap[parent], this.heap[i]
		i = parent
	}
}

func (this *KthLargest) siftDown(i int) {
	n := len(this.heap)
	for {
		smallest := i
		left := 2*i + 1
		right := 2*i + 2

		if left < n && this.heap[left] < this.heap[smallest] {
			smallest = left
		}
		if right < n && this.heap[right] < this.heap[smallest] {
			smallest = right
		}
		if smallest == i {
			break
		}
		this.heap[i], this.heap[smallest] = this.heap[smallest], this.heap[i]
		i = smallest
	}
}

func main() {
	kl := Constructor(3, []int{4, 5, 8, 2})
	fmt.Println(kl.Add(3))
	fmt.Println(kl.Add(5))
	fmt.Println(kl.Add(10))
	fmt.Println(kl.Add(9))
	fmt.Println(kl.Add(4))
}
