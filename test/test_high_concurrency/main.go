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
	const concurrency = 200 // 远超过最大并发数50，确保触发限流
	const repeatTimes = 1
	const delayBetweenRequests = 10 * time.Millisecond // 控制请求发送速率

	var wg sync.WaitGroup
	semaphore := make(chan struct{}, concurrency)

	var successCount, failedCount, circuitCount int64
	var mu sync.Mutex

	startTime := time.Now()

	for repeat := 1; repeat <= repeatTimes; repeat++ {
		fmt.Printf("=== 第 %d 轮测试 ===\n", repeat)

		for i := 1; i <= concurrency; i++ {
			wg.Add(1)
			semaphore <- struct{}{}

			go func(userID int) {
				defer wg.Done()
				defer func() { <-semaphore }()

				// 控制请求发送速率，避免瞬间发送太多请求
				time.Sleep(delayBetweenRequests * time.Duration(userID%10))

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
					fmt.Printf("❌ User %d login error: %v\n", userID, err)
					mu.Lock()
					failedCount++
					mu.Unlock()
					return
				}
				defer resp.Body.Close()

				mu.Lock()
				if resp.StatusCode == http.StatusOK {
					successCount++
					fmt.Printf("✅ User %d login success, time: %v\n", userID, responseTime)
				} else if resp.StatusCode == http.StatusTooManyRequests {
					circuitCount++
					fmt.Printf("🔒 User %d login failed: Circuit breaker triggered, Status %d, time: %v\n", userID, resp.StatusCode, responseTime)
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
	totalRequests := int64(concurrency * repeatTimes)

	fmt.Println("\n=== 高并发测试结果 ===")
	fmt.Printf("总请求数: %d\n", totalRequests)
	fmt.Printf("成功数: %d\n", successCount)
	fmt.Printf("熔断触发数: %d\n", circuitCount)
	fmt.Printf("其他失败数: %d\n", failedCount)
	fmt.Printf("熔断触发率: %.2f%%\n", float64(circuitCount)/float64(totalRequests)*100)
	fmt.Printf("总耗时: %v\n", totalTime)
	fmt.Printf("平均响应时间: %v\n", totalTime/time.Duration(totalRequests))
}
