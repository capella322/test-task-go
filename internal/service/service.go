package service

import (
	"errors"
	"strings"

	"org-structure-api/internal/domain"

	"gorm.io/gorm"
)

type Service struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Service {
	return &Service{db: db}
}

func (s *Service) CreateDepartment(input DepartmentCreate) (DepartmentResponse, error) {
	name, err := normalizeRequired(input.Name, "name")
	if err != nil {
		return DepartmentResponse{}, err
	}

	if input.ParentID != nil {
		if err := s.departmentExists(*input.ParentID); err != nil {
			return DepartmentResponse{}, err
		}
	}

	department := domain.Department{Name: name, ParentID: input.ParentID}
	if err := s.db.Create(&department).Error; err != nil {
		return DepartmentResponse{}, mapDBError(err)
	}

	return departmentResponse(department), nil
}

func (s *Service) CreateEmployee(departmentID uint, input EmployeeCreate) (EmployeeResponse, error) {
	fullName, err := normalizeRequired(input.FullName, "full_name")
	if err != nil {
		return EmployeeResponse{}, err
	}

	position, err := normalizeRequired(input.Position, "position")
	if err != nil {
		return EmployeeResponse{}, err
	}

	if err := s.departmentExists(departmentID); err != nil {
		return EmployeeResponse{}, err
	}

	employee := domain.Employee{
		DepartmentID: departmentID,
		FullName:     fullName,
		Position:     position,
		HiredAt:      input.HiredAt,
	}

	if err := s.db.Create(&employee).Error; err != nil {
		return EmployeeResponse{}, mapDBError(err)
	}

	return employeeResponse(employee), nil
}

func (s *Service) GetDepartment(id uint, depth int, includeEmployees bool) (DepartmentDetails, error) {
	var department domain.Department
	if err := s.db.First(&department, id).Error; err != nil {
		return DepartmentDetails{}, mapDBError(err)
	}

	employees := []EmployeeResponse{}
	if includeEmployees {
		employees = s.loadEmployees(id)
	}

	return DepartmentDetails{
		Department: departmentBase(department),
		Employees:  employees,
		Children:   s.loadChildren(id, depth, includeEmployees),
	}, nil
}

func (s *Service) UpdateDepartment(id uint, input DepartmentUpdate) (DepartmentResponse, error) {
	var department domain.Department
	if err := s.db.First(&department, id).Error; err != nil {
		return DepartmentResponse{}, mapDBError(err)
	}

	if input.Name != nil {
		name, err := normalizeRequired(*input.Name, "name")
		if err != nil {
			return DepartmentResponse{}, err
		}
		department.Name = name
	}

	if input.ParentIDSet {
		if input.ParentID != nil {
			if *input.ParentID == id {
				return DepartmentResponse{}, ErrConflict
			}
			if err := s.departmentExists(*input.ParentID); err != nil {
				return DepartmentResponse{}, err
			}
			cycle, err := s.isDescendant(*input.ParentID, id)
			if err != nil {
				return DepartmentResponse{}, err
			}
			if cycle {
				return DepartmentResponse{}, ErrConflict
			}
		}
		department.ParentID = input.ParentID
	}

	if err := s.db.Save(&department).Error; err != nil {
		return DepartmentResponse{}, mapDBError(err)
	}

	return departmentResponse(department), nil
}

func (s *Service) DeleteDepartment(id uint, mode string, reassignTo *uint) error {
	switch mode {
	case "cascade":
		return s.deleteCascade(id)
	case "reassign":
		if reassignTo == nil {
			return ErrReassignRequired
		}
		return s.deleteReassign(id, *reassignTo)
	default:
		return ValidationError{Fields: []FieldError{{Field: "mode", Message: "must be cascade or reassign"}}}
	}
}

func (s *Service) deleteCascade(id uint) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		var department domain.Department
		if err := tx.First(&department, id).Error; err != nil {
			return mapDBError(err)
		}
		if err := tx.Delete(&department).Error; err != nil {
			return mapDBError(err)
		}
		return nil
	})
}

