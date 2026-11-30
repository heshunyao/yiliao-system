package client

import (
	"payment-service/internal/model"
)

// AlipayClient 支付宝客户端接口
type AlipayClient interface {
	// CreatePayment 创建支付宝支付
	CreatePayment(orderID string, amount float64, subject string, body string) (string, error)
	
	// VerifyNotify 验证支付宝回调通知
	VerifyNotify(notifyReq *model.AlipayNotifyRequest) (bool, error)
	
	// VerifyReturn 验证支付宝同步返回
	VerifyReturn(returnReq *model.AlipayReturnRequest) (bool, error)
	
	// QueryPayment 查询支付状态
	QueryPayment(orderID string) (string, error)
	
	// CancelPayment 取消支付
	CancelPayment(orderID string) (bool, error)
	
	// RefundPayment 退款
	RefundPayment(orderID string, refundAmount float64, refundReason string) (bool, error)
}
