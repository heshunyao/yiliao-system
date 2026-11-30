package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"prescription-service/internal/model"
	"prescription-service/internal/service"

	response "yiliao_system/pkg/response"
)

// PrescriptionHandler 处方处理器
type PrescriptionHandler struct {
	drugService         service.DrugService
	stockService        service.StockService
	prescriptionService service.PrescriptionService
	logger              *logrus.Logger
}

// NewPrescriptionHandler 创建处方处理器实例
func NewPrescriptionHandler(drugService service.DrugService, stockService service.StockService, prescriptionService service.PrescriptionService, logger *logrus.Logger) *PrescriptionHandler {
	return &PrescriptionHandler{
		drugService:         drugService,
		stockService:        stockService,
		prescriptionService: prescriptionService,
		logger:              logger,
	}
}

// CreateDrug 创建药品
func (h *PrescriptionHandler) CreateDrug(c *gin.Context) {
	var req model.CreateDrugRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数无效: "+err.Error())
		return
	}

	drug, err := h.drugService.CreateDrug(&req)
	if err != nil {
		h.logger.WithError(err).Error("failed to create drug")
		response.BadRequest(c, err.Error())
		return
	}

	response.Created(c, drug)
}

// GetDrugByID 根据ID获取药品
func (h *PrescriptionHandler) GetDrugByID(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}

	drug, err := h.drugService.GetDrugByID(id)
	if err != nil {
		response.NotFound(c, "药品不存在")
		return
	}

	response.OK(c, drug)
}

// UpdateDrug 更新药品信息
func (h *PrescriptionHandler) UpdateDrug(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}

	var req model.UpdateDrugRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数无效: "+err.Error())
		return
	}

	drug, err := h.drugService.UpdateDrug(id, &req)
	if err != nil {
		h.logger.WithError(err).Error("failed to update drug")
		response.BadRequest(c, err.Error())
		return
	}

	response.OK(c, drug)
}

// DeleteDrug 删除药品
func (h *PrescriptionHandler) DeleteDrug(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}

	if err := h.drugService.DeleteDrug(id); err != nil {
		h.logger.WithError(err).Error("failed to delete drug")
		response.ServerError(c, "删除药品失败")
		return
	}

	response.OK(c, nil)
}

// ListDrugs 获取药品列表
func (h *PrescriptionHandler) ListDrugs(c *gin.Context) {
	page, pageSize := pagination(c)

	drugs, total, err := h.drugService.ListDrugs(page, pageSize)
	if err != nil {
		h.logger.WithError(err).Error("failed to list drugs")
		response.ServerError(c, "获取药品列表失败")
		return
	}

	response.Page(c, drugs, total, page, pageSize)
}

// SearchDrugs 搜索药品
func (h *PrescriptionHandler) SearchDrugs(c *gin.Context) {
	page, pageSize := pagination(c)
	keyword := c.Query("keyword")

	drugs, total, err := h.drugService.SearchDrugs(keyword, page, pageSize)
	if err != nil {
		h.logger.WithError(err).Error("failed to search drugs")
		response.ServerError(c, "搜索药品失败")
		return
	}

	response.Page(c, drugs, total, page, pageSize)
}

// UpdateStock 更新库存
func (h *PrescriptionHandler) UpdateStock(c *gin.Context) {
	var req model.StockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数无效: "+err.Error())
		return
	}

	if err := h.stockService.UpdateStock(&req); err != nil {
		h.logger.WithError(err).Error("failed to update stock")
		response.BadRequest(c, err.Error())
		return
	}

	response.OK(c, nil)
}

// GetStockWithDrug 获取库存及药品信息
func (h *PrescriptionHandler) GetStockWithDrug(c *gin.Context) {
	page, pageSize := pagination(c)

	stocks, total, err := h.stockService.GetStockWithDrug(page, pageSize)
	if err != nil {
		h.logger.WithError(err).Error("failed to get stocks")
		response.ServerError(c, "获取库存列表失败")
		return
	}

	response.Page(c, stocks, total, page, pageSize)
}

