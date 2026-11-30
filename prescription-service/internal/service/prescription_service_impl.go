package service

import (
	"errors"
	"prescription-service/internal/client"
	"prescription-service/internal/model"
	"prescription-service/internal/repository"
)

// prescriptionServiceImpl 处方服务实现
type prescriptionServiceImpl struct {
	prescriptionRepo repository.PrescriptionRepository
	drugRepo         repository.DrugRepository
	stockRepo        repository.StockRepository
	doctorClient     client.DoctorServiceAPI
}

// NewPrescriptionService 创建处方服务实例
func NewPrescriptionService(prescriptionRepo repository.PrescriptionRepository, drugRepo repository.DrugRepository, stockRepo repository.StockRepository, doctorClient client.DoctorServiceAPI) PrescriptionService {
	return &prescriptionServiceImpl{
		prescriptionRepo: prescriptionRepo,
		drugRepo:         drugRepo,
		stockRepo:        stockRepo,
		doctorClient:     doctorClient,
	}
}

// CreatePrescription 创建处方
func (s *prescriptionServiceImpl) CreatePrescription(req *model.CreatePrescriptionRequest) (*model.PrescriptionResponse, error) {
	// 验证医生是否存在
	_, err := s.doctorClient.GetDoctorByID(req.DoctorID)
	if err != nil {
		return nil, errors.New("医生不存在: " + err.Error())
	}
	
	// 创建处方对象
	prescription := &model.Prescription{
		PatientID: req.PatientID,
		DoctorID:  req.DoctorID,
		VisitID:   req.VisitID,
		Diagnosis: req.Diagnosis,
		Status:    1,
	}
	
	// 计算总价并准备处方药品项
	var totalAmount float64
	var items []model.PrescriptionItem
	
	for _, itemReq := range req.Items {
		// 获取药品信息
		drug, err := s.drugRepo.FindByID(itemReq.DrugID)
		if err != nil {
			return nil, errors.New("药品不存在: " + err.Error())
		}
		
		if drug.Status != 1 {
			return nil, errors.New("药品已停用: " + drug.Name)
		}
		
		// 检查库存
		stock, err := s.stockRepo.GetStockByDrugID(drug.ID)
		if err != nil {
			return nil, err
		}
		
		if stock.Quantity < itemReq.Quantity {
			return nil, errors.New("药品库存不足: " + drug.Name)
		}
		
		// 计算药品总价
		unitPrice := drug.Price
		totalPrice := unitPrice * float64(itemReq.Quantity)
		totalAmount += totalPrice
		
		// 创建处方药品项
		item := model.PrescriptionItem{
			DrugID:     drug.ID,
			Quantity:   itemReq.Quantity,
			UnitPrice:  unitPrice,
			TotalPrice: totalPrice,
			Usage:      itemReq.Usage,
		}
		
		items = append(items, item)
	}
	
	prescription.TotalAmount = totalAmount
	prescription.PrescriptionItems = items

	// 事务化创建处方并扣减库存，任一环节失败整体回滚
	if err := s.prescriptionRepo.CreateWithStock(prescription); err != nil {
		return nil, err
	}

	return s.GetPrescriptionByID(prescription.ID)
}

// GetPrescriptionByID 根据ID获取处方
func (s *prescriptionServiceImpl) GetPrescriptionByID(id uint) (*model.PrescriptionResponse, error) {
	prescription, err := s.prescriptionRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	
	return s.convertToResponse(prescription), nil
}

// GetPrescriptionDetail 获取处方详情（处方 + 明细 + 药品，多表嵌套预加载）
func (s *prescriptionServiceImpl) GetPrescriptionDetail(id uint) (*model.PrescriptionResponse, error) {
	prescription, err := s.prescriptionRepo.FindDetailByID(id)
	if err != nil {
		return nil, err
	}

	return s.convertToResponse(prescription), nil
}

