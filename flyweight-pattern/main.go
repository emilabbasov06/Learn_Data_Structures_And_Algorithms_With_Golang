package main

import "fmt"

type TreeType struct {
	Name    string
	Color   string
	Texture string
}

func (t *TreeType) Draw(x, y int) {
	fmt.Printf("Drawing %s at (%d, %d)\n", t.Name, x, y)
}

type TreeFactory struct {
	treeTypes map[string]*TreeType
}

func NewTreeFactory() *TreeFactory {
	return &TreeFactory{
		treeTypes: make(map[string]*TreeType),
	}
}

func (tf *TreeFactory) GetTreeType(name, color, texture string) *TreeType {
	if tree, exists := tf.treeTypes[name]; exists {
		return tree
	}

	tree := &TreeType{
		Name:    name,
		Color:   color,
		Texture: texture,
	}

	tf.treeTypes[name] = tree

	return tree
}

type Tree struct {
	X    int
	Y    int
	Type *TreeType
}

func (t *Tree) Draw() {
	t.Type.Draw(t.X, t.Y)
}

func main() {
	factory := NewTreeFactory()

	oak := factory.GetTreeType("Oak", "Green", "OakTexture")
	pine := factory.GetTreeType("Pine", "DarkGreen", "PineTexture")

	trees := []Tree{
		{X: 10, Y: 20, Type: oak},
		{X: 30, Y: 40, Type: oak},
		{X: 50, Y: 60, Type: pine},
		{X: 70, Y: 80, Type: oak},
	}

	for _, tree := range trees {
		tree.Draw()
	}
}
