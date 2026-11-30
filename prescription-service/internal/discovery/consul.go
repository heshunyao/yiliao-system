package discovery

import (
	"fmt"
	"prescription-service/internal/config"
	"time"

	"github.com/hashicorp/consul/api"
	"github.com/sirupsen/logrus"
)

// ConsulClient Consul客户端
type ConsulClient struct {
	client *api.Client
	logger *logrus.Logger
}

// NewConsulClient 创建Consul客户端实例
func NewConsulClient(address string, logger *logrus.Logger) (*ConsulClient, error) {
	config := api.DefaultConfig()
	config.Address = address
	
	client, err := api.NewClient(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create consul client: %w", err)
	}
	
	return &ConsulClient{
		client: client,
		logger: logger,
	}, nil
}

// RegisterService 注册服务到Consul
func (c *ConsulClient) RegisterService(cfg *config.Config) error {
	checkInterval, err := time.ParseDuration(cfg.Consul.CheckInterval)
	if err != nil {
		checkInterval = 10 * time.Second
	}
	
	timeout, err := time.ParseDuration(cfg.Consul.Timeout)
	if err != nil {
		timeout = 5 * time.Second
	}
	
	registration := &api.AgentServiceRegistration{
		ID:      cfg.Consul.ServiceID,
		Name:    cfg.Consul.ServiceName,
		Port:    cfg.Consul.ServicePort,
		Address: cfg.Consul.ServiceAddress,
		Check: &api.AgentServiceCheck{
			HTTP:                           fmt.Sprintf("http://%s:%d/health", cfg.Consul.ServiceAddress, cfg.Consul.ServicePort),
			Interval:                       checkInterval.String(),
			Timeout:                        timeout.String(),
			DeregisterCriticalServiceAfter: "1m",
		},
	}
	
	if err := c.client.Agent().ServiceRegister(registration); err != nil {
		return fmt.Errorf("failed to register service: %w", err)
	}
	
	c.logger.Infof("Service registered successfully: %s", cfg.Consul.ServiceName)
	return nil
}

// DeregisterService 从Consul注销服务
func (c *ConsulClient) DeregisterService(serviceID string) error {
	if err := c.client.Agent().ServiceDeregister(serviceID); err != nil {
		return fmt.Errorf("failed to deregister service: %w", err)
	}
	
	c.logger.Infof("Service deregistered successfully: %s", serviceID)
	return nil
}

// GetServiceAddress 获取服务地址
func (c *ConsulClient) GetServiceAddress(serviceName string) (string, error) {
	services, _, err := c.client.Health().Service(serviceName, "", true, nil)
	if err != nil {
		return "", fmt.Errorf("failed to get service: %w", err)
	}
	
	if len(services) == 0 {
		return "", fmt.Errorf("no healthy service found: %s", serviceName)
	}
	
	service := services[0].Service
	return fmt.Sprintf("%s:%d", service.Address, service.Port), nil
}
