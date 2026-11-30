# 智慧医疗系统（yiliao-system）

基于 Go 微服务架构 + Vue 3 的智慧医疗管理平台，覆盖用户、科室、医生、就诊、处方与药品库存、订单、支付、健康直播等业务，所有接口经统一网关汇聚，支持 Consul 服务发现与 JWT 鉴权。

## 功能特性

- **用户与权限**：注册 / 登录 / JWT 鉴权，角色分为 `admin`（管理员）、`doctor`（医生）、`patient`（患者），网关按角色控制读写权限
- **科室与医生**：科室 CRUD、医生 CRUD、医生排班管理、医生统计
- **就诊管理**：挂号创建、开始/完成/取消就诊、就诊列表与统计
- **处方与药品**：药品管理、库存入库与低库存预警、处方开具与明细查询
- **订单与支付**：订单创建与状态流转、支付单生成、模拟支付、退款、支付宝沙箱接入（含异步回调）
- **健康直播**：直播房间管理、开播/下播、推流地址与播放地址签发、HLS 观看、自动录播并写入模拟 OSS
- **工程化**：Consul 服务发现（可开关）、网关限流、健康检查、统一分页与响应结构、Docker Compose 编排、Makefile 构建脚本

## 界面预览

**登录页**

![登录页](docs/screenshots/login.png)

**首页仪表盘**

![首页仪表盘](docs/screenshots/dashboard.png)

| 就诊管理 | 科室管理 |
| :---: | :---: |
| ![就诊管理](docs/screenshots/visits.png) | ![科室管理](docs/screenshots/departments.png) |

| 医生管理 | 药品库存 |
| :---: | :---: |
| ![医生管理](docs/screenshots/doctors.png) | ![药品库存](docs/screenshots/drugs.png) |

| 处方管理 | 开具处方 |
| :---: | :---: |
| ![处方管理](docs/screenshots/prescriptions.png) | ![开具处方](docs/screenshots/prescription-create.png) |

| 订单管理 | 支付管理 |
| :---: | :---: |
| ![订单管理](docs/screenshots/orders.png) | ![支付管理](docs/screenshots/payments.png) |

| 健康直播 | 用户管理 |
| :---: | :---: |
| ![健康直播](docs/screenshots/lives.png) | ![用户管理](docs/screenshots/users.png) |

## 技术栈

| 层次 | 技术 |
| --- | --- |
| 后端语言 | Go 1.25 |
| Web 框架 | Gin |
| 服务通信 | HTTP（网关反向代理）、gRPC（doctor / payment 服务间调用） |
| 服务发现 | Consul（可关闭，关闭时使用静态地址） |
| 数据存储 | MySQL 8.0、Redis 7 |
| 媒体服务 | SRS 5（Docker）或 node-media-server（本地开发），HLS / HTTP-FLV |
| 前端 | Vue 3、Vite、Element Plus、Pinia、Vue Router、Axios、hls.js |

## 系统架构

```
                         ┌─────────────────────────────┐
  Vue 3 管理端 :3000 ───▶ │  API 网关 gateway :8080     │
                         │  JWT 鉴权 / 角色控制 / 限流  │
                         └──────────────┬──────────────┘
                                        │ Consul 服务发现 或 静态地址
     ┌──────────┬──────────┬────────────┼───────────┬──────────┬──────────┬──────────┐
     ▼          ▼          ▼            ▼           ▼          ▼          ▼          ▼
 user:8001  doctor:8002 dept:8003  prescription  payment    order      visit      live
                                    :8004         :8005      :8006      :8007      :8008
     │          │          │            │           │          │          │          │
     └──────────┴──────────┴────────────┴─────┬─────┴──────────┴──────────┴──────────┘
                                              ▼
                                    MySQL 8.0 / Redis 7
                                              │
                                    SRS / node-media-server（直播）
                                              │
                                    oss-mock :9000（录播文件模拟 OSS）
```

## 目录结构

