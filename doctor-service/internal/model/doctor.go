package model

import (
	"time"

	"gorm.io/gorm"
)

type Doctor struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deletedAt,omitempty"`
	Name      string         `gorm:"type:varchar(50);not null" json:"name"`
	Department string        `gorm:"type:varchar(100);not null" json:"department"`
	Title     string         `gorm:"type:varchar(50);not null" json:"title"`
	Phone     string         `gorm:"type:varchar(20)" json:"phone"`
	Email     string         `gorm:"type:varchar(100)" json:"email"`
	Avatar    string         `gorm:"type:varchar(255)" json:"avatar"`
	Status    int            `gorm:"type:tinyint;default:1;comment:0-禁用,1-正常" json:"status"`
	Schedules []Schedule     `gorm:"foreignKey:DoctorID" json:"schedules,omitempty"`
}

type Schedule struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deletedAt,omitempty"`
	DoctorID  uint           `gorm:"not null;index" json:"doctorId"`
	Date      time.Time      `gorm:"not null;index" json:"date"`
	StartTime time.Time      `gorm:"not null" json:"startTime"`
	EndTime   time.Time      `gorm:"not null" json:"endTime"`
	Status    int            `gorm:"type:tinyint;default:1;comment:0-不可约,1-可约" json:"status"`
	Available int            `gorm:"default:10;comment:可预约数量" json:"available"`
	Doctor    Doctor         `gorm:"foreignKey:DoctorID" json:"doctor,omitempty"`
}

type CreateDoctorRequest struct {
	Name       string `json:"name" binding:"required"`
	Department string `json:"department" binding:"required"`
	Title      string `json:"title" binding:"required"`
	Phone      string `json:"phone"`
	Email      string `json:"email" binding:"omitempty,email"`
	Avatar     string `json:"avatar"`
}

type UpdateDoctorRequest struct {
	Name       string `json:"name"`
	Department string `json:"department"`
	Title      string `json:"title"`
	Phone      string `json:"phone"`
	Email      string `json:"email" binding:"omitempty,email"`
	Avatar     string `json:"avatar"`
	Status     int    `json:"status"`
}

// DoctorStats 医生统计
type DoctorStats struct {
	Total        int64 `json:"total"`
	NewThisMonth int64 `json:"newThisMonth"`
}

// DoctorResponse 医生响应信息
type DoctorResponse struct {
	ID         uint      `json:"id"`
	Name       string    `json:"name"`
	Department string    `json:"department"`
	Title      string    `json:"title"`
	Phone      string    `json:"phone"`
	Email      string    `json:"email"`
	Avatar     string    `json:"avatar"`
	Status     int       `json:"status"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

type CreateScheduleRequest struct {
	DoctorID  uint      `json:"doctorId" binding:"required"`
	Date      string    `json:"date" binding:"required"`
	StartTime string    `json:"startTime" binding:"required"`
	EndTime   string    `json:"endTime" binding:"required"`
	Status    int       `json:"status"`
	Available int       `json:"available"`
}

type UpdateScheduleRequest struct {
	Status    int `json:"status"`
	Available int `json:"available"`
}

type ScheduleResponse struct {
	ID        uint      `json:"id"`
	DoctorID  uint      `json:"doctorId"`
	Date      string    `json:"date"`
	StartTime string    `json:"startTime"`
	EndTime   string    `json:"endTime"`
	Status    int       `json:"status"`
	Available int       `json:"available"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
	Doctor    DoctorResponse `json:"doctor,omitempty"`
}

type DoctorScheduleResponse struct {
	Doctor    DoctorResponse     `json:"doctor"`
	Schedules []ScheduleResponse `json:"schedules"`
}