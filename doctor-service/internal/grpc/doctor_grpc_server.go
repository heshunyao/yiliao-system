package grpc

import (
	"context"
	"fmt"

	"doctor-service/internal/service"

	pb "yiliao_system/proto/go/proto"
)

// DoctorGRPCServer gRPC服务端实现
type DoctorGRPCServer struct {
	pb.UnimplementedDoctorServiceServer
	doctorService service.DoctorService
}

// NewDoctorGRPCServer 创建gRPC服务端实例
func NewDoctorGRPCServer(doctorService service.DoctorService) *DoctorGRPCServer {
	return &DoctorGRPCServer{
		doctorService: doctorService,
	}
}

// GetDoctorByID 根据ID获取医生信息
func (s *DoctorGRPCServer) GetDoctorByID(ctx context.Context, req *pb.GetDoctorByIDRequest) (*pb.GetDoctorByIDResponse, error) {
	doctor, err := s.doctorService.GetDoctorByID(uint(req.DoctorId))
	if err != nil {
		return &pb.GetDoctorByIDResponse{
			Success: false,
			Error:   err.Error(),
		}, nil
	}

	return &pb.GetDoctorByIDResponse{
		Doctor: &pb.DoctorInfo{
			Id:             uint32(doctor.ID),
			Name:           doctor.Name,
			DepartmentName: doctor.Department,
			Title:          doctor.Title,
			Phone:          doctor.Phone,
			Email:          doctor.Email,
		},
		Success: true,
	}, nil
}

// GetDoctorsByDepartment 根据科室获取医生列表
func (s *DoctorGRPCServer) GetDoctorsByDepartment(ctx context.Context, req *pb.GetDoctorsByDepartmentRequest) (*pb.GetDoctorsByDepartmentResponse, error) {
	// 这里需要转换department_id为department名称
	// 暂时使用ID作为department名称
	doctors, err := s.doctorService.GetDoctorsByDepartment(fmt.Sprintf("%d", req.DepartmentId))
	if err != nil {
		return &pb.GetDoctorsByDepartmentResponse{
			Success: false,
			Error:   err.Error(),
		}, nil
	}

	var doctorInfos []*pb.DoctorInfo
	for _, doctor := range doctors {
		doctorInfos = append(doctorInfos, &pb.DoctorInfo{
			Id:             uint32(doctor.ID),
			Name:           doctor.Name,
			DepartmentName: doctor.Department,
			Title:          doctor.Title,
			Phone:          doctor.Phone,
			Email:          doctor.Email,
		})
	}

	return &pb.GetDoctorsByDepartmentResponse{
		Doctors: doctorInfos,
		Success: true,
	}, nil
}
