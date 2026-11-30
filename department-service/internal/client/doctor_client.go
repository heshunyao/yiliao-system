package client

import (
	"department-service/internal/discovery"
	"department-service/internal/model"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/sirupsen/logrus"
)

// API路径常量定义
const (
	// DoctorServiceName 服务名称
	DoctorServiceName = "doctor-service"
	// APIPathDoctorsByDepartment 获取医生列表接口路径
	APIPathDoctorsByDepartment = "/api/v1/doctors"
)

// DoctorServiceClient 实现DoctorServiceAPI接口的客户端
type DoctorServiceClient struct {
	consulClient *discovery.ConsulClient
	logger       *logrus.Logger
	httpClient   *http.Client
}

// NewDoctorServiceClient 创建doctor-service客户端实例
func NewDoctorServiceClient(consulClient *discovery.ConsulClient, logger *logrus.Logger) DoctorServiceAPI {
	return &DoctorServiceClient{
		consulClient: consulClient,
		logger:       logger,
		httpClient:   &http.Client{Timeout: 5 * time.Second},
	}
}

// GetDoctorsByDepartment 根据科室名称获取医生列表
// GET /api/v1/doctors?department={department}
func (c *DoctorServiceClient) GetDoctorsByDepartment(department string) ([]model.DoctorInfo, error) {
	// 通过服务发现获取doctor-service地址，未启用 Consul 时使用默认地址
	serviceAddr := "localhost:8002"
	if c.consulClient != nil {
		addr, err := c.consulClient.GetServiceAddress(DoctorServiceName)
		if err != nil {
			c.logger.WithFields(logrus.Fields{
				"department": department,
				"error":      err.Error(),
			}).Warn("Failed to get doctor-service address from consul, using fallback address")
		} else if addr != "" {
			serviceAddr = addr
		}
	}

	// 构建请求URL，使用url包来处理查询参数
	baseURL := fmt.Sprintf("http://%s%s", serviceAddr, APIPathDoctorsByDepartment)
	parsedURL, err := url.Parse(baseURL)
	if err != nil {
		return nil, fmt.Errorf("invalid URL: %w", err)
	}

	// 设置查询参数
	params := url.Values{}
	params.Add("department", department)
	parsedURL.RawQuery = params.Encode()
	finalURL := parsedURL.String()

	c.logger.WithFields(logrus.Fields{
		"department": department,
		"url":        finalURL,
	}).Info("Calling doctor-service GetDoctorsByDepartment API")

	// 发送HTTP请求
	resp, err := c.httpClient.Get(finalURL)
	if err != nil {
		c.logger.WithFields(logrus.Fields{
			"department": department,
			"url":        finalURL,
			"error":      err.Error(),
		}).Error("Failed to call doctor-service API")
		return nil, fmt.Errorf("failed to call doctor-service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		c.logger.WithFields(logrus.Fields{
			"department": department,
			"url":        finalURL,
			"status":     resp.StatusCode,
		}).Error("doctor-service API returned non-OK status")
		return nil, fmt.Errorf("doctor-service returned status: %d", resp.StatusCode)
	}

	// 解析响应
	var response struct {
		Code int `json:"code"`
		Data struct {
			List []struct {
				ID     uint   `json:"id"`
				Name   string `json:"name"`
				Title  string `json:"title"`
				Status int    `json:"status"`
			} `json:"list"`
		} `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		c.logger.WithFields(logrus.Fields{
			"department": department,
			"url":        finalURL,
			"error":      err.Error(),
		}).Error("Failed to decode doctor-service response")
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	// 转换为DoctorInfo
	doctors := make([]model.DoctorInfo, len(response.Data.List))
	for i, doc := range response.Data.List {
		doctors[i] = model.DoctorInfo{
			ID:     doc.ID,
			Name:   doc.Name,
			Title:  doc.Title,
			Status: doc.Status,
		}
	}

	c.logger.WithFields(logrus.Fields{
		"department": department,
		"count":      len(doctors),
	}).Info("Successfully retrieved doctors from doctor-service")

	return doctors, nil
}