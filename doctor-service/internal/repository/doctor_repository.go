package repository

import (
	"doctor-service/internal/model"
	"time"
)

type DoctorRepository interface {
	Create(doctor *model.Doctor) error
	FindByID(id uint) (*model.Doctor, error)
	FindAll(page, pageSize int) ([]*model.Doctor, int64, error)
	Update(doctor *model.Doctor) error
	Delete(id uint) error
	FindByDepartment(department string) ([]*model.Doctor, error)
	// Count 统计医生总数
	Count() (int64, error)
	// CountCreatedBetween 统计创建时间在 [start, end) 区间内的医生数
	CountCreatedBetween(start, end time.Time) (int64, error)
}

type ScheduleRepository interface {
	Create(schedule *model.Schedule) error
	FindByID(id uint) (*model.Schedule, error)
	FindAll(page, pageSize int) ([]*model.Schedule, int64, error)
	FindByDoctorID(doctorID uint) ([]*model.Schedule, error)
	FindByDate(date string) ([]*model.Schedule, error)
	FindByDoctorAndDate(doctorID uint, date string) ([]*model.Schedule, error)
	Update(schedule *model.Schedule) error
	Delete(id uint) error
}