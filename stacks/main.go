package main

import (
	"fmt"
	"strconv"
)

type Stack struct {
	elements     []*Element
	elementCount int
}

func (stack *Stack) New() {
	stack.elements = make([]*Element, 0)
}

func (stack *Stack) Push(element *Element) {
	stack.elements = append(stack.elements, element)
	stack.elementCount = stack.elementCount + 1
}

func (stack *Stack) Pop() *Element {
	if stack.elementCount == 0 {
		return nil
	}

	lastIdx := len(stack.elements) - 1
	element := stack.elements[lastIdx]

	stack.elements[lastIdx] = nil
	stack.elements = stack.elements[:lastIdx]

	return element
}

type Element struct {
	elementValue int
}

func (e *Element) String() string {
	return strconv.Itoa(e.elementValue)
}

func main() {
	stack := &Stack{}
	stack.New()

	element1 := &Element{3}
	element2 := &Element{5}
	element3 := &Element{7}
	element4 := &Element{9}

	stack.Push(element1)
	stack.Push(element2)
	stack.Push(element3)
	stack.Push(element4)

	fmt.Println(stack.elements)
	fmt.Println(stack.Pop(), stack.Pop(), stack.Pop(), stack.Pop())
}
