package main

import "fmt"

type Column struct {
	Id    int
	Value string
}

type Row struct {
	Id      int
	Columns []Column
}

type Table struct {
	Rows        []Row
	Name        string
	ColumnNames []string
}

func printTable(table Table) {
	fmt.Println("Table Name:", table.Name)

	for _, row := range table.Rows {
		for i, column := range row.Columns {
			fmt.Println(table.ColumnNames[i], column.Id, column.Value)
		}
	}
}

func main() {
	var table Table = Table{}
	table.Name = "Customer"
	table.ColumnNames = []string{"Id", "Name", "SSN"}
	var rows []Row = make([]Row, 2)
	rows[0] = Row{}
	var columns1 []Column = make([]Column, 3)
	columns1[0] = Column{1, "323"}
	columns1[1] = Column{1, "John Smith"}
	columns1[2] = Column{1, "3453223"}
	rows[0].Columns = columns1
	rows[1] = Row{}
	var columns2 []Column = make([]Column, 3)
	columns2[0] = Column{2, "223"}
	columns2[1] = Column{2, "Curran Smith"}
	columns2[2] = Column{2, "3223211"}
	rows[1].Columns = columns2

	table.Rows = rows
	fmt.Println(table)
	printTable(table)
}
