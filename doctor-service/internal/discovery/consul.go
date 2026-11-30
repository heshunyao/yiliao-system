 package discovery

import (
	"doctor-service/internal/config"
	"fmt"
	"time"

	"github.com/hashicorp/consul/api"
	"github.com/sirupsen/logrus"
)

type ConsulClient struct {
	client *api.Client
	logger *logrus.Logger
}

func NewConsulClient(address string, logger *logrus.Logger) (*ConsulClient, error) {
	cfg := api.DefaultConfig()
	cfg.Address = address

	client, err := api.NewClient(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create consul client: %w", err)
	}

	return &ConsulClient{
		client: client,
		logger: logger,
	}, nil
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