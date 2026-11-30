package service

import (
	"order-service/internal/model"
)

// OrderService 订单服务接口
type OrderService interface {
	// CreateOrder 创建订单
	CreateOrder(req *model.OrderRequest) (*model.OrderResponse, error)
	
	// GetOrderByID 根据ID获取订单
	GetOrderByID(id uint) (*model.OrderResponse, error)
	
	// GetOrderByOrderNo 根据订单号获取订单
	GetOrderByOrderNo(orderNo string) (*model.OrderResponse, error)
	
	// GetOrderByRelatedID 根据关联ID获取订单
	GetOrderByRelatedID(relatedID string) (*model.OrderResponse, error)
	
	// UpdateOrderStatus 更新订单状态
	UpdateOrderStatus(req *model.OrderStatusUpdateRequest) error
	
	// CancelOrder 取消订单
	CancelOrder(orderNo string) error
	
	// GetOrdersByPatientID 根据患者ID获取订单列表
	GetOrdersByPatientID(patientID uint, page, pageSize int) ([]*model.OrderResponse, int64, error)
	
	// GetOrdersByOrderType 根据订单类型获取订单列表
	GetOrdersByOrderType(orderType int, page, pageSize int) ([]*model.OrderResponse, int64, error)
	
	// GetOrdersByStatus 根据状态获取订单列表
	GetOrdersByStatus(status int, page, pageSize int) ([]*model.OrderResponse, int64, error)
	
	// ListOrders 获取订单列表（支持多条件查询）
	ListOrders(req *model.OrderQueryRequest) ([]*model.OrderResponse, int64, error)
}
