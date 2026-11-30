package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"visit-service/internal/model"
	"visit-service/internal/service"

	response "yiliao_system/pkg/response"
)

// VisitHandler 就诊处理器
type VisitHandler struct {
	visitService service.VisitService
	logger       *logrus.Logger
}

// NewVisitHandler 创建就诊处理器实例
func NewVisitHandler(visitService service.VisitService, logger *logrus.Logger) *VisitHandler {
	return &VisitHandler{
		visitService: visitService,
		logger:       logger,
	}
}

// CreateVisit 创建就诊记录（挂号）
func (h *VisitHandler) CreateVisit(c *gin.Context) {
	var req model.VisitRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("Invalid request body", logrus.Fields{"error": err})
		response.BadRequest(c, "请求参数错误")
		return
	}

	visit, err := h.visitService.CreateVisit(&req)
	if err != nil {
		h.logger.Error("Failed to create visit", logrus.Fields{"error": err})
		response.ServerError(c, "创建就诊记录失败")
		return
	}

	response.OK(c, visit)
}

// CreateVisitGRPC 创建就诊记录（挂号）- 使用gRPC
func (h *VisitHandler) CreateVisitGRPC(c *gin.Context) {
	var req model.VisitRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("Invalid request body", logrus.Fields{"error": err})
		response.BadRequest(c, "请求参数错误")
		return
	}

	visit, err := h.visitService.CreateVisitGRPC(&req)
	if err != nil {
		h.logger.Error("Failed to create visit via gRPC", logrus.Fields{"error": err})
		response.ServerError(c, "创建就诊记录失败")
		return
	}

	response.OK(c, visit)
}

// GetVisitByVisitNo 根据就诊号获取就诊信息
func (h *VisitHandler) GetVisitByVisitNo(c *gin.Context) {
	visitNo := c.Query("visitNo")
	if visitNo == "" {
		response.BadRequest(c, "就诊号不能为空")
		return
	}

	visit, err := h.visitService.GetVisitByVisitNo(visitNo)
	if err != nil {
		h.logger.Error("Failed to get visit", logrus.Fields{"visit_no": visitNo, "error": err})
		response.ServerError(c, "获取就诊信息失败")
		return
	}

	response.OK(c, visit)
}

// GetVisitsByPatientID 获取患者的就诊记录
func (h *VisitHandler) GetVisitsByPatientID(c *gin.Context) {
	patientIDStr := c.Param("patientId")
	patientID, err := strconv.ParseUint(patientIDStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "患者ID格式错误")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	visits, total, err := h.visitService.GetVisitsByPatientID(uint(patientID), page, pageSize)
	if err != nil {
		h.logger.Error("Failed to get visits by patient", logrus.Fields{"patient_id": patientID, "error": err})
		response.ServerError(c, "获取患者就诊记录失败")
		return
	}

	response.Page(c, visits, total, page, pageSize)
}

// GetVisitsByDoctorID 获取医生的就诊记录
func (h *VisitHandler) GetVisitsByDoctorID(c *gin.Context) {
	doctorIDStr := c.Param("doctorId")
	doctorID, err := strconv.ParseUint(doctorIDStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "医生ID格式错误")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	visits, total, err := h.visitService.GetVisitsByDoctorID(uint(doctorID), page, pageSize)
	if err != nil {
		h.logger.Error("Failed to get visits by doctor", logrus.Fields{"doctor_id": doctorID, "error": err})
		response.ServerError(c, "获取医生就诊记录失败")
		return
	}

	response.Page(c, visits, total, page, pageSize)
}

// UpdateVisitStatus 更新就诊状态
func (h *VisitHandler) UpdateVisitStatus(c *gin.Context) {
	var req model.VisitStatusUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("Invalid request body", logrus.Fields{"error": err})
		response.BadRequest(c, "请求参数错误")
		return
	}

	visit, err := h.visitService.UpdateVisitStatus(&req)
	if err != nil {
		h.logger.Error("Failed to update visit status", logrus.Fields{"visit_no": req.VisitNo, "error": err})
		response.ServerError(c, "更新就诊状态失败")
		return
	}

	response.OK(c, visit)
}

