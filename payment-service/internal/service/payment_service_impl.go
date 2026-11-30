package service

import (
	"errors"
	"fmt"
	"math"
	"payment-service/internal/client"
	"payment-service/internal/model"
	"payment-service/internal/repository"
	"time"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

// paymentServiceImpl 支付服务实现
type paymentServiceImpl struct {
	paymentRepo  repository.PaymentRepository
	alipayClient client.AlipayClient
	visitClient  client.VisitServiceAPI
	logger       *logrus.Logger
	mockEnabled  bool
}

// NewPaymentService 创建支付服务实例
func NewPaymentService(paymentRepo repository.PaymentRepository, alipayClient client.AlipayClient, visitClient client.VisitServiceAPI, logger *logrus.Logger, mockEnabled bool) PaymentService {
	return &paymentServiceImpl{
		paymentRepo:  paymentRepo,
		alipayClient: alipayClient,
		visitClient:  visitClient,
		logger:       logger,
		mockEnabled:  mockEnabled,
	}
}

// convertPaymentType 将字符串支付类型转换为整数
func (s *paymentServiceImpl) convertPaymentType(paymentType string) (int, error) {
	switch paymentType {
	case model.PaymentTypeRegistrationStr:
		return model.PaymentTypeRegistration, nil
	case model.PaymentTypeDrugStr:
		return model.PaymentTypeDrug, nil
	default:
		return 0, errors.New("invalid payment type")
	}
}

// CreatePayment 创建支付订单
func (s *paymentServiceImpl) CreatePayment(req *model.PaymentRequest) (*model.PaymentResponse, error) {
	// 生成订单号
	orderID := fmt.Sprintf("PAY%s", uuid.New().String()[:10])

	// 转换支付类型
	paymentType, err := s.convertPaymentType(req.PaymentType)
	if err != nil {
		return nil, err
	}

	// 创建支付记录
	payment := &model.Payment{
		OrderID:        orderID,
		PaymentType:    paymentType,
		Amount:         req.Amount,
		PatientID:      req.PatientID,
		DoctorID:       req.DoctorID,
		VisitID:        req.VisitID,
		PrescriptionID: req.PrescriptionID,
		PaymentMethod:  req.PaymentMethod,
		Status:         model.PaymentStatusPending,
		Remark:         req.Remark,
	}

	// 保存支付记录
	if err := s.paymentRepo.Create(payment); err != nil {
		return nil, fmt.Errorf("failed to create payment: %w", err)
	}

	// 根据支付方式创建支付链接
	var payURL string

	if s.mockEnabled {
		// 使用模拟支付
		payURL = fmt.Sprintf("/api/v1/payments/mock/pay?order_id=%s", orderID)
		s.logger.Info("Using mock payment", logrus.Fields{"order_id": orderID})
	} else if req.PaymentMethod == "alipay" {
		// 获取支付主题
		subject := s.getPaymentSubject(paymentType)
		body := fmt.Sprintf("患者ID: %d, 金额: %.2f", req.PatientID, req.Amount)

		var alipayErr error
		payURL, alipayErr = s.alipayClient.CreatePayment(orderID, req.Amount, subject, body)
		if alipayErr != nil {
			return nil, fmt.Errorf("failed to create alipay payment: %w", alipayErr)
		}
	}

	// 构建响应
	response := s.convertToResponse(payment)
	response.PayURL = payURL

	return response, nil
}

// GetPaymentByOrderID 根据订单号获取支付信息
func (s *paymentServiceImpl) GetPaymentByOrderID(orderID string) (*model.PaymentResponse, error) {
	payment, err := s.paymentRepo.FindByOrderID(orderID)
	if err != nil {
		return nil, err
	}

	return s.convertToResponse(payment), nil
}

// GetPaymentsByPatientID 根据患者ID获取支付列表
func (s *paymentServiceImpl) GetPaymentsByPatientID(patientID uint, page, pageSize int) ([]model.PaymentResponse, int64, error) {
	payments, total, err := s.paymentRepo.FindByPatientID(patientID, page, pageSize)
	if err != nil {
		return nil, 0, err
	}

	var responses []model.PaymentResponse
	for _, payment := range payments {
		responses = append(responses, *s.convertToResponse(&payment))
	}

	return responses, total, nil
}

// GetPaymentsByPaymentType 根据支付类型获取支付列表
func (s *paymentServiceImpl) GetPaymentsByPaymentType(paymentType int, page, pageSize int) ([]model.PaymentResponse, int64, error) {
	payments, total, err := s.paymentRepo.FindByPaymentType(paymentType, page, pageSize)
	if err != nil {
		return nil, 0, err
	}

	var responses []model.PaymentResponse
	for _, payment := range payments {
		responses = append(responses, *s.convertToResponse(&payment))
	}

	return responses, total, nil
}

// GetPaymentsByStatus 根据状态获取支付列表
func (s *paymentServiceImpl) GetPaymentsByStatus(status int, page, pageSize int) ([]model.PaymentResponse, int64, error) {
	payments, total, err := s.paymentRepo.FindByStatus(status, page, pageSize)
	if err != nil {
		return nil, 0, err
	}

	var responses []model.PaymentResponse
	for _, payment := range payments {
		responses = append(responses, *s.convertToResponse(&payment))
	}

	return responses, total, nil
}

// ListPayments 获取支付列表
func (s *paymentServiceImpl) ListPayments(page, pageSize int) ([]model.PaymentResponse, int64, error) {
	payments, total, err := s.paymentRepo.FindAll(page, pageSize)
	if err != nil {
		return nil, 0, err
	}

	var responses []model.PaymentResponse
	for _, payment := range payments {
		responses = append(responses, *s.convertToResponse(&payment))
	}

	return responses, total, nil
}

// HandleAlipayNotify 处理支付宝回调通知
func (s *paymentServiceImpl) HandleAlipayNotify(notifyReq *model.AlipayNotifyRequest) error {
	// 验证通知签名
	valid, err := s.alipayClient.VerifyNotify(notifyReq)
	if err != nil || !valid {
		return fmt.Errorf("invalid alipay notify: %w", err)
	}

	// 更新支付状态
	var status int
	switch notifyReq.TradeStatus {
	case "TRADE_SUCCESS", "TRADE_FINISHED":
		status = model.PaymentStatusSuccess
	case "TRADE_CLOSED":
		status = model.PaymentStatusCancelled
	default:
		return errors.New("unsupported trade status")
	}

	if err := s.paymentRepo.UpdateStatus(notifyReq.OutTradeNo, status, notifyReq.TradeNo); err != nil {
		return fmt.Errorf("failed to update payment status: %w", err)
	}

	s.logger.Infof("Alipay notify processed: order=%s, trade_no=%s, status=%d",
		notifyReq.OutTradeNo, notifyReq.TradeNo, status)

	return nil
}

// HandleAlipayReturn 处理支付宝同步返回
func (s *paymentServiceImpl) HandleAlipayReturn(returnReq *model.AlipayReturnRequest) (*model.PaymentResponse, error) {
	// 验证返回签名
	valid, err := s.alipayClient.VerifyReturn(returnReq)
	if err != nil || !valid {
		return nil, fmt.Errorf("invalid alipay return: %w", err)
	}

	// 查询支付状态
	payment, err := s.paymentRepo.FindByOrderID(returnReq.OutTradeNo)
	if err != nil {
		return nil, fmt.Errorf("payment not found: %w", err)
	}

	// 如果支付状态还是待支付，查询最新状态
	if payment.Status == model.PaymentStatusPending {
		tradeStatus, err := s.alipayClient.QueryPayment(returnReq.OutTradeNo)
		if err != nil {
			return nil, fmt.Errorf("failed to query payment status: %w", err)
		}

		var status int
		switch tradeStatus {
		case "TRADE_SUCCESS", "TRADE_FINISHED":
			status = model.PaymentStatusSuccess
		case "TRADE_CLOSED":
			status = model.PaymentStatusCancelled
		default:
			status = model.PaymentStatusFailed
		}

		if err := s.paymentRepo.UpdateStatus(returnReq.OutTradeNo, status, returnReq.TradeNo); err != nil {
			return nil, fmt.Errorf("failed to update payment status: %w", err)
		}

		// 重新获取支付记录
		payment, err = s.paymentRepo.FindByOrderID(returnReq.OutTradeNo)
		if err != nil {
			return nil, err
		}
	}

	return s.convertToResponse(payment), nil
}

// CancelPayment 取消支付
func (s *paymentServiceImpl) CancelPayment(orderID string) error {
	payment, err := s.paymentRepo.FindByOrderID(orderID)
	if err != nil {
		return err
	}

	if payment.Status != model.PaymentStatusPending {
		return errors.New("payment cannot be cancelled")
	}

	// 调用支付宝取消支付
	if payment.PaymentMethod == "alipay" {
		success, err := s.alipayClient.CancelPayment(orderID)
		if err != nil || !success {
			return fmt.Errorf("failed to cancel alipay payment: %w", err)
		}
	}

	// 更新支付状态
	if err := s.paymentRepo.UpdateStatus(orderID, model.PaymentStatusCancelled, ""); err != nil {
		return fmt.Errorf("failed to update payment status: %w", err)
	}

	s.logger.Infof("Payment cancelled: order=%s", orderID)
	return nil
}

// RefundPayment 退款
func (s *paymentServiceImpl) RefundPayment(orderID string, refundAmount float64, refundReason string) error {
	payment, err := s.paymentRepo.FindByOrderID(orderID)
	if err != nil {
		return err
	}

	if payment.Status != model.PaymentStatusSuccess {
		return errors.New("payment is not in success status")
	}

	if refundAmount > payment.Amount {
		return errors.New("refund amount exceeds payment amount")
	}

	// 调用支付宝退款
	if payment.PaymentMethod == "alipay" {
		success, err := s.alipayClient.RefundPayment(orderID, refundAmount, refundReason)
		if err != nil || !success {
			return fmt.Errorf("failed to refund alipay payment: %w", err)
		}
	}

	// 更新支付记录（这里可以添加退款记录，简化处理）
	payment.Remark = fmt.Sprintf("%s\n退款: %.2f, 原因: %s", payment.Remark, refundAmount, refundReason)
	if err := s.paymentRepo.Update(payment); err != nil {
		return fmt.Errorf("failed to update payment: %w", err)
	}

	s.logger.Infof("Payment refunded: order=%s, amount=%.2f", orderID, refundAmount)
	return nil
}

// MockPay 模拟支付
// GetPaymentStats 获取支付统计（今日/昨日收入及增长率）
func (s *paymentServiceImpl) GetPaymentStats() (*model.PaymentStats, error) {
	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	tomorrowStart := todayStart.AddDate(0, 0, 1)
	yesterdayStart := todayStart.AddDate(0, 0, -1)

	todayIncome, err := s.paymentRepo.SumPaidAmountBetween(todayStart, tomorrowStart)
	if err != nil {
		s.logger.Error("Failed to sum today income", logrus.Fields{"error": err})
		return nil, fmt.Errorf("统计今日收入失败: %w", err)
	}

	yesterdayIncome, err := s.paymentRepo.SumPaidAmountBetween(yesterdayStart, todayStart)
	if err != nil {
		s.logger.Error("Failed to sum yesterday income", logrus.Fields{"error": err})
		return nil, fmt.Errorf("统计昨日收入失败: %w", err)
	}

	return &model.PaymentStats{
		TodayIncome:     todayIncome,
		YesterdayIncome: yesterdayIncome,
		GrowthRate:      calcPaymentGrowthRate(todayIncome, yesterdayIncome),
	}, nil
}

// calcPaymentGrowthRate 计算环比增长率（百分比，保留一位小数）
func calcPaymentGrowthRate(current, previous float64) float64 {
	if previous == 0 {
		if current > 0 {
			return 100
		}
		return 0
	}
	return math.Round((current-previous)/previous*1000) / 10
}

func (s *paymentServiceImpl) MockPay(orderID string) (*model.PaymentResponse, error) {
	if !s.mockEnabled {
		return nil, errors.New("mock payment is not enabled")
	}

	s.logger.Info("Processing mock payment", logrus.Fields{"order_id": orderID})

	// 查询支付记录
	payment, err := s.paymentRepo.FindByOrderID(orderID)
	if err != nil {
		return nil, fmt.Errorf("payment not found: %w", err)
	}

	if payment.Status != model.PaymentStatusPending {
		return nil, errors.New("payment is not in pending status")
	}

	// 生成模拟交易ID
	transactionID := fmt.Sprintf("MOCK%s", uuid.New().String()[:16])

	// 更新支付状态为成功
	if err := s.paymentRepo.UpdateStatus(orderID, model.PaymentStatusSuccess, transactionID); err != nil {
		return nil, fmt.Errorf("failed to update payment status: %w", err)
	}

	// 重新获取支付记录
	payment, err = s.paymentRepo.FindByOrderID(orderID)
	if err != nil {
		return nil, err
	}

	// 如果是挂号支付，更新就诊记录的支付ID
	if payment.PaymentType == model.PaymentTypeRegistration && payment.VisitID > 0 {
		if err := s.visitClient.UpdatePaymentID(payment.VisitID, orderID); err != nil {
			s.logger.Error("Failed to update visit payment ID",
				logrus.Fields{
					"visit_id": payment.VisitID,
					"order_id": orderID,
					"error":    err,
				})
			// 支付成功但更新就诊记录失败，不影响支付流程
		} else {
			s.logger.Info("Visit payment ID updated",
				logrus.Fields{
					"visit_id": payment.VisitID,
					"order_id": orderID,
				})
		}
	}

	s.logger.Info("Mock payment completed", logrus.Fields{
		"order_id":       orderID,
		"transaction_id": transactionID,
		"amount":         payment.Amount,
	})

	return s.convertToResponse(payment), nil
}

// getPaymentSubject 获取支付主题
func (s *paymentServiceImpl) getPaymentSubject(paymentType int) string {
	switch paymentType {
	case model.PaymentTypeRegistration:
		return "挂号费支付"
	case model.PaymentTypeDrug:
		return "药品费用支付"
	default:
		return "医疗费用支付"
	}
}

// convertToResponse 将支付模型转换为响应模型
func (s *paymentServiceImpl) convertToResponse(payment *model.Payment) *model.PaymentResponse {
	statusText := s.getStatusText(payment.Status)

	return &model.PaymentResponse{
		ID:             payment.ID,
		OrderID:        payment.OrderID,
		PaymentType:    payment.PaymentType,
		Amount:         payment.Amount,
		PatientID:      payment.PatientID,
		DoctorID:       payment.DoctorID,
		VisitID:        payment.VisitID,
		PrescriptionID: payment.PrescriptionID,
		PaymentMethod:  payment.PaymentMethod,
		TransactionID:  payment.TransactionID,
		Status:         payment.Status,
		StatusText:     statusText,
		Remark:         payment.Remark,
		CreatedAt:      payment.CreatedAt,
		UpdatedAt:      payment.UpdatedAt,
	}
}

// getStatusText 获取状态文本
func (s *paymentServiceImpl) getStatusText(status int) string {
	switch status {
	case model.PaymentStatusPending:
		return "待支付"
	case model.PaymentStatusSuccess:
		return "支付成功"
	case model.PaymentStatusFailed:
		return "支付失败"
	case model.PaymentStatusCancelled:
		return "已取消"
	default:
		return "未知状态"
	}
}
