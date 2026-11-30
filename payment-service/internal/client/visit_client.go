package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	pkginit "yiliao_system/pkg/init"

	"github.com/sirupsen/logrus"
)

// VisitUpdatePaymentRequest 更新就诊支付ID请求
type VisitUpdatePaymentRequest struct {
	VisitID   uint   `json:"visitId"`
	PaymentID string `json:"paymentId"`
}

// visitClient 就诊服务客户端
type visitClient struct {
	logger       *logrus.Logger
	fallbackAddr string
	httpClient   *http.Client
}

// NewVisitClient 创建就诊服务客户端
// fallbackAddr 为 Consul 不可用时的静态地址（host:port）
func NewVisitClient(fallbackAddr string) VisitServiceAPI {
	logger := logrus.New()
	logger.SetLevel(logrus.InfoLevel)
	logger.SetFormatter(&logrus.TextFormatter{
		FullTimestamp: true,
	})

	return &visitClient{
		logger:       logger,
		fallbackAddr: fallbackAddr,
		httpClient:   &http.Client{Timeout: 5 * time.Second},
	}
}

// resolveAddress 获取就诊服务地址：优先 Consul，其次静态配置
func (c *visitClient) resolveAddress() (string, error) {
	if consulClient := pkginit.GetConsul(); consulClient != nil {
		addr, err := consulClient.GetServiceAddress("visit-service")
		if err == nil && addr != "" {
			return "http://" + addr, nil
		}
		if err != nil {
			c.logger.Warnf("Failed to resolve visit service from consul, falling back to static address: %v", err)
		}
	}

	if c.fallbackAddr != "" {
		return "http://" + c.fallbackAddr, nil
	}

	return "", fmt.Errorf("no available address for service: visit-service")
}

// UpdatePaymentID 更新就诊记录的支付ID
func (c *visitClient) UpdatePaymentID(visitID uint, paymentID string) error {
	// 获取就诊服务地址
	serviceAddr, err := c.resolveAddress()
	if err != nil {
		return err
	}

	// 构建请求URL
	url := serviceAddr + "/api/v1/visits/payment"

	// 创建请求数据
	req := VisitUpdatePaymentRequest{
		VisitID:   visitID,
		PaymentID: paymentID,
	}

	// 序列化请求数据
	jsonData, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("failed to marshal visit update request: %w", err)
	}

	// 发送POST请求
	resp, err := c.sendRequest("POST", url, jsonData)
	if err != nil {
		return fmt.Errorf("failed to update visit payment ID: %w", err)
	}

	// 解析统一响应体 {code,message,data}
	var result struct {
		Code    int         `json:"code"`
		Message string      `json:"message"`
		Data    interface{} `json:"data"`
	}

	if err := json.Unmarshal(resp, &result); err != nil {
		return fmt.Errorf("failed to unmarshal visit response: %w", err)
	}

	if result.Code != 0 {
		return fmt.Errorf("visit service returned error: code=%d message=%s", result.Code, result.Message)
	}

	return nil
}

// sendRequest 发送HTTP请求
func (c *visitClient) sendRequest(method, url string, data []byte) ([]byte, error) {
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

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("visit service returned status %d: %s", resp.StatusCode, string(body))
	}

	return body, nil
}
