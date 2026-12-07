package main

import "fmt"

type FileSystem interface {
	GetSize() int
}

type File struct {
	Name string
	Size int
}

func (file *File) GetSize() int {
	return file.Size
}

type Folder struct {
	Name     string
	Children []FileSystem
}

func (folder *Folder) GetSize() int {
	totalSize := 0
	for _, child := range folder.Children {
		totalSize += child.GetSize()
	}

	return totalSize
}

func main() {
	file1 := &File{Name: "main.go", Size: 100}
	file2 := &File{Name: "config.json", Size: 50}
	file3 := &File{Name: "backup.go", Size: 200}

	projects := &Folder{
		Name: "Projects",
		Children: []FileSystem{
			file3,
		},
	}

	documents := &Folder{
		Name: "Documents",
		Children: []FileSystem{
			file1,
			file2,
			projects,
		},
	}

	fmt.Println(documents.GetSize())
}
