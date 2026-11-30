package model

import (
	"time"

	"gorm.io/gorm"
)

// Department 科室实体
type Department struct {
	ID          uint           `gorm:"primarykey" json:"id"`
	CreatedAt   time.Time      `json:"createdAt"`
	UpdatedAt   time.Time      `json:"updatedAt"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
	Name        string         `gorm:"type:varchar(100);not null;unique" json:"name"`
	Code        string         `gorm:"type:varchar(50);not null;unique" json:"code"`
	Description string         `gorm:"type:text" json:"description"`
	Status      int            `gorm:"type:tinyint;default:1;comment:0-禁用,1-正常" json:"status"`
	Order       int            `gorm:"default:0;comment:排序" json:"order"`
}

// CreateDepartmentRequest 创建科室请求
type CreateDepartmentRequest struct {
	Name        string `json:"name" binding:"required"`
	Code        string `json:"code" binding:"required"`
	Description string `json:"description"`
	Order       int    `json:"order"`
}

// UpdateDepartmentRequest 更新科室请求
type UpdateDepartmentRequest struct {
	Name        string `json:"name"`
	Code        string `json:"code"`
	Description string `json:"description"`
	Status      *int   `json:"status" binding:"omitempty,oneof=0 1"`
	Order       int    `json:"order"`
}

// DepartmentResponse 科室响应
type DepartmentResponse struct {
	ID          uint      `json:"id"`
	Name        string    `json:"name"`
	Code        string    `json:"code"`
	Description string    `json:"description"`
	Status      int       `json:"status"`
	Order       int       `json:"order"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// DepartmentWithDoctorsResponse 科室及医生响应
type DepartmentWithDoctorsResponse struct {
	Department DepartmentResponse `json:"department"`
	Doctors    []DoctorInfo       `json:"doctors"`
}

// DoctorInfo 科室下的医生简要信息
type DoctorInfo struct {
	ID     uint   `json:"id"`
	Name   string `json:"name"`
	Title  string `json:"title"`
	Status int    `json:"status"`
}

// DepartmentListResponse 科室列表响应
type DepartmentListResponse struct {
	Departments []DepartmentResponse `json:"departments"`
	Page        int                  `json:"page"`
	PageSize    int                  `json:"pageSize"`
	Total       int64                `json:"total"`
}
