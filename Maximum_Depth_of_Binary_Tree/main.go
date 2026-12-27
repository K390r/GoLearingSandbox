package main

import "fmt"

type TreeNode struct {
	Left  *TreeNode
	Right *TreeNode
}

func addChilds(queue []*TreeNode, node *TreeNode) []*TreeNode {
	if node.Left != nil {
		queue = append(queue, node.Left)
	}
	if node.Right != nil {
		queue = append(queue, node.Right)
	}
	return queue
}

func maxDepth(root *TreeNode) int {
	if root == nil {
		return 0
	}
	queue := []*TreeNode{root}
	depth := 0
	for len(queue) > 0 {
		levelSize := len(queue)
		for i := 0; i < levelSize; i++ {
			first := queue[0]
			queue[0] = nil
			queue = queue[1:]

			queue = addChilds(queue, first)
		}
		depth++
	}
	return depth
}

func main() {
	root := &TreeNode{
		Left: &TreeNode{
			Left: &TreeNode{},
		},
		Right: &TreeNode{
			Left: &TreeNode{},
			Right: &TreeNode{
				Left: &TreeNode{},
			},
		},
	}
	fmt.Println(maxDepth(root))
}
