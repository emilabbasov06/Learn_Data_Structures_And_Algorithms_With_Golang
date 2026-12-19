package main

import (
	"fmt"
	"sync"
)

type Node struct {
	key   int
	left  *Node
	right *Node
}

type BinarySearchTree struct {
	root *Node
	lock sync.RWMutex
}

func (bst *BinarySearchTree) InsertElement(key int) {
	bst.lock.Lock()
	defer bst.lock.Unlock()

	node := &Node{
		key: key,
	}

	if bst.root == nil {
		bst.root = node
	} else {
		insertNode(bst.root, node)
	}
}

func insertNode(root, node *Node) {
	if node.key < root.key {
		if root.left == nil {
			root.left = node
		} else {
			insertNode(root.left, node)
		}
	} else {
		if root.right == nil {
			root.right = node
		} else {
			insertNode(root.right, node)
		}
	}
}

func (bst *BinarySearchTree) RemoveElement(key int) {
	bst.lock.Lock()
	defer bst.lock.Unlock()

	removeNode(bst.root, key)
}

func removeNode(node *Node, key int) *Node {
	if node == nil {
		return node
	}

	if key < node.key {
		removeNode(node.left, key)
	}

	if key > node.key {
		removeNode(node.right, key)
	}

	if node.left == nil && node.right == nil {
		return nil
	}

	if node.left == nil {
		return node.right
	}

	if node.right == nil {
		return node.left
	}

	leftMostRightNode := node.right
	for leftMostRightNode.left != nil {
		leftMostRightNode = leftMostRightNode.left
	}

	node.key = leftMostRightNode.key

	node.right = removeNode(node.right, node.key)

	return node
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
	} else {
		return searchNode(node.right, key)
	}

	return true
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

type TreeSet struct {
	bst *BinarySearchTree
}

func (ts *TreeSet) InsertTreeSetNode(nodes ...*Node) {
	for _, node := range nodes {
		ts.bst.InsertElement(node.key)
	}
}

func (ts *TreeSet) RemoveTreeSetNode(nodes ...*Node) {
	for _, node := range nodes {
		ts.bst.RemoveElement(node.key)
	}
}

func (ts *TreeSet) Search(nodes ...*Node) bool {
	for _, node := range nodes {
		if exists := ts.bst.SearchNode(node.key); !exists {
			return false
		}
	}

	return true
}

func (ts *TreeSet) String() {
	ts.bst.String()
}

func main() {
	treeset := &TreeSet{}
	treeset.bst = &BinarySearchTree{}

	node1 := &Node{8, nil, nil}
	node2 := &Node{3, nil, nil}
	node3 := &Node{10, nil, nil}
	node4 := &Node{1, nil, nil}
	node5 := &Node{6, nil, nil}

	treeset.InsertTreeSetNode(node1, node2, node3, node4, node5)
	treeset.String()
}
