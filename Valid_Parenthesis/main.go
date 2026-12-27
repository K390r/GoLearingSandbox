package main

import "fmt"

type Node struct {
	Val  rune
	Next *Node
}

type Stack struct {
	top *Node
}

func Constructor() Stack {
	return Stack{}
}

func (this *Stack) Push(value rune) {
	this.top = &Node{
		Val:  value,
		Next: this.top,
	}
}

func (this *Stack) Pop() {
	if this.top == nil {
		return
	}
	this.top = this.top.Next
}

func (this *Stack) IsEmpty() bool {
	return this.top == nil
}

func (this *Stack) Top() rune {
	return this.top.Val
}

func isValid(s string) bool {
	stack := Constructor()
	for _, ch := range s {
		switch ch {
		case '(':
			stack.Push(')')
		case '[':
			stack.Push(']')
		case '{':
			stack.Push('}')
		default:
			if stack.IsEmpty() || stack.Top() != ch {
				return false
			}
			stack.Pop()
		}
	}
	return stack.IsEmpty()
}

func main() {
	fmt.Println(isValid("(){{[]}}[]"))
	fmt.Println(isValid("(){{{[}]}}"))
	fmt.Println(isValid("([){{{[]}}]"))
}