// GetPrescriptionsByPatientID 根据患者ID获取处方列表
func (s *prescriptionServiceImpl) GetPrescriptionsByPatientID(patientID uint, page, pageSize int) ([]model.PrescriptionResponse, int64, error) {
	prescriptions, total, err := s.prescriptionRepo.FindByPatientID(patientID, page, pageSize)
	if err != nil {
		return nil, 0, err
	}
	
	var responses []model.PrescriptionResponse
	for _, prescription := range prescriptions {
		responses = append(responses, *s.convertToResponse(&prescription))
	}
	
	return responses, total, nil
}

// GetPrescriptionsByDoctorID 根据医生ID获取处方列表
func (s *prescriptionServiceImpl) GetPrescriptionsByDoctorID(doctorID uint, page, pageSize int) ([]model.PrescriptionResponse, int64, error) {
	prescriptions, total, err := s.prescriptionRepo.FindByDoctorID(doctorID, page, pageSize)
	if err != nil {
		return nil, 0, err
	}
	
	var responses []model.PrescriptionResponse
	for _, prescription := range prescriptions {
		responses = append(responses, *s.convertToResponse(&prescription))
	}
	
	return responses, total, nil
}

// GetPrescriptionByVisitID 根据就诊ID获取处方
func (s *prescriptionServiceImpl) GetPrescriptionByVisitID(visitID uint) (*model.PrescriptionResponse, error) {
	prescription, err := s.prescriptionRepo.FindByVisitID(visitID)
	if err != nil {
		return nil, err
	}
	
	return s.convertToResponse(prescription), nil
}

// ListPrescriptions 获取处方列表
func (s *prescriptionServiceImpl) ListPrescriptions(page, pageSize int) ([]model.PrescriptionResponse, int64, error) {
	prescriptions, total, err := s.prescriptionRepo.FindAll(page, pageSize)
	if err != nil {
		return nil, 0, err
	}
	
	var responses []model.PrescriptionResponse
	for _, prescription := range prescriptions {
		responses = append(responses, *s.convertToResponse(&prescription))
	}
	
	return responses, total, nil
}

// convertToResponse 将处方模型转换为响应模型
func (s *prescriptionServiceImpl) convertToResponse(prescription *model.Prescription) *model.PrescriptionResponse {
	// 获取医生信息，医生服务不可用时不影响处方主体信息返回
	doctor := &client.DoctorInfo{}
	if info, err := s.doctorClient.GetDoctorByID(prescription.DoctorID); err == nil && info != nil {
		doctor = info
	}
	
	response := &model.PrescriptionResponse{
		ID:        prescription.ID,
		PatientID: prescription.PatientID,
		DoctorID:  prescription.DoctorID,
		Doctor: model.DoctorResponse{
			ID:             doctor.ID,
			Name:           doctor.Name,
			Title:          doctor.Title,
			DepartmentName: doctor.Department,
		},
		VisitID:     prescription.VisitID,
		Diagnosis:   prescription.Diagnosis,
		TotalAmount: prescription.TotalAmount,
		Status:      prescription.Status,
		CreatedAt:   prescription.CreatedAt,
	}
	
	var items []model.PrescriptionItemResponse
	for _, item := range prescription.PrescriptionItems {
		itemResponse := model.PrescriptionItemResponse{
			ID:         item.ID,
			DrugID:     item.DrugID,
			Quantity:   item.Quantity,
			UnitPrice:  item.UnitPrice,
			TotalPrice: item.TotalPrice,
			Usage:      item.Usage,
			Drug: model.DrugResponse{
				ID:          item.Drug.ID,
				Name:        item.Drug.Name,
				Code:        item.Drug.Code,
				Spec:        item.Drug.Spec,
				Unit:        item.Drug.Unit,
				Price:       item.Drug.Price,
				Manufacturer: item.Drug.Manufacturer,
				Type:        item.Drug.Type,
				Status:      item.Drug.Status,
			},
		}
		items = append(items, itemResponse)
	}
	
	response.Items = items
	return response
}
