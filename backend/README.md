# TOTP Server - 后端服务

基于 Go + Echo + PostgreSQL 的 TOTP 管理服务

## 功能特性

- 工号（6位数字）登录体系
- JWT 认证（Access Token + Refresh Token）
- TOTP 密钥 AES-256-GCM 加密存储
- 服务端 TOTP 验证码生成
- 管理员密码重置功能
- SSO 扩展预留

## 技术栈

- **Web 框架**: Echo v4
- **数据库**: PostgreSQL + sqlx
- **认证**: JWT v5
- **密码哈希**: bcrypt
- **加密**: AES-256-GCM
- **TOTP 算法**: pquerna/otp
- **日志**: zerolog

## 快速开始

### 1. 安装依赖

```bash
cd backend
go mod tidy
```

### 2. 配置环境变量

```bash
cp .env.example .env
# 编辑 .env 文件，设置数据库和密钥
```

### 3. 启动 PostgreSQL

```bash
# 使用 Docker
docker run -d \
  --name totp-postgres \
  -e POSTGRES_USER=totp_user \
  -e POSTGRES_PASSWORD=totp_password \
  -e POSTGRES_DB=totp_db \
  -p 5432:5432 \
  postgres:15
```

### 4. 运行服务

```bash
# 开发模式
go run main.go

# 或构建后运行
go build -o totp-server
./totp-server
```

服务将启动在 `:8080` 端口

## API 接口

### 认证接口

| 接口 | 方法 | 描述 |
|------|------|------|
| `/api/auth/register` | POST | 用户注册（工号+密码）|
| `/api/auth/login` | POST | 用户登录 |
| `/api/auth/refresh` | POST | 刷新 Token |
| `/api/auth/logout` | POST | 登出 |
| `/api/auth/me` | GET | 获取当前用户 |
| `/api/auth/password` | PUT | 修改密码 |

### TOTP 管理

| 接口 | 方法 | 描述 |
|------|------|------|
| `/api/totp` | GET | 获取 TOTP 列表 |
| `/api/totp` | POST | 添加 TOTP |
| `/api/totp/:id` | GET | 获取 TOTP 详情 |
| `/api/totp/:id` | PUT | 更新 TOTP |
| `/api/totp/:id` | DELETE | 删除 TOTP |
| `/api/totp/:id/code` | POST | 获取验证码 |
| `/api/totp/:id/export` | GET | 获取导出数据（密钥，用于生成二维码）|

### 系统接口

| 接口 | 方法 | 描述 |
|------|------|------|
| `/healthz` | GET | 健康检查 |

## 项目结构

```
backend/
├── config/          # 配置管理
├── db/              # 数据库连接和迁移
│   └── migrations/  # SQL 迁移文件
├── handlers/        # HTTP 处理器
├── middleware/      # Echo 中间件
├── models/          # 数据模型
├── services/        # 业务逻辑层
├── utils/           # 工具函数
├── .env.example     # 环境变量示例
├── go.mod           # Go 模块定义
└── main.go          # 入口文件
```

## 安全说明

1. **TOTP 密钥加密**: 使用 AES-256-GCM 加密存储
2. **密码安全**: bcrypt 哈希，cost factor = 12
3. **JWT 安全**: 分离 Access/Refresh Token，支持撤销
4. **审计日志**: TOTP 导出操作会被记录（用户ID、TOTP ID、IP地址、时间）
5. **HTTPS**: 生产环境必须使用 HTTPS

## 环境变量

| 变量名 | 必填 | 说明 |
|--------|------|------|
| `DATABASE_URL` | 是 | PostgreSQL 连接字符串 |
| `JWT_SECRET` | 是 | JWT 签名密钥（≥32字符）|
| `JWT_REFRESH_SECRET` | 是 | Refresh Token 密钥（≥32字符）|
| `TOTP_ENCRYPTION_KEY` | 是 | AES 密钥（32字节）|
| `SERVER_ADDR` | 否 | 服务地址，默认 `:8080` |
| `LOG_LEVEL` | 否 | 日志级别，默认 `info` |
| `CORS_ORIGINS` | 否 | CORS 来源，默认 `*` |

## 生成加密密钥

```bash
# 生成 32 字节 Base64 编码的密钥
openssl rand -base64 32
```
