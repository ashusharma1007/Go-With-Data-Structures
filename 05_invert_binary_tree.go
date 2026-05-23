package main

import "fmt"

/*
PROBLEM: Invert Binary Tree

Given the root of a binary tree, invert the tree, and return its root.
Inverting means swapping the left and right children of all nodes.

Example 1:
Input:       4
           /   \
          2     7
         / \   / \
        1   3 6   9

Output:      4
           /   \
          7     2
         / \   / \
        9   6 3   1

Example 2:
Input:       2
           /   \
          1     3

Output:      2
           /   \
          3     1

Example 3:
Input:  []
Output: []

Task:
Implement a function that takes the root of a binary tree and returns the root
of the inverted tree. Use level order traversal (BFS) approach.
*/

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

// InvertTree inverts a binary tree using level order traversal (BFS)
func InvertTree(root *TreeNode) *TreeNode {
	if root == nil {
		return nil
	}

	queue := []*TreeNode{root}

	for len(queue) > 0 {
		// Dequeue from front
		node := queue[0]
		queue = queue[1:]

		// Swap left and right children
		node.Left, node.Right = node.Right, node.Left

		// Enqueue children to back
		if node.Left != nil {
			queue = append(queue, node.Left)
		}
		if node.Right != nil {
			queue = append(queue, node.Right)
		}
	}

	return root
}

// PrintLevelOrder prints tree in level order for visualization
func PrintLevelOrder(root *TreeNode) {
	if root == nil {
		fmt.Println("Empty tree")
		return
	}

	queue := []*TreeNode{root}
	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		fmt.Print(node.Val, " ")

		if node.Left != nil {
			queue = append(queue, node.Left)
		}
		if node.Right != nil {
			queue = append(queue, node.Right)
		}
	}
	fmt.Println()
}

func main() {
	// Create tree:
	//       4
	//     /   \
	//    2     7
	//   / \   / \
	//  1   3 6   9

	root := &TreeNode{Val: 4}
	root.Left = &TreeNode{Val: 2}
	root.Right = &TreeNode{Val: 7}
	root.Left.Left = &TreeNode{Val: 1}
	root.Left.Right = &TreeNode{Val: 3}
	root.Right.Left = &TreeNode{Val: 6}
	root.Right.Right = &TreeNode{Val: 9}

	fmt.Print("Before invert: ")
	PrintLevelOrder(root)

	InvertTree(root)

	fmt.Print("After invert:  ")
	PrintLevelOrder(root)

	// Visualize:
	// Before:    4
	//          /   \
	//         2     7
	//        / \   / \
	//       1   3 6   9
	//
	// After:     4
	//          /   \
	//         7     2
	//        / \   / \
	//       9   6 3   1
}
