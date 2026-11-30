package model

import (
	"time"

	"gorm.io/gorm"
)

// 订单类型常量
const (
	OrderTypeRegistration = 1 // 挂号单
	OrderTypeDrug         = 2 // 药品单
)

// 订单状态常量
const (
	OrderStatusPending   = 1 // 未支付
	OrderStatusPaid      = 2 // 已支付
	OrderStatusCancelled = 3 // 已取消
)

// Order 订单模型
type Order struct {
	ID            uint           `gorm:"primaryKey" json:"id"`
	OrderNo       string         `gorm:"uniqueIndex;size:64;not null" json:"orderNo"`
	PatientID     uint           `gorm:"not null;index" json:"patientId"`
	PatientName   string         `gorm:"size:100;not null" json:"patientName"`
	OrderType     int            `gorm:"not null;index" json:"orderType"`
	OrderTypeName string         `gorm:"size:50" json:"orderTypeName"`
	Amount        float64        `gorm:"type:decimal(10,2);not null" json:"amount"`
	Status        int            `gorm:"not null;index" json:"status"`
	StatusName    string         `gorm:"size:50" json:"statusName"`
	PaymentID     string         `gorm:"size:64;index" json:"paymentId"`
	RelatedID     string         `gorm:"size:64;index" json:"relatedId"` // 关联的挂号ID或处方ID
	Description   string         `gorm:"size:500" json:"description"`
	Remark        string         `gorm:"size:1000" json:"remark"`
	CreatedAt     time.Time      `json:"createdAt"`
	UpdatedAt     time.Time      `json:"updatedAt"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`
}

// OrderRequest 创建订单请求
type OrderRequest struct {
	PatientID   uint    `json:"patientId" binding:"required"`
	PatientName string  `json:"patientName" binding:"required"`
	OrderType   int     `json:"orderType" binding:"required,oneof=1 2"`
	Amount      float64 `json:"amount" binding:"required,gt=0"`
	RelatedID   string  `json:"relatedId" binding:"required"`
	Description string  `json:"description"`
}

// OrderResponse 订单响应
type OrderResponse struct {
	ID            uint      `json:"id"`
	OrderNo       string    `json:"orderNo"`
	PatientID     uint      `json:"patientId"`
	PatientName   string    `json:"patientName"`
	OrderType     int       `json:"orderType"`
	OrderTypeName string    `json:"orderTypeName"`
	Amount        float64   `json:"amount"`
	Status        int       `json:"status"`
	StatusName    string    `json:"statusName"`
	PaymentID     string    `json:"paymentId"`
	RelatedID     string    `json:"relatedId"`
	Description   string    `json:"description"`
	Remark        string    `json:"remark"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

// OrderStatusUpdateRequest 订单状态更新请求
type OrderStatusUpdateRequest struct {
	OrderNo   string `json:"orderNo" binding:"required"`
	Status    int    `json:"status" binding:"required,oneof=1 2 3"`
	PaymentID string `json:"paymentId"`
}

// OrderQueryRequest 订单查询请求
type OrderQueryRequest struct {
	PatientID uint   `form:"patientId"`
	OrderType int    `form:"orderType"`
	Status    int    `form:"status"`
	OrderNo   string `form:"orderNo"`
	RelatedID string `form:"relatedId"`
	StartDate string `form:"startDate"`
	EndDate   string `form:"endDate"`
	Page      int    `form:"page,default=1"`
	PageSize  int    `form:"pageSize,default=10"`
}

// GetOrderTypeName 获取订单类型名称
func GetOrderTypeName(orderType int) string {
	switch orderType {
	case OrderTypeRegistration:
		return "挂号单"
	case OrderTypeDrug:
		return "药品单"
	default:
		return "未知"
	}
}

// GetOrderStatusName 获取订单状态名称
func GetOrderStatusName(status int) string {
	switch status {
	case OrderStatusPending:
		return "未支付"
	case OrderStatusPaid:
		return "已支付"
	case OrderStatusCancelled:
		return "已取消"
	default:
		return "未知"
	}
}
