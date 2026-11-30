package repository

import (
	"order-service/internal/model"
)

// OrderRepository 订单仓库接口
type OrderRepository interface {
	// Create 创建订单
	Create(order *model.Order) error
	
	// FindByID 根据ID查询订单
	FindByID(id uint) (*model.Order, error)
	
	// FindByOrderNo 根据订单号查询订单
	FindByOrderNo(orderNo string) (*model.Order, error)
	
	// FindByRelatedID 根据关联ID查询订单
	FindByRelatedID(relatedID string) (*model.Order, error)
	
	// FindByPatientID 根据患者ID查询订单列表
	FindByPatientID(patientID uint, page, pageSize int) ([]*model.Order, int64, error)
	
	// FindByOrderType 根据订单类型查询订单列表
	FindByOrderType(orderType int, page, pageSize int) ([]*model.Order, int64, error)
	
	// FindByStatus 根据状态查询订单列表
	FindByStatus(status int, page, pageSize int) ([]*model.Order, int64, error)
	
	// UpdateStatus 更新订单状态
	UpdateStatus(orderNo string, status int, paymentID string) error
	
	// Update 更新订单
	Update(order *model.Order) error
	
	// Delete 删除订单
	Delete(id uint) error
	
	// List 获取订单列表（支持多条件查询）
	List(req *model.OrderQueryRequest) ([]*model.Order, int64, error)
}
