package main

import "fmt"

type Coffee interface {
	Cost() int
}

type SimpleCoffee struct{}

func (sc SimpleCoffee) Cost() int {
	return 5
}

type MilkDecorator struct {
	Coffee Coffee
}

func (md *MilkDecorator) Cost() int {
	return md.Coffee.Cost() + 2
}

type ChocolateDecorator struct {
	Coffee Coffee
}

func (cd *ChocolateDecorator) Cost() int {
	return cd.Coffee.Cost() + 5
}

func main() {
	coffee := &SimpleCoffee{}
	coffeeWithMilk := &MilkDecorator{Coffee: coffee}
	coffeeWithMilkAndChocolate := &ChocolateDecorator{Coffee: coffeeWithMilk}

	fmt.Println(coffee.Cost())
	fmt.Println(coffeeWithMilk.Cost())
	fmt.Println(coffeeWithMilkAndChocolate.Cost())
}
