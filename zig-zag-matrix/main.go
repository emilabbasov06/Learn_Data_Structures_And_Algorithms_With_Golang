package main

import "fmt"

func PrintZigZag(n int) []int {
	zigzag := make([]int, n*n)
	i := 0
	m := n * 2

	for p := range m + 1 {
		x := p - n
		if x < 0 {
			x = 0
		}

		y := p - 1
		if y > n-1 {
			y = n - 1
		}

		j := m - p
		if j > p {
			j = p
		}

		for k := range j {
			if p&1 == 0 {
				zigzag[(x+k)*n+y-k] = i
			} else {
				zigzag[(y-k)*n+x+k] = i
			}

			i++
		}
	}

	return zigzag
}

func main() {
	var n int
	n = 5
	var length int
	length = 2
	var i int
	var sketch int
	for i, sketch = range PrintZigZag(n) {
		fmt.Printf("%*d ", length, sketch)
		if i%n == n-1 {
			fmt.Println("")
		}
	}
}
