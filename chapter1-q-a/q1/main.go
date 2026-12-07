package main

import (
	"fmt"
	"slices"
)

type Component interface {
	GetSize() int
}

type File struct {
	Name string
	Size int
}

func NewFile(name string, size int) *File {
	return &File{
		Name: name,
		Size: size,
	}
}

func (f *File) GetSize() int {
	return f.Size
}

type Folder struct {
	Name     string
	Children []Component
}

func NewFolder(name string) *Folder {
	return &Folder{
		Name: name,
	}
}

func (fo *Folder) GetSize() int {
	size := 0
	for _, child := range fo.Children {
		size += child.GetSize()
	}

	return size
}

func (fo *Folder) Add(child Component) error {
	if child == nil {
		return fmt.Errorf("provided component is empty")
	}

	fo.Children = append(fo.Children, child)
	return nil
}

func (fo *Folder) Remove(child Component) error {
	if child == nil {
		return fmt.Errorf("provided component is empty")
	}

	for i, c := range fo.Children {
		if c == child {
			fo.Children = slices.Delete(fo.Children, i, i+1)
			return nil
		}
	}

	return fmt.Errorf("component not found")
}

func main() {
	root := NewFolder("root")

	documents := NewFolder("documents")
	images := NewFolder("images")

	cv := NewFile("cv.pdf", 500)
	notes := NewFile("notes.txt", 100)
	photo := NewFile("photo.png", 2000)
	mainFile := NewFile("main.go", 50)

	documents.Add(cv)
	documents.Add(notes)

	images.Add(photo)

	root.Add(documents)
	root.Add(images)
	root.Add(mainFile)

	fmt.Println("Root size:", root.GetSize())
	fmt.Println("Documents size:", documents.GetSize())
	fmt.Println("Images size:", images.GetSize())

	documents.Remove(cv)

	fmt.Println("\nAfter removing cv.pdf:")
	fmt.Println("Root size:", root.GetSize())
	fmt.Println("Documents size:", documents.GetSize())
}
