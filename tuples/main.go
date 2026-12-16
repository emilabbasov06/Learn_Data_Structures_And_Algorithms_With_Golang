package main

import "fmt"

func h(x, y int) int {
	return x * y
}

func g(l, m int) (int, int) {
	return l * 2, m * 4
}

func main() {
	fmt.Println(h(g(1, 3)))
}
