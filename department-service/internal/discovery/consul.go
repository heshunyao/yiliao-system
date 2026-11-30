package discovery

import (
	"department-service/internal/config"
	"fmt"
	"math/rand"
	"sync"
	"time"

	"github.com/hashicorp/consul/api"
	"github.com/sirupsen/logrus"
)

type ConsulClient struct {
	client *api.Client
	logger *logrus.Logger
	cache  sync.Map
}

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

func (c *ConsulClient) GetServiceAddress(serviceName string) (string, error) {
	// 先从缓存获取
	if val, ok := c.cache.Load(serviceName); ok {
		addresses := val.([]string)
		if len(addresses) > 0 {
			return addresses[rand.Intn(len(addresses))], nil
		}
	}

	// 从Consul获取健康实例
	services, _, err := c.client.Health().Service(serviceName, "", true, nil)
	if err != nil {
		return "", fmt.Errorf("failed to get service from consul: %w", err)
	}

	if len(services) == 0 {
		return "", fmt.Errorf("no healthy instances found for service: %s", serviceName)
	}

	// 收集所有健康实例地址
	var addresses []string
	for _, entry := range services {
		addr := fmt.Sprintf("%s:%d", entry.Service.Address, entry.Service.Port)
		addresses = append(addresses, addr)
	}

	// 更新缓存
	c.cache.Store(serviceName, addresses)

	// 定时刷新缓存
	go c.refreshCache(serviceName)

	return addresses[rand.Intn(len(addresses))], nil
}

func (c *ConsulClient) refreshCache(serviceName string) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		services, _, err := c.client.Health().Service(serviceName, "", true, nil)
		if err != nil {
			c.logger.Errorf("Failed to refresh service cache: %v", err)
			continue
		}

		var addresses []string
		for _, entry := range services {
			addr := fmt.Sprintf("%s:%d", entry.Service.Address, entry.Service.Port)
			addresses = append(addresses, addr)
		}

		if len(addresses) > 0 {
			c.cache.Store(serviceName, addresses)
		}
	}
}

func (c *ConsulClient) RegisterService(cfg *config.Config) error {
	if !cfg.Consul.Enabled {
		c.logger.Info("Consul service discovery is disabled")
		return nil
	}

	checkInterval, _ := time.ParseDuration(cfg.Consul.CheckInterval)
	timeout, _ := time.ParseDuration(cfg.Consul.Timeout)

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

func (c *ConsulClient) DeregisterService(serviceID string) error {
	if err := c.client.Agent().ServiceDeregister(serviceID); err != nil {
		return fmt.Errorf("failed to deregister service: %w", err)
	}

	c.logger.Infof("Service deregistered successfully: %s", serviceID)
	return nil
}