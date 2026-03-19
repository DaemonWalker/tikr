# TIKR - TOTP 管理系统

> ⚠️ **重要**: 详细文档请查看 [backend/README.md](backend/README.md)

## 技术栈

| 后端 | 前端 |
|------|------|
| Go + Echo | React 18 + TypeScript |
| PostgreSQL | Vite |
| JWT (Access/Refresh) | Ant Design 5 |
| AES-256-GCM | Zustand |

## 常用命令

```bash
# 后端
cd backend && go mod tidy && go run main.go        # 开发

# 前端  
cd frontend && npm install && npm run dev          # 开发
```

## 项目结构

```
backend/           # Go 服务
├── handlers/      # HTTP 处理器
├── services/      # 业务逻辑
├── models/        # 数据模型
└── db/migrations/ # SQL 迁移

frontend/          # React 应用
├── src/
│   ├── api/       # API 客户端
│   ├── stores/    # Zustand 状态
│   └── components/# React 组件
```

## 开发须知

1. **启动顺序**: 先 PostgreSQL → 后端 `:8080` → 前端 `:5173`
2. **环境变量**: 复制 `backend/.env.example` 并填写密钥
3. **密钥生成**: `openssl rand -base64 32`
