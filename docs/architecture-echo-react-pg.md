# TOTP 系统架构方案 - Echo + React + PostgreSQL

## 1. 技术栈选型

### 1.1 后端技术栈

| 组件 | 技术选型 | 版本 | 选型理由 |
|------|----------|------|----------|
| Web 框架 | Echo v4 | v4.11+ | 轻量高效、中间件设计简洁、内存占用低、文档清晰 |
| 数据库 | PostgreSQL | 15+ | 部门已有设施、支持 JSON 字段（预留SSO扩展）、并发性能优秀 |
| 数据库驱动 | lib/pq | 最新 | PostgreSQL 官方推荐驱动 |
| SQL 封装 | sqlx | v1.3+ | 轻量级查询辅助，不用 ORM，保持 SQL 控制权 |
| 认证 | JWT | v5 | 无状态认证，预留 SSO 扩展接口 |
| 密码哈希 | bcrypt | 标准库 | 安全、成熟 |
| TOTP 算法 | pquerna/otp | v1.4+ | 标准实现，支持 TOTP/HOTP |
| 日志 | zerolog | 最新 | 高性能结构化日志 |
| 配置 | envconfig + yaml | 标准 | 支持环境变量和配置文件 |
| 验证 | validator | v10 | 请求参数验证 |

### 1.2 前端技术栈

| 组件 | 技术选型 | 版本 | 选型理由 |
|------|----------|------|----------|
| 框架 | React | ^18.2.0 | 生态成熟、组件化开发 |
| 路由 | React Router | ^6.22.0 | 标准路由方案，已配置 v7 future flags |
| 构建工具 | Vite | ^5.1.0 | 极速冷启动、配置简单 |
| 语言 | TypeScript | ^5.3.3 | 类型安全、维护性好 |
| UI 组件库 | Ant Design | ^5.14.0 | 企业级设计、中文文档完善、组件丰富 |
| 图标 | @ant-design/icons | ^5.3.0 | 与 AntD 风格统一 |
| 路由 | React Router | ^6.22.0 | 标准路由方案 |
| 数据获取 | TanStack Query | ^5.20.0 | 自动缓存、刷新、错误处理，减少样板代码 |
| 状态管理 | Zustand | ^4.5.0 | 轻量级，比 Redux 简单，比 Context 性能好 |
| HTTP 客户端 | Axios | ^1.6.7 | 拦截器支持、请求取消 |
| 表单处理 | React Hook Form | ^7.50.0 | 性能优秀、验证集成方便 |
| 日期处理 | Dayjs | ^1.11.10 | 体积小巧、API 与 Moment 兼容 |
| 二维码解析 | jsQR | ^1.4.0 | 纯前端解析，不上传图片到服务器，保护隐私 |
| 通知提示 | react-hot-toast | ^2.4.1 | 简洁美观 |

---

## 2. 项目结构

