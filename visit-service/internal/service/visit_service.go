package service

import (
	"visit-service/internal/model"
)

// VisitService 就诊服务接口
type VisitService interface {
	// CreateVisit 创建就诊记录（挂号）- 使用REST API
	CreateVisit(req *model.VisitRequest) (*model.VisitResponse, error)
	
	// CreateVisitGRPC 创建就诊记录（挂号）- 使用gRPC
	CreateVisitGRPC(req *model.VisitRequest) (*model.VisitResponse, error)
	
	// GetVisitByVisitNo 根据就诊号获取就诊信息
	GetVisitByVisitNo(visitNo string) (*model.VisitResponse, error)
	
	// GetVisitByID 根据ID获取就诊信息
	GetVisitByID(id uint) (*model.VisitResponse, error)
	
	// GetVisitsByPatientID 获取患者的就诊记录
	GetVisitsByPatientID(patientID uint, page, pageSize int) ([]*model.VisitResponse, int64, error)
	
	// GetVisitsByDoctorID 获取医生的就诊记录
	GetVisitsByDoctorID(doctorID uint, page, pageSize int) ([]*model.VisitResponse, int64, error)
	
	// UpdateVisitStatus 更新就诊状态
	UpdateVisitStatus(req *model.VisitStatusUpdateRequest) (*model.VisitResponse, error)
	
	// CompleteVisit 完成就诊
	CompleteVisit(visitNo string, diagnosis, treatment, remark string) (*model.VisitResponse, error)
	
	// CancelVisit 取消就诊
	CancelVisit(visitNo string, remark string) (*model.VisitResponse, error)
	
	// ListVisits 列表查询就诊记录
	ListVisits(req *model.VisitQueryRequest) ([]*model.VisitResponse, int64, error)

	// GetVisitStats 获取就诊统计（今日/昨日就诊数及增长率）
	GetVisitStats() (*model.VisitStats, error)
}


