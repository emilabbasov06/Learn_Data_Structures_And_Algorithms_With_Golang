package main

import "fmt"

func LinearComplexity() {
	var m [10]int
	for k := range 10 {
		m[k] = k * 200
		fmt.Printf("m[%d] = %d\n", k, m[k])
	}
}

func QuadraticComplexity() {
	for k := range 10 {
		k++
		fmt.Println("Multiplication Table for", k)
		for l := range 10 {
			l++
			result := k * l
			fmt.Printf("%d x %d = %d\n", k, l, result)
		}
	}
}

func CubicComplexity() {
	arr := [10][10][10]int{}
	for k := range 10 {
		for l := range 10 {
			for m := range 10 {
				arr[k][l][m] = 1
				fmt.Printf("(%d, %d, %d) = %d\n", k, l, m, arr[k][l][m])
			}
		}
	}
}

type Node struct {
	LeftNode  *Node
	Value     int
	RightNode *Node
}

func (n *Node) Insert(m int) {
	if n != nil {
		if n.LeftNode == nil {
			n.LeftNode = &Node{nil, m, nil}
		} else {
			if n.RightNode == nil {
				n.RightNode = &Node{nil, m, nil}
			} else {
				if n.LeftNode != nil {
					n.LeftNode.Insert(m)
				} else {
					n.RightNode.Insert(m)
				}
			}
		}
	} else {
		n = &Node{nil, m, nil}
	}
}

func PrintNode(node *Node) {
	if node != nil {
		fmt.Println("Value:", node.Value)
		fmt.Printf("Left Node:")
		PrintNode(node.LeftNode)
		fmt.Printf("Right Node:")
		PrintNode(node.RightNode)
	} else {
		fmt.Println("Nil")
	}
}

func main() {
	var node *Node = &Node{nil, 1, nil}
	PrintNode(node)
	node.Insert(3)
	PrintNode(node)
	node.Insert(5)
	PrintNode(node)
	node.LeftNode.Insert(7)
	PrintNode(node)
}
