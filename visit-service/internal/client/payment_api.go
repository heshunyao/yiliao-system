package client

// PaymentServiceAPI 支付服务API接口
type PaymentServiceAPI interface {
	// CreatePayment 创建支付订单
	CreatePayment(paymentType string, amount float64, patientID uint, doctorID uint, visitID uint, paymentMethod string, remark string) (string, error)
}
