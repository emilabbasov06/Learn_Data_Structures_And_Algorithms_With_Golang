package main

import (
	"fmt"
)

type Node struct {
	property int
	next     *Node
}

type LinkedList struct {
	head *Node
}

func (ll *LinkedList) Add(property int) {
	node := &Node{
		property: property,
	}

	node.next = ll.head
	ll.head = node
}

func (ll *LinkedList) IterateList() {
	for node := ll.head; node != nil; node = node.next {
		fmt.Printf("%d -> ", node.property)
	}
	fmt.Printf("\n")
}

func (ll *LinkedList) Reverse() {
	if ll.head == nil {
		return
	}

	var prev *Node
	curr := ll.head

	for curr != nil {
		temp := curr.next

		curr.next = prev
		prev = curr
		curr = temp
	}

	ll.head = prev
}

func main() {
	list := &LinkedList{}
	list.Add(3)
	list.Add(2)
	list.Add(8)

	list.IterateList()

	list.Reverse()
	list.IterateList()
}
