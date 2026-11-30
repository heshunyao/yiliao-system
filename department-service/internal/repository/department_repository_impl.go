package repository

import (
	"department-service/internal/model"

	"gorm.io/gorm"
)

type departmentRepository struct {
	db *gorm.DB
}

func NewDepartmentRepository(db *gorm.DB) DepartmentRepository {
	return &departmentRepository{db: db}
}

func (r *departmentRepository) Create(department *model.Department) error {
	return r.db.Create(department).Error
}

func (r *departmentRepository) FindByID(id uint) (*model.Department, error) {
	var department model.Department
	err := r.db.First(&department, id).Error
	if err != nil {
		return nil, err
	}
	return &department, nil
}

func (r *departmentRepository) FindByCode(code string) (*model.Department, error) {
	var department model.Department
	err := r.db.Where("code = ?", code).First(&department).Error
	if err != nil {
		return nil, err
	}
	return &department, nil
}

func (r *departmentRepository) FindAll(page, pageSize int) ([]*model.Department, int64, error) {
	var departments []*model.Department
	var total int64

	offset := (page - 1) * pageSize

	r.db.Model(&model.Department{}).Count(&total)
	err := r.db.Offset(offset).Limit(pageSize).Order("`order` asc, id asc").Find(&departments).Error
	if err != nil {
		return nil, 0, err
	}

	return departments, total, nil
}

func (r *departmentRepository) Update(department *model.Department) error {
	return r.db.Save(department).Error
}

func (r *departmentRepository) Delete(id uint) error {
	return r.db.Delete(&model.Department{}, id).Error
}

func (r *departmentRepository) FindByIDs(ids []uint) ([]*model.Department, error) {
	var departments []*model.Department
	err := r.db.Where("id IN ?", ids).Find(&departments).Error
	if err != nil {
		return nil, err
	}
	return departments, nil
}