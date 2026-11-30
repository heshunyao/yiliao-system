package client

import "department-service/internal/model"

// DoctorServiceAPI 定义doctor-service的API接口，类似openFeign风格
type DoctorServiceAPI interface {
	// GetDoctorsByDepartment 根据科室名称获取医生列表
	// GET /api/v1/doctors?department={department}
	GetDoctorsByDepartment(department string) ([]model.DoctorInfo, error)
}
