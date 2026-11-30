package service

import (
	"context"
	"fmt"
	"log"
	"math"
	"math/rand"
	"time"
	"visit-service/internal/client"
	"visit-service/internal/grpc"
	"visit-service/internal/model"
	"visit-service/internal/repository"

	"github.com/sirupsen/logrus"
)

// visitServiceImpl 就诊服务实现
type visitServiceImpl struct {
	visitRepo         repository.VisitRepository
	doctorClient      client.DoctorServiceAPI
	paymentClient     client.PaymentServiceAPI
	doctorGRPCClient  *grpc.DoctorGRPCClient
	paymentGRPCClient *grpc.PaymentGRPCClient
	logger            *logrus.Logger
}

// NewVisitService 创建就诊服务实例
// 参数:
//
//	visitRepo: 就诊仓库接口
//	doctorClient: 医生服务REST客户端
//	paymentClient: 支付服务REST客户端
//	logger: 日志记录器
//
// 返回值:
//
//	VisitService: 就诊服务接口实例
func NewVisitService(visitRepo repository.VisitRepository, doctorClient client.DoctorServiceAPI, paymentClient client.PaymentServiceAPI, logger *logrus.Logger) VisitService {
	// 初始化gRPC客户端（用于服务间通信）
	var doctorGRPCClient *grpc.DoctorGRPCClient
	var paymentGRPCClient *grpc.PaymentGRPCClient

	var err error
	// 创建医生服务gRPC客户端（端口9002，HTTP端口8002+1000）
	doctorGRPCClient, err = grpc.NewDoctorGRPCClient("localhost:9002")
	if err != nil {
		logger.Warn("初始化医生gRPC客户端失败", logrus.Fields{"error": err})
	}

	// 创建支付服务gRPC客户端（端口9005）
	paymentGRPCClient, err = grpc.NewPaymentGRPCClient("localhost:9005")
	if err != nil {
		logger.Warn("初始化支付gRPC客户端失败", logrus.Fields{"error": err})
	}

	return &visitServiceImpl{
		visitRepo:         visitRepo,
		doctorClient:      doctorClient,
		paymentClient:     paymentClient,
		doctorGRPCClient:  doctorGRPCClient,
		paymentGRPCClient: paymentGRPCClient,
		logger:            logger,
	}
}

// generateVisitNo 生成就诊号
func generateVisitNo() string {
	now := time.Now()
	random := rand.Intn(1000)
	return fmt.Sprintf("V%s%03d", now.Format("20060102150405"), random)
}

// convertToResponse 转换为响应对象
func convertToResponse(visit *model.Visit) *model.VisitResponse {
	return &model.VisitResponse{
		ID:             visit.ID,
		VisitNo:        visit.VisitNo,
		PatientID:      visit.PatientID,
		PatientName:    visit.PatientName,
		DoctorID:       visit.DoctorID,
		DoctorName:     visit.DoctorName,
		DepartmentID:   visit.DepartmentID,
		DepartmentName: visit.DepartmentName,
		VisitDate:      visit.VisitDate,
		VisitTime:      visit.VisitTime,
		Status:         visit.Status,
		StatusName:     visit.StatusName,
		Description:    visit.Description,
		Diagnosis:      visit.Diagnosis,
		Treatment:      visit.Treatment,
		Remark:         visit.Remark,
		OrderID:        visit.OrderID,
		PaymentID:      visit.PaymentID,
		CreatedAt:      visit.CreatedAt,
		UpdatedAt:      visit.UpdatedAt,
	}
}

