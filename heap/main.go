package main

import (
	"container/heap"
	"fmt"
)

type IntegerHeap []int

func (iheap IntegerHeap) Len() int {
	return len(iheap)
}

func (iheap IntegerHeap) Less(i, j int) bool {
	return iheap[i] < iheap[j]
}

func (iheap IntegerHeap) Swap(i, j int) {
	iheap[i], iheap[j] = iheap[j], iheap[i]
}

func (iheap *IntegerHeap) Push(val any) {
	*iheap = append(*iheap, val.(int))
}

func (iheap *IntegerHeap) Pop() any {
	previous := *iheap
	popped := previous[len(previous)-1]
	*iheap = previous[0 : len(previous)-1]

	return popped
}

func main() {
	intHeap := &IntegerHeap{1, 4, 5}
	heap.Init(intHeap)
	heap.Push(intHeap, 2)

	fmt.Println("minimum:", (*intHeap)[0])

	for intHeap.Len() > 0 {
		fmt.Println("popped:", heap.Pop(intHeap))
	}
}
