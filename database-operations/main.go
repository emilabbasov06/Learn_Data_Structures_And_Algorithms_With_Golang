package main

import (
	"database/sql"
	"fmt"
)

type Customer struct {
	CustomerID   int
	CustomerName string
	SSN          string
}

func GetConnection() (database *sql.DB) {
	databaseDriver := "mysql"
	databaseUser := "root"
	databasePass := "admin001"
	databaseName := "crm"

	database, err := sql.Open(databaseDriver, databaseUser+":"+databasePass+"@/"+databaseName)
	if err != nil {
		panic(err.Error())
	}

	return database
}

func GetCustomers() []Customer {
	database := GetConnection()

	rows, err := database.Query("SELECT * FROM Customer ORDER BY CustomerID DESC")
	if err != nil {
		panic(err.Error())
	}

	customer := Customer{}
	customers := []Customer{}

	for rows.Next() {
		var customerID int
		var customerName string
		var ssn string

		err = rows.Scan(&customerID, &customerName, &ssn)
		if err != nil {
			panic(err.Error())
		}

		customer.CustomerID = customerID
		customer.CustomerName = customerName
		customer.SSN = ssn

		customers = append(customers, customer)
	}

	defer database.Close()
	return customers
}

func InsertCustomer(customer Customer) {
	database := GetConnection()
	insert, err := database.Prepare("INSERT INTO Customer(CustomerName,SSN) VALUES(?,?)")
	if err != nil {
		panic(err.Error())
	}

	insert.Exec(customer.CustomerName, customer.SSN)
	defer database.Close()
}

func main() {
	customers := GetCustomers()
	fmt.Println(customers)
}
