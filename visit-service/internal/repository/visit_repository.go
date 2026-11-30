package repository

import (
	"time"
	"visit-service/internal/model"
)

// VisitRepository 就诊仓库接口
type VisitRepository interface {
	// Create 创建就诊记录
	Create(visit *model.Visit) error
	
	// FindByID 根据ID查询就诊记录
	FindByID(id uint) (*model.Visit, error)
	
	// FindByVisitNo 根据就诊号查询就诊记录
	FindByVisitNo(visitNo string) (*model.Visit, error)
	
	// FindByPatientID 根据患者ID查询就诊列表
	FindByPatientID(patientID uint, page, pageSize int) ([]*model.Visit, int64, error)
	
	// FindByDoctorID 根据医生ID查询就诊列表
	FindByDoctorID(doctorID uint, page, pageSize int) ([]*model.Visit, int64, error)
	
	// FindByDepartmentID 根据科室ID查询就诊列表
	FindByDepartmentID(departmentID uint, page, pageSize int) ([]*model.Visit, int64, error)
	
	// FindByStatus 根据状态查询就诊列表
	FindByStatus(status int, page, pageSize int) ([]*model.Visit, int64, error)
	
	// UpdateStatus 更新就诊状态
	UpdateStatus(visitNo string, status int, diagnosis, treatment, remark, orderID, paymentID string) error
	
	// UpdateOrderID 更新就诊记录的订单ID
	UpdateOrderID(visitNo string, orderID string) error
	
	// UpdatePaymentID 更新就诊记录的支付ID
	UpdatePaymentID(visitNo string, paymentID string) error
	
	// Update 更新就诊记录
	Update(visit *model.Visit) error
	
	// Delete 删除就诊记录
	Delete(id uint) error
	
	// List 获取就诊列表（支持多条件查询）
	List(req *model.VisitQueryRequest) ([]*model.Visit, int64, error)

	// CountByVisitDate 统计就诊日期落在 [start, end) 区间内的记录数
	CountByVisitDate(start, end time.Time) (int64, error)
}
