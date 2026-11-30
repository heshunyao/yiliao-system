package model

import (
	"time"
)

// PaymentType 支付类型常量
const (
	PaymentTypeRegistration = 1 // 挂号支付
	PaymentTypeDrug         = 2 // 药品支付
	
	// 字符串类型的支付类型
	PaymentTypeRegistrationStr = "visit"    // 挂号支付
	PaymentTypeDrugStr         = "drug"     // 药品支付
)

// PaymentStatus 支付状态
const (
	PaymentStatusPending   = 1 // 待支付
	PaymentStatusSuccess   = 2 // 支付成功
	PaymentStatusFailed    = 3 // 支付失败
	PaymentStatusCancelled = 4 // 已取消
)

// Payment 支付记录模型
type Payment struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	OrderID      string    `gorm:"size:50;uniqueIndex;not null" json:"orderId"`
	PaymentType  int       `gorm:"not null" json:"paymentType"`
	Amount       float64   `gorm:"type:decimal(10,2);not null" json:"amount"`
	PatientID    uint      `gorm:"index;not null" json:"patientId"`
	DoctorID     uint      `gorm:"index" json:"doctorId"`
	VisitID      uint      `gorm:"index" json:"visitId"`
	PrescriptionID uint    `gorm:"index" json:"prescriptionId"`
	PaymentMethod string   `gorm:"size:50;not null" json:"paymentMethod"` // alipay, wechat, etc.
	TransactionID string   `gorm:"size:100" json:"transactionId"`
	Status       int       `gorm:"not null;default:1" json:"status"`
	Remark       string    `gorm:"size:200" json:"remark"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

// PaymentRequest 创建支付请求
type PaymentRequest struct {
	PaymentType    string  `json:"paymentType" binding:"required,oneof=visit drug"`
	Amount         float64 `json:"amount" binding:"required,gt=0"`
	PatientID      uint    `json:"patientId" binding:"required"`
	DoctorID       uint    `json:"doctorId"`
	VisitID        uint    `json:"visitId"`
	PrescriptionID uint    `json:"prescriptionId"`
	PaymentMethod  string  `json:"paymentMethod" binding:"required"`
	Remark         string  `json:"remark"`
}

// PaymentResponse 支付响应
type PaymentResponse struct {
	ID           uint      `json:"id"`
	OrderID      string    `json:"orderId"`
	PaymentType  int       `json:"paymentType"`
	Amount       float64   `json:"amount"`
	PatientID    uint      `json:"patientId"`
	DoctorID     uint      `json:"doctorId"`
	VisitID      uint      `json:"visitId"`
	PrescriptionID uint    `json:"prescriptionId"`
	PaymentMethod string   `json:"paymentMethod"`
	TransactionID string   `json:"transactionId"`
	Status       int       `json:"status"`
	StatusText   string    `json:"statusText"`
	PayURL       string    `json:"payUrl,omitempty"`
	Remark       string    `json:"remark"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

// PaymentStats 支付统计
type PaymentStats struct {
	TodayIncome     float64 `json:"todayIncome"`
	YesterdayIncome float64 `json:"yesterdayIncome"`
	GrowthRate      float64 `json:"growthRate"`
}

// AlipayNotifyRequest 支付宝回调通知请求
type AlipayNotifyRequest struct {
	AppID              string `form:"app_id"`
	OutTradeNo         string `form:"out_trade_no"`
	TradeNo            string `form:"trade_no"`
	TradeStatus        string `form:"trade_status"`
	TotalAmount        string `form:"total_amount"`
	ReceiptAmount      string `form:"receipt_amount"`
	BuyerPayAmount     string `form:"buyer_pay_amount"`
	BuyerLogonID       string `form:"buyer_logon_id"`
	NotifyTime         string `form:"notify_time"`
	NotifyType         string `form:"notify_type"`
	NotifyID           string `form:"notify_id"`
	SignType           string `form:"sign_type"`
	Sign               string `form:"sign"`
}

// AlipayReturnRequest 支付宝同步返回请求
type AlipayReturnRequest struct {
	AppID              string `form:"app_id"`
	OutTradeNo         string `form:"out_trade_no"`
	TradeNo            string `form:"trade_no"`
	TradeStatus        string `form:"trade_status"`
	TotalAmount        string `form:"total_amount"`
	ReturnMsg          string `form:"return_msg"`
	ReturnCode         string `form:"return_code"`
	SignType           string `form:"sign_type"`
	Sign               string `form:"sign"`
}

// PaymentQueryRequest 支付查询请求
type PaymentQueryRequest struct {
	OrderID string `form:"orderId" binding:"required"`
}

// PaymentCancelRequest 支付取消请求
type PaymentCancelRequest struct {
	OrderID string `form:"orderId" binding:"required"`
}

// PaymentRefundRequest 支付退款请求
type PaymentRefundRequest struct {
	OrderID     string  `form:"orderId" binding:"required"`
	RefundAmount float64 `form:"refundAmount" binding:"required,gt=0"`
	RefundReason string `form:"refundReason" binding:"required"`
}

// PaymentListRequest 支付列表查询请求
type PaymentListRequest struct {
	PatientID     uint   `form:"patientId"`
	PaymentType   int    `form:"paymentType"`
	Status        int    `form:"status"`
	StartDate     string `form:"startDate"`
	EndDate       string `form:"endDate"`
	Page          int    `form:"page" binding:"min=1"`
	PageSize      int    `form:"pageSize" binding:"min=1,max=100"`
}
