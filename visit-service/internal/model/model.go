package model

import (
	"time"

	"gorm.io/gorm"
)

// 就诊状态常量
const (
	VisitStatusRegistered = 1 // 已挂号
	VisitStatusInProgress = 2 // 就诊中
	VisitStatusCompleted  = 3 // 已完成
	VisitStatusCancelled  = 4 // 已取消
)

// Visit 就诊模型
type Visit struct {
	ID             uint           `gorm:"primaryKey" json:"id"`
	VisitNo        string         `gorm:"uniqueIndex;size:64;not null" json:"visitNo"`
	PatientID      uint           `gorm:"not null;index" json:"patientId"`
	PatientName    string         `gorm:"size:100;not null" json:"patientName"`
	DoctorID       uint           `gorm:"not null;index" json:"doctorId"`
	DoctorName     string         `gorm:"size:100;not null" json:"doctorName"`
	DepartmentID   uint           `gorm:"not null;index" json:"departmentId"`
	DepartmentName string         `gorm:"size:100;not null" json:"departmentName"`
	VisitDate      time.Time      `gorm:"not null;index" json:"visitDate"`
	VisitTime      string         `gorm:"size:20;not null" json:"visitTime"`
	Status         int            `gorm:"not null;index" json:"status"`
	StatusName     string         `gorm:"size:50" json:"statusName"`
	Description    string         `gorm:"size:500" json:"description"`
	Diagnosis      string         `gorm:"size:1000" json:"diagnosis"`
	Treatment      string         `gorm:"size:1000" json:"treatment"`
	Remark         string         `gorm:"size:1000" json:"remark"`
	OrderID        string         `gorm:"size:64;index" json:"orderId"`
	PaymentID      string         `gorm:"size:64;index" json:"paymentId"`
	CreatedAt      time.Time      `json:"createdAt"`
	UpdatedAt      time.Time      `json:"updatedAt"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`
}

// VisitRequest 创建就诊请求
type VisitRequest struct {
	PatientID    uint      `json:"patientId" binding:"required"`
	PatientName  string    `json:"patientName" binding:"required"`
	DoctorID     uint      `json:"doctorId" binding:"required"`
	DepartmentID uint      `json:"departmentId" binding:"required"`
	VisitDate    time.Time `json:"visitDate" binding:"required"`
	VisitTime    string    `json:"visitTime" binding:"required"`
	Description  string    `json:"description"`
}

// VisitResponse 就诊响应
type VisitResponse struct {
	ID             uint      `json:"id"`
	VisitNo        string    `json:"visitNo"`
	PatientID      uint      `json:"patientId"`
	PatientName    string    `json:"patientName"`
	DoctorID       uint      `json:"doctorId"`
	DoctorName     string    `json:"doctorName"`
	DepartmentID   uint      `json:"departmentId"`
	DepartmentName string    `json:"departmentName"`
	VisitDate      time.Time `json:"visitDate"`
	VisitTime      string    `json:"visitTime"`
	Status         int       `json:"status"`
	StatusName     string    `json:"statusName"`
	Description    string    `json:"description"`
	Diagnosis      string    `json:"diagnosis"`
	Treatment      string    `json:"treatment"`
	Remark         string    `json:"remark"`
	OrderID        string    `json:"orderId"`
	PaymentID      string    `json:"paymentId"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

// VisitStatusUpdateRequest 就诊状态更新请求
type VisitStatusUpdateRequest struct {
	VisitNo   string `json:"visitNo" binding:"required"`
	Status    int    `json:"status" binding:"required"`
	Diagnosis string `json:"diagnosis"`
	Treatment string `json:"treatment"`
	Remark    string `json:"remark"`
	OrderID   string `json:"orderId"`
	PaymentID string `json:"paymentId"`
}

// VisitQueryRequest 就诊查询请求
type VisitQueryRequest struct {
	PatientID    uint   `form:"patientId"`
	DoctorID     uint   `form:"doctorId"`
	DepartmentID uint   `form:"departmentId"`
	Status       int    `form:"status"`
	VisitNo      string `form:"visitNo"`
	// Keyword 按就诊号或患者姓名模糊搜索
	Keyword   string `form:"keyword"`
	StartDate string `form:"startDate"`
	EndDate   string `form:"endDate"`
	Page      int    `form:"page,default=1"`
	PageSize  int    `form:"pageSize,default=10"`
}

// DoctorInfo 医生信息
type DoctorInfo struct {
	ID         uint   `json:"id"`
	Name       string `json:"name"`
	Title      string `json:"title"`
	Department string `json:"department"`
	Status     int    `json:"status"`
}

// VisitStats 就诊统计
type VisitStats struct {
	TodayCount     int64   `json:"todayCount"`
	YesterdayCount int64   `json:"yesterdayCount"`
	GrowthRate     float64 `json:"growthRate"`
}

// GetVisitStatusName 获取就诊状态名称
func GetVisitStatusName(status int) string {
	switch status {
	case VisitStatusRegistered:
		return "已挂号"
	case VisitStatusInProgress:
		return "就诊中"
	case VisitStatusCompleted:
		return "已完成"
	case VisitStatusCancelled:
		return "已取消"
	default:
		return "未知"
	}
}
