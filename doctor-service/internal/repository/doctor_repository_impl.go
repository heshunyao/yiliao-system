package repository

import (
	"doctor-service/internal/model"
	"time"

	"gorm.io/gorm"
)

type doctorRepository struct {
	db *gorm.DB
}

type scheduleRepository struct {
	db *gorm.DB
}

func NewDoctorRepository(db *gorm.DB) DoctorRepository {
	return &doctorRepository{db: db}
}

func NewScheduleRepository(db *gorm.DB) ScheduleRepository {
	return &scheduleRepository{db: db}
}

func (r *doctorRepository) Create(doctor *model.Doctor) error {
	return r.db.Create(doctor).Error
}

func (r *doctorRepository) FindByID(id uint) (*model.Doctor, error) {
	var doctor model.Doctor
	err := r.db.First(&doctor, id).Error
	if err != nil {
		return nil, err
	}
	return &doctor, nil
}

func (r *doctorRepository) FindAll(page, pageSize int) ([]*model.Doctor, int64, error) {
	var doctors []*model.Doctor
	var total int64

	offset := (page - 1) * pageSize

	r.db.Model(&model.Doctor{}).Count(&total)
	err := r.db.Offset(offset).Limit(pageSize).Find(&doctors).Error
	if err != nil {
		return nil, 0, err
	}

	return doctors, total, nil
}

func (r *doctorRepository) Update(doctor *model.Doctor) error {
	return r.db.Save(doctor).Error
}

func (r *doctorRepository) Delete(id uint) error {
	return r.db.Delete(&model.Doctor{}, id).Error
}

func (r *doctorRepository) FindByDepartment(department string) ([]*model.Doctor, error) {
	var doctors []*model.Doctor
	err := r.db.Where("department = ?", department).Find(&doctors).Error
	if err != nil {
		return nil, err
	}
	return doctors, nil
}

// Count 统计医生总数
func (r *doctorRepository) Count() (int64, error) {
	var count int64
	err := r.db.Model(&model.Doctor{}).Count(&count).Error
	return count, err
}

// CountCreatedBetween 统计创建时间在 [start, end) 区间内的医生数
func (r *doctorRepository) CountCreatedBetween(start, end time.Time) (int64, error) {
	var count int64
	err := r.db.Model(&model.Doctor{}).
		Where("created_at >= ? AND created_at < ?", start, end).
		Count(&count).Error
	return count, err
}

func (r *scheduleRepository) Create(schedule *model.Schedule) error {
	return r.db.Create(schedule).Error
}

func (r *scheduleRepository) FindByID(id uint) (*model.Schedule, error) {
	var schedule model.Schedule
	err := r.db.Preload("Doctor").First(&schedule, id).Error
	if err != nil {
		return nil, err
	}
	return &schedule, nil
}

func (r *scheduleRepository) FindAll(page, pageSize int) ([]*model.Schedule, int64, error) {
	var schedules []*model.Schedule
	var total int64

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}
	offset := (page - 1) * pageSize

	r.db.Model(&model.Schedule{}).Count(&total)
	err := r.db.Preload("Doctor").Order("date asc").Offset(offset).Limit(pageSize).Find(&schedules).Error
	if err != nil {
		return nil, 0, err
	}
	return schedules, total, nil
}

func (r *scheduleRepository) FindByDoctorID(doctorID uint) ([]*model.Schedule, error) {
	var schedules []*model.Schedule
	err := r.db.Preload("Doctor").Where("doctor_id = ?", doctorID).Order("date asc").Find(&schedules).Error
	if err != nil {
		return nil, err
	}
	return schedules, nil
}

func (r *scheduleRepository) FindByDate(date string) ([]*model.Schedule, error) {
	targetDate, err := time.Parse("2006-01-02", date)
	if err != nil {
		return nil, err
	}

	var schedules []*model.Schedule
	err = r.db.Preload("Doctor").Where("date = ?", targetDate).Find(&schedules).Error
	if err != nil {
		return nil, err
	}
	return schedules, nil
}

func (r *scheduleRepository) FindByDoctorAndDate(doctorID uint, date string) ([]*model.Schedule, error) {
	targetDate, err := time.Parse("2006-01-02", date)
	if err != nil {
		return nil, err
	}

	var schedules []*model.Schedule
	err = r.db.Preload("Doctor").Where("doctor_id = ? AND date = ?", doctorID, targetDate).Find(&schedules).Error
	if err != nil {
		return nil, err
	}
	return schedules, nil
}

func (r *scheduleRepository) Update(schedule *model.Schedule) error {
	return r.db.Save(schedule).Error
}

func (r *scheduleRepository) Delete(id uint) error {
	return r.db.Delete(&model.Schedule{}, id).Error
}