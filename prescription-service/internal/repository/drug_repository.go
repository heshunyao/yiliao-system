package repository

import (
	"prescription-service/internal/model"
)

// DrugRepository 药品仓库接口
type DrugRepository interface {
	// Create 创建药品
	Create(drug *model.Drug) error
	
	// FindByID 根据ID查找药品
	FindByID(id uint) (*model.Drug, error)
	
	// FindByCode 根据药品编码查找药品
	FindByCode(code string) (*model.Drug, error)
	
	// FindAll 查询所有药品
	FindAll(page, pageSize int) ([]model.Drug, int64, error)
	
	// Update 更新药品信息
	Update(drug *model.Drug) error
	
	// Delete 删除药品
	Delete(id uint) error
	
	// Search 搜索药品
	Search(keyword string, page, pageSize int) ([]model.Drug, int64, error)
}
