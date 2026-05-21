package service

import "time"

type DepartmentCreate struct {
	Name     string `json:"name"`
	ParentID *uint  `json:"parent_id"`
}

type DepartmentUpdate struct {
	Name        *string `json:"name"`
	ParentID    *uint   `json:"parent_id"`
	ParentIDSet bool    `json:"-"`
}

type EmployeeCreate struct {
	FullName string     `json:"full_name"`
	Position string     `json:"position"`
	HiredAt  *time.Time `json:"hired_at"`
}

type EmployeeResponse struct {
	ID           uint      `json:"id"`
	DepartmentID uint      `json:"department_id"`
	FullName     string    `json:"full_name"`
	Position     string    `json:"position"`
	HiredAt      *string   `json:"hired_at"`
	CreatedAt    time.Time `json:"created_at"`
}

type DepartmentBase struct {
	ID        uint      `json:"id"`
	Name      string    `json:"name"`
	ParentID  *uint     `json:"parent_id"`
	CreatedAt time.Time `json:"created_at"`
}

type DepartmentResponse struct {
	ID        uint                 `json:"id"`
	Name      string               `json:"name"`
	ParentID  *uint                `json:"parent_id"`
	CreatedAt time.Time            `json:"created_at"`
	Employees []EmployeeResponse   `json:"employees,omitempty"`
	Children  []DepartmentResponse `json:"children"`
}

type DepartmentDetails struct {
	Department DepartmentBase       `json:"department"`
	Employees  []EmployeeResponse   `json:"employees,omitempty"`
	Children   []DepartmentResponse `json:"children"`
}
