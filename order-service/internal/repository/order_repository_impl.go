package repository

import (
	"order-service/internal/model"
	"time"

	"gorm.io/gorm"
)

// orderRepositoryImpl 订单仓库实现
type orderRepositoryImpl struct {
	db *gorm.DB
}

// NewOrderRepository 创建订单仓库实例
func NewOrderRepository(db *gorm.DB) OrderRepository {
	return &orderRepositoryImpl{db: db}
}

// Create 创建订单
func (r *orderRepositoryImpl) Create(order *model.Order) error {
	return r.db.Create(order).Error
}

// FindByID 根据ID查询订单
func (r *orderRepositoryImpl) FindByID(id uint) (*model.Order, error) {
	var order model.Order
	err := r.db.First(&order, id).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

// FindByOrderNo 根据订单号查询订单
func (r *orderRepositoryImpl) FindByOrderNo(orderNo string) (*model.Order, error) {
	var order model.Order
	err := r.db.Where("order_no = ?", orderNo).First(&order).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

// FindByRelatedID 根据关联ID查询订单
func (r *orderRepositoryImpl) FindByRelatedID(relatedID string) (*model.Order, error) {
	var order model.Order
	err := r.db.Where("related_id = ?", relatedID).First(&order).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

// FindByPatientID 根据患者ID查询订单列表
func (r *orderRepositoryImpl) FindByPatientID(patientID uint, page, pageSize int) ([]*model.Order, int64, error) {
	var orders []*model.Order
	var total int64
	
	offset := (page - 1) * pageSize
	
	query := r.db.Model(&model.Order{}).Where("patient_id = ?", patientID)
	
	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	
	// 获取分页数据
	err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&orders).Error
	if err != nil {
		return nil, 0, err
	}
	
	return orders, total, nil
}

// FindByOrderType 根据订单类型查询订单列表
func (r *orderRepositoryImpl) FindByOrderType(orderType int, page, pageSize int) ([]*model.Order, int64, error) {
	var orders []*model.Order
	var total int64
	
	offset := (page - 1) * pageSize
	
	query := r.db.Model(&model.Order{}).Where("order_type = ?", orderType)
	
	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	
	// 获取分页数据
	err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&orders).Error
	if err != nil {
		return nil, 0, err
	}
	
	return orders, total, nil
}

// FindByStatus 根据状态查询订单列表
func (r *orderRepositoryImpl) FindByStatus(status int, page, pageSize int) ([]*model.Order, int64, error) {
	var orders []*model.Order
	var total int64
	
	offset := (page - 1) * pageSize
	
	query := r.db.Model(&model.Order{}).Where("status = ?", status)
	
	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	
	// 获取分页数据
	err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&orders).Error
	if err != nil {
		return nil, 0, err
	}
	
	return orders, total, nil
}

// UpdateStatus 更新订单状态
func (r *orderRepositoryImpl) UpdateStatus(orderNo string, status int, paymentID string) error {
	updates := map[string]interface{}{
		"status":     status,
		"status_name": model.GetOrderStatusName(status),
		"updated_at": time.Now(),
	}
	
	if paymentID != "" {
		updates["payment_id"] = paymentID
	}
	
	return r.db.Model(&model.Order{}).Where("order_no = ?", orderNo).Updates(updates).Error
}

// Update 更新订单
func (r *orderRepositoryImpl) Update(order *model.Order) error {
	return r.db.Save(order).Error
}

// Delete 删除订单
func (r *orderRepositoryImpl) Delete(id uint) error {
	return r.db.Delete(&model.Order{}, id).Error
}

// List 获取订单列表（支持多条件查询）
func (r *orderRepositoryImpl) List(req *model.OrderQueryRequest) ([]*model.Order, int64, error) {
	var orders []*model.Order
	var total int64
	
	offset := (req.Page - 1) * req.PageSize
	
	query := r.db.Model(&model.Order{})
	
	// 添加查询条件
	if req.PatientID != 0 {
		query = query.Where("patient_id = ?", req.PatientID)
	}
	
	if req.OrderType != 0 {
		query = query.Where("order_type = ?", req.OrderType)
	}
	
	if req.Status != 0 {
		query = query.Where("status = ?", req.Status)
	}
	
	if req.OrderNo != "" {
		query = query.Where("order_no LIKE ?", "%"+req.OrderNo+"%")
	}
	
	if req.RelatedID != "" {
		query = query.Where("related_id = ?", req.RelatedID)
	}
	
	if req.StartDate != "" {
		startDate, err := time.Parse("2006-01-02", req.StartDate)
		if err == nil {
			query = query.Where("created_at >= ?", startDate)
		}
	}
	
	if req.EndDate != "" {
		endDate, err := time.Parse("2006-01-02", req.EndDate)
		if err == nil {
			// 设置为当天结束时间
			endDate = endDate.Add(24*time.Hour - time.Second)
			query = query.Where("created_at <= ?", endDate)
		}
	}
	
	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	
	// 获取分页数据
	err := query.Order("created_at DESC").Offset(offset).Limit(req.PageSize).Find(&orders).Error
	if err != nil {
		return nil, 0, err
	}
	
	return orders, total, nil
}