```
totp-server/
├── backend/                          # Go 后端
│   ├── go.mod
│   ├── go.sum
│   ├── main.go                       # 入口：服务启动、路由注册、静态文件嵌入
│   ├── config/                       # 配置管理
│   │   └── config.go                 # 配置结构体、加载逻辑（ENV + YAML）
│   ├── db/                           # 数据库相关
│   │   ├── db.go                     # sqlx.DB 初始化、连接池配置
│   │   ├── migrations/               # SQL 迁移文件
│   │   │   ├── 001_init_schema.sql
│   │   │   └── 002_add_sso_fields.sql
│   │   └── queries.go                # SQL 查询常量（可选）
│   ├── handlers/                     # HTTP 处理器（Controller）
│   │   ├── auth.go                   # 登录、注册、刷新 Token
│   │   ├── totp.go                   # TOTP 增删改查、获取实时码
│   │   └── health.go                 # 健康检查
│   ├── middleware/                   # Echo 中间件
│   │   ├── jwt.go                    # JWT 验证中间件
│   │   ├── cors.go                   # 跨域配置
│   │   ├── logger.go                 # 请求日志
│   │   └── error.go                  # 统一错误处理
│   ├── models/                       # 数据模型（结构体 + 方法）
│   │   ├── user.go                   # 用户模型
│   │   ├── totp_secret.go            # TOTP 密钥模型
│   │   └── login_log.go              # 登录日志模型
│   ├── services/                     # 业务逻辑层
│   │   ├── auth_service.go           # 认证业务（密码验证、Token 签发）
│   │   ├── totp_service.go           # TOTP 业务（密钥加密存储、码生成）
│   │   └── crypto_service.go         # 加密服务（AES 加密 TOTP 密钥）
│   ├── utils/                        # 工具函数
│   │   ├── response.go               # 统一响应格式封装
│   │   ├── validator.go              # 验证器工具
│   │   └── time.go                   # 时间工具（时区处理）
│   └── dist/                         # 前端构建产物（由构建流程复制）
│       ├── index.html
│       ├── assets/
│       └── ...
│
├── frontend/                         # React 前端（已完整实现）
│   ├── index.html                    # HTML 入口
│   ├── package.json                  # 项目依赖
│   ├── tsconfig.json                 # TypeScript 配置
│   ├── vite.config.ts                # Vite 配置
│   └── src/
│       ├── main.tsx                  # 应用入口（QueryClient + ConfigProvider）
│       ├── App.tsx                   # 根组件、路由配置
│       ├── vite-env.d.ts             # Vite 类型声明
│       ├── api/                      # API 请求封装
│       │   ├── client.ts             # Axios 实例配置（拦截器、BASE_URL）
│       │   ├── auth.ts               # 认证相关接口
│       │   ├── totp.ts               # TOTP 相关接口
│       │   ├── admin.ts              # 管理后台接口
│       │   └── index.ts              # 统一导出
│       ├── components/               # 公共/业务组件
│       │   ├── Layout.tsx            # 页面布局（侧边栏/顶部导航）
│       │   ├── PrivateRoute.tsx      # 路由守卫
│       │   ├── TOTPCodeCard.tsx      # TOTP 码展示卡片（含复制按钮）
│       │   ├── QRCodeUploader.tsx    # 二维码图片上传/解析组件（支持粘贴）
│       │   ├── GlobalCountdown.tsx   # 全局倒计时进度条（底部固定）
│       │   ├── GlobalCountdown.tsx   # 全局倒计时进度条（底部固定）
│       │   ├── CopyButton.tsx        # 一键复制按钮
│       │   └── index.ts              # 统一导出
│       ├── pages/                    # 页面组件
│       │   ├── Login.tsx             # 登录页
│       │   ├── Register.tsx          # 注册页
│       │   ├── Dashboard.tsx         # 首页（TOTP 列表、搜索）
│       │   ├── AddTOTP.tsx           # 添加 TOTP 页面（二维码/手动）
│       │   ├── EditTOTP.tsx          # 编辑 TOTP 页面
│       │   ├── Settings.tsx          # 个人设置（密码修改、登录日志）
│       │   ├── index.ts              # 统一导出
│       │   └── admin/
│       │       └── UserManagement.tsx  # 用户管理（管理员）
│       ├── hooks/                    # 自定义 Hooks
│       │   ├── useAuth.ts            # 认证相关 Hook
│       │   ├── useTOTP.ts            # TOTP 刷新逻辑（定时器）
│       │   ├── useCountdown.ts       # 倒计时 Hook
│       │   ├── useCopy.ts            # 剪贴板复制 Hook
│       │   ├── useDebounce.ts        # 防抖 Hook
│       │   ├── useMediaQuery.ts      # 响应式断点检测
│       │   └── index.ts              # 统一导出
│       ├── store/                    # 状态管理（Zustand）
│       │   ├── authStore.ts          # 用户认证状态（持久化）
│       │   ├── totpStore.ts          # TOTP 列表状态
│       │   ├── uiStore.ts            # UI 状态（侧边栏折叠）
│       │   └── index.ts              # 统一导出
│       ├── types/                    # TypeScript 类型定义
│       │   └── index.ts              # 所有类型定义
│       └── utils/                    # 工具函数
│           ├── time.ts               # 时间计算（TOTP 有效期、格式化）
│           └── copy.ts               # 剪贴板操作
│
├── scripts/                          # 构建脚本
│   ├── build.sh                      # Linux/Mac 构建脚本
│   └── build.ps1                     # Windows 构建脚本
│
├── deploy/                           # 部署配置
│   ├── docker/
│   │   ├── Dockerfile                # 单容器构建（Go + React + embed）
│   │   └── Dockerfile.multi          # 多阶段构建示例
│   ├── docker-compose.yml            # 生产部署（App + PostgreSQL）
│   └── docker-compose.dev.yml        # 开发部署
│
└── docs/                             # 文档
    ├── architecture-echo-react-pg.md # 本架构文档
    ├── deployment-guide.md           # 部署指南
    ├── api-spec.md                   # API 接口规范
    └── frontend/                     # 前端设计文档
        ├── README.md
        ├── auth/                     # 认证模块设计
        ├── totp/                     # TOTP 模块设计
        ├── settings/                 # 设置模块设计
        ├── admin/                    # 管理后台设计
        ├── common/                   # 公共组件设计
        ├── components/               # 业务组件设计
        ├── api/                      # API 层设计
        ├── store/                    # 状态管理设计
        └── hooks/                    # Hooks 设计
```

