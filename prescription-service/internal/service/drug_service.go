package service

import (
	"prescription-service/internal/model"
)

// DrugService 药品服务接口
type DrugService interface {
	// CreateDrug 创建药品
	CreateDrug(req *model.CreateDrugRequest) (*model.DrugResponse, error)
	
	// GetDrugByID 根据ID获取药品
	GetDrugByID(id uint) (*model.DrugResponse, error)
	
	// UpdateDrug 更新药品信息
	UpdateDrug(id uint, req *model.UpdateDrugRequest) (*model.DrugResponse, error)
	
	// DeleteDrug 删除药品
	DeleteDrug(id uint) error
	
	// ListDrugs 获取药品列表
	ListDrugs(page, pageSize int) ([]model.DrugResponse, int64, error)
	
	// SearchDrugs 搜索药品
	SearchDrugs(keyword string, page, pageSize int) ([]model.DrugResponse, int64, error)
}