```
yiliao_system/
├── gateway/                 # API 网关（鉴权、限流、代理、服务发现）
├── user-service/            # 用户服务（注册登录、资料、用户管理）
├── doctor-service/          # 医生服务（医生信息、排班，含 gRPC 服务端）
├── department-service/      # 科室服务
├── prescription-service/    # 处方服务（药品、库存、处方）
├── payment-service/         # 支付服务（支付单、退款、支付宝沙箱）
├── order-service/           # 订单服务
├── visit-service/           # 就诊服务
├── live-service/            # 直播服务（房间、推流密钥、播放地址、录播）
├── pkg/                     # 公共库（配置、数据库、响应、常量）
├── proto/                   # Protobuf 定义与生成代码
├── deploy/
│   ├── init/01-schema.sql   # 数据库初始化脚本
│   ├── srs/srs.conf         # SRS 流媒体配置
│   ├── local-media/         # 本地 node-media-server（无需 Docker）
│   └── oss/                 # 本地模拟 OSS 存储（录制文件，不入库）
├── oss-mock/                # 模拟 OSS 的静态文件服务
├── yiliao_web/              # Vue 3 前端管理端
├── docker-compose.yml       # MySQL / Redis / SRS / Consul 编排
├── Makefile                 # 构建、静态检查、启动脚本
└── .env.example             # 环境变量示例
```

## 服务与端口

| 服务 | 端口 | 数据库 | 说明 |
| --- | --- | --- | --- |
| gateway | 8080 | - | 统一入口，`/api/v1/**` |
| user-service | 8001 | `user_service` | 认证与用户 |
| doctor-service | 8002 | `doctor_service` | 医生与排班 |
| department-service | 8003 | `department_service` | 科室 |
| prescription-service | 8004 | `prescription_service` | 药品、库存、处方 |
| payment-service | 8005 | `yiliao_payment` | 支付与退款 |
| order-service | 8006 | `yiliao_order` | 订单 |
| visit-service | 8007 | `yiliao_payment` | 就诊（与支付共库） |
| live-service | 8008 | `live_service` | 健康直播 |
| SRS | 1935 / 8081 / 1985 | - | RTMP 推流 / HLS 播放 / HTTP API |
| node-media-server | 1935 / 8888 | - | 本地开发替代 SRS |
| oss-mock | 9000 | - | 录播文件访问 |
| 前端 | 3000 | - | Vite 开发服务器，代理 `/api` 到 8080 |

表结构由各服务启动时的 GORM `AutoMigrate` 自动创建，`deploy/init/01-schema.sql` 只负责创建数据库。

## 快速开始

### 1. 环境要求

- Go 1.25+
- Node.js 18+ 与 npm
- MySQL 8.0、Redis 7（也可用 Docker 启动）
- Docker（可选，用于 SRS / Consul）
- ffmpeg（可选，直播录播需要）

### 2. 启动依赖组件

```bash
docker compose up -d mysql redis
# 需要 Consul 时再执行：
docker compose --profile consul up -d consul
```

未使用 Docker 时，请自行启动本地 MySQL（3306）与 Redis（6379），并执行 `deploy/init/01-schema.sql` 创建数据库。

### 3. 启动后端服务

各服务分别读取自身 `config/config.yml`，需在服务目录下启动：

```bash
# 方式一：逐个启动（每个服务一个终端）
cd gateway              && go run ./cmd    # :8080
cd user-service         && go run ./cmd    # :8001
cd doctor-service       && go run ./cmd    # :8002
cd department-service   && go run ./cmd    # :8003
cd prescription-service && go run ./cmd    # :8004
cd payment-service      && go run ./cmd    # :8005
cd order-service        && go run ./cmd    # :8006
cd visit-service        && go run ./cmd    # :8007
cd live-service         && go run ./cmd    # :8008

# 方式二：Makefile（不含 live-service）
make build                 # 编译到 bin/
make run-gateway           # 运行单个服务，如 make run-user-service
```

服务启动后可访问 `http://localhost:8080/health` 检查网关状态。

### 4. 启动前端

```bash
cd yiliao_web
npm install
npm run dev                # http://localhost:3000
```

生产构建：`npm run build`，产物位于 `yiliao_web/dist`。

### 5. 默认账号

开发环境启动 user-service 时会自动初始化管理员账号：

```
用户名：admin
密码：admin123
```

## 健康直播配置

直播服务支持两种媒体服务器模式，通过 `live-service/config/config.yml` 的 `live.media_mode` 切换，切换时无需改动代码。