---

## 3. 部署方案

### 3.1 方案一：双容器部署（推荐生产环境）

使用 Docker Compose 分别运行应用和数据库，数据持久化，易于维护。

**适用场景**：生产环境、需要数据持久化、便于备份升级

**架构**：
```
┌─────────────────────────────────────────────┐
│              Docker Compose                  │
│  ┌──────────────────┐  ┌──────────────────┐ │
│  │    totp-app      │  │   postgres:15    │ │
│  │  (Echo + React)  │  │   (数据卷挂载)    │ │
│  │   - 端口 8080     │  │   - 端口 5432    │ │
│  └──────────────────┘  └──────────────────┘ │
└─────────────────────────────────────────────┘
```

**特点**：
- 应用与数据库分离，便于独立升级
- PostgreSQL 数据使用命名卷持久化
- 支持环境变量配置数据库连接
- 一键启动/停止

### 3.2 方案二：单容器部署（简化部署）

将 PostgreSQL 和应用打包在同一个容器，使用 supervisor 管理多进程。

**适用场景**：快速演示、单机部署、简化分发

**架构**：
```
┌─────────────────────────────────────────────┐
│              单 Docker 容器                  │
│  ┌───────────────────────────────────────┐  │
│  │  supervisord                          │  │
│  │   ├─ Echo Server (前台)               │  │
│  │   └─ PostgreSQL (后台)                │  │
│  └───────────────────────────────────────┘  │
│  端口：8080 (App)                           │
└─────────────────────────────────────────────┘
```

**特点**：
- 只需运行一个容器
- 内置数据库，零外部依赖
- 数据通过卷挂载持久化
- 镜像较大（约 200MB+）

### 3.3 方案三：裸机部署

直接在 Ubuntu/Windows 服务器上部署，不依赖 Docker。

**适用场景**：已有 PostgreSQL 服务器、容器限制环境

**组件**：
1. 编译 Go 后端为单二进制文件
2. 构建 React 前端为静态文件
3. 配置反向代理（Nginx/Caddy，可选）
4. 使用 systemd 管理服务（Linux）

---

## 4. 数据库设计

### 4.1 表结构

