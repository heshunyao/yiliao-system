package service

import (
	"prescription-service/internal/model"
)

// StockService 库存服务接口
type StockService interface {
	// UpdateStock 更新库存
	UpdateStock(req *model.StockRequest) error
	
	// GetStockByDrugID 根据药品ID获取库存
	GetStockByDrugID(drugID uint) (*model.DrugStock, error)
	
	// ListStocks 获取库存列表
	ListStocks(page, pageSize int) ([]model.DrugStock, int64, error)
	
	// GetLowStock 获取低库存药品
	GetLowStock() ([]model.DrugStock, error)
	
	// GetStockWithDrug 获取库存及药品信息
	GetStockWithDrug(page, pageSize int) ([]model.DrugStock, int64, error)
}
