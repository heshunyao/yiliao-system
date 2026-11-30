# 医疗系统前端

## 项目简介

这是一个基于Vue3 + Element Plus开发的医疗系统前端管理平台，提供就诊管理、医生管理、支付管理等功能。

## 技术栈

- Vue 3
- Vue Router 4
- Element Plus
- Axios
- Vite

## 项目结构

```
yiliao_web/
├── src/
│   ├── api/              # API服务
│   │   ├── base.js       # axios基础配置
│   │   ├── visit.js      # 就诊服务API
│   │   ├── doctor.js     # 医生服务API
│   │   └── payment.js    # 支付服务API
│   ├── assets/           # 静态资源
│   │   └── styles.css    # 全局样式
│   ├── router/           # 路由配置
│   │   └── index.js      # 路由定义
│   ├── views/            # 页面组件
│   │   ├── Dashboard.vue         # 首页仪表盘
│   │   ├── VisitManagement.vue   # 就诊管理
│   │   ├── DoctorManagement.vue  # 医生管理
│   │   └── PaymentManagement.vue # 支付管理
│   ├── App.vue           # 主应用组件
│   └── main.js           # 应用入口
├── index.html            # HTML入口
├── vite.config.js        # Vite配置
├── package.json          # 项目依赖
└── README.md            # 项目说明
```

## 安装依赖

```bash
npm install
```

## 开发运行

```bash
npm run dev
```

访问地址：http://localhost:3000

## 构建生产版本

```bash
npm run build
```

## 预览生产版本

```bash
npm run preview
```

## API配置

前端通过网关（http://localhost:8080）统一访问后端服务，后端服务通过Consul进行服务发现。

Vite配置中的代理设置：
```javascript
proxy: {
  '/api': {
    target: 'http://localhost:8080',
    changeOrigin: true,
    rewrite: (path) => path.replace(/^\/api/, '')
  }
}
```

## 功能模块

### 1. 首页仪表盘
- 显示今日就诊数、医生总数、今日收入等统计信息
- 展示近期就诊记录

### 2. 就诊管理
- 创建就诊记录（挂号）
- 查询就诊记录
- 开始就诊、完成就诊、取消就诊
- 查看就诊详情

### 3. 医生管理
- 查询医生列表
- 查看医生详情

### 4. 支付管理
- 查询支付记录
- 模拟支付
- 取消支付
- 退款操作

## 注意事项

1. 请确保后端服务已经启动并注册到Consul
2. 网关服务（8080端口）需要正常运行
3. 前端默认访问地址：http://localhost:3000