```sql
-- 用户表
CREATE TABLE users (
    id              SERIAL PRIMARY KEY,
    employee_id     VARCHAR(6) UNIQUE NOT NULL, -- 工号（6位数字）
    password_hash   VARCHAR(255),              -- bcrypt 哈希，SSO 用户可为空
    
    -- 角色和权限
    role            VARCHAR(20) DEFAULT 'user', -- 'user', 'admin'
    
    -- SSO 预留字段
    sso_provider    VARCHAR(20) DEFAULT 'local', -- 'local', 'oauth2', 'ldap', 'oidc'
    sso_id          VARCHAR(100),               -- 外部系统用户标识
    
    -- 安全字段
    is_active       BOOLEAN DEFAULT TRUE,
    last_login_at   TIMESTAMP,
    created_at      TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at      TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- TOTP 密钥表
CREATE TABLE totp_secrets (
    id              SERIAL PRIMARY KEY,
    user_id         INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    
    -- 显示信息
    name            VARCHAR(100) NOT NULL,      -- 显示名称，如 "公司邮箱"
    description     TEXT,                       -- 用户备注
    issuer          VARCHAR(100),               -- 服务商，如 "Google"
    icon_url        VARCHAR(500),               -- 图标 URL 或 base64
    
    -- TOTP 核心数据（AES 加密存储）
    secret_encrypted BYTEA NOT NULL,            -- 加密后的密钥
    
    -- TOTP 参数（通常默认值即可）
    algorithm       VARCHAR(10) DEFAULT 'SHA1', -- 算法: SHA1/SHA256/SHA512
    digits          INTEGER DEFAULT 6,          -- 位数: 6 或 8
    period          INTEGER DEFAULT 30,         -- 周期: 30 秒
    
    -- 排序和管理
    sort_order      INTEGER DEFAULT 0,
    is_favorite     BOOLEAN DEFAULT FALSE,
    
    created_at      TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at      TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 登录日志（审计）
CREATE TABLE login_logs (
    id              SERIAL PRIMARY KEY,
    user_id         INTEGER REFERENCES users(id) ON DELETE SET NULL,
    employee_id     VARCHAR(6),                 -- 尝试登录的工号
    ip_address      INET,
    user_agent      TEXT,
    success         BOOLEAN NOT NULL,
    fail_reason     VARCHAR(100),               -- 失败原因
    created_at      TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- SSO 配置表（预留）
CREATE TABLE sso_configs (
    id              SERIAL PRIMARY KEY,
    provider        VARCHAR(20) UNIQUE NOT NULL, -- 'oauth2', 'oidc', 'saml'
    name            VARCHAR(50) NOT NULL,        -- 显示名称
    config_json     JSONB NOT NULL,              -- 灵活配置参数
    is_enabled      BOOLEAN DEFAULT FALSE,
    created_at      TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at      TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 管理员操作日志（预留）
CREATE TABLE admin_logs (
    id              SERIAL PRIMARY KEY,
    admin_id        INTEGER NOT NULL REFERENCES users(id),
    action          VARCHAR(50) NOT NULL,        -- 'reset_password', 'disable_user', etc.
    target_type     VARCHAR(50) NOT NULL,        -- 'user', 'totp'
    target_id       INTEGER NOT NULL,
    old_value       JSONB,
    new_value       JSONB,
    ip_address      INET,
    created_at      TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 刷新令牌表（用于撤销功能）
CREATE TABLE refresh_tokens (
    id              SERIAL PRIMARY KEY,
    user_id         INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_jti       VARCHAR(255) UNIQUE NOT NULL,
    expires_at      TIMESTAMP NOT NULL,
    created_at      TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 索引
CREATE INDEX idx_users_employee_id ON users(employee_id);
CREATE INDEX idx_users_role ON users(role);
CREATE INDEX idx_totp_secrets_user_id ON totp_secrets(user_id);
CREATE INDEX idx_login_logs_user_id ON login_logs(user_id);
CREATE INDEX idx_login_logs_created_at ON login_logs(created_at);
CREATE INDEX idx_login_logs_employee_id ON login_logs(employee_id);
CREATE INDEX idx_admin_logs_admin_id ON admin_logs(admin_id);
CREATE INDEX idx_refresh_tokens_user_id ON refresh_tokens(user_id);
CREATE INDEX idx_refresh_tokens_token_jti ON refresh_tokens(token_jti);

-- 插入默认管理员账号（工号: 000001, 密码: 000001）
-- 注意：生产环境应该修改默认密码
-- 密码哈希使用 bcrypt 生成
INSERT INTO users (employee_id, password_hash, role, sso_provider, is_active)
VALUES ('000001', '$2a$12$6Ij2xsLb2a20a7ZZXbWfqOnc9SFaCl2.XZECvzjdTWfIOT7u59/yu', 'admin', 'local', true)
ON CONFLICT (employee_id) DO NOTHING;
```

