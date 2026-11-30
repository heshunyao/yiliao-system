package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

// VisitRequest 就诊请求结构体
type VisitRequest struct {
	PatientID    uint      `json:"patient_id"`    // 患者ID
	PatientName  string    `json:"patient_name"`  // 患者姓名
	DoctorID     uint      `json:"doctor_id"`     // 医生ID
	DepartmentID uint      `json:"department_id"` // 科室ID
	VisitDate    time.Time `json:"visit_date"`    // 就诊日期
	VisitTime    string    `json:"visit_time"`    // 就诊时间
	Description  string    `json:"description"`   // 就诊描述
}

// TestRESTAPI 测试REST API性能
// 参数:
//
//	url: 测试的API地址
//	requests: 总请求数
//	concurrency: 并发数
func TestRESTAPI(url string, requests int, concurrency int) {
	log.Printf("开始测试: %s", url)

	// 创建HTTP客户端，设置30秒超时
	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	// 记录开始时间
	start := time.Now()

	// 等待组，用于等待所有并发协程完成
	var wg sync.WaitGroup

	// 成功请求计数器（需要互斥锁保护）
	var successCount int32
	var mu sync.Mutex

	// 创建并发协程
	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			// 每个协程处理的请求数
			requestsPerGoroutine := requests / concurrency

			for j := 0; j < requestsPerGoroutine; j++ {
				// 构造测试数据
				visitDate := time.Date(2025, 1, 1, 0, 0, 0, 0, time.Local)
				reqBody := VisitRequest{
					PatientID:    10001,
					PatientName:  "测试患者",
					DoctorID:     1,
					DepartmentID: 1,
					VisitDate:    visitDate,
					VisitTime:    "09:00",
					Description:  "常规体检",
				}

				// 序列化请求体为JSON
				jsonData, err := json.Marshal(reqBody)
				if err != nil {
					log.Printf("JSON序列化错误: %v", err)
					continue
				}

				// 创建HTTP请求
				req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
				if err != nil {
					log.Printf("创建请求错误: %v", err)
					continue
				}

				// 设置请求头
				req.Header.Set("Content-Type", "application/json")

				// 发送请求
				resp, err := client.Do(req)
				if err != nil {
					log.Printf("请求失败: %v", err)
					continue
				}
				resp.Body.Close() // 关闭响应体

				// 增加成功计数（需要加锁）
				mu.Lock()
				successCount++
				mu.Unlock()
			}
		}()
	}

	// 等待所有协程完成
	wg.Wait()

	// 计算性能指标
	duration := time.Since(start)
	throughput := float64(successCount) / duration.Seconds()

	// 输出测试结果
	log.Printf("测试完成")
	log.Printf("总请求数: %d", successCount)
	log.Printf("并发数: %d", concurrency)
	log.Printf("总耗时: %.2f秒", duration.Seconds())
	log.Printf("吞吐量: %.2f 请求/秒", throughput)
	log.Printf("平均响应时间: %.4f秒", duration.Seconds()/float64(successCount))
}

// main 主函数，性能测试入口
func main() {
	// 测试配置 - 增加测试压力以获得更明显的性能对比
	requests := 1    // 总请求数（增加到10000）
	concurrency := 1 // 并发数（增加到50）

	log.Println("=== 性能测试对比 ===")
	log.Printf("测试配置: 请求数=%d, 并发数=%d", requests, concurrency)

	// 测试REST API（原始REST实现）
	fmt.Println("\n--- REST API 性能测试 ---")
	TestRESTAPI("http://localhost:8007/api/v1/visits", requests, concurrency)

	// 测试REST API（gRPC后端实现）
	fmt.Println("\n--- REST API (gRPC后端) 性能测试 ---")
	TestRESTAPI("http://localhost:8007/api/v1/visits/grpc", requests, concurrency)
}
