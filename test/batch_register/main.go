package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
)

type RegisterRequest struct {
	Username  string `json:"username"`
	Password  string `json:"password"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
	RealName  string `json:"real_name"`
	Role      int    `json:"role"`
}

func main() {
	const totalUsers = 10000
	const concurrency = 10
	
	var wg sync.WaitGroup
	semaphore := make(chan struct{}, concurrency)
	
	for i := 1; i <= totalUsers; i++ {
		wg.Add(1)
		semaphore <- struct{}{}
		
		go func(userID int) {
			defer wg.Done()
			defer func() { <-semaphore }()
			
			req := RegisterRequest{
				Username:  fmt.Sprintf("testuser%d", userID),
				Password:  "password123",
				Email:     fmt.Sprintf("test%d@example.com", userID),
				Phone:     fmt.Sprintf("138%08d", userID),
				RealName:  fmt.Sprintf("测试用户%d", userID),
				Role:      2,
			}
			
			jsonData, err := json.Marshal(req)
			if err != nil {
				fmt.Printf("Error marshaling user %d: %v\n", userID, err)
				return
			}
			
			resp, err := http.Post(
				"http://localhost:8001/api/v1/auth/register",
				"application/json",
				bytes.NewBuffer(jsonData),
			)
			if err != nil {
				fmt.Printf("Error registering user %d: %v\n", userID, err)
				return
			}
			defer resp.Body.Close()
			
			if resp.StatusCode == http.StatusCreated {
				fmt.Printf("✅ User %d registered successfully\n", userID)
			} else {
				fmt.Printf("❌ User %d registration failed: Status %d\n", userID, resp.StatusCode)
			}
		}(i)
	}
	
	wg.Wait()
	fmt.Println("✅ All users registered!")
}
