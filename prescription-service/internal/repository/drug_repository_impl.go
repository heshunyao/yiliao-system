package repository

import (
	"prescription-service/internal/model"

	"gorm.io/gorm"
)

// drugRepositoryImpl 药品仓库实现
type drugRepositoryImpl struct {
	db *gorm.DB
}

// NewDrugRepository 创建药品仓库实例
func NewDrugRepository(db *gorm.DB) DrugRepository {
	return &drugRepositoryImpl{
		db: db,
	}
}

// Create 创建药品
func (r *drugRepositoryImpl) Create(drug *model.Drug) error {
	return r.db.Create(drug).Error
}

// FindByID 根据ID查找药品
func (r *drugRepositoryImpl) FindByID(id uint) (*model.Drug, error) {
	var drug model.Drug
	err := r.db.First(&drug, id).Error
	if err != nil {
		return nil, err
	}
	return &drug, nil
}

// FindByCode 根据药品编码查找药品
func (r *drugRepositoryImpl) FindByCode(code string) (*model.Drug, error) {
	var drug model.Drug
	err := r.db.Where("code = ?", code).First(&drug).Error
	if err != nil {
		return nil, err
	}
	return &drug, nil
}

// FindAll 查询所有药品
func (r *drugRepositoryImpl) FindAll(page, pageSize int) ([]model.Drug, int64, error) {
	var drugs []model.Drug
	var total int64
	
	offset := (page - 1) * pageSize
	
	// 获取总数
	if err := r.db.Model(&model.Drug{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	
	// 获取分页数据
	err := r.db.Offset(offset).Limit(pageSize).Find(&drugs).Error
	if err != nil {
		return nil, 0, err
	}
	
	return drugs, total, nil
}

// Update 更新药品信息
func (r *drugRepositoryImpl) Update(drug *model.Drug) error {
	return r.db.Save(drug).Error
}

// Delete 删除药品
func (r *drugRepositoryImpl) Delete(id uint) error {
	return r.db.Delete(&model.Drug{}, id).Error
}

// Search 搜索药品
func (r *drugRepositoryImpl) Search(keyword string, page, pageSize int) ([]model.Drug, int64, error) {
	var drugs []model.Drug
	var total int64
	
	offset := (page - 1) * pageSize
	
	query := r.db.Model(&model.Drug{})
	
	if keyword != "" {
		query = query.Where("name LIKE ? OR code LIKE ? OR manufacturer LIKE ?", 
			"%"+keyword+"%", "%"+keyword+"%", "%"+keyword+"%")
	}
	
	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	
	// 获取分页数据
	err := query.Offset(offset).Limit(pageSize).Find(&drugs).Error
	if err != nil {
		return nil, 0, err
	}
	
	return drugs, total, nil
}
