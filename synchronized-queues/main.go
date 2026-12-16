package main

import (
	"fmt"
	"sync"
)

type Queue []string

type SynchronizedQueue struct {
	mu    sync.Mutex
	queue Queue
}

func (sq *SynchronizedQueue) Add(color string) {
	sq.mu.Lock()
	defer sq.mu.Unlock()

	sq.queue.Add(color)
}

func (sq *SynchronizedQueue) Print() {
	sq.mu.Lock()
	defer sq.mu.Unlock()

	fmt.Println(sq.queue)
}

func (q *Queue) Add(color string) {
	*q = append(*q, color)
}

func main() {
	sq := &SynchronizedQueue{}
	var wg sync.WaitGroup

	colors := []string{
		"Red",
		"Blue",
		"Green",
		"Yellow",
		"Purple",
	}

	for _, color := range colors {
		wg.Add(1)
		go func(color string) {
			defer wg.Done()
			sq.Add(color)
		}(color)
	}

	wg.Wait()

	fmt.Println("Final Queue:")
	sq.Print()
}
