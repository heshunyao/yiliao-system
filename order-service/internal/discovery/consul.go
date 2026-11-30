package discovery

import (
	"fmt"
	"time"

	"github.com/hashicorp/consul/api"
	"github.com/sirupsen/logrus"
)

// ConsulService Consul服务发现
type ConsulService struct {
	client        *api.Client
	serviceName   string
	serviceID     string
	servicePort   int
	serviceAddr   string
	checkInterval time.Duration
	logger        *logrus.Logger
}

// NewConsulService 创建Consul服务实例
func NewConsulService(addr, serviceName, serviceID string, servicePort int, serviceAddr string, checkInterval string, logger *logrus.Logger) (*ConsulService, error) {
	config := api.DefaultConfig()
	config.Address = addr
	
	client, err := api.NewClient(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create consul client: %w", err)
	}
	
	interval, err := time.ParseDuration(checkInterval)
	if err != nil {
		interval = 10 * time.Second
	}
	
	return &ConsulService{
		client:        client,
		serviceName:   serviceName,
		serviceID:     serviceID,
		servicePort:   servicePort,
		serviceAddr:   serviceAddr,
		checkInterval: interval,
		logger:        logger,
	}, nil
}

// RegisterService 注册服务
func (c *ConsulService) RegisterService() error {
	// 创建健康检查
	check := &api.AgentServiceCheck{
		HTTP:                           fmt.Sprintf("http://%s:%d/api/v1/health", c.serviceAddr, c.servicePort),
		Interval:                       c.checkInterval.String(),
		Timeout:                        "5s",
		DeregisterCriticalServiceAfter: "1m",
	}
	
	// 创建服务注册信息
	registration := &api.AgentServiceRegistration{
		ID:      c.serviceID,
		Name:    c.serviceName,
		Port:    c.servicePort,
		Address: c.serviceAddr,
		Check:   check,
		Tags:    []string{"order-service", "v1"},
	}
	
	// 注册服务
	if err := c.client.Agent().ServiceRegister(registration); err != nil {
		return fmt.Errorf("failed to register service: %w", err)
	}
	
	c.logger.Infof("Service registered: %s (ID: %s)", c.serviceName, c.serviceID)
	return nil
}

// DeregisterService 注销服务
func (c *ConsulService) DeregisterService() error {
	if err := c.client.Agent().ServiceDeregister(c.serviceID); err != nil {
		return fmt.Errorf("failed to deregister service: %w", err)
	}
	
	c.logger.Infof("Service deregistered: %s (ID: %s)", c.serviceName, c.serviceID)
	return nil
}

// GetServiceAddress 获取服务地址
func (c *ConsulService) GetServiceAddress(serviceName string) (string, error) {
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

// ListServices 列出所有服务
func (c *ConsulService) ListServices() ([]*api.AgentService, error) {
	services, err := c.client.Agent().Services()
	if err != nil {
		return nil, fmt.Errorf("failed to list services: %w", err)
	}
	
	var result []*api.AgentService
	for _, service := range services {
		result = append(result, service)
	}
	
	return result, nil
}
