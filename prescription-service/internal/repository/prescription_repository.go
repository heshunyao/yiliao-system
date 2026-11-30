package repository

import (
	"prescription-service/internal/model"
)

// PrescriptionRepository 处方仓库接口
type PrescriptionRepository interface {
	// Create 创建处方
	Create(prescription *model.Prescription) error

	// CreateWithStock 在同一事务内创建处方并扣减库存，任一环节失败整体回滚
	CreateWithStock(prescription *model.Prescription) error
	
	// FindByID 根据ID查找处方
	FindByID(id uint) (*model.Prescription, error)

	// FindDetailByID 多表嵌套预加载：处方 -> 处方明细 -> 药品
	FindDetailByID(id uint) (*model.Prescription, error)
	
	// FindByPatientID 根据患者ID查询处方
	FindByPatientID(patientID uint, page, pageSize int) ([]model.Prescription, int64, error)
	
	// FindByDoctorID 根据医生ID查询处方
	FindByDoctorID(doctorID uint, page, pageSize int) ([]model.Prescription, int64, error)
	
	// FindByVisitID 根据就诊ID查询处方
	FindByVisitID(visitID uint) (*model.Prescription, error)
	
	// Update 更新处方信息
	Update(prescription *model.Prescription) error
	
	// Delete 删除处方
	Delete(id uint) error
	
	// FindAll 查询所有处方
	FindAll(page, pageSize int) ([]model.Prescription, int64, error)
}
