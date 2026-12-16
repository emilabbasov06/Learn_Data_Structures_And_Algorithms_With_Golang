package main

import "fmt"

type Queue []*Order

type Order struct {
	priority int
	quantity int
	product  string
	customer string
}

func (o *Order) New(priority int, quantity int, product string, customer string) {
	o.priority = priority
	o.quantity = quantity
	o.product = product
	o.customer = customer
}

func (queue *Queue) Add(order *Order) {
	if len(*queue) == 0 {
		*queue = append(*queue, order)
	} else {
		appended := false
		for i, addedOrder := range *queue {
			if order.priority > addedOrder.priority {
				newQueue := append(Queue{order}, (*queue)[i:]...)
				*queue = append((*queue)[:i], newQueue...)
				appended = true
				break
			}
		}
		if !appended {
			*queue = append(*queue, order)
		}
	}
}

func main() {
	var queue Queue

	A := &Order{}
	A.New(2, 20, "Computer", "Greg White")

	B := &Order{}
	B.New(1, 10, "Monitor", "John Smith")

	C := &Order{}
	C.New(5, 5, "Keyboard", "Alex Brown")

	D := &Order{}
	D.New(3, 15, "Mouse", "David Miller")

	fmt.Println("ADDING A")
	queue.Add(A)
	fmt.Println(queue)

	fmt.Println("\nADDING B")
	queue.Add(B)
	fmt.Println(queue)

	fmt.Println("\nADDING C")
	queue.Add(C)
	fmt.Println(queue)

	fmt.Println("\nADDING D")
	queue.Add(D)
	fmt.Println(queue)

	fmt.Println("\nFINAL QUEUE:")

	for i, order := range queue {
		fmt.Printf("Index: %d | Product: %s | Priority: %d\n",
			i, order.product, order.priority)
	}
}
