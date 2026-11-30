package main

import (
	"context"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "yiliao_system/proto/go/proto"
)

func main() {
	log.Println("=== 微服务连接测试 ===")

	// 测试连接医生服务
	log.Println("正在连接医生服务...")
	doctorConn, err := grpc.Dial("localhost:9002", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Printf("连接医生服务失败: %v", err)
	} else {
		defer doctorConn.Close()
		doctorClient := pb.NewDoctorServiceClient(doctorConn)
		
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		
		resp, err := doctorClient.GetDoctorByID(ctx, &pb.GetDoctorByIDRequest{DoctorId: 1})
		if err != nil {
			log.Printf("调用医生服务失败: %v", err)
		} else {
			log.Printf("医生服务调用成功! 医生名称: %s", resp.Doctor.Name)
		}
	}

	// 测试连接支付服务
	log.Println("正在连接支付服务...")
	paymentConn, err := grpc.Dial("localhost:9005", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Printf("连接支付服务失败: %v", err)
	} else {
		defer paymentConn.Close()
		paymentClient := pb.NewPaymentServiceClient(paymentConn)
		
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		
		resp, err := paymentClient.CreatePayment(ctx, &pb.PaymentRequest{
			PaymentType:   "就诊费",
			Amount:        100.0,
			PatientId:     1,
			DoctorId:      1,
			VisitId:       1,
			PaymentMethod: "微信支付",
			Remark:        "测试支付",
		})
		if err != nil {
			log.Printf("调用支付服务失败: %v", err)
		} else {
			log.Printf("支付服务调用成功! 订单ID: %s", resp.OrderId)
		}
	}
}
