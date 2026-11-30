package grpc

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	pb "yiliao_system/proto/go/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/keepalive"
)

// Connection 表示单个gRPC连接
type Connection struct {
	client pb.DoctorServiceClient
	conn   *grpc.ClientConn
	inUse  bool
	mu     sync.Mutex
}

// DoctorGRPCClient 医生服务gRPC客户端，实现连接池
type DoctorGRPCClient struct {
	pool      []*Connection
	poolSize  int
	cache     sync.Map
	mu        sync.RWMutex
	address   string
	nextIndex int
}

// NewDoctorGRPCClient 创建医生服务gRPC客户端
// 实现真正的连接池，支持并发调用
func NewDoctorGRPCClient(address string) (*DoctorGRPCClient, error) {
	poolSize := 10 // 连接池大小

	// 设置连接配置
	opts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		// 设置keepalive配置，保持连接活跃
		grpc.WithKeepaliveParams(keepalive.ClientParameters{
			Time:                30 * time.Second, // 发送keepalive ping的时间间隔
			Timeout:             10 * time.Second, // 等待pong的超时时间
			PermitWithoutStream: true,             // 允许在没有活动流的情况下发送ping
		}),
	}

	pool := make([]*Connection, poolSize)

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
			return nil, fmt.Errorf("创建连接池失败: %w", err)
		}

		client := pb.NewDoctorServiceClient(conn)
		pool[i] = &Connection{
			client: client,
			conn:   conn,
			inUse:  false,
		}
	}

	return &DoctorGRPCClient{
		pool:      pool,
		poolSize:  poolSize,
		cache:     sync.Map{},
		address:   address,
		nextIndex: 0,
	}, nil
}

// getConnection 从连接池获取一个可用的连接
func (c *DoctorGRPCClient) getConnection() (*Connection, error) {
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

	return nil, fmt.Errorf("连接池已满，无可用连接")
}

// releaseConnection 释放连接回连接池
func (c *DoctorGRPCClient) releaseConnection(conn *Connection) {
	if conn != nil {
		conn.mu.Lock()
		conn.inUse = false
		conn.mu.Unlock()
	}
}

// GetDoctorByID 根据ID获取医生信息
// 使用连接池和缓存机制
func (c *DoctorGRPCClient) GetDoctorByID(ctx context.Context, doctorID uint) (*pb.DoctorInfo, error) {
	// 先从缓存获取
	//cacheKey := fmt.Sprintf("doctor:%d", doctorID)
	//if cached, ok := c.cache.Load(cacheKey); ok {
	//	if doctor, ok := cached.(*pb.DoctorInfo); ok {
	//		return doctor, nil
	//	}
	//}

	// 从连接池获取连接
	conn, err := c.getConnection()
	if err != nil {
		return nil, fmt.Errorf("获取连接失败: %w", err)
	}
	defer c.releaseConnection(conn)

	req := &pb.GetDoctorByIDRequest{
		DoctorId: uint32(doctorID),
	}

	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	start := time.Now()
	resp, err := conn.client.GetDoctorByID(ctx, req)
	duration := time.Since(start)
	log.Printf("Grpc调用的时间: %v", duration)
	if err != nil {
		return nil, fmt.Errorf("获取医生信息失败: %w", err)
	}

	if !resp.Success {
		return nil, fmt.Errorf("医生服务错误: %s", resp.Error)
	}

	// 缓存结果，有效期5分钟
	//c.cache.Store(cacheKey, resp.Doctor)

	// 启动定时清理缓存的goroutine（只执行一次）
	//go func() {
	//	time.Sleep(5 * time.Minute)
	//	c.cache.Delete(cacheKey)
	//}()

	return resp.Doctor, nil
}

// GetDoctorsByDepartment 根据科室获取医生列表
// 使用连接池和缓存机制
func (c *DoctorGRPCClient) GetDoctorsByDepartment(ctx context.Context, departmentID uint) ([]*pb.DoctorInfo, error) {
	// 先从缓存获取
	cacheKey := fmt.Sprintf("doctors:department:%d", departmentID)
	if cached, ok := c.cache.Load(cacheKey); ok {
		if doctors, ok := cached.([]*pb.DoctorInfo); ok {
			return doctors, nil
		}
	}

	// 从连接池获取连接
	conn, err := c.getConnection()
	if err != nil {
		return nil, fmt.Errorf("获取连接失败: %w", err)
	}
	defer c.releaseConnection(conn)

	req := &pb.GetDoctorsByDepartmentRequest{
		DepartmentId: uint32(departmentID),
	}

	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	resp, err := conn.client.GetDoctorsByDepartment(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("获取科室医生列表失败: %w", err)
	}

	if !resp.Success {
		return nil, fmt.Errorf("医生服务错误: %s", resp.Error)
	}

	// 缓存结果，有效期3分钟
	c.cache.Store(cacheKey, resp.Doctors)

	// 启动定时清理缓存的goroutine（只执行一次）
	go func() {
		time.Sleep(3 * time.Minute)
		c.cache.Delete(cacheKey)
	}()

	return resp.Doctors, nil
}
