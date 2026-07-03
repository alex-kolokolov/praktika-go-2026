package model

type Employee struct {
	ID           int    `db:"id" json:"id"`
	FirstName    string `db:"first_name" json:"first_name"`
	LastName     string `db:"last_name" json:"last_name"`
	Position     string `db:"position" json:"position"`
	HireYear     int    `db:"hire_year" json:"hire_year"`
	DepartmentID int    `db:"department_id" json:"department_id"`
}
