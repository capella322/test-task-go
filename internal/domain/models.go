package domain

import "time"

type Department struct {
	ID        uint         `gorm:"primaryKey" json:"id"`
	Name      string       `gorm:"size:200;not null" json:"name"`
	ParentID  *uint        `gorm:"index" json:"parent_id"`
	Parent    *Department  `gorm:"foreignKey:ParentID;constraint:OnDelete:CASCADE" json:"-"`
	Children  []Department `gorm:"foreignKey:ParentID;constraint:OnDelete:CASCADE" json:"-"`
	Employees []Employee   `gorm:"foreignKey:DepartmentID;constraint:OnDelete:CASCADE" json:"-"`
	CreatedAt time.Time    `gorm:"not null" json:"created_at"`
}

type Employee struct {
	ID           uint       `gorm:"primaryKey" json:"id"`
	DepartmentID uint       `gorm:"not null;index" json:"department_id"`
	FullName     string     `gorm:"size:200;not null" json:"full_name"`
	Position     string     `gorm:"size:200;not null" json:"position"`
	HiredAt      *time.Time `gorm:"type:date" json:"hired_at"`
	CreatedAt    time.Time  `gorm:"not null" json:"created_at"`
}
