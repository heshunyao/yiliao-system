package service

import (
	"payment-service/internal/repository"

	"github.com/sirupsen/logrus"
)

type AaServiceImpl struct {
	logger      *logrus.Logger
	paymentRepo repository.PaymentRepository
}

func (a AaServiceImpl) AaMethod() string {
	//TODO implement me
	panic("implement me")
}

func NewAaServiceImpl(logger *logrus.Logger, paymentRepo repository.PaymentRepository) AaService {
	return AaServiceImpl{
		logger:      logger,
		paymentRepo: paymentRepo,
	}
}
