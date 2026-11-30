package discovery

import (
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
		return nil, err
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

// 获取所有服务实例（用于负载均衡）
func (c *ConsulClient) GetAllServiceAddresses(serviceName string) ([]string, error) {
	services, _, err := c.client.Health().Service(serviceName, "", true, nil)
	if err != nil {
		return nil, err
	}

	var addresses []string
	for _, entry := range services {
		addr := fmt.Sprintf("%s:%d", entry.Service.Address, entry.Service.Port)
		addresses = append(addresses, addr)
	}

	return addresses, nil
}

// 注册服务（用于其他服务向Consul注册）
func (c *ConsulClient) RegisterService(serviceName, serviceID, address string, port int) error {
	registration := &api.AgentServiceRegistration{
		ID:      serviceID,
		Name:    serviceName,
		Address: address,
		Port:    port,
		Check: &api.AgentServiceCheck{
			HTTP:     fmt.Sprintf("http://%s:%d/health", address, port),
			Interval: "10s",
			Timeout:  "5s",
		},
	}

	return c.client.Agent().ServiceRegister(registration)
}

// 注销服务
func (c *ConsulClient) DeregisterService(serviceID string) error {
	return c.client.Agent().ServiceDeregister(serviceID)
}
