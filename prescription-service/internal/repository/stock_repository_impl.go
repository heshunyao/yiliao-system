package repository

import (
	"prescription-service/internal/model"
	"time"

	"gorm.io/gorm"
)

// stockRepositoryImpl 库存仓库实现
type stockRepositoryImpl struct {
	db *gorm.DB
}

// NewStockRepository 创建库存仓库实例
func NewStockRepository(db *gorm.DB) StockRepository {
	return &stockRepositoryImpl{
		db: db,
	}
}

// GetStockByDrugID 根据药品ID获取库存
func (r *stockRepositoryImpl) GetStockByDrugID(drugID uint) (*model.DrugStock, error) {
	var stock model.DrugStock
	err := r.db.Where("drug_id = ?", drugID).First(&stock).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return &model.DrugStock{DrugID: drugID, Quantity: 0, MinStock: 10}, nil
		}
		return nil, err
	}
	return &stock, nil
}

// UpdateStock 更新库存
func (r *stockRepositoryImpl) UpdateStock(drugID uint, quantity int) error {
	stock, err := r.GetStockByDrugID(drugID)
	if err != nil {
		return err
	}
	
	if stock.ID == 0 {
		// 创建新的库存记录
		now := time.Now()
		stock.Quantity = quantity
		stock.LastStock = &now
		return r.db.Create(stock).Error
	}
	
	// 更新现有库存
	now := time.Now()
	stock.Quantity += quantity
	stock.LastStock = &now
	return r.db.Save(stock).Error
}

// CreateStock 创建库存记录
func (r *stockRepositoryImpl) CreateStock(stock *model.DrugStock) error {
	return r.db.Create(stock).Error
}

// FindAll 查询所有库存
func (r *stockRepositoryImpl) FindAll(page, pageSize int) ([]model.DrugStock, int64, error) {
	var stocks []model.DrugStock
	var total int64
	
	offset := (page - 1) * pageSize
	
	// 获取总数
	if err := r.db.Model(&model.DrugStock{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	
	// 获取分页数据
	err := r.db.Offset(offset).Limit(pageSize).Find(&stocks).Error
	if err != nil {
		return nil, 0, err
	}
	
	return stocks, total, nil
}

// FindLowStock 查询低库存药品
func (r *stockRepositoryImpl) FindLowStock() ([]model.DrugStock, error) {
	var stocks []model.DrugStock
	err := r.db.Where("quantity <= min_stock").Find(&stocks).Error
	return stocks, err
}

// GetStockWithDrug 获取库存及其药品信息
func (r *stockRepositoryImpl) GetStockWithDrug(page, pageSize int) ([]model.DrugStock, int64, error) {
	var stocks []model.DrugStock
	var total int64
	
	offset := (page - 1) * pageSize
	
	// 获取总数
	if err := r.db.Model(&model.DrugStock{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	
	// 获取分页数据，包含药品信息
	err := r.db.Preload("Drug").Offset(offset).Limit(pageSize).Find(&stocks).Error
	if err != nil {
		return nil, 0, err
	}
	
	return stocks, total, nil
}
