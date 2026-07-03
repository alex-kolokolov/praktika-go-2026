package service

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"practice2026/internal/model"
	"practice2026/internal/repository"
)

type EmployeeService struct {
	employees   *repository.EmployeeRepository
	departments *repository.DepartmentRepository
}

func NewEmployeeService(
	employees *repository.EmployeeRepository,
	departments *repository.DepartmentRepository,
) *EmployeeService {
	return &EmployeeService{employees: employees, departments: departments}
}

func (s *EmployeeService) Create(ctx context.Context, employee model.Employee) (model.Employee, error) {
	normalized, err := s.normalizeAndValidate(ctx, employee)
	if err != nil {
		return model.Employee{}, err
	}

	return s.employees.Create(ctx, normalized)
}

func (s *EmployeeService) GetByDepartmentID(ctx context.Context, departmentID int) ([]model.Employee, error) {
	if err := s.ensureDepartmentExists(ctx, departmentID); err != nil {
		return nil, err
	}

	return s.employees.GetByDepartmentID(ctx, departmentID)
}

func (s *EmployeeService) GetByDepartmentIDRecursive(ctx context.Context, departmentID int) ([]model.Employee, error) {
	if err := s.ensureDepartmentExists(ctx, departmentID); err != nil {
		return nil, err
	}

	return s.employees.GetByDepartmentIDRecursive(ctx, departmentID)
}

func (s *EmployeeService) Update(ctx context.Context, id int, employee model.Employee) (model.Employee, error) {
	if id <= 0 {
		return model.Employee{}, InvalidInput("employee id must be positive")
	}

	employee.ID = id
	normalized, err := s.normalizeAndValidate(ctx, employee)
	if err != nil {
		return model.Employee{}, err
	}

	updated, err := s.employees.Update(ctx, normalized)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Employee{}, NotFound("employee not found")
	}
	return updated, err
}

func (s *EmployeeService) Delete(ctx context.Context, id int) error {
	if id <= 0 {
		return InvalidInput("employee id must be positive")
	}

	err := s.employees.Delete(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return NotFound("employee not found")
	}
	return err
}

func (s *EmployeeService) normalizeAndValidate(ctx context.Context, employee model.Employee) (model.Employee, error) {
	employee.FirstName = strings.TrimSpace(employee.FirstName)
	employee.LastName = strings.TrimSpace(employee.LastName)
	employee.Position = strings.TrimSpace(employee.Position)

	if employee.FirstName == "" {
		return model.Employee{}, InvalidInput("first_name is required")
	}
	if employee.LastName == "" {
		return model.Employee{}, InvalidInput("last_name is required")
	}
	if employee.Position == "" {
		return model.Employee{}, InvalidInput("position is required")
	}
	if employee.HireYear < 1900 || employee.HireYear > time.Now().Year() {
		return model.Employee{}, InvalidInput("hire_year is invalid")
	}
	if err := s.ensureDepartmentExists(ctx, employee.DepartmentID); err != nil {
		if serviceErr, ok := err.(*Error); ok && serviceErr.Kind == KindNotFound {
			return model.Employee{}, InvalidInput("department_id references unknown department")
		}
		return model.Employee{}, err
	}

	return employee, nil
}

func (s *EmployeeService) ensureDepartmentExists(ctx context.Context, departmentID int) error {
	if departmentID <= 0 {
		return InvalidInput("department_id must be positive")
	}

	exists, err := s.departments.Exists(ctx, departmentID)
	if err != nil {
		return err
	}
	if !exists {
		return NotFound("department not found")
	}

	return nil
}
