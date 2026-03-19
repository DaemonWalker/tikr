# Tikr - TOTP 双因素认证管理系统

一个支持多用户、带管理员功能的 TOTP（基于时间的一次性密码）管理工具。

## 技术栈

- **后端**: Go + Echo + SQLite
- **前端**: React + TypeScript + Vite + Ant Design

## 功能特性

- 用户注册/登录（JWT 认证）
- TOTP 密钥管理（增删改查）
- 实时生成 TOTP 验证码
- 二维码扫描/导入
- 管理员后台（用户管理、密码重置）
- 密钥加密存储

## 快速开始

### 后端启动

```bash
cd backend
cp .env.example .env
go mod tidy
go run main.go
```

### 前端启动

```bash
cd frontend
npm install
npm run dev
```

## 项目结构

```
.
├── backend/          # Go 后端
│   ├── handlers/     # HTTP 处理器
│   ├── middleware/   # 中间件
│   ├── models/       # 数据模型
│   ├── services/     # 业务逻辑
│   └── db/           # 数据库
├── frontend/         # React 前端
│   └── src/
└── docs/             # 文档
```

## 默认端口

- 后端: `http://localhost:8080`
- 前端: `http://localhost:5173`
