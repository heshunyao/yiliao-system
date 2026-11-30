package service

import (
	"department-service/internal/client"
	"department-service/internal/model"
	"department-service/internal/repository"
	"errors"
)

type departmentService struct {
	departmentRepo repository.DepartmentRepository
	doctorClient   client.DoctorServiceAPI
}

func NewDepartmentService(departmentRepo repository.DepartmentRepository, doctorClient client.DoctorServiceAPI) DepartmentService {
	return &departmentService{
		departmentRepo: departmentRepo,
		doctorClient:   doctorClient,
	}
}

func (s *departmentService) CreateDepartment(req *model.CreateDepartmentRequest) (*model.DepartmentResponse, error) {
	department := &model.Department{
		Name:        req.Name,
		Code:        req.Code,
		Description: req.Description,
		Status:      1,
		Order:       req.Order,
	}

	if err := s.departmentRepo.Create(department); err != nil {
		return nil, err
	}

	return &model.DepartmentResponse{
		ID:          department.ID,
		Name:        department.Name,
		Code:        department.Code,
		Description: department.Description,
		Status:      department.Status,
		Order:       department.Order,
		CreatedAt:   department.CreatedAt,
		UpdatedAt:   department.UpdatedAt,
	}, nil
}

func (s *departmentService) GetDepartmentByID(id uint) (*model.DepartmentResponse, error) {
	department, err := s.departmentRepo.FindByID(id)
	if err != nil {
		return nil, err
	}

	return &model.DepartmentResponse{
		ID:          department.ID,
		Name:        department.Name,
		Code:        department.Code,
		Description: department.Description,
		Status:      department.Status,
		Order:       department.Order,
		CreatedAt:   department.CreatedAt,
		UpdatedAt:   department.UpdatedAt,
	}, nil
}

func (s *departmentService) ListDepartments(page, pageSize int) (*model.DepartmentListResponse, error) {
	departments, total, err := s.departmentRepo.FindAll(page, pageSize)
	if err != nil {
		return nil, err
	}

	responses := make([]model.DepartmentResponse, len(departments))
	for i, department := range departments {
		responses[i] = model.DepartmentResponse{
			ID:          department.ID,
			Name:        department.Name,
			Code:        department.Code,
			Description: department.Description,
			Status:      department.Status,
			Order:       department.Order,
			CreatedAt:   department.CreatedAt,
			UpdatedAt:   department.UpdatedAt,
		}
	}

	return &model.DepartmentListResponse{
		Departments: responses,
		Page:        page,
		PageSize:    pageSize,
		Total:       total,
	}, nil
}

func (s *departmentService) UpdateDepartment(id uint, req *model.UpdateDepartmentRequest) error {
	department, err := s.departmentRepo.FindByID(id)
	if err != nil {
		return err
	}

	if req.Name != "" {
		department.Name = req.Name
	}
	if req.Code != "" {
		department.Code = req.Code
	}
	if req.Description != "" {
		department.Description = req.Description
	}
	if req.Status != nil {
		department.Status = *req.Status
	}
	if req.Order != 0 {
		department.Order = req.Order
	}

	return s.departmentRepo.Update(department)
}

func (s *departmentService) DeleteDepartment(id uint) error {
	return s.departmentRepo.Delete(id)
}

func (s *departmentService) GetDepartmentWithDoctors(id uint) (*model.DepartmentWithDoctorsResponse, error) {
	department, err := s.departmentRepo.FindByID(id)
	if err != nil {
		return nil, err
	}

	doctors, err := s.getDoctorsByDepartment(department.Name)
	if err != nil {
		return nil, err
	}

	return &model.DepartmentWithDoctorsResponse{
		Department: model.DepartmentResponse{
			ID:          department.ID,
			Name:        department.Name,
			Code:        department.Code,
			Description: department.Description,
			Status:      department.Status,
			Order:       department.Order,
			CreatedAt:   department.CreatedAt,
			UpdatedAt:   department.UpdatedAt,
		},
		Doctors: doctors,
	}, nil
}

func (s *departmentService) getDoctorsByDepartment(departmentName string) ([]model.DoctorInfo, error) {
	if s.doctorClient == nil {
		return nil, errors.New("doctor client is not initialized")
	}

	return s.doctorClient.GetDoctorsByDepartment(departmentName)
}
