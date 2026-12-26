package main

import "fmt"

type ListNode struct {
	Val  int
	Next *ListNode
}

func mergeTwoLists(list1 *ListNode, list2 *ListNode) *ListNode {
	if list1 == nil {
		return list2
	}
	if list2 == nil {
		return list1
	}

	var res, tail *ListNode
	if list1.Val <= list2.Val {
		res = list1
		list1 = list1.Next
	} else {
		res = list2
		list2 = list2.Next
	}
	tail = res

	for list1 != nil && list2 != nil {
		if list1.Val <= list2.Val {
			tail.Next = list1
			list1 = list1.Next
		} else {
			tail.Next = list2
			list2 = list2.Next
		}
		tail = tail.Next
	}

	if list1 != nil {
		tail.Next = list1
	} else {
		tail.Next = list2
	}

	return res
}

func main() {
	head1 := &ListNode{-2, &ListNode{3, nil}}
	head2 := &ListNode{2, nil}
	for cur, steps := mergeTwoLists(head1, head2), 0; cur != nil && steps < 10; cur, steps = cur.Next, steps+1 {
		fmt.Print(cur.Val, " ")
	}
}
