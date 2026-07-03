package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"practice2026/internal/model"
	"practice2026/internal/service"
)

type EmployeeHandler struct {
	employees *service.EmployeeService
}

func NewEmployeeHandler(employees *service.EmployeeService) *EmployeeHandler {
	return &EmployeeHandler{employees: employees}
}

func (h *EmployeeHandler) RegisterRoutes(r chi.Router) {
	r.Post("/employees", h.Create)
	r.Get("/departments/{id}/employees", h.GetByDepartmentID)
	r.Get("/departments/{id}/employees/all", h.GetByDepartmentIDRecursive)
	r.Put("/employees/{id}", h.Update)
	r.Delete("/employees/{id}", h.Delete)
}

func (h *EmployeeHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input model.Employee
	if err := readJSON(r, &input); err != nil {
		writeError(w, service.InvalidInput("invalid request body"))
		return
	}

	employee, err := h.employees.Create(r.Context(), input)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, employee)
}

func (h *EmployeeHandler) GetByDepartmentID(w http.ResponseWriter, r *http.Request) {
	departmentID, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, err)
		return
	}

	employees, err := h.employees.GetByDepartmentID(r.Context(), departmentID)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, employees)
}

func (h *EmployeeHandler) GetByDepartmentIDRecursive(w http.ResponseWriter, r *http.Request) {
	departmentID, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, err)
		return
	}

	employees, err := h.employees.GetByDepartmentIDRecursive(r.Context(), departmentID)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, employees)
}

func (h *EmployeeHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, err)
		return
	}

	var input model.Employee
	if err := readJSON(r, &input); err != nil {
		writeError(w, service.InvalidInput("invalid request body"))
		return
	}

	employee, err := h.employees.Update(r.Context(), id, input)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, employee)
}

func (h *EmployeeHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, err)
		return
	}

	if err := h.employees.Delete(r.Context(), id); err != nil {
		writeError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
