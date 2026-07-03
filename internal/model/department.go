package model

type Department struct {
	ID       int    `db:"id" json:"id"`
	Name     string `db:"name" json:"name"`
	ParentID *int   `db:"parent_id" json:"parent_id"`
}

type DepartmentWithCounts struct {
	ID          int    `db:"id" json:"id"`
	Name        string `db:"name" json:"name"`
	ParentID    *int   `db:"parent_id" json:"parent_id"`
	CountDirect int    `db:"count_direct" json:"count_direct"`
	CountTotal  int    `db:"count_total" json:"count_total"`
}