### 4.2 数据安全设计

1. **TOTP 密钥加密**：
   - 使用 AES-256-GCM 加密存储于 `secret_encrypted` 字段
   - 加密密钥通过环境变量注入，不存储于代码或数据库
   - 即使数据库泄露，密钥也无法直接读取

2. **密码安全**：
   - 使用 bcrypt 算法，cost factor >= 10
   - 不存储明文密码

3. **审计日志**：
   - 记录所有登录尝试（成功/失败）
   - 记录管理员操作（密码重置、用户禁用等）
   - 记录 IP 和用户代理，便于安全分析

4. **权限控制**：
   - 普通用户只能操作自己的 TOTP
   - 管理员可操作所有用户（不能操作自己）
   - SSO 用户密码由外部系统管理，不支持密码重置

---

## 5. API 路由设计

```
GET    /healthz                  # 健康检查

# 认证接口（无需登录）
POST   /api/auth/register       # 用户注册（工号+密码）
POST   /api/auth/login          # 用户登录（工号+密码）
POST   /api/auth/refresh        # 刷新 Token

# 认证接口（需要登录）
POST   /api/auth/logout         # 登出
GET    /api/auth/me             # 获取当前用户信息
PUT    /api/auth/password       # 修改密码
GET    /api/auth/login-logs     # 获取登录日志（分页）

# TOTP 管理（需要登录）
GET    /api/totp                 # 获取用户 TOTP 列表
POST   /api/totp                 # 添加 TOTP
GET    /api/totp/:id             # 获取单个 TOTP 详情
PUT    /api/totp/:id             # 更新 TOTP（名称、备注等）
DELETE /api/totp/:id             # 删除 TOTP
POST   /api/totp/:id/code        # 获取当前验证码（不暴露密钥）

# 管理后台（需要管理员权限）
GET    /api/admin/users                    # 获取用户列表（分页、筛选）
PUT    /api/admin/users/:id                # 更新用户状态/角色
POST   /api/admin/users/:id/reset-password # 重置用户密码为工号
GET    /api/admin/users/:id/logs           # 获取用户登录日志

# 前端路由由后端统一托管（SPA 模式）
GET    /*                        # 返回 index.html
```

---

## 6. 前端页面设计

### 6.1 页面清单

| 路由 | 页面 | 权限 | 主要功能 |
|------|------|------|----------|
| `/login` | 登录页 | 公开 | 6位数字工号/密码登录、SSO按钮预留 |
| `/register` | 注册页 | 公开 | 工号/密码/确认密码注册 |
| `/` | 仪表盘 | 登录用户 | TOTP卡片网格、全局倒计时刷新、搜索筛选、一键复制 |
| `/add` | 添加TOTP | 登录用户 | 二维码上传解析(jsQR)、手动输入、信息确认 |
| `/edit/:id` | 编辑TOTP | 登录用户 | 修改名称/备注、查看当前码、删除TOTP |
| `/settings` | 个人设置 | 登录用户 | 账号信息、修改密码、登录日志 |
| `/admin` | 用户管理 | 管理员 | 用户列表、启用/禁用、重置密码、查看日志 |

### 6.2 核心功能设计

