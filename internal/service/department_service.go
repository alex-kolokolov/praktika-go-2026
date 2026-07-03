package service

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"practice2026/internal/model"
	"practice2026/internal/repository"
)

type DepartmentService struct {
	departments *repository.DepartmentRepository
}

func NewDepartmentService(departments *repository.DepartmentRepository) *DepartmentService {
	return &DepartmentService{departments: departments}
}

func (s *DepartmentService) Create(ctx context.Context, department model.Department) (model.Department, error) {
	department.Name = strings.TrimSpace(department.Name)
	if err := validateDepartment(department); err != nil {
		return model.Department{}, err
	}

	if department.ParentID != nil {
		exists, err := s.departments.Exists(ctx, *department.ParentID)
		if err != nil {
			return model.Department{}, err
		}
		if !exists {
			return model.Department{}, InvalidInput("parent_id references unknown department")
		}
	}

	return s.departments.Create(ctx, department)
}

func (s *DepartmentService) GetAll(ctx context.Context) ([]model.DepartmentWithCounts, error) {
	return s.departments.GetAllWithCounts(ctx)
}

func (s *DepartmentService) GetByID(ctx context.Context, id int) (model.Department, error) {
	if id <= 0 {
		return model.Department{}, InvalidInput("department id must be positive")
	}

	department, err := s.departments.GetByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Department{}, NotFound("department not found")
	}
	return department, err
}

func (s *DepartmentService) Update(ctx context.Context, id int, department model.Department) (model.Department, error) {
	if id <= 0 {
		return model.Department{}, InvalidInput("department id must be positive")
	}

	department.ID = id
	department.Name = strings.TrimSpace(department.Name)
	if err := validateDepartment(department); err != nil {
		return model.Department{}, err
	}

	exists, err := s.departments.Exists(ctx, id)
	if err != nil {
		return model.Department{}, err
	}
	if !exists {
		return model.Department{}, NotFound("department not found")
	}

	if department.ParentID != nil {
		if *department.ParentID == id {
			return model.Department{}, Conflict("department cannot be its own parent")
		}

		parentExists, err := s.departments.Exists(ctx, *department.ParentID)
		if err != nil {
			return model.Department{}, err
		}
		if !parentExists {
			return model.Department{}, InvalidInput("parent_id references unknown department")
		}

		inSubtree, err := s.departments.IsInSubtree(ctx, id, *department.ParentID)
		if err != nil {
			return model.Department{}, err
		}
		if inSubtree {
			return model.Department{}, Conflict("parent_id cannot point to a child department")
		}
	}

	updated, err := s.departments.Update(ctx, department)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Department{}, NotFound("department not found")
	}
	return updated, err
}

func (s *DepartmentService) Delete(ctx context.Context, id int) error {
	if id <= 0 {
		return InvalidInput("department id must be positive")
	}

	err := s.departments.Delete(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return NotFound("department not found")
	}
	return err
}

func validateDepartment(department model.Department) error {
	if department.Name == "" {
		return InvalidInput("name is required")
	}
	if department.ParentID != nil && *department.ParentID <= 0 {
		return InvalidInput("parent_id must be positive")
	}
	return nil
}
