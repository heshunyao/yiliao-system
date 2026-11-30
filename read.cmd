services/
├── appointment-service/           # 预约服务
│   ├── cmd/                       # 主入口
│   │   └── main.go
│   ├── internal/                   # 私有代码
│   │   ├── handler/                # HTTP处理器
│   │   │   ├── appointment_handler.go
│   │   │   ├── schedule_handler.go
│   │   │   └── dto/                # 数据传输对象
│   │   │       ├── request.go
│   │   │       └── response.go
│   │   ├── service/                # 业务逻辑层
│   │   │   ├── appointment_service.go
│   │   │   ├── schedule_service.go
│   │   │   └── cache_service.go
│   │   ├── repository/             # 数据访问层
│   │   │   ├── appointment_repo.go
│   │   │   ├── schedule_repo.go
│   │   │   └── models/             # 数据模型
│   │   │       ├── appointment.go
│   │   │       └── schedule.go
│   │   ├── middleware/             # 中间件
│   │   │   ├── auth.go
│   │   │   ├── logging.go
│   │   │   └── rate_limit.go
│   │   └── pkg/                     # 内部工具包
│   │       ├── database/
│   │       │   ├── mysql.go
│   │       │   └── redis.go
│   │       ├── queue/
│   │       │   └── kafka.go
│   │       └── logger/
│   │           └── zap.go
│   ├── api/                         # API定义
│   │   ├── proto/                    # gRPC协议
│   │   │   ├── appointment.proto
│   │   │   └── schedule.proto
│   │   └── swagger/                  # Swagger文档
│   │       └── docs.go
│   ├── config/                       # 配置
│   │   ├── config.go
│   │   └── config.yaml
│   ├── scripts/                      # 脚本
│   │   ├── migrate.sh
│   │   └── init.sql
│   ├── test/                         # 测试
│   │   ├── unit/
│   │   └── integration/
│   ├── go.mod
│   ├── go.sum
│   └── Dockerfile
│
├── user-service/                    # 用户服务
│   ├── cmd/
│   │   └── main.go
│   ├── internal/
│   │   ├── handler/
│   │   │   ├── user_handler.go
│   │   │   ├── auth_handler.go
│   │   │   └── role_handler.go
│   │   ├── service/
│   │   │   ├── user_service.go
│   │   │   ├── auth_service.go
│   │   │   └── token_service.go
│   │   ├── repository/
│   │   │   ├── user_repo.go
│   │   │   └── models/
│   │   │       ├── user.go
│   │   │       └── role.go
│   │   └── middleware/
│   │       └── jwt.go
│   ├── api/
│   │   └── proto/
│   │       └── user.proto
│   ├── config/
│   └── ...
│
├── consultation-service/            # 问诊服务
│   ├── cmd/
│   │   └── main.go
│   ├── internal/
│   │   ├── handler/
│   │   │   ├── consultation_handler.go
│   │   │   └── websocket_handler.go
│   │   ├── service/
│   │   │   ├── consultation_service.go
│   │   │   ├── message_service.go
│   │   │   └── room_service.go
│   │   ├── repository/
│   │   │   ├── consultation_repo.go
│   │   │   ├── message_repo.go
│   │   │   └── models/
│   │   │       ├── consultation.go
│   │   │       └── message.go
│   │   └── pkg/
│   │       └── websocket/
│   │           ├── hub.go
│   │           ├── client.go
│   │           └── message.go
│   └── ...
│
├── medical-record-service/          # 病历服务
│   ├── cmd/
│   │   └── main.go
│   ├── internal/
│   │   ├── handler/
│   │   │   ├── record_handler.go
│   │   │   └── prescription_handler.go
│   │   ├── service/
│   │   │   ├── record_service.go
│   │   │   └── search_service.go
│   │   ├── repository/
│   │   │   ├── mongo_repo.go      # MongoDB
│   │   │   ├── es_repo.go         # Elasticsearch
│   │   │   └── models/
│   │   │       └── medical_record.go
│   │   └── pkg/
│   │       ├── minio/
│   │       │   └── storage.go
│   │       └── es/
│   │           └── client.go
│   └── ...
│
├── payment-service/                 # 支付服务
│   ├── cmd/
│   │   └── main.go
│   ├── internal/
│   │   ├── handler/
│   │   │   ├── payment_handler.go
│   │   │   └── refund_handler.go
│   │   ├── service/
│   │   │   ├── payment_service.go
│   │   │   ├── alipay_service.go
│   │   │   └── wechat_service.go
│   │   ├── repository/
│   │   │   ├── payment_repo.go
│   │   │   └── models/
│   │   │       └── payment.go
│   │   └── pkg/
│   │       └── saga/
│   │           ├── coordinator.go
│   │           └── compensator.go
│   └── ...
│
├── gateway/                         # API网关
│   ├── cmd/
│   │   └── main.go
│   ├── internal/
│   │   ├── router/
│   │   │   └── router.go
│   │   ├── middleware/
│   │   │   ├── auth.go
│   │   │   ├── cors.go
│   │   │   └── rate_limit.go
│   │   └── proxy/
│   │       ├── service_discovery.go
│   │       └── load_balancer.go
│   ├── config/
│   └── ...
│
└── pkg/                             # 公共库
    ├── client/                      # 服务客户端
    │   ├── user_client.go
    │   ├── appointment_client.go
    │   └── consultation_client.go
    ├── proto/                       # 公共proto
    │   ├── common.proto
    │   └── health.proto
    ├── utils/                       # 工具函数
    │   ├── encrypt.go
    │   ├── jwt.go
    │   └── validator.go
    ├── constants/                    # 常量
    │   └── error_code.go
    └── types/                        # 公共类型
        └── common.go

