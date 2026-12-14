package company

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

func RunMenu(scanner *bufio.Scanner) {
	company := NewCompany()

	for {
		fmt.Println("\nCOMPANY MENU")
		fmt.Println("1. Add Full-time Employee")
		fmt.Println("2. Add Part-time Employee")
		fmt.Println("3. List Employees")
		fmt.Println("0. Back")
		fmt.Print("Choose: ")

		if !scanner.Scan() {
			return
		}

		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			addFullTimeEmployee(scanner, company)
		case "2":
			addPartTimeEmployee(scanner, company)
		case "3":
			company.ListEmployees()
		case "0":
			return
		default:
			fmt.Println("Invalid choice.")
		}
	}
}

func addFullTimeEmployee(scanner *bufio.Scanner, c *Company) {
	fmt.Print("Enter ID: ")
	if !scanner.Scan() {
		return
	}
	id, err := strconv.ParseUint(strings.TrimSpace(scanner.Text()), 10, 64)
	if err != nil {
		fmt.Println("Invalid ID.")
		return
	}

	fmt.Print("Enter name: ")
	if !scanner.Scan() {
		return
	}
	name := strings.TrimSpace(scanner.Text())

	fmt.Print("Enter position: ")
	if !scanner.Scan() {
		return
	}
	position := strings.TrimSpace(scanner.Text())

	fmt.Print("Enter monthly salary: ")
	if !scanner.Scan() {
		return
	}
	salary, err := strconv.ParseFloat(strings.TrimSpace(scanner.Text()), 64)
	if err != nil {
		fmt.Println("Invalid salary.")
		return
	}

	employee := FullTimeEmployee{
		ID:            id,
		Name:          name,
		Position:      position,
		MonthlySalary: salary,
	}

	if err := c.AddEmployee(employee); err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Employee added successfully.")
}

func addPartTimeEmployee(scanner *bufio.Scanner, c *Company) {
	fmt.Print("Enter ID: ")
	if !scanner.Scan() {
		return
	}
	id, err := strconv.ParseUint(strings.TrimSpace(scanner.Text()), 10, 64)
	if err != nil {
		fmt.Println("Invalid ID.")
		return
	}

	fmt.Print("Enter name: ")
	if !scanner.Scan() {
		return
	}
	name := strings.TrimSpace(scanner.Text())

	fmt.Print("Enter position: ")
	if !scanner.Scan() {
		return
	}
	position := strings.TrimSpace(scanner.Text())

	fmt.Print("Enter hourly rate: ")
	if !scanner.Scan() {
		return
	}
	rate, err := strconv.ParseFloat(strings.TrimSpace(scanner.Text()), 64)
	if err != nil {
		fmt.Println("Invalid hourly rate.")
		return
	}

	fmt.Print("Enter hours worked: ")
	if !scanner.Scan() {
		return
	}
	hours, err := strconv.ParseFloat(strings.TrimSpace(scanner.Text()), 64)
	if err != nil {
		fmt.Println("Invalid hours.")
		return
	}

	employee := PartTimeEmployee{
		ID:          id,
		Name:        name,
		Position:    position,
		HourlyRate:  rate,
		HoursWorked: hours,
	}

	if err := c.AddEmployee(employee); err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Employee added successfully.")
}
