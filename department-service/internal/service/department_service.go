package service

import (
	"department-service/internal/model"
)

type DepartmentService interface {
	CreateDepartment(req *model.CreateDepartmentRequest) (*model.DepartmentResponse, error)
	GetDepartmentByID(id uint) (*model.DepartmentResponse, error)
	ListDepartments(page, pageSize int) (*model.DepartmentListResponse, error)
	UpdateDepartment(id uint, req *model.UpdateDepartmentRequest) error
	DeleteDepartment(id uint) error
	GetDepartmentWithDoctors(id uint) (*model.DepartmentWithDoctorsResponse, error)
}