// CompleteVisit 完成就诊
func (h *VisitHandler) CompleteVisit(c *gin.Context) {
	var req struct {
		VisitNo   string `json:"visitNo" binding:"required"`
		Diagnosis string `json:"diagnosis"`
		Treatment string `json:"treatment"`
		Remark    string `json:"remark"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("Invalid request body", logrus.Fields{"error": err})
		response.BadRequest(c, "请求参数错误")
		return
	}

	visit, err := h.visitService.CompleteVisit(req.VisitNo, req.Diagnosis, req.Treatment, req.Remark)
	if err != nil {
		h.logger.Error("Failed to complete visit", logrus.Fields{"visit_no": req.VisitNo, "error": err})
		response.ServerError(c, "完成就诊失败")
		return
	}

	response.OK(c, visit)
}

// CancelVisit 取消就诊
func (h *VisitHandler) CancelVisit(c *gin.Context) {
	var req struct {
		VisitNo string `json:"visitNo" binding:"required"`
		Remark  string `json:"remark"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("Invalid request body", logrus.Fields{"error": err})
		response.BadRequest(c, "请求参数错误")
		return
	}

	visit, err := h.visitService.CancelVisit(req.VisitNo, req.Remark)
	if err != nil {
		h.logger.Error("Failed to cancel visit", logrus.Fields{"visit_no": req.VisitNo, "error": err})
		response.ServerError(c, "取消就诊失败")
		return
	}

	response.OK(c, visit)
}

// GetVisitStats 获取就诊统计
func (h *VisitHandler) GetVisitStats(c *gin.Context) {
	stats, err := h.visitService.GetVisitStats()
	if err != nil {
		h.logger.Error("Failed to get visit stats", logrus.Fields{"error": err})
		response.ServerError(c, "获取就诊统计失败")
		return
	}

	response.OK(c, stats)
}

// ListVisits 列表查询就诊记录
func (h *VisitHandler) ListVisits(c *gin.Context) {
	var req model.VisitQueryRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		h.logger.Error("Invalid query parameters", logrus.Fields{"error": err})
		response.BadRequest(c, "查询参数错误")
		return
	}

	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}

	visits, total, err := h.visitService.ListVisits(&req)
	if err != nil {
		h.logger.Error("Failed to list visits", logrus.Fields{"error": err})
		response.ServerError(c, "查询就诊记录列表失败")
		return
	}

	response.Page(c, visits, total, req.Page, req.PageSize)
}

// UpdatePaymentID 更新就诊记录的支付ID
func (h *VisitHandler) UpdatePaymentID(c *gin.Context) {
	var req struct {
		VisitID   uint   `json:"visitId" binding:"required"`
		PaymentID string `json:"paymentId" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("Invalid request body", logrus.Fields{"error": err})
		response.BadRequest(c, "请求参数错误")
		return
	}

	// 查询就诊记录
	visit, err := h.visitService.GetVisitByID(req.VisitID)
	if err != nil {
		h.logger.Error("Failed to get visit by ID", logrus.Fields{"visit_id": req.VisitID, "error": err})
		response.ServerError(c, "获取就诊记录失败")
		return
	}

	// 更新支付ID
	updateReq := &model.VisitStatusUpdateRequest{
		VisitNo:   visit.VisitNo,
		Status:    visit.Status,
		PaymentID: req.PaymentID,
	}

	updatedVisit, err := h.visitService.UpdateVisitStatus(updateReq)
	if err != nil {
		h.logger.Error("Failed to update payment ID", logrus.Fields{"visit_id": req.VisitID, "payment_id": req.PaymentID, "error": err})
		response.ServerError(c, "更新支付ID失败")
		return
	}

	response.OK(c, updatedVisit)
}
