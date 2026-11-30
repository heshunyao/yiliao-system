package discovery

import (
	"fmt"
	"visit-service/internal/config"

	"github.com/hashicorp/consul/api"
	"github.com/sirupsen/logrus"
)

// InitConsul 初始化Consul客户端
func InitConsul(cfg *config.Config, logger *logrus.Logger) (*api.Client, error) {
	consulConfig := api.DefaultConfig()
	consulConfig.Address = cfg.Consul.Address

	client, err := api.NewClient(consulConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create consul client: %w", err)
	}

	logger.Info("Consul client initialized successfully")
	return client, nil
}

// RegisterService 注册服务到Consul
func RegisterService(client *api.Client, cfg *config.Config, logger *logrus.Logger) error {
	registration := &api.AgentServiceRegistration{
		ID:      cfg.Consul.ServiceID,
		Name:    cfg.Consul.ServiceName,
		Port:    cfg.Consul.ServicePort,
		Address: cfg.Consul.ServiceAddress,
		Check: &api.AgentServiceCheck{
			HTTP:     fmt.Sprintf("http://%s:%d/health", cfg.Consul.ServiceAddress, cfg.Consul.ServicePort),
			Interval: cfg.Consul.CheckInterval,
			Timeout:  cfg.Consul.Timeout,
		},
	}

	err := client.Agent().ServiceRegister(registration)
	if err != nil {
		return fmt.Errorf("failed to register service: %w", err)
	}

	logger.Info("Service registered to Consul",
		logrus.Fields{
			"service_name": cfg.Consul.ServiceName,
			"service_id":   cfg.Consul.ServiceID,
			"address":      cfg.Consul.ServiceAddress,
			"port":         cfg.Consul.ServicePort,
		})
	return nil
}

// DeregisterService 从Consul注销服务
func DeregisterService(client *api.Client, serviceID string, logger *logrus.Logger) error {
	err := client.Agent().ServiceDeregister(serviceID)
	if err != nil {
		return fmt.Errorf("failed to deregister service: %w", err)
	}

	logger.Info("Service deregistered from Consul",
		logrus.Fields{
			"service_id": serviceID,
		})
	return nil
}
