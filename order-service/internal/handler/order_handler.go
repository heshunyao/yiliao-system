package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"order-service/internal/model"
	"order-service/internal/service"

	response "yiliao_system/pkg/response"
)

// OrderHandler 订单处理器
type OrderHandler struct {
	orderService service.OrderService
	logger       *logrus.Logger
}

// NewOrderHandler 创建订单处理器实例
func NewOrderHandler(orderService service.OrderService, logger *logrus.Logger) *OrderHandler {
	return &OrderHandler{
		orderService: orderService,
		logger:       logger,
	}
}

// CreateOrder 创建订单
func (h *OrderHandler) CreateOrder(c *gin.Context) {
	var req model.OrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数无效: "+err.Error())
		return
	}

	order, err := h.orderService.CreateOrder(&req)
	if err != nil {
		h.logger.WithError(err).Error("failed to create order")
		response.BadRequest(c, err.Error())
		return
	}

	response.Created(c, order)
}

// GetOrderByID 根据ID获取订单
func (h *OrderHandler) GetOrderByID(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}

	order, err := h.orderService.GetOrderByID(id)
	if err != nil {
		response.NotFound(c, "订单不存在")
		return
	}

	response.OK(c, order)
}

// GetOrderByOrderNo 根据订单号获取订单
func (h *OrderHandler) GetOrderByOrderNo(c *gin.Context) {
	orderNo := c.Query("orderNo")
	if orderNo == "" {
		response.BadRequest(c, "订单号不能为空")
		return
	}

	order, err := h.orderService.GetOrderByOrderNo(orderNo)
	if err != nil {
		response.NotFound(c, "订单不存在")
		return
	}

	response.OK(c, order)
}

// UpdateOrderStatus 更新订单状态
func (h *OrderHandler) UpdateOrderStatus(c *gin.Context) {
	var req model.OrderStatusUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数无效: "+err.Error())
		return
	}

	if err := h.orderService.UpdateOrderStatus(&req); err != nil {
		h.logger.WithError(err).Error("failed to update order status")
		response.BadRequest(c, err.Error())
		return
	}

	response.OK(c, nil)
}

// CancelOrder 取消订单
func (h *OrderHandler) CancelOrder(c *gin.Context) {
	orderNo := c.Query("orderNo")
	if orderNo == "" {
		response.BadRequest(c, "订单号不能为空")
		return
	}

	if err := h.orderService.CancelOrder(orderNo); err != nil {
		h.logger.WithError(err).Error("failed to cancel order")
		response.BadRequest(c, err.Error())
		return
	}

	response.OK(c, nil)
}

// GetOrdersByPatientID 根据患者ID获取订单列表
func (h *OrderHandler) GetOrdersByPatientID(c *gin.Context) {
	patientID, ok := pathID(c, "patientId")
	if !ok {
		return
	}

	page, pageSize := pagination(c)
	orders, total, err := h.orderService.GetOrdersByPatientID(patientID, page, pageSize)
	if err != nil {
		h.logger.WithError(err).Error("failed to get orders")
		response.ServerError(c, "获取订单列表失败")
		return
	}

	response.Page(c, orders, total, page, pageSize)
}

// GetOrdersByOrderType 根据订单类型获取订单列表
func (h *OrderHandler) GetOrdersByOrderType(c *gin.Context) {
	orderType, err := strconv.Atoi(c.Param("type"))
	if err != nil {
		response.BadRequest(c, "订单类型格式无效")
		return
	}

	page, pageSize := pagination(c)
	orders, total, err := h.orderService.GetOrdersByOrderType(orderType, page, pageSize)
	if err != nil {
		h.logger.WithError(err).Error("failed to get orders")
		response.ServerError(c, "获取订单列表失败")
		return
	}

	response.Page(c, orders, total, page, pageSize)
}

// GetOrdersByStatus 根据状态获取订单列表
func (h *OrderHandler) GetOrdersByStatus(c *gin.Context) {
	status, err := strconv.Atoi(c.Param("status"))
	if err != nil {
		response.BadRequest(c, "订单状态格式无效")
		return
	}

	page, pageSize := pagination(c)
	orders, total, err := h.orderService.GetOrdersByStatus(status, page, pageSize)
	if err != nil {
		h.logger.WithError(err).Error("failed to get orders")
		response.ServerError(c, "获取订单列表失败")
		return
	}

	response.Page(c, orders, total, page, pageSize)
}

// ListOrders 获取订单列表（支持多条件查询）
func (h *OrderHandler) ListOrders(c *gin.Context) {
	var req model.OrderQueryRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, "查询参数无效: "+err.Error())
		return
	}

	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 || req.PageSize > 100 {
		req.PageSize = 10
	}

	orders, total, err := h.orderService.ListOrders(&req)
	if err != nil {
		h.logger.WithError(err).Error("failed to list orders")
		response.ServerError(c, "获取订单列表失败")
		return
	}

	response.Page(c, orders, total, req.Page, req.PageSize)
}

// pathID 解析路径参数
func pathID(c *gin.Context, name string) (uint, bool) {
	id, err := strconv.ParseUint(c.Param(name), 10, 32)
	if err != nil {
		response.BadRequest(c, "ID格式无效")
		return 0, false
	}
	return uint(id), true
}

// pagination 解析分页参数
func pagination(c *gin.Context) (int, int) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	return page, pageSize
}