**仪表盘页**：
- 响应式网格布局展示 TOTP 卡片（1/2/3/4列）
- 每张卡片：名称、服务商、当前6位码、复制按钮、收藏/编辑/删除
- 全局底部倒计时进度条，统一控制所有验证码刷新
- 自动同步刷新（30秒周期，倒计时归零自动获取新码）
- 实时搜索筛选（防抖300ms）
- 收藏置顶、支持排序

**添加 TOTP**：
- Tab切换：二维码导入 / 手动输入
- 二维码图片上传，支持点击、拖拽、粘贴三种方式
- 前端 jsQR 本地解析（图片不上传服务器）
- 解析 `otpauth://` URL格式，自动提取密钥/服务商/账号
- 表单验证：显示名称必填、备注可选
- 保存成功后返回仪表盘

**编辑 TOTP**：
- 当前验证码预览（用于验证）
- 可编辑：显示名称、备注、收藏状态
- 不可编辑：密钥、服务商、算法参数（安全考虑）
- 支持删除（二次确认）

**个人设置**：
- 账号信息：工号、角色、认证方式、注册时间、最后登录
- 修改密码：原密码验证、新密码确认（SSO用户隐藏）
- 登录日志：最近20条，含时间/IP/设备/状态

**用户管理（管理员）**：
- 用户列表：分页、筛选（角色/状态/关键词）
- 操作：启用/禁用开关、重置密码、查看日志
- 安全限制：管理员不能操作自己

---

## 7. 关键依赖版本锁定

### Go Modules
```
require (
    github.com/labstack/echo/v4 v4.11.4
    github.com/lib/pq v1.10.9
    github.com/jmoiron/sqlx v1.3.5
    github.com/pquerna/otp v1.4.0
    golang.org/x/crypto v0.21.0
    github.com/golang-jwt/jwt/v5 v5.2.0
    github.com/rs/zerolog v1.32.0
    github.com/kelseyhightower/envconfig v1.4.0
    github.com/go-playground/validator/v10 v10.19.0
)
```

### NPM Packages (package.json)
```json
{
  "dependencies": {
    "react": "^18.2.0",
    "react-dom": "^18.2.0",
    "react-router-dom": "^6.22.0",
    "antd": "^5.14.0",
    "@ant-design/icons": "^5.3.0",
    "@tanstack/react-query": "^5.20.0",
    "axios": "^1.6.7",
    "zustand": "^4.5.0",
    "jsqr": "^1.4.0",
    "react-hook-form": "^7.50.0",
    "dayjs": "^1.11.10",
    "react-hot-toast": "^2.4.1"
  },
  "devDependencies": {
    "@types/react": "^18.2.55",
    "@types/react-dom": "^18.2.19",
    "@vitejs/plugin-react": "^4.2.1",
    "typescript": "^5.3.3",
    "vite": "^5.1.0"
  }
}
```

---

## 8. 开发与部署流程

### 8.1 开发环境启动

**后端**：
```bash
cd backend
go mod tidy
go run main.go
# 服务启动在 :8080
```

**前端**：
```bash
cd frontend
npm install
npm run dev
# 默认端口 5173，代理已配置到后端 8080
```

**启动顺序**：先启动后端，再启动前端

### 8.2 API 响应格式

后端采用统一响应格式：

```typescript
// 成功响应
{
  code: 0,
  message: "success",
  data: { ... }  // 实际数据在 data 字段中
}

// 错误响应
{
  code: 110001,  // 错误码
  message: "invalid employee_id or password"
}
```

前端 API 客户端自动提取 `response.data.data`。

### 8.3 Token 字段说明

登录响应字段：
```typescript
{
  access_token: string;   // 访问令牌（注意不是 token）
  refresh_token: string;  // 刷新令牌
  user: User;
}
```

### 8.4 TOTP 列表响应

```typescript
// GET /api/totp
{
  total: number;
  items: TOTPItem[];
}

### 8.5 构建流程

**前端构建**：
```bash
cd frontend
npm run build
# 生成 dist/ 目录
```

**后端构建**（嵌入前端静态文件）：
```bash
# 复制前端构建产物到后端
cp -r frontend/dist backend/dist

