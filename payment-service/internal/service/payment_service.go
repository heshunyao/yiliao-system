package service

import (
	"payment-service/internal/model"
)

// PaymentService 支付服务接口
type PaymentService interface {
	// CreatePayment 创建支付订单
	CreatePayment(req *model.PaymentRequest) (*model.PaymentResponse, error)

	// GetPaymentByOrderID 根据订单号获取支付信息
	GetPaymentByOrderID(orderID string) (*model.PaymentResponse, error)

	// GetPaymentsByPatientID 根据患者ID获取支付列表
	GetPaymentsByPatientID(patientID uint, page, pageSize int) ([]model.PaymentResponse, int64, error)

	// GetPaymentsByPaymentType 根据支付类型获取支付列表
	GetPaymentsByPaymentType(paymentType int, page, pageSize int) ([]model.PaymentResponse, int64, error)

	// GetPaymentsByStatus 根据状态获取支付列表
	GetPaymentsByStatus(status int, page, pageSize int) ([]model.PaymentResponse, int64, error)

	// ListPayments 获取支付列表
	ListPayments(page, pageSize int) ([]model.PaymentResponse, int64, error)

	// HandleAlipayNotify 处理支付宝回调通知
	HandleAlipayNotify(notifyReq *model.AlipayNotifyRequest) error

	// HandleAlipayReturn 处理支付宝同步返回
	HandleAlipayReturn(returnReq *model.AlipayReturnRequest) (*model.PaymentResponse, error)

	// CancelPayment 取消支付
	CancelPayment(orderID string) error

	// RefundPayment 退款
	RefundPayment(orderID string, refundAmount float64, refundReason string) error

	// MockPay 模拟支付
	MockPay(orderID string) (*model.PaymentResponse, error)

	// GetPaymentStats 获取支付统计（今日/昨日收入及增长率）
	GetPaymentStats() (*model.PaymentStats, error)
}
