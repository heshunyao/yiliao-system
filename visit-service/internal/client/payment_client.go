package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/hashicorp/consul/api"
	"github.com/sirupsen/logrus"
)

// PaymentRequest 支付请求
type PaymentRequest struct {
	PaymentType    string  `json:"paymentType"`
	Amount         float64 `json:"amount"`
	PatientID      uint    `json:"patientId"`
	DoctorID       uint    `json:"doctorId"`
	VisitID        uint    `json:"visitId"`
	PrescriptionID uint    `json:"prescriptionId"`
	PaymentMethod  string  `json:"paymentMethod"`
	Remark         string  `json:"remark"`
}

// PaymentResponse 支付响应
type PaymentResponse struct {
	OrderID string `json:"orderId"`
	PayURL  string `json:"payUrl"`
}

// paymentClient 支付服务客户端
type paymentClient struct {
	consulClient *api.Client
	logger       *logrus.Logger
	fallbackAddr string
	httpClient   *http.Client
}

// NewPaymentClient 创建支付服务客户端
// fallbackAddr 为 Consul 不可用时的静态地址（host:port）
func NewPaymentClient(consulClient *api.Client, logger *logrus.Logger, fallbackAddr string) PaymentServiceAPI {
	return &paymentClient{
		consulClient: consulClient,
		logger:       logger,
		fallbackAddr: fallbackAddr,
		httpClient:   &http.Client{Timeout: 10 * time.Second},
	}
}

// resolveAddress 获取支付服务地址：优先 Consul，其次静态配置
func (c *paymentClient) resolveAddress() (string, error) {
	if c.consulClient != nil {
		services, _, err := c.consulClient.Health().Service("payment-service", "", true, nil)
		if err == nil && len(services) > 0 {
			service := services[0].Service
			return fmt.Sprintf("http://%s:%d", service.Address, service.Port), nil
		}
		if err != nil {
			c.logger.Warn("Failed to resolve payment service from consul, falling back to static address",
				logrus.Fields{"error": err})
		}
	}

	if c.fallbackAddr != "" {
		return "http://" + c.fallbackAddr, nil
	}

	return "", fmt.Errorf("no available address for service: payment-service")
}

// CreatePayment 创建支付订单
func (c *paymentClient) CreatePayment(paymentType string, amount float64, patientID uint, doctorID uint, visitID uint, paymentMethod string, remark string) (string, error) {
	// 获取支付服务地址
	serviceAddr, err := c.resolveAddress()
	if err != nil {
		return "", err
	}

	// 构建请求URL
	url := serviceAddr + "/api/v1/payments"

	// 创建请求数据
	req := PaymentRequest{
		PaymentType:   paymentType,
		Amount:        amount,
		PatientID:     patientID,
		DoctorID:      doctorID,
		VisitID:       visitID,
		PaymentMethod: paymentMethod,
		Remark:        remark,
	}

	// 序列化请求数据
	jsonData, err := json.Marshal(req)
	if err != nil {
		return "", fmt.Errorf("failed to marshal payment request: %w", err)
	}

	// 发送POST请求
	body, err := c.sendRequest("POST", url, jsonData)
	if err != nil {
		return "", fmt.Errorf("failed to create payment: %w", err)
	}

	// 解析统一响应体 {code,message,data}
	var result struct {
		Code    int              `json:"code"`
		Message string           `json:"message"`
		Data    *PaymentResponse `json:"data"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("failed to unmarshal payment response: %w", err)
	}
	if result.Code != 0 {
		return "", fmt.Errorf("payment service error: code=%d message=%s", result.Code, result.Message)
	}
	if result.Data == nil || result.Data.OrderID == "" {
		return "", fmt.Errorf("payment service returned empty orderId")
	}

	return result.Data.OrderID, nil
}

// sendRequest 发送HTTP请求
func (c *paymentClient) sendRequest(method, url string, data []byte) ([]byte, error) {
	req, err := http.NewRequest(method, url, bytes.NewBuffer(data))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	// 创建成功返回 201，兼容 200
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("payment service returned status %d: %s", resp.StatusCode, string(body))
	}

	return body, nil
}
