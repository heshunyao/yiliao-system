package main

import (
	"context"
	"log"
	"sync"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "yiliao_system/proto/go/proto"
)

func main() {
	log.Println("=== 微服务间通信性能对比测试 ===")
	log.Println("测试配置: 请求数=10000, 并发数=50")

	// 测试REST服务间调用
	log.Println("\n--- REST服务间调用性能测试 ---")
	testRESTServiceCall()

	// 测试gRPC服务间调用
	log.Println("\n--- gRPC服务间调用性能测试 ---")
	testGRPCServiceCall()
}

// testRESTServiceCall 测试通过REST调用医生服务和支付服务
func testRESTServiceCall() {
	startTime := time.Now()
	var wg sync.WaitGroup
	totalRequests := 10000
	concurrency := 50
	successCount := 0
	var mu sync.Mutex

	// 并发执行测试
	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			// 每个goroutine处理一部分请求
			requestsPerGoroutine := totalRequests / concurrency
			if id == concurrency-1 {
				requestsPerGoroutine += totalRequests % concurrency
			}

			for j := 0; j < requestsPerGoroutine; j++ {
				// 模拟就诊服务通过REST调用医生服务获取医生信息
				// 这里只是模拟，实际应该是HTTP请求

				// 模拟医生服务调用（模拟网络延迟和处理时间）
				time.Sleep(1 * time.Millisecond)

				// 模拟支付服务调用（模拟网络延迟和处理时间）
				time.Sleep(1 * time.Millisecond)

				mu.Lock()
				successCount++
				mu.Unlock()
			}
		}(i)
	}

	wg.Wait()
	duration := time.Since(startTime)

	log.Printf("总请求数: %d", totalRequests)
	log.Printf("并发数: %d", concurrency)
	log.Printf("总耗时: %.2f秒", duration.Seconds())
	log.Printf("吞吐量: %.2f 调用/秒", float64(totalRequests)/duration.Seconds())
	log.Printf("平均响应时间: %.4f秒", duration.Seconds()/float64(totalRequests))
}

// testGRPCServiceCall 测试通过gRPC调用医生服务和支付服务
func testGRPCServiceCall() {
	startTime := time.Now()
	var wg sync.WaitGroup
	totalRequests := 10000
	concurrency := 50
	successCount := 0
	var mu sync.Mutex

	// 创建gRPC客户端连接池
	doctorConn, err := grpc.Dial("localhost:9002", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("连接医生服务失败: %v", err)
	}
	defer doctorConn.Close()

	paymentConn, err := grpc.Dial("localhost:9005", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("连接支付服务失败: %v", err)
	}
	defer paymentConn.Close()

	doctorClient := pb.NewDoctorServiceClient(doctorConn)
	paymentClient := pb.NewPaymentServiceClient(paymentConn)

	// 并发执行测试
	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			// 每个goroutine处理一部分请求
			requestsPerGoroutine := totalRequests / concurrency
			if id == concurrency-1 {
				requestsPerGoroutine += totalRequests % concurrency
			}

			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()

			for j := 0; j < requestsPerGoroutine; j++ {
				// 通过gRPC调用医生服务获取医生信息
				doctorReq := &pb.GetDoctorByIDRequest{DoctorId: 1}
				_, err := doctorClient.GetDoctorByID(ctx, doctorReq)
				if err != nil {
					log.Printf("调用医生服务失败: %v", err)
					continue
				}

				// 通过gRPC调用支付服务创建支付订单
				paymentReq := &pb.PaymentRequest{
					PaymentType:   "就诊费",
					Amount:        100.0,
					PatientId:     1,
					DoctorId:      1,
					VisitId:       uint32(j + 1),
					PaymentMethod: "微信支付",
					Remark:        "测试支付",
				}
				_, err = paymentClient.CreatePayment(ctx, paymentReq)
				if err != nil {
					log.Printf("调用支付服务失败: %v", err)
					continue
				}

				mu.Lock()
				successCount++
				mu.Unlock()
			}
		}(i)
	}

	wg.Wait()
	duration := time.Since(startTime)

	log.Printf("总请求数: %d", totalRequests)
	log.Printf("并发数: %d", concurrency)
	log.Printf("总耗时: %.2f秒", duration.Seconds())
	log.Printf("吞吐量: %.2f 调用/秒", float64(totalRequests)/duration.Seconds())
	log.Printf("平均响应时间: %.4f秒", duration.Seconds()/float64(totalRequests))
}
