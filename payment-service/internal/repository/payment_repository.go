package repository

import (
	"time"
	"payment-service/internal/model"
)

// PaymentRepository 支付仓库接口
type PaymentRepository interface {
	// Create 创建支付记录
	Create(payment *model.Payment) error
	
	// FindByID 根据ID查找支付记录
	FindByID(id uint) (*model.Payment, error)
	
	// FindByOrderID 根据订单号查找支付记录
	FindByOrderID(orderID string) (*model.Payment, error)
	
	// FindByPatientID 根据患者ID查找支付记录列表
	FindByPatientID(patientID uint, page, pageSize int) ([]model.Payment, int64, error)
	
	// FindByPaymentType 根据支付类型查找支付记录列表
	FindByPaymentType(paymentType int, page, pageSize int) ([]model.Payment, int64, error)
	
	// FindByStatus 根据状态查找支付记录列表
	FindByStatus(status int, page, pageSize int) ([]model.Payment, int64, error)
	
	// UpdateStatus 更新支付状态
	UpdateStatus(orderID string, status int, transactionID string) error
	
	// Update 更新支付记录
	Update(payment *model.Payment) error
	
	// Delete 删除支付记录
	Delete(id uint) error
	
	// FindAll 查找所有支付记录
	FindAll(page, pageSize int) ([]model.Payment, int64, error)

	// SumPaidAmountBetween 统计创建时间在 [start, end) 区间内、支付成功的金额合计
	SumPaidAmountBetween(start, end time.Time) (float64, error)
}
