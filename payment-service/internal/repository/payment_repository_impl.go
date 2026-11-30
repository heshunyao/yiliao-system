package repository

import (
	"errors"
	"payment-service/internal/model"
	"time"

	"gorm.io/gorm"
)

// paymentRepositoryImpl 支付仓库实现
type paymentRepositoryImpl struct {
	db *gorm.DB
}

// NewPaymentRepository 创建支付仓库实例
func NewPaymentRepository(db *gorm.DB) PaymentRepository {
	return &paymentRepositoryImpl{
		db: db,
	}
}

// Create 创建支付记录
func (r *paymentRepositoryImpl) Create(payment *model.Payment) error {
	return r.db.Create(payment).Error
}

// FindByID 根据ID查找支付记录
func (r *paymentRepositoryImpl) FindByID(id uint) (*model.Payment, error) {
	var payment model.Payment
	err := r.db.First(&payment, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("payment not found")
		}
		return nil, err
	}
	return &payment, nil
}

// FindByOrderID 根据订单号查找支付记录
func (r *paymentRepositoryImpl) FindByOrderID(orderID string) (*model.Payment, error) {
	var payment model.Payment
	err := r.db.Where("order_id = ?", orderID).First(&payment).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("payment not found")
		}
		return nil, err
	}
	return &payment, nil
}

// FindByPatientID 根据患者ID查找支付记录列表
func (r *paymentRepositoryImpl) FindByPatientID(patientID uint, page, pageSize int) ([]model.Payment, int64, error) {
	var payments []model.Payment
	var total int64
	
	offset := (page - 1) * pageSize
	
	// 查询总数
	if err := r.db.Model(&model.Payment{}).Where("patient_id = ?", patientID).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	
	// 查询分页数据
	if err := r.db.Where("patient_id = ?", patientID).
		Order("created_at DESC").
		Offset(offset).
		Limit(pageSize).
		Find(&payments).Error; err != nil {
		return nil, 0, err
	}
	
	return payments, total, nil
}

// FindByPaymentType 根据支付类型查找支付记录列表
func (r *paymentRepositoryImpl) FindByPaymentType(paymentType int, page, pageSize int) ([]model.Payment, int64, error) {
	var payments []model.Payment
	var total int64
	
	offset := (page - 1) * pageSize
	
	// 查询总数
	if err := r.db.Model(&model.Payment{}).Where("payment_type = ?", paymentType).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	
	// 查询分页数据
	if err := r.db.Where("payment_type = ?", paymentType).
		Order("created_at DESC").
		Offset(offset).
		Limit(pageSize).
		Find(&payments).Error; err != nil {
		return nil, 0, err
	}
	
	return payments, total, nil
}

// FindByStatus 根据状态查找支付记录列表
func (r *paymentRepositoryImpl) FindByStatus(status int, page, pageSize int) ([]model.Payment, int64, error) {
	var payments []model.Payment
	var total int64
	
	offset := (page - 1) * pageSize
	
	// 查询总数
	if err := r.db.Model(&model.Payment{}).Where("status = ?", status).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	
	// 查询分页数据
	if err := r.db.Where("status = ?", status).
		Order("created_at DESC").
		Offset(offset).
		Limit(pageSize).
		Find(&payments).Error; err != nil {
		return nil, 0, err
	}
	
	return payments, total, nil
}

// UpdateStatus 更新支付状态
func (r *paymentRepositoryImpl) UpdateStatus(orderID string, status int, transactionID string) error {
	updates := map[string]interface{}{
		"status": status,
	}
	
	if transactionID != "" {
		updates["transaction_id"] = transactionID
	}
	
	return r.db.Model(&model.Payment{}).Where("order_id = ?", orderID).Updates(updates).Error
}

// Update 更新支付记录
func (r *paymentRepositoryImpl) Update(payment *model.Payment) error {
	return r.db.Save(payment).Error
}

// Delete 删除支付记录
func (r *paymentRepositoryImpl) Delete(id uint) error {
	return r.db.Delete(&model.Payment{}, id).Error
}

// FindAll 查找所有支付记录
func (r *paymentRepositoryImpl) FindAll(page, pageSize int) ([]model.Payment, int64, error) {
	var payments []model.Payment
	var total int64
	
	offset := (page - 1) * pageSize
	
	// 查询总数
	if err := r.db.Model(&model.Payment{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	
	// 查询分页数据
	if err := r.db.Order("created_at DESC").
		Offset(offset).
		Limit(pageSize).
		Find(&payments).Error; err != nil {
		return nil, 0, err
	}
	
	return payments, total, nil
}

// SumPaidAmountBetween 统计创建时间在 [start, end) 区间内、支付成功的金额合计
func (r *paymentRepositoryImpl) SumPaidAmountBetween(start, end time.Time) (float64, error) {
	var total float64
	err := r.db.Model(&model.Payment{}).
		Where("status = ? AND created_at >= ? AND created_at < ?", model.PaymentStatusSuccess, start, end).
		Select("COALESCE(SUM(amount), 0)").
		Scan(&total).Error
	return total, err
}
