package repository

import (
	"context"
	"database/sql"

	"github.com/jmoiron/sqlx"

	"practice2026/internal/model"
)

type EmployeeRepository struct {
	db *sqlx.DB
}

func NewEmployeeRepository(db *sqlx.DB) *EmployeeRepository {
	return &EmployeeRepository{db: db}
}

func (r *EmployeeRepository) Create(ctx context.Context, employee model.Employee) (model.Employee, error) {
	const query = `
		INSERT INTO employees (first_name, last_name, position, hire_year, department_id)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, first_name, last_name, position, hire_year, department_id
	`

	var created model.Employee
	err := r.db.GetContext(
		ctx,
		&created,
		query,
		employee.FirstName,
		employee.LastName,
		employee.Position,
		employee.HireYear,
		employee.DepartmentID,
	)
	return created, err
}

func (r *EmployeeRepository) GetByDepartmentID(ctx context.Context, departmentID int) ([]model.Employee, error) {
	const query = `
		SELECT id, first_name, last_name, position, hire_year, department_id
		FROM employees
		WHERE department_id = $1
		ORDER BY id
	`

	var employees []model.Employee
	err := r.db.SelectContext(ctx, &employees, query, departmentID)
	if employees == nil {
		employees = []model.Employee{}
	}
	return employees, err
}

func (r *EmployeeRepository) GetByDepartmentIDRecursive(ctx context.Context, departmentID int) ([]model.Employee, error) {
	const query = `
		WITH RECURSIVE subtree AS (
			SELECT id
			FROM departments
			WHERE id = $1

			UNION ALL

			SELECT d.id
			FROM departments d
			JOIN subtree s ON d.parent_id = s.id
		)
		SELECT e.id, e.first_name, e.last_name, e.position, e.hire_year, e.department_id
		FROM employees e
		JOIN subtree s ON s.id = e.department_id
		ORDER BY e.id
	`

	var employees []model.Employee
	err := r.db.SelectContext(ctx, &employees, query, departmentID)
	if employees == nil {
		employees = []model.Employee{}
	}
	return employees, err
}

func (r *EmployeeRepository) Update(ctx context.Context, employee model.Employee) (model.Employee, error) {
	const query = `
		UPDATE employees
		SET first_name = $1, last_name = $2, position = $3, hire_year = $4, department_id = $5
		WHERE id = $6
		RETURNING id, first_name, last_name, position, hire_year, department_id
	`

	var updated model.Employee
	err := r.db.GetContext(
		ctx,
		&updated,
		query,
		employee.FirstName,
		employee.LastName,
		employee.Position,
		employee.HireYear,
		employee.DepartmentID,
		employee.ID,
	)
	return updated, err
}

func (r *EmployeeRepository) Delete(ctx context.Context, id int) error {
	const query = `
		DELETE FROM employees
		WHERE id = $1
	`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err == nil && rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}
