package company

import (
	"fmt"
	"strings"
)

type Employee interface {
	GetDetails() string
}

type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

func (f FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Full-Time [ID: %d] %s | Monthly Salary: %.2f", f.ID, f.Name, f.MonthlySalary)
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (p PartTimeEmployee) GetDetails() string {
	total := p.HourlyRate * p.HoursWorked
	return fmt.Sprintf("Part-Time [ID: %d] %s | Rate: %.2f/h, Hours: %.1f, Pay: %.2f", p.ID, p.Name, p.HourlyRate, p.HoursWorked, total)
}

type Company struct {
	employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{
		employees: make(map[uint64]Employee),
	}
}

func (c *Company) AddEmployee(id uint64, e Employee) error {
	if c == nil {
		return fmt.Errorf("company is not initialized")
	}
	if e == nil {
		return fmt.Errorf("employee cannot be nil")
	}
	if _, exists := c.employees[id]; exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}
	c.employees[id] = e
	return nil
}

func (c *Company) ListEmployees() {
	if c == nil || len(c.employees) == 0 {
		fmt.Println("No employees in the company.")
		return
	}
	for _, emp := range c.employees {
		fmt.Println("-", emp.GetDetails())
	}
}

func RunDemo() {
	comp := NewCompany()

	ft := FullTimeEmployee{
		ID:            101,
		Name:          strings.TrimSpace("Dana"),
		MonthlySalary: 3500.00,
	}
	pt := PartTimeEmployee{
		ID:          102,
		Name:        strings.TrimSpace("Timur"),
		HourlyRate:  25.00,
		HoursWorked: 80.0,
	}

	if err := comp.AddEmployee(ft.ID, ft); err != nil {
		fmt.Println("Error:", err)
	}
	if err := comp.AddEmployee(pt.ID, pt); err != nil {
		fmt.Println("Error:", err)
	}

	// Проверка ошибки при добавлении дубликата ID
	if err := comp.AddEmployee(ft.ID, ft); err != nil {
		fmt.Println("Expected error on duplicate:", err)
	}

	fmt.Println("--- Company Employees ---")
	comp.ListEmployees()
}
