package main

import (
	"context"
	"log"
	"time"

	pb "yiliao_system/proto/go/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// TestDoctorServiceGRPC 测试医生服务gRPC
func TestDoctorServiceGRPC() {
	log.Println("=== 测试医生服务gRPC ===")

	// 连接医生服务gRPC（端口9002）
	conn, err := grpc.Dial("localhost:9002", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Printf("连接医生服务gRPC失败: %v", err)
		return
	}
	defer conn.Close()

	client := pb.NewDoctorServiceClient(conn)

	// 测试根据ID获取医生信息
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req := &pb.GetDoctorByIDRequest{
		DoctorId: 1,
	}

	resp, err := client.GetDoctorByID(ctx, req)
	if err != nil {
		log.Printf("调用GetDoctorByID失败: %v", err)
		return
	}

	if resp.Success {
		log.Printf("获取医生信息成功: ID=%d, Name=%s, Department=%s, Title=%s",
			resp.Doctor.Id, resp.Doctor.Name, resp.Doctor.DepartmentName, resp.Doctor.Title)
	} else {
		log.Printf("获取医生信息失败: %s", resp.Error)
	}

	// 测试根据科室获取医生列表
	departmentReq := &pb.GetDoctorsByDepartmentRequest{
		DepartmentId: 1,
	}

	departmentResp, err := client.GetDoctorsByDepartment(ctx, departmentReq)
	if err != nil {
		log.Printf("调用GetDoctorsByDepartment失败: %v", err)
		return
	}

	if departmentResp.Success {
		log.Printf("获取科室医生列表成功，共%d名医生", len(departmentResp.Doctors))
		for _, doctor := range departmentResp.Doctors {
			log.Printf("  - ID=%d, Name=%s, Title=%s", doctor.Id, doctor.Name, doctor.Title)
		}
	} else {
		log.Printf("获取科室医生列表失败: %s", departmentResp.Error)
	}
}

// TestPaymentServiceGRPC 测试支付服务gRPC
func TestPaymentServiceGRPC() {
	log.Println("\n=== 测试支付服务gRPC ===")

	// 连接支付服务gRPC（端口9005）
	conn, err := grpc.Dial("localhost:9005", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Printf("连接支付服务gRPC失败: %v", err)
		return
	}
	defer conn.Close()

	client := pb.NewPaymentServiceClient(conn)

	// 测试创建支付订单
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req := &pb.PaymentRequest{
		PaymentType:   "visit",
		Amount:        50.00,
		PatientId:     10001,
		DoctorId:      1,
		VisitId:       1,
		PaymentMethod: "alipay",
		Remark:        "挂号费",
	}

	resp, err := client.CreatePayment(ctx, req)
	if err != nil {
		log.Printf("调用CreatePayment失败: %v", err)
		return
	}

	if resp.Success {
		log.Printf("创建支付订单成功: OrderID=%s, PayURL=%s", resp.OrderId, resp.PayUrl)
	} else {
		log.Printf("创建支付订单失败: %s", resp.Error)
	}
}

// TestVisitServiceREST 测试就诊服务REST API（使用gRPC后端）
func TestVisitServiceREST() {
	log.Println("\n=== 测试就诊服务REST API (gRPC后端) ===")

	// 这里应该调用就诊服务的REST API
	// 由于这是一个简单的测试示例，我们只输出测试信息
	log.Println("请使用以下curl命令测试就诊服务的gRPC后端:")
	log.Println(`curl -X POST http://localhost:8007/api/v1/visits/grpc \
  -H "Content-Type: application/json" \
  -d '{
    "patient_id": 10001,
    "patient_name": "测试患者",
    "doctor_id": 1,
    "department_id": 1,
    "visit_date": "2025-01-01",
    "visit_time": "09:00",
    "description": "常规体检"
  }'`)
}

func main() {
	log.Println("开始gRPC功能测试")

	// 测试医生服务gRPC
	TestDoctorServiceGRPC()

	// 测试支付服务gRPC
	TestPaymentServiceGRPC()

	// 测试就诊服务REST API（使用gRPC后端）
	TestVisitServiceREST()

	log.Println("\ngRPC功能测试完成")
}
