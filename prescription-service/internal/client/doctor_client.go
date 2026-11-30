package client

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"prescription-service/internal/discovery"
	"time"

	"github.com/sirupsen/logrus"
)

const (
	doctorServiceName = "doctor-service"
	doctorAPIPath     = "/api/v1/doctors"
)

// DoctorClient 医生服务客户端
type DoctorClient struct {
	consulClient *discovery.ConsulClient
	logger       *logrus.Logger
	fallbackAddr string
	httpClient   *http.Client
}

// NewDoctorClient 创建医生服务客户端实例
// consulClient 可为 nil，此时使用 fallbackAddr 静态地址
func NewDoctorClient(consulClient *discovery.ConsulClient, logger *logrus.Logger, fallbackAddr string) *DoctorClient {
	return &DoctorClient{
		consulClient: consulClient,
		logger:       logger,
		fallbackAddr: fallbackAddr,
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

// resolveAddress 解析医生服务地址：优先 Consul，其次静态配置
func (c *DoctorClient) resolveAddress() (string, error) {
	if c.consulClient != nil {
		if addr, err := c.consulClient.GetServiceAddress(doctorServiceName); err == nil && addr != "" {
			return addr, nil
		}
		c.logger.Warn("consul lookup for doctor-service failed, fallback to static address")
	}

	if c.fallbackAddr == "" {
		return "", fmt.Errorf("doctor service address not configured")
	}

	return c.fallbackAddr, nil
}

// GetDoctorByID 根据ID获取医生信息
func (c *DoctorClient) GetDoctorByID(id uint) (*DoctorInfo, error) {
	serviceAddr, err := c.resolveAddress()
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("http://%s%s/%d", serviceAddr, doctorAPIPath, id)

	resp, err := c.httpClient.Get(url)
	if err != nil {
		c.logger.WithError(err).Errorf("Failed to call doctor service: %s", url)
		return nil, fmt.Errorf("failed to call doctor service: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应体
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		c.logger.WithError(err).Error("Failed to read response body")
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// 检查响应状态码
	if resp.StatusCode != http.StatusOK {
		c.logger.Errorf("Doctor service returned non-OK status: %d, body: %s", resp.StatusCode, string(body))
		return nil, fmt.Errorf("doctor service returned status %d", resp.StatusCode)
	}

	// 解析响应（doctor-service 返回 {"code":200,"data":{...}} 包装结构）
	var result struct {
		Code int        `json:"code"`
		Data DoctorInfo `json:"data"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		c.logger.WithError(err).Error("Failed to unmarshal doctor response")
		return nil, fmt.Errorf("failed to parse doctor response: %w", err)
	}

	return &result.Data, nil
}
