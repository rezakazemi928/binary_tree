package bst

import "fmt"

type Node struct {
	Value int
	Left  *Node
	Right *Node
}

type BinaryTree struct {
	Root *Node
}

func (t *BinaryTree) Insert(value int) {
	t.Root = insertNode(t.Root, value)
}

func insertNode(root *Node, value int) *Node {
	if root == nil {
		return &Node{Value: value}
	}

	if value < root.Value {
		root.Left = insertNode(root.Left, value)
	} else if value > root.Value {
		root.Right = insertNode(root.Right, value)
	}

	return root
}

func (t *BinaryTree) InOrder() {
	inOrderTraversal(t.Root)
	fmt.Println()
}

func inOrderTraversal(root *Node) {
	if root == nil {
		return
	}

	inOrderTraversal(root.Left)
	fmt.Print(root.Value, " ")
	inOrderTraversal(root.Right)
}
