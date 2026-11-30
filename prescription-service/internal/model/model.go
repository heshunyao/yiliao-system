package model

import (
	"time"
)

// Drug 药品信息模型
type Drug struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Name         string    `gorm:"size:100;not null" json:"name"`
	Code         string    `gorm:"size:50;uniqueIndex;not null" json:"code"`
	Spec         string    `gorm:"size:100" json:"spec"`
	Unit         string    `gorm:"size:20;not null" json:"unit"`
	Price        float64   `gorm:"type:decimal(10,2);not null" json:"price"`
	Manufacturer string    `gorm:"size:100" json:"manufacturer"`
	Type         string    `gorm:"size:50" json:"type"`
	Status       int       `gorm:"default:1" json:"status"` // 1: 正常, 0: 停用
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

// DrugStock 药品库存模型
type DrugStock struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	DrugID    uint      `gorm:"index;not null" json:"drugId"`
	Drug      Drug      `gorm:"foreignKey:DrugID" json:"drug"`
	Quantity  int        `gorm:"not null;default:0" json:"quantity"`
	MinStock  int        `gorm:"default:10" json:"minStock"`
	LastStock *time.Time `gorm:"default:null" json:"lastStock"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// Prescription 处方模型
type Prescription struct {
	ID                uint               `gorm:"primaryKey" json:"id"`
	PatientID         uint               `gorm:"index;not null" json:"patientId"`
	DoctorID          uint               `gorm:"index;not null" json:"doctorId"`
	VisitID           uint               `gorm:"index" json:"visitId"` // 关联就诊记录
	Diagnosis         string             `gorm:"size:500" json:"diagnosis"`
	TotalAmount       float64            `gorm:"type:decimal(10,2)" json:"totalAmount"`
	Status            int                `gorm:"default:1" json:"status"` // 1: 有效, 0: 无效
	PrescriptionItems []PrescriptionItem `gorm:"foreignKey:PrescriptionID" json:"items"`
	CreatedAt         time.Time          `json:"createdAt"`
	UpdatedAt         time.Time          `json:"updatedAt"`
}

// PrescriptionItem 处方药品项模型
type PrescriptionItem struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	PrescriptionID uint      `gorm:"index;not null" json:"prescriptionId"`
	DrugID         uint      `gorm:"index;not null" json:"drugId"`
	Drug           Drug      `gorm:"foreignKey:DrugID" json:"drug"`
	Quantity       int       `gorm:"not null" json:"quantity"`
	UnitPrice      float64   `gorm:"type:decimal(10,2)" json:"unitPrice"`
	TotalPrice     float64   `gorm:"type:decimal(10,2)" json:"totalPrice"`
	Usage          string    `gorm:"size:200" json:"usage"` // 用法用量
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

// CreateDrugRequest 创建药品请求
type CreateDrugRequest struct {
	Name         string  `json:"name" binding:"required"`
	Code         string  `json:"code" binding:"required"`
	Spec         string  `json:"spec"`
	Unit         string  `json:"unit" binding:"required"`
	Price        float64 `json:"price" binding:"required"`
	Manufacturer string  `json:"manufacturer"`
	Type         string  `json:"type"`
}

// UpdateDrugRequest 更新药品请求
type UpdateDrugRequest struct {
	Name         string  `json:"name"`
	Spec         string  `json:"spec"`
	Unit         string  `json:"unit"`
	Price        float64 `json:"price"`
	Manufacturer string  `json:"manufacturer"`
	Type         string  `json:"type"`
	Status       *int    `json:"status" binding:"omitempty,oneof=0 1"`
}

// DrugResponse 药品响应
type DrugResponse struct {
	ID           uint      `json:"id"`
	Name         string    `json:"name"`
	Code         string    `json:"code"`
	Spec         string    `json:"spec"`
	Unit         string    `json:"unit"`
	Price        float64   `json:"price"`
	Manufacturer string    `json:"manufacturer"`
	Type         string    `json:"type"`
	Status       int       `json:"status"`
	Stock        int       `json:"stock"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

// CreatePrescriptionRequest 创建处方请求
type CreatePrescriptionRequest struct {
	PatientID uint                      `json:"patientId" binding:"required"`
	DoctorID  uint                      `json:"doctorId" binding:"required"`
	VisitID   uint                      `json:"visitId"`
	Diagnosis string                    `json:"diagnosis"`
	Items     []PrescriptionItemRequest `json:"items" binding:"required,min=1,dive"`
}

// PrescriptionItemRequest 处方药品项请求
type PrescriptionItemRequest struct {
	DrugID   uint   `json:"drugId" binding:"required"`
	Quantity int    `json:"quantity" binding:"required,min=1"`
	Usage    string `json:"usage"`
}

// DoctorResponse 医生响应
type DoctorResponse struct {
	ID             uint   `json:"id"`
	Name           string `json:"name"`
	Gender         string `json:"gender"`
	Title          string `json:"title"`
	DepartmentID   uint   `json:"departmentId"`
	DepartmentName string `json:"departmentName"`
}

// PrescriptionResponse 处方响应
type PrescriptionResponse struct {
	ID          uint                       `json:"id"`
	PatientID   uint                       `json:"patientId"`
	DoctorID    uint                       `json:"doctorId"`
	Doctor      DoctorResponse             `json:"doctor"`
	VisitID     uint                       `json:"visitId"`
	Diagnosis   string                     `json:"diagnosis"`
	TotalAmount float64                    `json:"totalAmount"`
	Status      int                        `json:"status"`
	Items       []PrescriptionItemResponse `json:"items"`
	CreatedAt   time.Time                  `json:"createdAt"`
}

// PrescriptionItemResponse 处方药品项响应
type PrescriptionItemResponse struct {
	ID         uint        `json:"id"`
	DrugID     uint        `json:"drugId"`
	Drug       DrugResponse `json:"drug"`
	Quantity   int         `json:"quantity"`
	UnitPrice  float64     `json:"unitPrice"`
	TotalPrice float64     `json:"totalPrice"`
	Usage      string      `json:"usage"`
}

// StockRequest 库存调整请求
type StockRequest struct {
	DrugID   uint `json:"drugId" binding:"required"`
	Quantity int  `json:"quantity" binding:"required"` // 正数为入库，负数为出库
}
