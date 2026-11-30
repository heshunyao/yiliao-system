package service

import (
	"errors"
	"prescription-service/internal/model"
	"prescription-service/internal/repository"
)

// stockServiceImpl 库存服务实现
type stockServiceImpl struct {
	stockRepo repository.StockRepository
	drugRepo  repository.DrugRepository
}

// NewStockService 创建库存服务实例
func NewStockService(stockRepo repository.StockRepository, drugRepo repository.DrugRepository) StockService {
	return &stockServiceImpl{
		stockRepo: stockRepo,
		drugRepo:  drugRepo,
	}
}

// UpdateStock 更新库存
func (s *stockServiceImpl) UpdateStock(req *model.StockRequest) error {
	// 检查药品是否存在
	drug, err := s.drugRepo.FindByID(req.DrugID)
	if err != nil {
		return errors.New("药品不存在")
	}
	
	if drug.Status != 1 {
		return errors.New("药品已停用，无法进行库存操作")
	}
	
	// 获取当前库存
	stock, err := s.stockRepo.GetStockByDrugID(req.DrugID)
	if err != nil {
		return err
	}
	
	// 如果是出库操作，检查库存是否足够
	if req.Quantity < 0 && stock.Quantity < -req.Quantity {
		return errors.New("库存不足")
	}
	
	return s.stockRepo.UpdateStock(req.DrugID, req.Quantity)
}

// GetStockByDrugID 根据药品ID获取库存
func (s *stockServiceImpl) GetStockByDrugID(drugID uint) (*model.DrugStock, error) {
	return s.stockRepo.GetStockByDrugID(drugID)
}

// ListStocks 获取库存列表
func (s *stockServiceImpl) ListStocks(page, pageSize int) ([]model.DrugStock, int64, error) {
	return s.stockRepo.FindAll(page, pageSize)
}

// GetLowStock 获取低库存药品
func (s *stockServiceImpl) GetLowStock() ([]model.DrugStock, error) {
	return s.stockRepo.FindLowStock()
}

// GetStockWithDrug 获取库存及药品信息
func (s *stockServiceImpl) GetStockWithDrug(page, pageSize int) ([]model.DrugStock, int64, error) {
	return s.stockRepo.GetStockWithDrug(page, pageSize)
}
