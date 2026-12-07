package main

import (
	"container/list"
	"fmt"
)

func main() {
	list := list.New()
	list.PushBack(11)
	list.PushBack(22)
	list.PushBack(33)

	for element := list.Front(); element != nil; element = element.Next() {
		fmt.Println(element.Value.(int))
	}
}
