package grpc

import (
	"context"
	"fmt"
	"sync"
	"time"

	pb "yiliao_system/proto/go/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/keepalive"
)

// PaymentConnection 表示单个支付服务gRPC连接
type PaymentConnection struct {
	client pb.PaymentServiceClient
	conn   *grpc.ClientConn
	inUse  bool
	mu     sync.Mutex
}

// PaymentGRPCClient 支付服务gRPC客户端，实现连接池
type PaymentGRPCClient struct {
	pool      []*PaymentConnection
	poolSize  int
	cache     sync.Map
	mu        sync.RWMutex
	address   string
	nextIndex int
}

// NewPaymentGRPCClient 创建支付服务gRPC客户端
// 实现真正的连接池，支持并发调用
func NewPaymentGRPCClient(address string) (*PaymentGRPCClient, error) {
	poolSize := 10 // 连接池大小
	
	// 设置连接配置
	opts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		// 设置keepalive配置，保持连接活跃
		grpc.WithKeepaliveParams(keepalive.ClientParameters{
			Time:                30 * time.Second,   // 发送keepalive ping的时间间隔
			Timeout:             10 * time.Second,   // 等待pong的超时时间
			PermitWithoutStream: true,               // 允许在没有活动流的情况下发送ping
		}),
	}

	pool := make([]*PaymentConnection, poolSize)
	
	// 初始化连接池
	for i := 0; i < poolSize; i++ {
		conn, err := grpc.Dial(address, opts...)
		if err != nil {
			// 关闭已创建的连接
			for j := 0; j < i; j++ {
				if pool[j] != nil && pool[j].conn != nil {
					pool[j].conn.Close()
				}
			}
			return nil, fmt.Errorf("创建支付服务连接池失败: %w", err)
		}
		
		client := pb.NewPaymentServiceClient(conn)
		pool[i] = &PaymentConnection{
			client: client,
			conn:   conn,
			inUse:  false,
		}
	}

	return &PaymentGRPCClient{
		pool:      pool,
		poolSize:  poolSize,
		cache:     sync.Map{},
		address:   address,
		nextIndex: 0,
	}, nil
}

// getConnection 从连接池获取一个可用的连接
func (c *PaymentGRPCClient) getConnection() (*PaymentConnection, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	// 循环查找可用连接
	for attempts := 0; attempts < c.poolSize*2; attempts++ {
		conn := c.pool[c.nextIndex]
		c.nextIndex = (c.nextIndex + 1) % c.poolSize
		
		conn.mu.Lock()
		if !conn.inUse {
			conn.inUse = true
			conn.mu.Unlock()
			return conn, nil
		}
		conn.mu.Unlock()
		
		// 如果没有可用连接，短暂等待后重试
		if attempts == c.poolSize-1 {
			time.Sleep(10 * time.Millisecond)
		}
	}
	
	return nil, fmt.Errorf("支付服务连接池已满，无可用连接")
}

// releaseConnection 释放连接回连接池
func (c *PaymentGRPCClient) releaseConnection(conn *PaymentConnection) {
	if conn != nil {
		conn.mu.Lock()
		conn.inUse = false
		conn.mu.Unlock()
	}
}

// CreatePayment 创建支付订单
// 使用连接池和优化的超时时间
func (c *PaymentGRPCClient) CreatePayment(ctx context.Context, paymentType string, amount float64, patientID, doctorID, visitID uint, paymentMethod, remark string) (string, error) {
	// 从连接池获取连接
	conn, err := c.getConnection()
	if err != nil {
		return "", fmt.Errorf("获取支付服务连接失败: %w", err)
	}
	defer c.releaseConnection(conn)

	req := &pb.PaymentRequest{
		PaymentType:   paymentType,
		Amount:        amount,
		PatientId:     uint32(patientID),
		DoctorId:      uint32(doctorID),
		VisitId:       uint32(visitID),
		PaymentMethod: paymentMethod,
		Remark:        remark,
	}

	// 减少超时时间，提高响应速度
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	resp, err := conn.client.CreatePayment(ctx, req)
	if err != nil {
		return "", fmt.Errorf("创建支付订单失败: %w", err)
	}

	if !resp.Success {
		return "", fmt.Errorf("支付服务错误: %s", resp.Error)
	}

	return resp.OrderId, nil
}
