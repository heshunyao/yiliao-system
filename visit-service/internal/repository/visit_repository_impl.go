package repository

import (
	"time"
	"visit-service/internal/model"

	"gorm.io/gorm"
)

// visitRepositoryImpl 就诊仓库实现
type visitRepositoryImpl struct {
	db *gorm.DB
}

// NewVisitRepository 创建就诊仓库实例
func NewVisitRepository(db *gorm.DB) VisitRepository {
	return &visitRepositoryImpl{db: db}
}

// Create 创建就诊记录
func (r *visitRepositoryImpl) Create(visit *model.Visit) error {
	return r.db.Create(visit).Error
}

// FindByID 根据ID查询就诊记录
func (r *visitRepositoryImpl) FindByID(id uint) (*model.Visit, error) {
	var visit model.Visit
	err := r.db.First(&visit, id).Error
	if err != nil {
		return nil, err
	}
	return &visit, nil
}

// FindByVisitNo 根据就诊号查询就诊记录
func (r *visitRepositoryImpl) FindByVisitNo(visitNo string) (*model.Visit, error) {
	var visit model.Visit
	err := r.db.Where("visit_no = ?", visitNo).First(&visit).Error
	if err != nil {
		return nil, err
	}
	return &visit, nil
}

// FindByPatientID 根据患者ID查询就诊列表
func (r *visitRepositoryImpl) FindByPatientID(patientID uint, page, pageSize int) ([]*model.Visit, int64, error) {
	var visits []*model.Visit
	var total int64

	offset := (page - 1) * pageSize

	query := r.db.Model(&model.Visit{}).Where("patient_id = ?", patientID)

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 获取分页数据
	err := query.Order("visit_date DESC, visit_time DESC").Offset(offset).Limit(pageSize).Find(&visits).Error
	if err != nil {
		return nil, 0, err
	}

	return visits, total, nil
}

// FindByDoctorID 根据医生ID查询就诊列表
func (r *visitRepositoryImpl) FindByDoctorID(doctorID uint, page, pageSize int) ([]*model.Visit, int64, error) {
	var visits []*model.Visit
	var total int64

	offset := (page - 1) * pageSize

	query := r.db.Model(&model.Visit{}).Where("doctor_id = ?", doctorID)

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 获取分页数据
	err := query.Order("visit_date ASC, visit_time ASC").Offset(offset).Limit(pageSize).Find(&visits).Error
	if err != nil {
		return nil, 0, err
	}

	return visits, total, nil
}

// FindByDepartmentID 根据科室ID查询就诊列表
func (r *visitRepositoryImpl) FindByDepartmentID(departmentID uint, page, pageSize int) ([]*model.Visit, int64, error) {
	var visits []*model.Visit
	var total int64

	offset := (page - 1) * pageSize

	query := r.db.Model(&model.Visit{}).Where("department_id = ?", departmentID)

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 获取分页数据
	err := query.Order("visit_date DESC, visit_time DESC").Offset(offset).Limit(pageSize).Find(&visits).Error
	if err != nil {
		return nil, 0, err
	}

	return visits, total, nil
}

// FindByStatus 根据状态查询就诊列表
func (r *visitRepositoryImpl) FindByStatus(status int, page, pageSize int) ([]*model.Visit, int64, error) {
	var visits []*model.Visit
	var total int64

	offset := (page - 1) * pageSize

	query := r.db.Model(&model.Visit{}).Where("status = ?", status)

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 获取分页数据
	err := query.Order("visit_date DESC, visit_time DESC").Offset(offset).Limit(pageSize).Find(&visits).Error
	if err != nil {
		return nil, 0, err
	}

	return visits, total, nil
}

// UpdateStatus 更新就诊状态
func (r *visitRepositoryImpl) UpdateStatus(visitNo string, status int, diagnosis, treatment, remark, orderID, paymentID string) error {
	updates := map[string]interface{}{
		"status":      status,
		"status_name": model.GetVisitStatusName(status),
		"updated_at":  time.Now(),
	}

	if diagnosis != "" {
		updates["diagnosis"] = diagnosis
	}
	if treatment != "" {
		updates["treatment"] = treatment
	}
	if remark != "" {
		updates["remark"] = remark
	}
	if orderID != "" {
		updates["order_id"] = orderID
	}
	if paymentID != "" {
		updates["payment_id"] = paymentID
	}

	return r.db.Model(&model.Visit{}).Where("visit_no = ?", visitNo).Updates(updates).Error
}

// UpdateOrderID 更新就诊记录的订单ID
func (r *visitRepositoryImpl) UpdateOrderID(visitNo string, orderID string) error {
	return r.db.Model(&model.Visit{}).Where("visit_no = ?", visitNo).Update("order_id", orderID).Error
}

// UpdatePaymentID 更新就诊记录的支付ID
func (r *visitRepositoryImpl) UpdatePaymentID(visitNo string, paymentID string) error {
	return r.db.Model(&model.Visit{}).Where("visit_no = ?", visitNo).Update("payment_id", paymentID).Error
}

// Update 更新就诊记录
func (r *visitRepositoryImpl) Update(visit *model.Visit) error {
	return r.db.Save(visit).Error
}

// Delete 删除就诊记录
func (r *visitRepositoryImpl) Delete(id uint) error {
	return r.db.Delete(&model.Visit{}, id).Error
}

// List 获取就诊列表（支持多条件查询）
func (r *visitRepositoryImpl) List(req *model.VisitQueryRequest) ([]*model.Visit, int64, error) {
	var visits []*model.Visit
	var total int64

	offset := (req.Page - 1) * req.PageSize

	query := r.db.Model(&model.Visit{})

	// 添加查询条件
	if req.PatientID != 0 {
		query = query.Where("patient_id = ?", req.PatientID)
	}

	if req.DoctorID != 0 {
		query = query.Where("doctor_id = ?", req.DoctorID)
	}

	if req.DepartmentID != 0 {
		query = query.Where("department_id = ?", req.DepartmentID)
	}

	if req.Status != 0 {
		query = query.Where("status = ?", req.Status)
	}

	if req.VisitNo != "" {
		query = query.Where("visit_no LIKE ?", "%"+req.VisitNo+"%")
	}

	if req.Keyword != "" {
		like := "%" + req.Keyword + "%"
		query = query.Where("visit_no LIKE ? OR patient_name LIKE ?", like, like)
	}

	if req.StartDate != "" {
		startDate, err := time.Parse("2006-01-02", req.StartDate)
		if err == nil {
			query = query.Where("visit_date >= ?", startDate)
		}
	}

	if req.EndDate != "" {
		endDate, err := time.Parse("2006-01-02", req.EndDate)
		if err == nil {
			// 设置为当天结束时间
			endDate = endDate.Add(24*time.Hour - time.Second)
			query = query.Where("visit_date <= ?", endDate)
		}
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 获取分页数据
	err := query.Order("visit_date DESC, visit_time DESC").Offset(offset).Limit(req.PageSize).Find(&visits).Error
	if err != nil {
		return nil, 0, err
	}

	return visits, total, nil
}

// CountByVisitDate 统计就诊日期落在 [start, end) 区间内的记录数
func (r *visitRepositoryImpl) CountByVisitDate(start, end time.Time) (int64, error) {
	var count int64
	err := r.db.Model(&model.Visit{}).
		Where("visit_date >= ? AND visit_date < ?", start, end).
		Count(&count).Error
	return count, err
}
