package company

import (
	"fmt"
)

type Employee interface {
	GetDetails() string
	GetSalary() float64
}
type FullTimeEmployee struct {
	ID            uint64
	Name          string
	Position      string
	MonthlySalary float64
}

func (e FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf(
		"ID: %d | Name: %s | Position: %s | Type: Full-time",
		e.ID, e.Name, e.Position,
	)
}

func (e FullTimeEmployee) GetSalary() float64 {
	return e.MonthlySalary
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	Position    string
	HourlyRate  float64
	HoursWorked float64
}

func (e PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf(
		"ID: %d | Name: %s | Position: %s | Type: Part-time",
		e.ID, e.Name, e.Position,
	)
}

func (e PartTimeEmployee) GetSalary() float64 {
	return e.HourlyRate * e.HoursWorked
}

type Company struct {
	employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{
		employees: make(map[uint64]Employee),
	}
}

func (c *Company) AddEmployee(employee Employee) error {
	if employee == nil {
		return fmt.Errorf("employee cannot be nil")
	}

	if _, exists := c.employees[getEmployeeID(employee)]; exists {
		return fmt.Errorf("employee with this ID already exists")
	}

	if getEmployeeID(employee) == 0 {
		return fmt.Errorf("employee ID cannot be zero")
	}

	if employee.GetSalary() < 0 {
		return fmt.Errorf("salary cannot be negative")
	}

	c.employees[getEmployeeID(employee)] = employee
	return nil
}

func getEmployeeID(employee Employee) uint64 {
	switch e := employee.(type) {
	case FullTimeEmployee:
		return e.ID
	case PartTimeEmployee:
		return e.ID
	default:
		return 0
	}
}

func (c *Company) ListEmployees() {
	if len(c.employees) == 0 {
		fmt.Println("No employees found.")
		return
	}

	for _, employee := range c.employees {
		fmt.Println(employee.GetDetails())
		fmt.Printf("Salary: %.2f\n", employee.GetSalary())
		fmt.Println("----------------------")
	}
}
