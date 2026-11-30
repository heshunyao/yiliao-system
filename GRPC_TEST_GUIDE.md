# gRPC功能测试指南

## 一、服务启动顺序

### 1. 启动Consul服务发现
```bash
# 在D:\consul目录下运行
D:\consul\consul.exe agent -dev
```
- 访问地址：http://localhost:8500
- 验证：打开浏览器访问，确认Consul界面正常显示

### 2. 启动医生服务
```bash
cd doctor-service
go run cmd/main.go
```
- HTTP端口：8002
- gRPC端口：9002（自动计算：8002+1000）
- 验证：访问 http://localhost:8002/health 返回 `{"status":"ok"}`

### 3. 启动支付服务
```bash
cd payment-service
go run cmd/main.go
```
- HTTP端口：8005
- gRPC端口：9005（自动计算：8005+1000）
- 验证：访问 http://localhost:8005/health 返回健康状态

### 4. 启动就诊服务
```bash
cd visit-service
go run cmd/main.go
```
- HTTP端口：8007
- 验证：访问 http://localhost:8007/health 返回 `{"status":"ok"}`

## 二、测试用例

### 1. 直接gRPC测试

运行gRPC测试脚本：
```bash
go run grpc_client.go
```

测试内容：
- 医生服务gRPC：测试GetDoctorByID和GetDoctorsByDepartment方法
- 支付服务gRPC：测试CreatePayment方法
- 就诊服务REST API（使用gRPC后端）：提供curl命令示例

### 2. REST API测试

#### 测试原始REST接口（使用REST调用）
```bash
curl -X POST http://localhost:8007/api/v1/visits \
  -H "Content-Type: application/json" \
  -d '{
    "patient_id": 10001,
    "patient_name": "测试患者",
    "doctor_id": 1,
    "department_id": 1,
    "visit_date": "2025-01-01",
    "visit_time": "09:00",
    "description": "常规体检"
  }'
```

#### 测试gRPC后端接口（使用gRPC调用）
```bash
curl -X POST http://localhost:8007/api/v1/visits/grpc \
  -H "Content-Type: application/json" \
  -d '{
    "patient_id": 10001,
    "patient_name": "测试患者",
    "doctor_id": 1,
    "department_id": 1,
    "visit_date": "2025-01-01",
    "visit_time": "09:00",
    "description": "常规体检"
  }'
```

### 3. 性能测试

运行性能测试脚本：
```bash
go run simple_performance_test.go
```

测试内容：
- 对比REST API和gRPC后端API的性能差异
- 输出吞吐量和平均响应时间

## 三、端口配置说明

| 服务名称 | HTTP端口 | gRPC端口 | gRPC端口计算方式 |
|---------|---------|---------|---------------|
| 医生服务 | 8002 | 9002 | 8002 + 1000 |
| 支付服务 | 8005 | 9005 | 8005 + 1000 |
| 就诊服务 | 8007 | - | 仅提供REST API |

## 四、故障排查

### 1. 常见问题

#### 端口被占用
```bash
# 查找占用端口的进程
netstat -ano | findstr :9002
netstat -ano | findstr :9005

# 杀死占用端口的进程
taskkill /PID <进程ID> /F
```

#### 服务连接失败
- 检查服务是否启动
- 检查端口配置是否正确
- 检查防火墙设置

#### gRPC调用失败
- 检查目标服务是否正常运行
- 检查gRPC端口是否正确
- 查看服务日志中的错误信息

### 2. 日志检查

查看各服务的日志输出，确认：
- gRPC服务器启动成功
- 服务注册到Consul成功
- gRPC客户端连接成功
- 服务间调用正常

## 五、测试报告

测试完成后，可以整理以下数据：

### 1. 功能测试报告
- 医生服务gRPC：✅ 通过/❌ 失败
- 支付服务gRPC：✅ 通过/❌ 失败
- 就诊服务REST API（gRPC后端）：✅ 通过/❌ 失败

### 2. 性能测试报告
| 测试项 | 请求数 | 并发数 | 总耗时(秒) | 吞吐量(请求/秒) | 平均响应时间(秒) |
|-------|-------|-------|-----------|---------------|----------------|
| REST API | 100 | 10 | - | - | - |
| gRPC后端API | 100 | 10 | - | - | - |

### 3. 稳定性评估
- 系统稳定性：✅ 稳定/⚠️ 一般/❌ 不稳定
- 错误率：-
- 资源占用：-

## 六、注意事项

1. 确保所有服务都已正确启动
2. 确保数据库连接正常
3. 确保Redis服务运行正常
4. 确保Consul服务发现正常
5. 首次运行时，可能需要创建测试数据（医生、患者等）
6. 性能测试时，建议先进行小规模测试，再逐步增加压力

## 七、后续优化建议

1. 添加更多的错误处理和重试机制
2. 实现服务发现，动态获取gRPC服务地址
3. 添加监控和指标收集
4. 优化gRPC连接池配置
5. 考虑添加负载均衡
