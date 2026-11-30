package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func main() {
	const totalUsers = 10000
	const concurrency = 50
	const repeatTimes = 5

	var wg sync.WaitGroup
	semaphore := make(chan struct{}, concurrency)

	var successCount, failedCount int64
	var totalResponseTime time.Duration
	var mu sync.Mutex

	startTime := time.Now()

	for repeat := 1; repeat <= repeatTimes; repeat++ {
		fmt.Printf("=== 第 %d 轮测试 ===\n", repeat)

		for i := 1; i <= totalUsers; i++ {
			wg.Add(1)
			semaphore <- struct{}{}

			go func(userID int) {
				defer wg.Done()
				defer func() { <-semaphore }()

				req := LoginRequest{
					Username: fmt.Sprintf("testuser%d", userID),
					Password: "password123",
				}

				jsonData, err := json.Marshal(req)
				if err != nil {
					fmt.Printf("Error marshaling user %d: %v\n", userID, err)
					mu.Lock()
					failedCount++
					mu.Unlock()
					return
				}

				reqStart := time.Now()
				resp, err := http.Post(
					"http://localhost:8001/api/v1/auth/login",
					"application/json",
					bytes.NewBuffer(jsonData),
				)
				reqEnd := time.Now()
				responseTime := reqEnd.Sub(reqStart)

				if err != nil {
					fmt.Printf("Error logging in user %d: %v\n", userID, err)
					mu.Lock()
					failedCount++
					mu.Unlock()
					return
				}
				defer resp.Body.Close()

				mu.Lock()
				totalResponseTime += responseTime
				if resp.StatusCode == http.StatusOK {
					successCount++
					fmt.Printf("✅ User %d login success, time: %v\n", userID, responseTime)
				} else {
					failedCount++
					fmt.Printf("❌ User %d login failed: Status %d, time: %v\n", userID, resp.StatusCode, responseTime)
				}
				mu.Unlock()
			}(i)
		}

		wg.Wait()
	}

	totalTime := time.Since(startTime)
	totalRequests := int64(totalUsers * repeatTimes)
	avgResponseTime := totalResponseTime / time.Duration(totalRequests)

	fmt.Println("\n=== 测试结果 ===")
	fmt.Printf("总请求数: %d\n", totalRequests)
	fmt.Printf("成功数: %d\n", successCount)
	fmt.Printf("失败数: %d\n", failedCount)
	fmt.Printf("成功率: %.2f%%\n", float64(successCount)/float64(totalRequests)*100)
	fmt.Printf("平均响应时间: %v\n", avgResponseTime)
	fmt.Printf("总耗时: %v\n", totalTime)
	fmt.Printf("QPS: %.2f\n", float64(totalRequests)/totalTime.Seconds())
}
