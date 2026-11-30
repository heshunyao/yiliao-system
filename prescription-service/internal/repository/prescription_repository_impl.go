package repository

import (
	"fmt"
	"time"

	"prescription-service/internal/model"

	"gorm.io/gorm"
)

// prescriptionRepositoryImpl 处方仓库实现
type prescriptionRepositoryImpl struct {
	db *gorm.DB
}

// NewPrescriptionRepository 创建处方仓库实例
func NewPrescriptionRepository(db *gorm.DB) PrescriptionRepository {
	return &prescriptionRepositoryImpl{
		db: db,
	}
}

// Create 创建处方
func (r *prescriptionRepositoryImpl) Create(prescription *model.Prescription) error {
	return r.db.Create(prescription).Error
}

// CreateWithStock 事务化创建处方并扣减库存
// 扣减库存使用带条件的 UPDATE，避免高并发下的超卖
func (r *prescriptionRepositoryImpl) CreateWithStock(prescription *model.Prescription) error {
	items := prescription.PrescriptionItems
	prescription.PrescriptionItems = nil

	err := r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(prescription).Error; err != nil {
			return fmt.Errorf("创建处方失败: %w", err)
		}

		for i := range items {
			items[i].PrescriptionID = prescription.ID
		}
		if len(items) > 0 {
			if err := tx.Create(&items).Error; err != nil {
				return fmt.Errorf("创建处方明细失败: %w", err)
			}
		}

		for _, item := range items {
			result := tx.Model(&model.DrugStock{}).
				Where("drug_id = ? AND quantity >= ?", item.DrugID, item.Quantity).
				Updates(map[string]interface{}{
					"quantity":   gorm.Expr("quantity - ?", item.Quantity),
					"last_stock": time.Now(),
				})
			if result.Error != nil {
				return fmt.Errorf("扣减库存失败: %w", result.Error)
			}
			if result.RowsAffected == 0 {
				return fmt.Errorf("药品(ID=%d)库存不足，扣减库存失败", item.DrugID)
			}
		}

		return nil
	})

	prescription.PrescriptionItems = items
	return err
}

// FindByID 根据ID查找处方
func (r *prescriptionRepositoryImpl) FindByID(id uint) (*model.Prescription, error) {
	var prescription model.Prescription
	err := r.db.Preload("PrescriptionItems").Preload("PrescriptionItems.Drug").First(&prescription, id).Error
	if err != nil {
		return nil, err
	}
	return &prescription, nil
}

// FindByPatientID 根据患者ID查询处方
func (r *prescriptionRepositoryImpl) FindByPatientID(patientID uint, page, pageSize int) ([]model.Prescription, int64, error) {
	var prescriptions []model.Prescription
	var total int64

	offset := (page - 1) * pageSize

	// 获取总数
	if err := r.db.Model(&model.Prescription{}).Where("patient_id = ?", patientID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 获取分页数据
	err := r.db.Where("patient_id = ?", patientID).
		Preload("PrescriptionItems").
		Preload("PrescriptionItems.Drug").
		Offset(offset).Limit(pageSize).
		Order("created_at DESC").
		Find(&prescriptions).Error
	if err != nil {
		return nil, 0, err
	}

	return prescriptions, total, nil
}

// FindByDoctorID 根据医生ID查询处方
func (r *prescriptionRepositoryImpl) FindByDoctorID(doctorID uint, page, pageSize int) ([]model.Prescription, int64, error) {
	var prescriptions []model.Prescription
	var total int64

	offset := (page - 1) * pageSize

	// 获取总数
	if err := r.db.Model(&model.Prescription{}).Where("doctor_id = ?", doctorID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 获取分页数据
	err := r.db.Where("doctor_id = ?", doctorID).
		Preload("PrescriptionItems").
		Preload("PrescriptionItems.Drug").
		Offset(offset).Limit(pageSize).
		Order("created_at DESC").
		Find(&prescriptions).Error
	if err != nil {
		return nil, 0, err
	}

	return prescriptions, total, nil
}

// FindByVisitID 根据就诊ID查询处方
func (r *prescriptionRepositoryImpl) FindByVisitID(visitID uint) (*model.Prescription, error) {
	var prescription model.Prescription
	err := r.db.Where("visit_id = ?", visitID).
		Preload("PrescriptionItems").
		Preload("PrescriptionItems.Drug").
		First(&prescription).Error
	if err != nil {
		return nil, err
	}
	return &prescription, nil
}

// FindDetailByID 多表嵌套预加载：处方(prescriptions) -> 处方明细(prescription_items) -> 药品(drugs)
// GORM 实际执行三条查询：先查处方，再用 IN 查明细，最后按明细的 drug_id 用 IN 查药品
func (r *prescriptionRepositoryImpl) FindDetailByID(id uint) (*model.Prescription, error) {
	var prescription model.Prescription

	err := r.db.
		Preload("PrescriptionItems"). // 关联处方明细
		Preload("PrescriptionItems.Drug"). // 关联明细对应的药品
		First(&prescription, id).Error

	if err != nil {
		return nil, err
	}

	return &prescription, nil
}

// Update 更新处方信息
func (r *prescriptionRepositoryImpl) Update(prescription *model.Prescription) error {
	return r.db.Save(prescription).Error
}

// Delete 删除处方
func (r *prescriptionRepositoryImpl) Delete(id uint) error {
	return r.db.Delete(&model.Prescription{}, id).Error
}

// FindAll 查询所有处方
func (r *prescriptionRepositoryImpl) FindAll(page, pageSize int) ([]model.Prescription, int64, error) {
	var prescriptions []model.Prescription
	var total int64

	offset := (page - 1) * pageSize

	// 获取总数
	if err := r.db.Model(&model.Prescription{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 获取分页数据
	err := r.db.Preload("PrescriptionItems").
		Preload("PrescriptionItems.Drug").
		Offset(offset).Limit(pageSize).
		Order("created_at DESC").
		Find(&prescriptions).Error
	if err != nil {
		return nil, 0, err
	}

	return prescriptions, total, nil
}
