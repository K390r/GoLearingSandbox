package main

import "fmt"

type ListNode struct {
	Val  int
	Next *ListNode
}

func reverseList(head *ListNode) *ListNode {
	if head == nil {
		return head
	}
	cur := head
	var arr []*ListNode
	for cur != nil {
		arr = append(arr, cur)
		cur = cur.Next
	}
	for i := len(arr) - 1; i > 0; i-- {
		arr[i].Next = arr[i-1]
	}
	arr[0].Next = nil
	return arr[len(arr)-1]
}

func main() {
	head := &ListNode{1, &ListNode{2, &ListNode{3, nil}}}
	for cur, steps := reverseList(head), 0; cur != nil && steps < 10; cur, steps = cur.Next, steps+1 {
		fmt.Print(cur.Val, " ")
	}
}
