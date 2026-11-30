package repository

import (
	"department-service/internal/model"
)

type DepartmentRepository interface {
	Create(department *model.Department) error
	FindByID(id uint) (*model.Department, error)
	FindByCode(code string) (*model.Department, error)
	FindAll(page, pageSize int) ([]*model.Department, int64, error)
	Update(department *model.Department) error
	Delete(id uint) error
	FindByIDs(ids []uint) ([]*model.Department, error)
}