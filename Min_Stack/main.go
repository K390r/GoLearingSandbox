package main

import "fmt"

type Node struct {
	Val  int
	Min  int
	Next *Node
}

type MinStack struct {
	top *Node
}

func Constructor() MinStack {
	return MinStack{}
}

func (this *MinStack) Push(value int) {
	curMin := value
	if this.top != nil && this.top.Min < value {
		curMin = this.top.Min
	}

	this.top = &Node{
		Val:  value,
		Min:  curMin,
		Next: this.top,
	}
}

func (this *MinStack) Pop() {
	if this.top == nil {
		return
	}
	this.top = this.top.Next
}

func (this *MinStack) Top() int {
	return this.top.Val
}

func (this *MinStack) GetMin() int {
	return this.top.Min
}

func main() {
	stack := Constructor()

	stack.Push(-2)
	stack.Push(1)
	stack.Push(0)
	stack.Push(-3)

	fmt.Println("Min: ", stack.GetMin())
	fmt.Println("Top: ", stack.Top())

	stack.Pop()
	fmt.Println("Pop")
	fmt.Println("Min: ", stack.GetMin())
	fmt.Println("Top: ", stack.Top())

	stack.Pop()
	fmt.Println("Pop")
	fmt.Println("Min: ", stack.GetMin())
	fmt.Println("Top: ", stack.Top())
}