# 构建 Go 二进制文件
cd backend
go build -o totp-server main.go
```

### 8.6 部署方式

**Docker Compose（推荐）**：
```bash
cd deploy
docker-compose up -d
```

**裸机部署**：
```bash
# 1. 上传 totp-server 二进制和 dist 目录
# 2. 配置环境变量或 config.yaml
# 3. 使用 systemd 管理服务
sudo systemctl start totp-server
```

---

## 9. 已知问题与注意事项

### 9.1 浏览器扩展冲突

某些浏览器扩展（如密码管理器、广告拦截器）可能会注入 `autoinsert.js` 脚本，导致控制台出现 `isDragging` 重复声明的错误。这是扩展的问题，不影响应用功能。

**解决方案**：
- 使用无痕模式访问
- 或禁用可疑的浏览器扩展

### 9.2 前端响应式处理

- 标题文字使用 `wordBreak: 'break-all'` 自动换行
- Card 组件使用 `styles.body` 替代已弃用的 `bodyStyle`
- Tabs 组件使用 `items` 属性替代 `TabPane`

### 9.3 React Router Future Flags

已配置 v7 迁移所需的 future flags：
```tsx
<Router future={{ v7_startTransition: true, v7_relativeSplatPath: true }}>
```

## 10. 身份认证与权限
- 用户使用 **6位数字工号** 作为唯一标识登录
- 示例：`123456`, `000001`
- 正则验证：`^\d{6}$`

### 10.2 角色系统
| 角色 | 权限 |
|------|------|
| `user` | 管理自己的 TOTP，修改自己的密码 |
| `admin` | 用户所有权限 + 管理其他用户（禁用/启用、重置密码） |

### 10.3 管理员功能
- **重置密码**：将用户密码重置为其工号，并强制撤销该用户所有登录会话
- **用户管理**：查看用户列表、启用/禁用用户账户、查看用户登录日志
- **操作审计**：所有管理员操作记录到 `admin_logs` 表

### 10.4 SSO 扩展预留
当前架构已为 SSO 预留扩展点：

1. **数据库层面**：
   - `users.sso_provider` 和 `sso_id` 字段支持多源认证
   - `sso_configs` 表存储外部认证配置

2. **后端层面**：
   - JWT 认证与 SSO 兼容
   - 可新增 `/api/auth/sso/:provider/callback` 路由
   - 登录逻辑支持 provider 路由分发

3. **前端层面**：
   - 登录页预留 SSO 登录按钮区域
   - 通过 API 获取启用的 SSO 提供商列表
   - 个人设置中SSO用户隐藏密码修改区域

未来引入 SSO 时，无需改动核心架构，只需新增 handler 和配置。

---

## 11. 前端架构特点

### 11.1 隐私保护设计
- **二维码本地解析**：使用 `jsQR` 在浏览器端完成解析，图片数据不会发送到后端
- **粘贴上传支持**：支持直接粘贴截图，无需保存文件
- **密钥不暴露**：TOTP密钥仅用于添加时传输，日常通过API获取验证码

### 11.2 状态管理策略
- **服务端状态**：使用 TanStack Query 管理（TOTP列表、用户数据）
- **客户端全局状态**：使用 Zustand 管理（认证状态、UI状态）
- **本地状态**：React useState/useReducer

### 11.3 性能优化
- TOTP验证码通过全局倒计时统一刷新
- 使用 `React.memo` 优化卡片组件
- 搜索使用防抖（300ms）
- 全局进度条使用 CSS transition 动画

### 11.4 响应式设计
| 屏幕宽度 | 布局调整 |
|----------|----------|
| < 576px | 单列卡片、侧边栏折叠为抽屉 |
| 576px - 768px | 双列卡片 |
| 768px - 1200px | 三列卡片 |
| > 1200px | 四列卡片 |