// GetLowStock 获取低库存药品
func (h *PrescriptionHandler) GetLowStock(c *gin.Context) {
	stocks, err := h.stockService.GetLowStock()
	if err != nil {
		h.logger.WithError(err).Error("failed to get low stock")
		response.ServerError(c, "获取低库存列表失败")
		return
	}

	response.OK(c, stocks)
}

// CreatePrescription 创建处方
func (h *PrescriptionHandler) CreatePrescription(c *gin.Context) {
	var req model.CreatePrescriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数无效: "+err.Error())
		return
	}

	prescription, err := h.prescriptionService.CreatePrescription(&req)
	if err != nil {
		h.logger.WithError(err).Error("failed to create prescription")
		response.BadRequest(c, err.Error())
		return
	}

	response.Created(c, prescription)
}

// GetPrescriptionByID 根据ID获取处方
func (h *PrescriptionHandler) GetPrescriptionByID(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}

	prescription, err := h.prescriptionService.GetPrescriptionByID(id)
	if err != nil {
		response.NotFound(c, "处方不存在")
		return
	}

	response.OK(c, prescription)
}

// GetPrescriptionDetail 获取处方详情（处方 -> 明细 -> 药品）
func (h *PrescriptionHandler) GetPrescriptionDetail(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}

	prescription, err := h.prescriptionService.GetPrescriptionDetail(id)
	if err != nil {
		response.NotFound(c, "处方不存在")
		return
	}

	response.OK(c, prescription)
}

// GetPrescriptionsByPatientID 根据患者ID获取处方列表
func (h *PrescriptionHandler) GetPrescriptionsByPatientID(c *gin.Context) {
	patientID, ok := pathID(c, "patientId")
	if !ok {
		return
	}

	page, pageSize := pagination(c)
	prescriptions, total, err := h.prescriptionService.GetPrescriptionsByPatientID(patientID, page, pageSize)
	if err != nil {
		h.logger.WithError(err).Error("failed to get prescriptions")
		response.ServerError(c, "获取处方列表失败")
		return
	}

	response.Page(c, prescriptions, total, page, pageSize)
}

// GetPrescriptionsByDoctorID 根据医生ID获取处方列表
func (h *PrescriptionHandler) GetPrescriptionsByDoctorID(c *gin.Context) {
	doctorID, ok := pathID(c, "doctorId")
	if !ok {
		return
	}

	page, pageSize := pagination(c)
	prescriptions, total, err := h.prescriptionService.GetPrescriptionsByDoctorID(doctorID, page, pageSize)
	if err != nil {
		h.logger.WithError(err).Error("failed to get prescriptions")
		response.ServerError(c, "获取处方列表失败")
		return
	}

	response.Page(c, prescriptions, total, page, pageSize)
}

// GetPrescriptionByVisitID 根据就诊ID获取处方
func (h *PrescriptionHandler) GetPrescriptionByVisitID(c *gin.Context) {
	visitID, ok := pathID(c, "visitId")
	if !ok {
		return
	}

	prescription, err := h.prescriptionService.GetPrescriptionByVisitID(visitID)
	if err != nil {
		response.NotFound(c, "处方不存在")
		return
	}

	response.OK(c, prescription)
}

// ListPrescriptions 获取处方列表
func (h *PrescriptionHandler) ListPrescriptions(c *gin.Context) {
	page, pageSize := pagination(c)

	prescriptions, total, err := h.prescriptionService.ListPrescriptions(page, pageSize)
	if err != nil {
		h.logger.WithError(err).Error("failed to list prescriptions")
		response.ServerError(c, "获取处方列表失败")
		return
	}

	response.Page(c, prescriptions, total, page, pageSize)
}

// pathID 解析路径参数
func pathID(c *gin.Context, name string) (uint, bool) {
	id, err := strconv.ParseUint(c.Param(name), 10, 32)
	if err != nil {
		response.BadRequest(c, "ID格式无效")
		return 0, false
	}
	return uint(id), true
}

// pagination 解析分页参数
func pagination(c *gin.Context) (int, int) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	return page, pageSize
}