| 模式 | media_mode | http_port | 播放地址 |
| --- | --- | --- | --- |
| SRS（Docker，生产） | `srs` | 8081 | `http://<host>:8081/live/<streamKey>.m3u8` |
| 本地媒体服务器 | `hls_path` | 8888 | `http://<host>:8888/live/<streamKey>/index.m3u8` |

**SRS 模式**

```bash
docker compose up -d srs
```

**本地模式（无需 Docker）**

```bash
cd deploy/local-media
npm install
npm start        # RTMP 1935，HTTP/HLS 8888
```

**OBS 推流步骤**

1. 在「健康直播」页面创建直播并点击「开始直播」，弹窗会给出服务器地址与推流密钥
2. OBS「设置 → 推流 → 自定义」：服务器填 `rtmp://127.0.0.1:1935/live`，推流码填 16 位 `streamKey`（只填密钥，不要填完整地址）
3. 在 OBS 场景中添加「视频采集设备」或「显示器采集」，否则观众看不到画面
4. 点击「开始推流」，页面播放器即可看到 HLS 直播画面

ffmpeg 测试推流：

```bash
ffmpeg -re -f lavfi -i testsrc=size=1280x720:rate=25 -f lavfi -i sine=frequency=1000 \
  -c:v libx264 -preset veryfast -c:a aac -f flv rtmp://127.0.0.1:1935/live/<streamKey>
```

录播开启后，开播会通过 ffmpeg 拉流写成分片 MP4，下播后文件落到 `deploy/oss/bucket/recordings`，并由 oss-mock（9000）对外提供访问。

## 配置说明

- 每个服务在 `config/config.yml` 中配置端口、MySQL、Redis、Consul、JWT 等
- 网关与各服务默认关闭 Consul（`consul.enabled: false`），使用配置中的静态地址直连；启用后请把所有服务 `consul.enabled` 置为 `true` 并启动 Consul
- 健康检查间隔为 10s，`DeregisterCriticalServiceAfter` 为 1m；`/health` 不记录访问日志
- 敏感配置支持环境变量覆盖（参见 `.env.example`）：

```bash
MYSQL_ROOT_PASSWORD=123456
JWT_SECRET=change-me-in-production     # 网关与 user-service 必须一致
ALIPAY_APP_ID=
ALIPAY_PRIVATE_KEY=
ALIPAY_PUBLIC_KEY=
```

> 请勿将真实密钥、数据库口令提交到仓库；本地 `.env` 已被 `.gitignore` 忽略。

## 接口约定

- 统一前缀 `/api/v1`，经网关 8080 转发
- 请求头携带 `Authorization: Bearer <token>`
- 统一响应结构：

```json
{
  "code": 0,
  "message": "success",
  "data": {},
  "traceId": "..."
}
```

- 分页响应统一为 `{ "list": [], "total": 0, "page": 1, "pageSize": 10 }`
- 字段命名统一使用 camelCase
- 公开路径（无需登录）：`/health`、`/metrics`、`/api/v1/auth/login`、`/api/v1/auth/register`、`/api/v1/payments/alipay/return`、`/api/v1/payments/alipay/notify`
- 观看端接口 `/api/v1/lives` 采用可选鉴权（匿名可看），开播与管理接口要求医生或管理员角色

主要模块路径：`/auth`、`/users`、`/departments`、`/doctors`、`/schedules`、`/visits`、`/drugs`、`/stocks`、`/prescriptions`、`/orders`、`/payments`、`/lives`

## 常用命令

```bash
make help          # 查看可用命令
make infra-up      # 启动 MySQL / Redis
make build         # 编译所有服务到 bin/
make vet           # 静态检查
make test          # 运行测试
make tidy          # 整理 go.mod
make web-install   # 安装前端依赖
make web-dev       # 启动前端开发服务器
make web-build     # 构建前端
make run-gateway   # 运行指定服务
make clean         # 清理编译产物
```

## 说明

- `bin/`、`logs/`、`yiliao_web/node_modules`、`deploy/oss` 等目录已被 `.gitignore` 忽略，不随仓库提交
- 若某服务启动时提示数据库不存在，请先执行 `deploy/init/01-schema.sql` 或确认 MySQL 已随 compose 初始化
- 直播页面在主播未推流时会提示「暂无画面」并自动重试，属正常现象
