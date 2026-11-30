gateway/
├── cmd/
│   └── main.go                    # 主入口
├── internal/
│   ├── config/
│   │   └── config.go              # 配置加载
│   ├── discovery/
│   │   └── consul.go              # 服务发现
│   ├── middleware/
│   │   ├── auth.go                 # JWT认证
│   │   ├── cors.go                 # 跨域
│   │   ├── logger.go               # 日志
│   │   ├── rate_limit.go           # 限流
│   │   └── recovery.go             # 异常恢复
│   ├── proxy/
│   │   └── proxy.go                # 服务代理
│   ├── router/
│   │   └── router.go               # 路由配置
│   └── utils/
│       └── response.go             # 统一响应
├── config/
│   └── config.yaml                 # 配置文件
├── scripts/
│   └── start.sh                    # 启动脚本
├── go.mod
├── go.sum
└── Dockerfile