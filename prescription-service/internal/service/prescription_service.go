package service

import (
	"prescription-service/internal/model"
)

// PrescriptionService 处方服务接口
type PrescriptionService interface {
	// CreatePrescription 创建处方
	CreatePrescription(req *model.CreatePrescriptionRequest) (*model.PrescriptionResponse, error)

	// GetPrescriptionByID 根据ID获取处方
	GetPrescriptionByID(id uint) (*model.PrescriptionResponse, error)

	// GetPrescriptionDetail 获取处方详情（处方 + 明细 + 药品，多表嵌套预加载）
	GetPrescriptionDetail(id uint) (*model.PrescriptionResponse, error)

	// GetPrescriptionsByPatientID 根据患者ID获取处方列表
	GetPrescriptionsByPatientID(patientID uint, page, pageSize int) ([]model.PrescriptionResponse, int64, error)

	// GetPrescriptionsByDoctorID 根据医生ID获取处方列表
	GetPrescriptionsByDoctorID(doctorID uint, page, pageSize int) ([]model.PrescriptionResponse, int64, error)

	// GetPrescriptionByVisitID 根据就诊ID获取处方
	GetPrescriptionByVisitID(visitID uint) (*model.PrescriptionResponse, error)

	// ListPrescriptions 获取处方列表
	ListPrescriptions(page, pageSize int) ([]model.PrescriptionResponse, int64, error)
}
