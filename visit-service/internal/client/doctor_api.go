package client

import (
	"visit-service/internal/model"
)

// DoctorServiceAPI 医生服务API接口
type DoctorServiceAPI interface {
	// GetDoctorByID 根据ID获取医生信息
	GetDoctorByID(doctorID uint) (*model.DoctorInfo, error)
	
	// GetDoctorsByDepartment 根据科室获取医生列表
	GetDoctorsByDepartment(departmentID uint) ([]*model.DoctorInfo, error)
}
