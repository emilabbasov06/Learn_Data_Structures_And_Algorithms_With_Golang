package main

import "fmt"

type Node struct {
	property int
	next     *Node
	prev     *Node
}

type LinkedList struct {
	head *Node
}

func (ll *LinkedList) IterateOver() {
	for node := ll.head; node != nil; node = node.next {
		fmt.Print(node.property, " <--> ")
	}
}

func (ll *LinkedList) NodeWithValue(property int) *Node {
	for node := ll.head; node != nil; node = node.next {
		if node.property == property {
			return node
		}
	}

	return nil
}

func (ll *LinkedList) NodeBetweenValues(first, second int) *Node {
	for node := ll.head; node != nil; node = node.next {
		if node.prev.property == first && node.next.property == second {
			return node
		}
	}

	return nil
}

func (ll *LinkedList) AddToHead(property int) {
	node := Node{
		property: property,
	}

	if ll.head != nil {
		ll.head.prev = &node
		node.next = ll.head
	}

	ll.head = &node
}

func (ll *LinkedList) AddAfter(nodeProperty, property int) {
	node := Node{
		property: property,
	}
	nodeWith := ll.NodeWithValue(nodeProperty)

	if nodeWith != nil {
		node.next = nodeWith.next
		node.prev = nodeWith

		nodeWith.next = &node
	}
}

func (ll *LinkedList) LastNode() *Node {
	for node := ll.head; node != nil; node = node.next {
		if node.next == nil {
			return node
		}
	}

	return nil
}

func (ll *LinkedList) AddToEnd(property int) {
	node := Node{
		property: property,
	}

	lastNode := ll.LastNode()
	if lastNode != nil {
		lastNode.next = &node
		node.prev = lastNode
	}
}

func main() {
	ll := LinkedList{}

	ll.AddToHead(3)
	ll.AddToHead(1)
	ll.AddToHead(4)

	ll.AddAfter(4, 5)

	ll.AddToEnd(8)

	ll.IterateOver()
}
