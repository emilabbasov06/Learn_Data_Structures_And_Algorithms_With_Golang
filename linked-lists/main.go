package main

import "fmt"

type Node struct {
	property int
	nextNode *Node
}

type LinkedList struct {
	headNode *Node
}

func (ll *LinkedList) AddToHead(property int) {
	node := Node{
		property: property,
	}

	node.nextNode = ll.headNode
	ll.headNode = &node
}

func (ll *LinkedList) IterateList() {
	for node := ll.headNode; node != nil; node = node.nextNode {
		fmt.Println(node.property)
	}
}

func (ll *LinkedList) LastNode() *Node {
	var lastNode *Node

	for node := ll.headNode; node != nil; node = node.nextNode {
		if node.nextNode == nil {
			lastNode = node
		}
	}

	return lastNode
}

func (ll *LinkedList) AddToEnd(property int) {
	node := Node{
		property: property,
	}

	lastNode := ll.LastNode()
	if lastNode != nil {
		lastNode.nextNode = &node
	}
}

func (ll *LinkedList) NodeWithValue(property int) *Node {
	for node := ll.headNode; node != nil; node = node.nextNode {
		if node.property == property {
			return node
		}
	}

	return nil
}

func (ll *LinkedList) AddAfter(nodeProp, property int) {
	node := Node{
		property: property,
	}
	nodeWith := ll.NodeWithValue(nodeProp)

	if nodeWith != nil {
		node.nextNode = nodeWith.nextNode
		nodeWith.nextNode = &node
	}
}

func main() {
	linkedList := LinkedList{}
	linkedList.AddToHead(1)
	linkedList.AddToHead(3)
	linkedList.AddToHead(5)
	linkedList.AddToHead(7)

	linkedList.IterateList()
	fmt.Println("Last node:", linkedList.LastNode().property)

	linkedList.AddToEnd(10)

	fmt.Println("######################")

	linkedList.IterateList()
	fmt.Println("Last node:", linkedList.LastNode().property)

	fmt.Println("Node with:", linkedList.NodeWithValue(3).property)

	fmt.Println("##########")
	linkedList.AddAfter(3, 18)
	linkedList.IterateList()
}
