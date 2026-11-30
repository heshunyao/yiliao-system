package client

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
	"visit-service/internal/model"

	"github.com/hashicorp/consul/api"
	"github.com/sirupsen/logrus"
)

// DoctorClient 医生服务客户端
type DoctorClient struct {
	consulClient *api.Client
	logger       *logrus.Logger
	fallbackAddr string
	httpClient   *http.Client
}

// NewDoctorClient 创建医生服务客户端
// fallbackAddr 为 Consul 不可用时的静态地址（host:port）
func NewDoctorClient(consulClient *api.Client, logger *logrus.Logger, fallbackAddr string) DoctorServiceAPI {
	return &DoctorClient{
		consulClient: consulClient,
		logger:       logger,
		fallbackAddr: fallbackAddr,
		httpClient:   &http.Client{Timeout: 5 * time.Second},
	}
}

// GetServiceAddress 获取服务地址：优先 Consul，其次静态配置
func (c *DoctorClient) GetServiceAddress(serviceName string) (string, error) {
	if c.consulClient != nil {
		services, _, err := c.consulClient.Health().Service(serviceName, "", true, nil)
		if err == nil && len(services) > 0 {
			service := services[0].Service
			return fmt.Sprintf("http://%s:%d", service.Address, service.Port), nil
		}
		if err != nil {
			c.logger.Warn("Failed to resolve service from consul, falling back to static address",
				logrus.Fields{"service": serviceName, "error": err})
		}
	}

	if c.fallbackAddr != "" {
		return "http://" + c.fallbackAddr, nil
	}

	return "", fmt.Errorf("no available address for service: %s", serviceName)
}

// GetDoctorByID 根据ID获取医生信息
func (c *DoctorClient) GetDoctorByID(doctorID uint) (*model.DoctorInfo, error) {
	serviceAddr, err := c.GetServiceAddress("doctor-service")
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("%s/api/v1/doctors/%d", serviceAddr, doctorID)

	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to call doctor service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("doctor service returned status: %d", resp.StatusCode)
	}

	var result struct {
		Code int                `json:"code"`
		Data *model.DoctorInfo  `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if result.Code != 0 {
		return nil, fmt.Errorf("doctor service error: %d", result.Code)
	}

	return result.Data, nil
}

// GetDoctorsByDepartment 根据科室获取医生列表
func (c *DoctorClient) GetDoctorsByDepartment(departmentID uint) ([]*model.DoctorInfo, error) {
	serviceAddr, err := c.GetServiceAddress("doctor-service")
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("%s/api/v1/doctors/department/%d", serviceAddr, departmentID)

	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to call doctor service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("doctor service returned status: %d", resp.StatusCode)
	}

	var result struct {
		Code int                 `json:"code"`
		Data []*model.DoctorInfo `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if result.Code != 0 {
		return nil, fmt.Errorf("doctor service error: %d", result.Code)
	}

	return result.Data, nil
}
