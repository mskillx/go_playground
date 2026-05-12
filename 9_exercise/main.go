package main

import "fmt"

// TODO: Define a struct 'Person' with fields:
//   Name    string
//   Age     int
//   Email   string

// TODO: Define a struct 'Address' with fields:
//   Street string
//   City   string
//   Zip    string

// TODO: Define a struct 'Employee' that embeds Person and has an additional field:
//   Address Address
//   Company string
//   Salary  float64

// TODO: Implement a function newPerson(name string, age int, email string) Person
// that returns an initialized Person struct.
func newPerson(name string, age int, email string) interface{} {
	return nil
}

func main() {
	// TODO: Create a Person using newPerson and print all fields

	// TODO: Create an Employee using a struct literal (with embedded Person and Address)

	// TODO: Print the employee's name, company, city, and salary
	// Hint: Access embedded fields directly, e.g., emp.Name or emp.Address.City

	fmt.Println("Exercise 9: Structs")
}
