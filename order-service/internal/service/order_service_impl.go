package service

import (
	"errors"
	"fmt"
	"order-service/internal/model"
	"order-service/internal/repository"
	"time"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

// orderServiceImpl 订单服务实现
type orderServiceImpl struct {
	orderRepo repository.OrderRepository
	logger    *logrus.Logger
}

// NewOrderService 创建订单服务实例
func NewOrderService(orderRepo repository.OrderRepository, logger *logrus.Logger) OrderService {
	return &orderServiceImpl{
		orderRepo: orderRepo,
		logger:    logger,
	}
}

// CreateOrder 创建订单
func (s *orderServiceImpl) CreateOrder(req *model.OrderRequest) (*model.OrderResponse, error) {
	// 生成订单号
	orderNo := s.generateOrderNo()
	
	// 创建订单对象
	order := &model.Order{
		OrderNo:        orderNo,
		PatientID:      req.PatientID,
		PatientName:    req.PatientName,
		OrderType:      req.OrderType,
		OrderTypeName:  model.GetOrderTypeName(req.OrderType),
		Amount:         req.Amount,
		Status:         model.OrderStatusPending,
		StatusName:     model.GetOrderStatusName(model.OrderStatusPending),
		RelatedID:      req.RelatedID,
		Description:    req.Description,
	}
	
	// 保存订单
	if err := s.orderRepo.Create(order); err != nil {
		s.logger.Errorf("Failed to create order: %v", err)
		return nil, fmt.Errorf("failed to create order: %w", err)
	}
	
	return s.convertToResponse(order), nil
}

// GetOrderByID 根据ID获取订单
func (s *orderServiceImpl) GetOrderByID(id uint) (*model.OrderResponse, error) {
	order, err := s.orderRepo.FindByID(id)
	if err != nil {
		s.logger.Errorf("Failed to find order by ID: %v", err)
		return nil, fmt.Errorf("order not found: %w", err)
	}
	
	return s.convertToResponse(order), nil
}

// GetOrderByOrderNo 根据订单号获取订单
func (s *orderServiceImpl) GetOrderByOrderNo(orderNo string) (*model.OrderResponse, error) {
	order, err := s.orderRepo.FindByOrderNo(orderNo)
	if err != nil {
		s.logger.Errorf("Failed to find order by orderNo: %v", err)
		return nil, fmt.Errorf("order not found: %w", err)
	}
	
	return s.convertToResponse(order), nil
}

// GetOrderByRelatedID 根据关联ID获取订单
func (s *orderServiceImpl) GetOrderByRelatedID(relatedID string) (*model.OrderResponse, error) {
	order, err := s.orderRepo.FindByRelatedID(relatedID)
	if err != nil {
		s.logger.Errorf("Failed to find order by relatedID: %v", err)
		return nil, fmt.Errorf("order not found: %w", err)
	}
	
	return s.convertToResponse(order), nil
}

// UpdateOrderStatus 更新订单状态
func (s *orderServiceImpl) UpdateOrderStatus(req *model.OrderStatusUpdateRequest) error {
	// 查询订单是否存在
	order, err := s.orderRepo.FindByOrderNo(req.OrderNo)
	if err != nil {
		s.logger.Errorf("Failed to find order: %v", err)
		return fmt.Errorf("order not found: %w", err)
	}
	
	// 检查状态转换是否合法
	if !s.isValidStatusTransition(order.Status, req.Status) {
		return errors.New("invalid status transition")
	}
	
	// 更新订单状态
	if err := s.orderRepo.UpdateStatus(req.OrderNo, req.Status, req.PaymentID); err != nil {
		s.logger.Errorf("Failed to update order status: %v", err)
		return fmt.Errorf("failed to update order status: %w", err)
	}
	
	s.logger.Infof("Order status updated: orderNo=%s, status=%d", req.OrderNo, req.Status)
	return nil
}

// CancelOrder 取消订单
func (s *orderServiceImpl) CancelOrder(orderNo string) error {
	// 查询订单是否存在
	order, err := s.orderRepo.FindByOrderNo(orderNo)
	if err != nil {
		s.logger.Errorf("Failed to find order: %v", err)
		return fmt.Errorf("order not found: %w", err)
	}
	
	// 只有未支付的订单可以取消
	if order.Status != model.OrderStatusPending {
		return errors.New("only pending orders can be cancelled")
	}
	
	// 更新订单状态为已取消
	if err := s.orderRepo.UpdateStatus(orderNo, model.OrderStatusCancelled, ""); err != nil {
		s.logger.Errorf("Failed to cancel order: %v", err)
		return fmt.Errorf("failed to cancel order: %w", err)
	}
	
	s.logger.Infof("Order cancelled: orderNo=%s", orderNo)
	return nil
}

// GetOrdersByPatientID 根据患者ID获取订单列表
func (s *orderServiceImpl) GetOrdersByPatientID(patientID uint, page, pageSize int) ([]*model.OrderResponse, int64, error) {
	orders, total, err := s.orderRepo.FindByPatientID(patientID, page, pageSize)
	if err != nil {
		s.logger.Errorf("Failed to find orders by patientID: %v", err)
		return nil, 0, fmt.Errorf("failed to find orders: %w", err)
	}
	
	return s.convertToResponseList(orders), total, nil
}

// GetOrdersByOrderType 根据订单类型获取订单列表
func (s *orderServiceImpl) GetOrdersByOrderType(orderType int, page, pageSize int) ([]*model.OrderResponse, int64, error) {
	orders, total, err := s.orderRepo.FindByOrderType(orderType, page, pageSize)
	if err != nil {
		s.logger.Errorf("Failed to find orders by orderType: %v", err)
		return nil, 0, fmt.Errorf("failed to find orders: %w", err)
	}
	
	return s.convertToResponseList(orders), total, nil
}

// GetOrdersByStatus 根据状态获取订单列表
func (s *orderServiceImpl) GetOrdersByStatus(status int, page, pageSize int) ([]*model.OrderResponse, int64, error) {
	orders, total, err := s.orderRepo.FindByStatus(status, page, pageSize)
	if err != nil {
		s.logger.Errorf("Failed to find orders by status: %v", err)
		return nil, 0, fmt.Errorf("failed to find orders: %w", err)
	}
	
	return s.convertToResponseList(orders), total, nil
}

// ListOrders 获取订单列表（支持多条件查询）
func (s *orderServiceImpl) ListOrders(req *model.OrderQueryRequest) ([]*model.OrderResponse, int64, error) {
	orders, total, err := s.orderRepo.List(req)
	if err != nil {
		s.logger.Errorf("Failed to list orders: %v", err)
		return nil, 0, fmt.Errorf("failed to list orders: %w", err)
	}
	
	return s.convertToResponseList(orders), total, nil
}

// 生成订单号
func (s *orderServiceImpl) generateOrderNo() string {
	// 使用时间戳+随机数生成订单号
	timestamp := time.Now().Format("20060102150405")
	random := uuid.New().String()[:6]
	return fmt.Sprintf("%s%s", timestamp, random)
}

// 检查状态转换是否合法
func (s *orderServiceImpl) isValidStatusTransition(currentStatus, newStatus int) bool {
	// 定义合法的状态转换规则
	switch currentStatus {
	case model.OrderStatusPending:
		return newStatus == model.OrderStatusPaid || newStatus == model.OrderStatusCancelled
	case model.OrderStatusPaid:
		return false // 已支付订单不能再转换状态
	case model.OrderStatusCancelled:
		return false // 已取消订单不能再转换状态
	default:
		return false
	}
}

// 转换为响应对象
func (s *orderServiceImpl) convertToResponse(order *model.Order) *model.OrderResponse {
	return &model.OrderResponse{
		ID:            order.ID,
		OrderNo:       order.OrderNo,
		PatientID:     order.PatientID,
		PatientName:   order.PatientName,
		OrderType:     order.OrderType,
		OrderTypeName: order.OrderTypeName,
		Amount:        order.Amount,
		Status:        order.Status,
		StatusName:    order.StatusName,
		PaymentID:     order.PaymentID,
		RelatedID:     order.RelatedID,
		Description:   order.Description,
		Remark:        order.Remark,
		CreatedAt:     order.CreatedAt,
		UpdatedAt:     order.UpdatedAt,
	}
}

// 转换为响应对象列表
func (s *orderServiceImpl) convertToResponseList(orders []*model.Order) []*model.OrderResponse {
	responses := make([]*model.OrderResponse, len(orders))
	for i, order := range orders {
		responses[i] = s.convertToResponse(order)
	}
	return responses
}