func (s *Service) deleteReassign(id uint, reassignTo uint) error {
	if id == reassignTo {
		return ErrConflict
	}

	return s.db.Transaction(func(tx *gorm.DB) error {
		var department domain.Department
		if err := tx.First(&department, id).Error; err != nil {
			return mapDBError(err)
		}

		var target domain.Department
		if err := tx.First(&target, reassignTo).Error; err != nil {
			return mapDBError(err)
		}

		descendant, err := (&Service{db: tx}).isDescendant(reassignTo, id)
		if err != nil {
			return err
		}
		if descendant {
			return ErrConflict
		}

		if err := tx.Model(&domain.Employee{}).Where("department_id = ?", id).Update("department_id", reassignTo).Error; err != nil {
			return mapDBError(err)
		}
		if err := tx.Model(&domain.Department{}).Where("parent_id = ?", id).Update("parent_id", department.ParentID).Error; err != nil {
			return mapDBError(err)
		}
		if err := tx.Delete(&department).Error; err != nil {
			return mapDBError(err)
		}
		return nil
	})
}

func (s *Service) departmentExists(id uint) error {
	var count int64
	if err := s.db.Model(&domain.Department{}).Where("id = ?", id).Count(&count).Error; err != nil {
		return mapDBError(err)
	}
	if count == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Service) isDescendant(candidateID uint, ancestorID uint) (bool, error) {
	current := candidateID
	for {
		var department domain.Department
		if err := s.db.Select("id", "parent_id").First(&department, current).Error; err != nil {
			return false, mapDBError(err)
		}
		if department.ParentID == nil {
			return false, nil
		}
		if *department.ParentID == ancestorID {
			return true, nil
		}
		current = *department.ParentID
	}
}

func (s *Service) loadChildren(parentID uint, depth int, includeEmployees bool) []DepartmentResponse {
	if depth <= 0 {
		return []DepartmentResponse{}
	}

	var children []domain.Department
	if err := s.db.Where("parent_id = ?", parentID).Order("created_at asc, id asc").Find(&children).Error; err != nil {
		return []DepartmentResponse{}
	}

	result := make([]DepartmentResponse, 0, len(children))
	for _, child := range children {
		item := departmentResponse(child)
		if includeEmployees {
			item.Employees = s.loadEmployees(child.ID)
		}
		item.Children = s.loadChildren(child.ID, depth-1, includeEmployees)
		result = append(result, item)
	}
	return result
}

func (s *Service) loadEmployees(departmentID uint) []EmployeeResponse {
	var employees []domain.Employee
	if err := s.db.Where("department_id = ?", departmentID).Order("full_name asc, id asc").Find(&employees).Error; err != nil {
		return []EmployeeResponse{}
	}

	result := make([]EmployeeResponse, 0, len(employees))
	for _, employee := range employees {
		result = append(result, employeeResponse(employee))
	}
	return result
}

func normalizeRequired(value string, field string) (string, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" || len([]rune(trimmed)) > 200 {
		return "", ValidationError{Fields: []FieldError{{Field: field, Message: "must be between 1 and 200 characters"}}}
	}
	return trimmed, nil
}

func departmentResponse(department domain.Department) DepartmentResponse {
	return DepartmentResponse{
		ID:        department.ID,
		Name:      department.Name,
		ParentID:  department.ParentID,
		CreatedAt: department.CreatedAt,
		Children:  []DepartmentResponse{},
	}
}

func departmentBase(department domain.Department) DepartmentBase {
	return DepartmentBase{
		ID:        department.ID,
		Name:      department.Name,
		ParentID:  department.ParentID,
		CreatedAt: department.CreatedAt,
	}
}

func employeeResponse(employee domain.Employee) EmployeeResponse {
	var hiredAt *string
	if employee.HiredAt != nil {
		value := employee.HiredAt.Format("2006-01-02")
		hiredAt = &value
	}

	return EmployeeResponse{
		ID:           employee.ID,
		DepartmentID: employee.DepartmentID,
		FullName:     employee.FullName,
		Position:     employee.Position,
		HiredAt:      hiredAt,
		CreatedAt:    employee.CreatedAt,
	}
}

func mapDBError(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrNotFound
	}
	message := strings.ToLower(err.Error())
	if strings.Contains(message, "duplicate key") || strings.Contains(message, "unique constraint") || strings.Contains(message, "unique failed") {
		return ErrConflict
	}
	if strings.Contains(message, "foreign key") {
		return ErrNotFound
	}
	return err
}
