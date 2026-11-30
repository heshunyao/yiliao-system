package client

// VisitServiceAPI 就诊服务API接口
type VisitServiceAPI interface {
	// UpdatePaymentID 更新就诊记录的支付ID
	UpdatePaymentID(visitID uint, paymentID string) error
}
