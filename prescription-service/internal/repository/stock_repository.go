package repository

import (
	"prescription-service/internal/model"
)

// StockRepository 库存仓库接口
type StockRepository interface {
	// GetStockByDrugID 根据药品ID获取库存
	GetStockByDrugID(drugID uint) (*model.DrugStock, error)
	
	// UpdateStock 更新库存
	UpdateStock(drugID uint, quantity int) error
	
	// CreateStock 创建库存记录
	CreateStock(stock *model.DrugStock) error
	
	// FindAll 查询所有库存
	FindAll(page, pageSize int) ([]model.DrugStock, int64, error)
	
	// FindLowStock 查询低库存药品
	FindLowStock() ([]model.DrugStock, error)
	
	// GetStockWithDrug 获取库存及其药品信息
	GetStockWithDrug(page, pageSize int) ([]model.DrugStock, int64, error)
}
