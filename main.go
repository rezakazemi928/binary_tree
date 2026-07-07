package main

import (
	"github.com/rezakazemi928/binary_tree/bst"
)



func main(){
	tree := &bst.BinaryTree{}
	values := []int{1, 4, 8, 9, 7}
	for _, v := range values {
		tree.Insert(v)
	}
	tree.InOrder()

}
