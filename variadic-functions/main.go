package main

import "database/sql"

type Customer struct {
	CustomerID int
	Name       string
	SSN        string
}

func GetConnection() *sql.DB {
	driver := "mysql"
	user := "root"
	pass := "admin_001"
	name := "crm"

	db, err := sql.Open(driver, user+":"+pass+"@/"+name)
	if err != nil {
		panic(err.Error())
	}

	return db
}

func GetCustomers() []Customer {
	db := GetConnection()

	rows, err := db.Query("SELECT * FROM Customers ORDER BY CustomerID DESC")
	if err != nil {
		panic(err.Error())
	}

	customers := []Customer{}
	customer := Customer{}

	for rows.Next() {
		var cID int
		var cName string
		var cSSN string

		err = rows.Scan(&cID, &cName, &cSSN)
		if err != nil {
			panic(err.Error())
		}

		customer.CustomerID = cID
		customer.Name = cName
		customer.SSN = cSSN

		customers = append(customers, customer)
	}

	defer db.Close()
	return customers
}

func InsertCustomer(customer Customer) {
	db := GetConnection()

	insert, err := db.Prepare("INSERT INTO Customers(CustomerName,SSN) VALUES(?,?)")
	if err != nil {
		panic(err.Error())
	}

	insert.Exec(customer.Name, customer.SSN)
	defer db.Close()
}

func UpdateCustomer(customer Customer) {
	db := GetConnection()

	update, err := db.Prepare("UPDATE Customers SET CustomerName=?, SSN=? WHERE CustomerID=?")
	if err != nil {
		panic(err.Error())
	}

	update.Exec(customer.Name, customer.SSN, customer.CustomerID)
	defer db.Close()
}

func DeleteCustomer(customer Customer) {
	db := GetConnection()

	delete, err := db.Prepare("DELETE FROM Customers WHERE CustomerID=?")
	if err != nil {
		panic(err.Error())
	}

	delete.Exec(customer.CustomerID)
	defer db.Close()
}
