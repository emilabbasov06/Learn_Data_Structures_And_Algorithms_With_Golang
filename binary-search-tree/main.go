package main

import (
	"fmt"
	"sync"
)

type Node struct {
	key   int
	value int
	left  *Node
	right *Node
}

type BinarySearchTree struct {
	root *Node
	lock sync.RWMutex
}

func (bst *BinarySearchTree) InsertElement(key, value int) {
	bst.lock.Lock()
	defer bst.lock.Unlock()

	node := &Node{
		key:   key,
		value: value,
	}

	if bst.root == nil {
		bst.root = node
	} else {
		insertNode(bst.root, node)
	}
}

func insertNode(root, newNode *Node) {
	if newNode.key < root.key {
		if root.left == nil {
			root.left = newNode
		} else {
			insertNode(root.left, newNode)
		}
	} else {
		if root.right == nil {
			root.right = newNode
		} else {
			insertNode(root.right, newNode)
		}
	}
}

func (bst *BinarySearchTree) InOrderTraverseTree(function func(int)) {
	bst.lock.RLock()
	defer bst.lock.RUnlock()
	inOrderTraverseTree(bst.root, function)
}

func inOrderTraverseTree(node *Node, function func(int)) {
	if node != nil {
		inOrderTraverseTree(node.left, function)
		function(node.value)
		inOrderTraverseTree(node.right, function)
	}
}

func (bst *BinarySearchTree) PreOrderTraverseTree(function func(int)) {
	bst.lock.Lock()
	defer bst.lock.Unlock()

	preOrderTraverseTree(bst.root, function)
}

func preOrderTraverseTree(node *Node, function func(int)) {
	if node != nil {
		function(node.value)
		preOrderTraverseTree(node.left, function)
		preOrderTraverseTree(node.right, function)
	}
}

func (bst *BinarySearchTree) PostOrderTraverseTree(function func(int)) {
	bst.lock.Lock()
	defer bst.lock.Unlock()

	postOrderTraverseTree(bst.root, function)
}

func postOrderTraverseTree(node *Node, function func(int)) {
	if node != nil {
		postOrderTraverseTree(node.left, function)
		postOrderTraverseTree(node.right, function)
		function(node.value)
	}
}

func (bst *BinarySearchTree) MinNode() *Node {
	bst.lock.Lock()
	defer bst.lock.Unlock()

	minNode := bst.root

	if minNode == nil {
		return minNode
	}

	for {
		if minNode.left == nil {
			return minNode
		}
		minNode = minNode.left
	}
}

func (bst *BinarySearchTree) MaxNode() *Node {
	bst.lock.RLock()
	defer bst.lock.RUnlock()

	maxNode := bst.root

	if maxNode == nil {
		return maxNode
	}

	for {
		if maxNode.right == nil {
			return maxNode
		}

		maxNode = maxNode.right
	}
}

func (bst *BinarySearchTree) SearchNode(key int) bool {
	bst.lock.RLock()
	defer bst.lock.RUnlock()

	return searchNode(bst.root, key)
}

func searchNode(node *Node, key int) bool {
	if node == nil {
		return false
	}

	if key < node.key {
		return searchNode(node.left, key)
	}

	if key > node.key {
		return searchNode(node.right, key)
	}

	return true
}

func (bst *BinarySearchTree) RemoveNode(key int) {
	bst.lock.Lock()
	defer bst.lock.Unlock()

	removeNode(bst.root, key)
}

func removeNode(node *Node, key int) *Node {
	if node == nil {
		return nil
	}

	if key < node.key {
		node.left = removeNode(node.left, key)
		return node
	}

	if key > node.key {
		node.right = removeNode(node.right, key)
		return node
	}

	// no child
	if node.left == nil && node.right == nil {
		return nil
	}

	// has right child
	if node.left == nil {
		return node.right
	}

	// has left child
	if node.right == nil {
		return node.left
	}

	// has 2 children
	leftmostRightNode := node.right

	for leftmostRightNode.left != nil {
		leftmostRightNode = leftmostRightNode.left
	}

	node.key = leftmostRightNode.key
	node.value = leftmostRightNode.value

	node.right = removeNode(node.right, node.key)

	return node
}

func (bst *BinarySearchTree) String() {
	bst.lock.Lock()
	defer bst.lock.Unlock()

	fmt.Println("--------------------------------------------------")
	stringify(bst.root, 0)
	fmt.Println("--------------------------------------------------")
}

func stringify(node *Node, level int) {
	if node != nil {
		format := ""
		for i := 0; i < level; i++ {
			format += " "
		}
		format += "---[ "
		level++
		stringify(node.left, level)
		fmt.Printf(format+"%d\n", node.key)
		stringify(node.right, level)
	}
}

func main() {
	var tree *BinarySearchTree = &BinarySearchTree{}
	tree.InsertElement(8, 8)
	tree.InsertElement(3, 3)
	tree.InsertElement(10, 10)
	tree.InsertElement(1, 1)
	tree.InsertElement(6, 6)
	tree.String()
}
