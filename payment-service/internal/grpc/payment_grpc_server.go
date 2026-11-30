package grpc

import (
	"context"

	"payment-service/internal/model"
	"payment-service/internal/service"

	pb "yiliao_system/proto/go/proto"
)

// PaymentGRPCServer gRPC服务端实现
type PaymentGRPCServer struct {
	pb.UnimplementedPaymentServiceServer
	paymentService service.PaymentService
}

// NewPaymentGRPCServer 创建gRPC服务端实例
func NewPaymentGRPCServer(paymentService service.PaymentService) *PaymentGRPCServer {
	return &PaymentGRPCServer{
		paymentService: paymentService,
	}
}

// CreatePayment 创建支付订单
func (s *PaymentGRPCServer) CreatePayment(ctx context.Context, req *pb.PaymentRequest) (*pb.PaymentResponse, error) {
	paymentReq := &model.PaymentRequest{
		PaymentType:    req.PaymentType,
		Amount:         req.Amount,
		PatientID:      uint(req.PatientId),
		DoctorID:       uint(req.DoctorId),
		VisitID:        uint(req.VisitId),
		PaymentMethod:  req.PaymentMethod,
		Remark:         req.Remark,
	}

	paymentResp, err := s.paymentService.CreatePayment(paymentReq)
	if err != nil {
		return &pb.PaymentResponse{
			Success: false,
			Error:   err.Error(),
		}, nil
	}

	return &pb.PaymentResponse{
		OrderId: paymentResp.OrderID,
		PayUrl:  paymentResp.PayURL,
		Success: true,
	}, nil
}