// CreateVisit 创建就诊记录（挂号）
func (s *visitServiceImpl) CreateVisit(req *model.VisitRequest) (*model.VisitResponse, error) {
	s.logger.Info("Creating visit record",
		logrus.Fields{
			"patient_id":    req.PatientID,
			"patient_name":  req.PatientName,
			"doctor_id":     req.DoctorID,
			"department_id": req.DepartmentID,
			"visit_date":    req.VisitDate,
			"visit_time":    req.VisitTime,
		})

	// 获取医生信息
	var doctorName, departmentName string
	//计算服务调用的时间
	start := time.Now()
	doctor, err := s.doctorClient.GetDoctorByID(req.DoctorID)
	duration := time.Since(start)
	log.Printf("restAPI调用时间: %v", duration)
	if err != nil {
		s.logger.Warn("Failed to get doctor info, using default values",
			logrus.Fields{
				"doctor_id": req.DoctorID,
				"error":     err,
			})
		doctorName = fmt.Sprintf("医生%d", req.DoctorID)
		departmentName = fmt.Sprintf("科室%d", req.DepartmentID)
	} else {
		doctorName = doctor.Name
		departmentName = doctor.Department
	}

	// 创建就诊记录
	visit := &model.Visit{
		VisitNo:        generateVisitNo(),
		PatientID:      req.PatientID,
		PatientName:    req.PatientName,
		DoctorID:       req.DoctorID,
		DoctorName:     doctorName,
		DepartmentID:   req.DepartmentID,
		DepartmentName: departmentName,
		VisitDate:      req.VisitDate,
		VisitTime:      req.VisitTime,
		Status:         model.VisitStatusRegistered,
		StatusName:     model.GetVisitStatusName(model.VisitStatusRegistered),
		Description:    req.Description,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	if err := s.visitRepo.Create(visit); err != nil {
		s.logger.Error("Failed to create visit",
			logrus.Fields{
				"visit_no": visit.VisitNo,
				"error":    err,
			})
		return nil, fmt.Errorf("创建就诊记录失败: %w", err)
	}

	s.logger.Info("Visit record created successfully",
		logrus.Fields{
			"visit_no": visit.VisitNo,
			"visit_id": visit.ID,
		})

	// 自动创建支付订单
	orderID, err := s.paymentClient.CreatePayment(
		"visit", // 支付类型：挂号
		50.00,   // 挂号费用
		visit.PatientID,
		visit.DoctorID,
		visit.ID,
		"alipay", // 支付方式
		"挂号费",    // 备注
	)
	if err != nil {
		s.logger.Error("Failed to create payment order",
			logrus.Fields{
				"visit_no": visit.VisitNo,
				"error":    err,
			})
		// 支付订单创建失败不影响就诊记录创建，继续返回就诊记录
	} else {
		s.logger.Info("Payment order created successfully",
			logrus.Fields{
				"visit_no": visit.VisitNo,
				"order_id": orderID,
			})
		// 更新就诊记录的订单ID
		if err := s.visitRepo.UpdateOrderID(visit.VisitNo, orderID); err != nil {
			s.logger.Error("Failed to update visit order ID",
				logrus.Fields{
					"visit_no": visit.VisitNo,
					"order_id": orderID,
					"error":    err,
				})
		} else {
			visit.OrderID = orderID
		}
	}

	return convertToResponse(visit), nil
}

// CreateVisitGRPC 创建就诊记录（挂号）- 使用gRPC
func (s *visitServiceImpl) CreateVisitGRPC(req *model.VisitRequest) (*model.VisitResponse, error) {
	s.logger.Info("Creating visit record using gRPC",
		logrus.Fields{
			"patient_id":    req.PatientID,
			"patient_name":  req.PatientName,
			"doctor_id":     req.DoctorID,
			"department_id": req.DepartmentID,
			"visit_date":    req.VisitDate,
			"visit_time":    req.VisitTime,
		})

	// 使用gRPC获取医生信息
	var doctorName, departmentName string
	if s.doctorGRPCClient != nil {
		ctx := context.Background()
		doctor, err := s.doctorGRPCClient.GetDoctorByID(ctx, req.DoctorID)
		if err != nil {
			s.logger.Warn("Failed to get doctor info via gRPC, using default values",
				logrus.Fields{
					"doctor_id": req.DoctorID,
					"error":     err,
				})
			doctorName = fmt.Sprintf("医生%d", req.DoctorID)
			departmentName = fmt.Sprintf("科室%d", req.DepartmentID)
		} else {
			doctorName = doctor.Name
			departmentName = doctor.DepartmentName
		}
	} else {
		s.logger.Warn("Doctor gRPC client not available, using default values")
		doctorName = fmt.Sprintf("医生%d", req.DoctorID)
		departmentName = fmt.Sprintf("科室%d", req.DepartmentID)
	}

	// 创建就诊记录
	visit := &model.Visit{
		VisitNo:        generateVisitNo(),
		PatientID:      req.PatientID,
		PatientName:    req.PatientName,
		DoctorID:       req.DoctorID,
		DoctorName:     doctorName,
		DepartmentID:   req.DepartmentID,
		DepartmentName: departmentName,
		VisitDate:      req.VisitDate,
		VisitTime:      req.VisitTime,
		Status:         model.VisitStatusRegistered,
		StatusName:     model.GetVisitStatusName(model.VisitStatusRegistered),
		Description:    req.Description,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	if err := s.visitRepo.Create(visit); err != nil {
		s.logger.Error("Failed to create visit",
			logrus.Fields{
				"visit_no": visit.VisitNo,
				"error":    err,
			})
		return nil, fmt.Errorf("创建就诊记录失败: %w", err)
	}

	s.logger.Info("Visit record created successfully",
		logrus.Fields{
			"visit_no": visit.VisitNo,
			"visit_id": visit.ID,
		})

	// 使用gRPC自动创建支付订单
	if s.paymentGRPCClient != nil {
		ctx := context.Background()
		orderID, err := s.paymentGRPCClient.CreatePayment(
			ctx,
			"visit", // 支付类型：挂号
			50.00,   // 挂号费用
			visit.PatientID,
			visit.DoctorID,
			visit.ID,
			"alipay", // 支付方式
			"挂号费",    // 备注
		)
		if err != nil {
			s.logger.Error("Failed to create payment order via gRPC",
				logrus.Fields{
					"visit_no": visit.VisitNo,
					"error":    err,
				})
			// 支付订单创建失败不影响就诊记录创建，继续返回就诊记录
		} else {
			s.logger.Info("Payment order created successfully via gRPC",
				logrus.Fields{
					"visit_no": visit.VisitNo,
					"order_id": orderID,
				})
			// 更新就诊记录的订单ID
			if err := s.visitRepo.UpdateOrderID(visit.VisitNo, orderID); err != nil {
				s.logger.Error("Failed to update visit order ID",
					logrus.Fields{
						"visit_no": visit.VisitNo,
						"order_id": orderID,
						"error":    err,
					})
			} else {
				visit.OrderID = orderID
			}
		}
	} else {
		s.logger.Warn("Payment gRPC client not available, skipping payment creation")
	}

	return convertToResponse(visit), nil
}

// GetVisitByVisitNo 根据就诊号获取就诊信息
func (s *visitServiceImpl) GetVisitByVisitNo(visitNo string) (*model.VisitResponse, error) {
	visit, err := s.visitRepo.FindByVisitNo(visitNo)
	if err != nil {
		s.logger.Error("Failed to get visit by visit_no",
			logrus.Fields{
				"visit_no": visitNo,
				"error":    err,
			})
		return nil, fmt.Errorf("获取就诊记录失败: %w", err)
	}

	return convertToResponse(visit), nil
}

// GetVisitByID 根据ID获取就诊信息
func (s *visitServiceImpl) GetVisitByID(id uint) (*model.VisitResponse, error) {
	visit, err := s.visitRepo.FindByID(id)
	if err != nil {
		s.logger.Error("Failed to get visit by ID",
			logrus.Fields{
				"visit_id": id,
				"error":    err,
			})
		return nil, fmt.Errorf("获取就诊记录失败: %w", err)
	}

	return convertToResponse(visit), nil
}

// GetVisitsByPatientID 获取患者的就诊记录
func (s *visitServiceImpl) GetVisitsByPatientID(patientID uint, page, pageSize int) ([]*model.VisitResponse, int64, error) {
	visits, total, err := s.visitRepo.FindByPatientID(patientID, page, pageSize)
	if err != nil {
		s.logger.Error("Failed to get visits by patient_id",
			logrus.Fields{
				"patient_id": patientID,
				"error":      err,
			})
		return nil, 0, fmt.Errorf("获取患者就诊记录失败: %w", err)
	}

	var responses []*model.VisitResponse
	for _, visit := range visits {
		responses = append(responses, convertToResponse(visit))
	}

	return responses, total, nil
}

// GetVisitsByDoctorID 获取医生的就诊记录
func (s *visitServiceImpl) GetVisitsByDoctorID(doctorID uint, page, pageSize int) ([]*model.VisitResponse, int64, error) {
	visits, total, err := s.visitRepo.FindByDoctorID(doctorID, page, pageSize)
	if err != nil {
		s.logger.Error("Failed to get visits by doctor_id",
			logrus.Fields{
				"doctor_id": doctorID,
				"error":     err,
			})
		return nil, 0, fmt.Errorf("获取医生就诊记录失败: %w", err)
	}

	var responses []*model.VisitResponse
	for _, visit := range visits {
		responses = append(responses, convertToResponse(visit))
	}

	return responses, total, nil
}

// UpdateVisitStatus 更新就诊状态
func (s *visitServiceImpl) UpdateVisitStatus(req *model.VisitStatusUpdateRequest) (*model.VisitResponse, error) {
	s.logger.Info("Updating visit status",
		logrus.Fields{
			"visit_no": req.VisitNo,
			"status":   req.Status,
		})

	if err := s.visitRepo.UpdateStatus(req.VisitNo, req.Status, req.Diagnosis, req.Treatment, req.Remark, req.OrderID, req.PaymentID); err != nil {
		s.logger.Error("Failed to update visit status",
			logrus.Fields{
				"visit_no": req.VisitNo,
				"error":    err,
			})
		return nil, fmt.Errorf("更新就诊状态失败: %w", err)
	}

	visit, err := s.visitRepo.FindByVisitNo(req.VisitNo)
	if err != nil {
		s.logger.Error("Failed to get updated visit",
			logrus.Fields{
				"visit_no": req.VisitNo,
				"error":    err,
			})
		return nil, fmt.Errorf("获取更新后的就诊记录失败: %w", err)
	}

	s.logger.Info("Visit status updated successfully",
		logrus.Fields{
			"visit_no": req.VisitNo,
			"status":   model.GetVisitStatusName(req.Status),
		})

	return convertToResponse(visit), nil
}

// CompleteVisit 完成就诊
func (s *visitServiceImpl) CompleteVisit(visitNo string, diagnosis, treatment, remark string) (*model.VisitResponse, error) {
	req := &model.VisitStatusUpdateRequest{
		VisitNo:   visitNo,
		Status:    model.VisitStatusCompleted,
		Diagnosis: diagnosis,
		Treatment: treatment,
		Remark:    remark,
	}

	return s.UpdateVisitStatus(req)
}

// CancelVisit 取消就诊
func (s *visitServiceImpl) CancelVisit(visitNo string, remark string) (*model.VisitResponse, error) {
	req := &model.VisitStatusUpdateRequest{
		VisitNo: visitNo,
		Status:  model.VisitStatusCancelled,
		Remark:  remark,
	}

	return s.UpdateVisitStatus(req)
}

// GetVisitStats 获取就诊统计（今日/昨日就诊数及增长率）
func (s *visitServiceImpl) GetVisitStats() (*model.VisitStats, error) {
	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	tomorrowStart := todayStart.AddDate(0, 0, 1)
	yesterdayStart := todayStart.AddDate(0, 0, -1)

	todayCount, err := s.visitRepo.CountByVisitDate(todayStart, tomorrowStart)
	if err != nil {
		s.logger.Error("Failed to count today visits", logrus.Fields{"error": err})
		return nil, fmt.Errorf("统计今日就诊数失败: %w", err)
	}

	yesterdayCount, err := s.visitRepo.CountByVisitDate(yesterdayStart, todayStart)
	if err != nil {
		s.logger.Error("Failed to count yesterday visits", logrus.Fields{"error": err})
		return nil, fmt.Errorf("统计昨日就诊数失败: %w", err)
	}

	return &model.VisitStats{
		TodayCount:     todayCount,
		YesterdayCount: yesterdayCount,
		GrowthRate:     calcGrowthRate(float64(todayCount), float64(yesterdayCount)),
	}, nil
}

// calcGrowthRate 计算环比增长率（百分比，保留一位小数）
func calcGrowthRate(current, previous float64) float64 {
	if previous == 0 {
		if current > 0 {
			return 100
		}
		return 0
	}
	return math.Round((current-previous)/previous*1000) / 10
}

// ListVisits 列表查询就诊记录
func (s *visitServiceImpl) ListVisits(req *model.VisitQueryRequest) ([]*model.VisitResponse, int64, error) {
	visits, total, err := s.visitRepo.List(req)
	if err != nil {
		s.logger.Error("Failed to list visits",
			logrus.Fields{
				"request": req,
				"error":   err,
			})
		return nil, 0, fmt.Errorf("查询就诊记录列表失败: %w", err)
	}

	var responses []*model.VisitResponse
	for _, visit := range visits {
		responses = append(responses, convertToResponse(visit))
	}

	return responses, total, nil
}
