## gRPC使用教程（以doctor服务为例）

### 一、什么是gRPC？

gRPC是Google开发的高性能、开源的RPC（远程过程调用）框架，基于HTTP/2协议和Protocol Buffers序列化机制。

### 二、使用流程

#### 1. 定义服务接口（Protocol Buffers）

创建.proto文件定义服务和消息结构：

```
protobuf
syntax = "proto3";

package doctor;
option go_package = "yiliao_system/
proto/go/proto";

// DoctorInfo 医生信息
message DoctorInfo {
    uint32 id = 1;
    string name = 2;
    string department_name = 3;
    string title = 4;
    string specialty = 5;
}

// GetDoctorByIDRequest 请求消息
message GetDoctorByIDRequest {
    uint32 doctor_id = 1;
}

// GetDoctorByIDResponse 响应消息
message GetDoctorByIDResponse {
    DoctorInfo doctor = 1;
    bool success = 2;
    string error = 3;
}

// DoctorService 服务接口
service DoctorService {
    rpc GetDoctorByID
    (GetDoctorByIDRequest) returns 
    (GetDoctorByIDResponse);
}
```

#### 2. 生成Go代码

使用protoc工具生成Go代码：

```
Bash
运行
protoc --go_out=. --go-grpc_out=. 
proto/doctor_service.proto
```

这会生成：

- proto/go/proto/doctor_service.pb.go（消息结构）
- proto/go/proto/doctor_service_grpc.pb.go（服务接口）

#### 3. 服务器端实现

在doctor-service中：

- 创建gRPC服务器
- 实现DoctorService接口
- 注册服务并启动监听

#### 4. 客户端使用（以visit-service为例）

**步骤1：创建连接**

```
Go

// 创建gRPC连接
conn, err := grpc.Dial
("localhost:9002", grpc.
WithTransportCredentials(insecure.
NewCredentials()))
defer conn.Close()
```

**步骤2：创建客户端**

```
Go
// 创建客户端实例
client := pb.NewDoctorServiceClient
(conn)
```

**步骤3：创建上下文**

```
Go
// 创建带超时的上下文
ctx, cancel := context.WithTimeout
(context.Background(), 5*time.
Second)
defer cancel()
```

**步骤4：调用方法**

```
Go

// 创建请求
req := &pb.GetDoctorByIDRequest
{DoctorId: 1}

// 调用gRPC方法
resp, err := client.GetDoctorByID
(ctx, req)

// 处理响应
if resp.Success {
    doctor := resp.Doctor
    fmt.Println("医生姓名:", doctor.
    Name)
    fmt.Println("科室:", doctor.
    DepartmentName)
}
```

### 三、完整示例流程

#### 客户端代码结构：

```
Go

package main

import (
    "context"
    "log"
    "time"
    
    pb "yiliao_system/proto/go/
    proto"
    "google.golang.org/grpc"
    "google.golang.org/grpc/
    credentials/insecure"
)

func main() {
    // 1. 创建连接
    conn, err := grpc.Dial
    ("localhost:9002", grpc.
    WithTransportCredentials
    (insecure.NewCredentials()))
    if err != nil {
        log.Fatal("连接失败:", err)
    }
    defer conn.Close()
    
    // 2. 创建客户端
    client := pb.
    NewDoctorServiceClient(conn)
    
    // 3. 创建上下文
    ctx, cancel := context.
    WithTimeout(context.Background
    (), 5*time.Second)
    defer cancel()
    
    // 4. 调用方法
    req := &pb.GetDoctorByIDRequest
    {DoctorId: 1}
    resp, err := client.
    GetDoctorByID(ctx, req)
    
    if err != nil {
        log.Fatal("调用失败:", err)
    }
    
    if resp.Success {
        doctor := resp.Doctor
        log.Printf("获取医生信息成功: 
        %s, 科室: %s", 
                   doctor.Name, 
                   doctor.
                   DepartmentName)
    } else {
        log.Printf("服务返回错误: 
        %s", resp.Error)
    }
}
```

### 四、高级特性

#### 1. 连接池管理

- 创建多个连接并循环使用
- 避免频繁创建和销毁连接
- 提高并发性能

#### 2. 超时控制

- 使用context.WithTimeout设置调用超时
- 防止长时间阻塞

#### 3. 错误处理

- 处理网络错误
- 处理服务端返回的业务错误

#### 4. 性能优化

- 使用keepalive保持连接活跃
- 设置合理的连接参数

### 五、与REST API对比

| 特性     | gRPC                           | REST API               |
| -------- | ------------------------------ | ---------------------- |
| 传输协议 | HTTP/2                         | HTTP/1.1               |
| 数据格式 | Protocol Buffers (二进制)      | JSON (文本)            |
| 性能     | 更高（二进制传输，HTTP/2特性） | 较低（文本解析开销大） |
| 开发效率 | 需要定义proto文件              | 简单直接               |
| 工具支持 | 强类型，IDE支持好              | 灵活但类型不安全       |
| 适用场景 | 内部服务间通信                 | 对外API                |

### 六、实际应用建议

1. **内部服务通信**：使用gRPC，性能更好
2. **对外API**：使用REST API，更易于集成
3. **混合模式**：对外REST，对内gRPC

通过以上流程，您可以轻松实现基于gRPC的服务间通信，提高系统性能和开发效率。