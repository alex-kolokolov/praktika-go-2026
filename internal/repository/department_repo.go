package repository

import (
	"context"
	"database/sql"

	"github.com/jmoiron/sqlx"

	"practice2026/internal/model"
)

type DepartmentRepository struct {
	db *sqlx.DB
}

func NewDepartmentRepository(db *sqlx.DB) *DepartmentRepository {
	return &DepartmentRepository{db: db}
}

func (r *DepartmentRepository) Create(ctx context.Context, department model.Department) (model.Department, error) {
	const query = `
		INSERT INTO departments (name, parent_id)
		VALUES ($1, $2)
		RETURNING id, name, parent_id
	`

	var created model.Department
	err := r.db.GetContext(ctx, &created, query, department.Name, department.ParentID)
	return created, err
}

func (r *DepartmentRepository) GetByID(ctx context.Context, id int) (model.Department, error) {
	const query = `
		SELECT id, name, parent_id
		FROM departments
		WHERE id = $1
	`

	var department model.Department
	err := r.db.GetContext(ctx, &department, query, id)
	return department, err
}

func (r *DepartmentRepository) GetAllWithCounts(ctx context.Context) ([]model.DepartmentWithCounts, error) {
	const query = `
		WITH RECURSIVE department_tree AS (
			SELECT id AS ancestor_id, id AS descendant_id
			FROM departments

			UNION ALL

			SELECT dt.ancestor_id, d.id AS descendant_id
			FROM department_tree dt
			JOIN departments d ON d.parent_id = dt.descendant_id
		),
		direct_counts AS (
			SELECT department_id, COUNT(*)::INT AS count_direct
			FROM employees
			GROUP BY department_id
		),
		total_counts AS (
			SELECT dt.ancestor_id AS department_id, COUNT(e.id)::INT AS count_total
			FROM department_tree dt
			LEFT JOIN employees e ON e.department_id = dt.descendant_id
			GROUP BY dt.ancestor_id
		)
		SELECT
			d.id,
			d.name,
			d.parent_id,
			COALESCE(dc.count_direct, 0) AS count_direct,
			COALESCE(tc.count_total, 0) AS count_total
		FROM departments d
		LEFT JOIN direct_counts dc ON dc.department_id = d.id
		LEFT JOIN total_counts tc ON tc.department_id = d.id
		ORDER BY d.id
	`

	var departments []model.DepartmentWithCounts
	err := r.db.SelectContext(ctx, &departments, query)
	if departments == nil {
		departments = []model.DepartmentWithCounts{}
	}
	return departments, err
}

func (r *DepartmentRepository) Update(ctx context.Context, department model.Department) (model.Department, error) {
	const query = `
		UPDATE departments
		SET name = $1, parent_id = $2
		WHERE id = $3
		RETURNING id, name, parent_id
	`

	var updated model.Department
	err := r.db.GetContext(ctx, &updated, query, department.Name, department.ParentID, department.ID)
	return updated, err
}

func (r *DepartmentRepository) Delete(ctx context.Context, id int) error {
	const query = `
		DELETE FROM departments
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

func (r *DepartmentRepository) Exists(ctx context.Context, id int) (bool, error) {
	const query = `
		SELECT EXISTS(
			SELECT 1
			FROM departments
			WHERE id = $1
		)
	`

	var exists bool
	err := r.db.GetContext(ctx, &exists, query, id)
	return exists, err
}

func (r *DepartmentRepository) IsInSubtree(ctx context.Context, rootID, targetID int) (bool, error) {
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
		SELECT EXISTS(
			SELECT 1
			FROM subtree
			WHERE id = $2
		)
	`

	var exists bool
	err := r.db.GetContext(ctx, &exists, query, rootID, targetID)
	return exists, err
}
