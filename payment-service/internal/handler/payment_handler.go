package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"payment-service/internal/model"
	"payment-service/internal/service"

	"yiliao_system/pkg/constants"
	response "yiliao_system/pkg/response"
)

// PaymentHandler 支付处理器
type PaymentHandler struct {
	paymentService service.PaymentService
	logger         *logrus.Logger
}

// NewPaymentHandler 创建支付处理器实例
func NewPaymentHandler(paymentService service.PaymentService, logger *logrus.Logger) *PaymentHandler {
	return &PaymentHandler{
		paymentService: paymentService,
		logger:         logger,
	}
}

// CreatePayment 创建支付订单
func (h *PaymentHandler) CreatePayment(c *gin.Context) {
	var req model.PaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.WithError(err).Error("Invalid request body")
		response.BadRequest(c, "请求参数无效")
		return
	}

	payment, err := h.paymentService.CreatePayment(&req)
	if err != nil {
		h.logger.WithError(err).Error("Failed to create payment")
		response.ServerError(c, "创建支付失败")
		return
	}

	response.Created(c, payment)
}

// GetPaymentByOrderID 根据订单号获取支付信息
func (h *PaymentHandler) GetPaymentByOrderID(c *gin.Context) {
	orderID := c.Query("orderId")
	if orderID == "" {
		response.BadRequest(c, "orderId is required")
		return
	}

	payment, err := h.paymentService.GetPaymentByOrderID(orderID)
	if err != nil {
		h.logger.WithError(err).Error("Failed to get payment")
		response.Fail(c, http.StatusNotFound, constants.PaymentNotFound, "支付记录不存在")
		return
	}

	response.OK(c, payment)
}

// GetPaymentsByPatientID 根据患者ID获取支付列表
func (h *PaymentHandler) GetPaymentsByPatientID(c *gin.Context) {
	patientIDStr := c.Param("patientId")
	patientID, err := strconv.ParseUint(patientIDStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid patient ID")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	payments, total, err := h.paymentService.GetPaymentsByPatientID(uint(patientID), page, pageSize)
	if err != nil {
		h.logger.WithError(err).Error("Failed to get payments")
		response.ServerError(c, "获取支付列表失败")
		return
	}

	response.Page(c, payments, total, page, pageSize)
}

// GetPaymentsByPaymentType 根据支付类型获取支付列表
func (h *PaymentHandler) GetPaymentsByPaymentType(c *gin.Context) {
	paymentTypeStr := c.Param("type")
	paymentType, err := strconv.Atoi(paymentTypeStr)
	if err != nil {
		response.BadRequest(c, "Invalid payment type")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	payments, total, err := h.paymentService.GetPaymentsByPaymentType(paymentType, page, pageSize)
	if err != nil {
		h.logger.WithError(err).Error("Failed to get payments")
		response.ServerError(c, "获取支付列表失败")
		return
	}

	response.Page(c, payments, total, page, pageSize)
}

// GetPaymentsByStatus 根据状态获取支付列表
func (h *PaymentHandler) GetPaymentsByStatus(c *gin.Context) {
	statusStr := c.Param("status")
	status, err := strconv.Atoi(statusStr)
	if err != nil {
		response.BadRequest(c, "Invalid status")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	payments, total, err := h.paymentService.GetPaymentsByStatus(status, page, pageSize)
	if err != nil {
		h.logger.WithError(err).Error("Failed to get payments")
		response.ServerError(c, "获取支付列表失败")
		return
	}

	response.Page(c, payments, total, page, pageSize)
}

// ListPayments 获取支付列表
func (h *PaymentHandler) ListPayments(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	payments, total, err := h.paymentService.ListPayments(page, pageSize)
	if err != nil {
		h.logger.WithError(err).Error("Failed to list payments")
		response.ServerError(c, "获取支付列表失败")
		return
	}

	response.Page(c, payments, total, page, pageSize)
}

// HandleAlipayNotify 处理支付宝回调通知
func (h *PaymentHandler) HandleAlipayNotify(c *gin.Context) {
	var notifyReq model.AlipayNotifyRequest
	if err := c.ShouldBindQuery(&notifyReq); err != nil {
		h.logger.WithError(err).Error("Invalid alipay notify parameters")
		response.BadRequest(c, "请求参数无效")
		return
	}

	if err := h.paymentService.HandleAlipayNotify(&notifyReq); err != nil {
		h.logger.WithError(err).Error("Failed to handle alipay notify")
		c.String(http.StatusOK, "fail")
		return
	}

	c.String(http.StatusOK, "success")
}

// HandleAlipayReturn 处理支付宝同步返回
func (h *PaymentHandler) HandleAlipayReturn(c *gin.Context) {
	var returnReq model.AlipayReturnRequest
	if err := c.ShouldBindQuery(&returnReq); err != nil {
		h.logger.WithError(err).Error("Invalid alipay return parameters")
		response.BadRequest(c, "请求参数无效")
		return
	}

	payment, err := h.paymentService.HandleAlipayReturn(&returnReq)
	if err != nil {
		h.logger.WithError(err).Error("Failed to handle alipay return")
		response.ServerError(c, "处理支付宝返回结果失败")
		return
	}

	response.OK(c, payment)
}

// CancelPayment 取消支付
func (h *PaymentHandler) CancelPayment(c *gin.Context) {
	orderID := c.Query("orderId")
	if orderID == "" {
		response.BadRequest(c, "orderId is required")
		return
	}

	if err := h.paymentService.CancelPayment(orderID); err != nil {
		h.logger.WithError(err).Error("Failed to cancel payment")
		response.ServerError(c, "取消支付失败")
		return
	}

	response.OK(c, nil)
}

// RefundPayment 退款
func (h *PaymentHandler) RefundPayment(c *gin.Context) {
	orderID := c.Query("orderId")
	if orderID == "" {
		response.BadRequest(c, "orderId is required")
		return
	}

	refundAmountStr := c.Query("refundAmount")
	refundAmount, err := strconv.ParseFloat(refundAmountStr, 64)
	if err != nil {
		response.BadRequest(c, "Invalid refund amount")
		return
	}

	refundReason := c.Query("refundReason")
	if refundReason == "" {
		response.BadRequest(c, "refundReason is required")
		return
	}

	if err := h.paymentService.RefundPayment(orderID, refundAmount, refundReason); err != nil {
		h.logger.WithError(err).Error("Failed to refund payment")
		response.ServerError(c, "退款失败")
		return
	}

	response.OK(c, nil)
}

// GetPaymentStats 获取支付统计
func (h *PaymentHandler) GetPaymentStats(c *gin.Context) {
	stats, err := h.paymentService.GetPaymentStats()
	if err != nil {
		h.logger.Error("Failed to get payment stats", logrus.Fields{"error": err})
		response.ServerError(c, "获取支付统计失败")
		return
	}

	response.OK(c, stats)
}

// MockPay 模拟支付回调
func (h *PaymentHandler) MockPay(c *gin.Context) {
	orderID := c.Query("orderId")
	if orderID == "" {
		response.BadRequest(c, "orderId is required")
		return
	}

	payment, err := h.paymentService.MockPay(orderID)
	if err != nil {
		h.logger.WithError(err).Error("Failed to process mock payment")
		response.ServerError(c, "模拟支付失败")
		return
	}

	response.OK(c, payment)
}
