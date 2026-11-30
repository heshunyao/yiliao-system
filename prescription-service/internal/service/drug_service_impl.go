package service

import (
	"errors"
	"prescription-service/internal/model"
	"prescription-service/internal/repository"

	"gorm.io/gorm"
)

// drugServiceImpl 药品服务实现
type drugServiceImpl struct {
	drugRepo  repository.DrugRepository
	stockRepo repository.StockRepository
}

// NewDrugService 创建药品服务实例
func NewDrugService(drugRepo repository.DrugRepository, stockRepo repository.StockRepository) DrugService {
	return &drugServiceImpl{
		drugRepo:  drugRepo,
		stockRepo: stockRepo,
	}
}

// CreateDrug 创建药品
func (s *drugServiceImpl) CreateDrug(req *model.CreateDrugRequest) (*model.DrugResponse, error) {
	// 检查药品编码是否已存在
	_, err := s.drugRepo.FindByCode(req.Code)
	if err == nil {
		return nil, errors.New("药品编码已存在")
	} else if err != gorm.ErrRecordNotFound {
		return nil, err
	}
	
	drug := &model.Drug{
		Name:         req.Name,
		Code:         req.Code,
		Spec:         req.Spec,
		Unit:         req.Unit,
		Price:        req.Price,
		Manufacturer: req.Manufacturer,
		Type:         req.Type,
		Status:       1,
	}
	
	if err := s.drugRepo.Create(drug); err != nil {
		return nil, err
	}
	
	// 创建库存记录
	stock := &model.DrugStock{
		DrugID:   drug.ID,
		Quantity: 0,
		MinStock: 10,
	}
	
	if err := s.stockRepo.CreateStock(stock); err != nil {
		return nil, err
	}
	
	return &model.DrugResponse{
		ID:          drug.ID,
		Name:        drug.Name,
		Code:        drug.Code,
		Spec:        drug.Spec,
		Unit:        drug.Unit,
		Price:       drug.Price,
		Manufacturer: drug.Manufacturer,
		Type:        drug.Type,
		Status:      drug.Status,
		Stock:       0,
		CreatedAt:   drug.CreatedAt,
		UpdatedAt:   drug.UpdatedAt,
	}, nil
}

// GetDrugByID 根据ID获取药品
func (s *drugServiceImpl) GetDrugByID(id uint) (*model.DrugResponse, error) {
	drug, err := s.drugRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	
	stock, err := s.stockRepo.GetStockByDrugID(drug.ID)
	if err != nil {
		return nil, err
	}
	
	return &model.DrugResponse{
		ID:          drug.ID,
		Name:        drug.Name,
		Code:        drug.Code,
		Spec:        drug.Spec,
		Unit:        drug.Unit,
		Price:       drug.Price,
		Manufacturer: drug.Manufacturer,
		Type:        drug.Type,
		Status:      drug.Status,
		Stock:       stock.Quantity,
		CreatedAt:   drug.CreatedAt,
		UpdatedAt:   drug.UpdatedAt,
	}, nil
}

// UpdateDrug 更新药品信息
func (s *drugServiceImpl) UpdateDrug(id uint, req *model.UpdateDrugRequest) (*model.DrugResponse, error) {
	drug, err := s.drugRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	
	if req.Name != "" {
		drug.Name = req.Name
	}
	if req.Spec != "" {
		drug.Spec = req.Spec
	}
	if req.Unit != "" {
		drug.Unit = req.Unit
	}
	if req.Price > 0 {
		drug.Price = req.Price
	}
	if req.Manufacturer != "" {
		drug.Manufacturer = req.Manufacturer
	}
	if req.Type != "" {
		drug.Type = req.Type
	}
	if req.Status != nil {
		drug.Status = *req.Status
	}
	
	if err := s.drugRepo.Update(drug); err != nil {
		return nil, err
	}
	
	return s.GetDrugByID(id)
}

// DeleteDrug 删除药品
func (s *drugServiceImpl) DeleteDrug(id uint) error {
	return s.drugRepo.Delete(id)
}

// ListDrugs 获取药品列表
func (s *drugServiceImpl) ListDrugs(page, pageSize int) ([]model.DrugResponse, int64, error) {
	drugs, total, err := s.drugRepo.FindAll(page, pageSize)
	if err != nil {
		return nil, 0, err
	}
	
	var responses []model.DrugResponse
	for _, drug := range drugs {
		stock, err := s.stockRepo.GetStockByDrugID(drug.ID)
		if err != nil {
			continue
		}
		
		responses = append(responses, model.DrugResponse{
			ID:          drug.ID,
			Name:        drug.Name,
			Code:        drug.Code,
			Spec:        drug.Spec,
			Unit:        drug.Unit,
			Price:       drug.Price,
			Manufacturer: drug.Manufacturer,
			Type:        drug.Type,
			Status:      drug.Status,
			Stock:       stock.Quantity,
			CreatedAt:   drug.CreatedAt,
			UpdatedAt:   drug.UpdatedAt,
		})
	}
	
	return responses, total, nil
}

// SearchDrugs 搜索药品
func (s *drugServiceImpl) SearchDrugs(keyword string, page, pageSize int) ([]model.DrugResponse, int64, error) {
	drugs, total, err := s.drugRepo.Search(keyword, page, pageSize)
	if err != nil {
		return nil, 0, err
	}
	
	var responses []model.DrugResponse
	for _, drug := range drugs {
		stock, err := s.stockRepo.GetStockByDrugID(drug.ID)
		if err != nil {
			continue
		}
		
		responses = append(responses, model.DrugResponse{
			ID:          drug.ID,
			Name:        drug.Name,
			Code:        drug.Code,
			Spec:        drug.Spec,
			Unit:        drug.Unit,
			Price:       drug.Price,
			Manufacturer: drug.Manufacturer,
			Type:        drug.Type,
			Status:      drug.Status,
			Stock:       stock.Quantity,
			CreatedAt:   drug.CreatedAt,
			UpdatedAt:   drug.UpdatedAt,
		})
	}
	
	return responses, total, nil
}
