# 后端需求总览

## 一、核心功能模块

| 模块 | 功能点 | 说明 |
|------|--------|------|
| **用户认证** | 注册/登录/登出 | JWT 无状态认证，工号（6位数字）登录，bcrypt 密码加密 |
| | Token 刷新 | 支持 access token + refresh token 机制 |
| | 获取/修改用户信息 | 个人资料管理 |
| | 管理员重置密码 | 管理员可将用户密码重置为工号 |
| **TOTP 管理** | 添加 TOTP | 接收密钥参数，AES 加密存储 |
| | 列表/详情/修改/删除 | CRUD 操作，列表不返回密钥 |
| | 获取实时验证码 | 服务端生成当前 TOTP 码 |
| **安全审计** | 登录日志 | 记录 IP、UA、成功/失败状态 |
| **SSO 预留** | 多认证源支持 | 预留字段和配置表 |
| **管理后台（预留）** | 用户管理 | 查看用户列表、启用/禁用用户、重置密码 |

---

## 二、用户标识说明

### 工号体系
- 用户使用 **6位数字工号** 作为唯一标识登录
- 示例：`123456`, `000001`
- 数据库字段：`employee_id` (VARCHAR(6))
- 正则验证：`^\d{6}$`

### 管理员重置密码
- 管理员可将任意本地用户的密码重置为该用户的工号
- 重置后用户需使用工号作为密码登录
- 重置操作会强制撤销该用户的所有登录会话

---

## 三、数据库表结构

| 表名 | 用途 | 关键字段 |
|------|------|----------|
| `users` | 用户信息 | `employee_id`(6位数字), `password_hash`, `role`, `sso_provider`, `sso_id` |
| `totp_secrets` | TOTP 密钥 | `secret_encrypted`(加密存储), `name`, `description`, `issuer` |
| `login_logs` | 登录审计 | `ip_address`, `user_agent`, `success` |
| `sso_configs` | SSO 配置 | `provider`, `config_json`(JSONB) |
| `admin_logs`（预留） | 管理操作审计 | `admin_id`, `action`, `target_type`, `target_id` |

---

## 四、API 接口清单

### 4.1 认证接口

```
POST   /api/auth/register       # 用户注册（工号+密码）
POST   /api/auth/login          # 用户登录（工号+密码）→ 返回 JWT
POST   /api/auth/refresh        # 刷新 Token
POST   /api/auth/logout         # 登出
GET    /api/auth/me             # 获取当前用户信息
PUT    /api/auth/password       # 修改密码
```

### 4.2 TOTP 管理接口

```
GET    /api/totp                # TOTP 列表（无密钥）
POST   /api/totp                # 添加 TOTP
GET    /api/totp/:id            # 获取单个 TOTP 详情
PUT    /api/totp/:id            # 更新 TOTP（名称、备注等）
DELETE /api/totp/:id            # 删除 TOTP
POST   /api/totp/:id/code       # 获取当前验证码（不暴露密钥）
```

### 4.3 系统接口

```
GET    /healthz                 # 健康检查
```

### 4.4 预留管理接口

```
GET    /api/admin/users          # 管理员：获取用户列表
PUT    /api/admin/users/:id      # 管理员：更新用户状态
POST   /api/admin/users/:id/reset-password  # 管理员：重置用户密码为工号
```

---

## 五、安全设计要点

### 5.1 TOTP 密钥加密
- 使用 **AES-256-GCM** 加密存储于 `secret_encrypted` 字段
- 加密密钥通过环境变量注入，不存储于代码或数据库
- 即使数据库泄露，密钥也无法直接读取

### 5.2 密码安全
- 使用 **bcrypt** 算法，cost factor >= 10
- 不存储明文密码
- 管理员重置后的密码默认为用户工号，用户登录后可自行修改

### 5.3 认证安全
- JWT Access Token 有效期：15-30 分钟
- 支持 Refresh Token 机制
- 所有 API（除注册/登录/健康检查外）需 JWT 验证

### 5.4 传输安全
- 生产环境强制 HTTPS
- 密钥等敏感信息不在日志中输出

### 5.5 审计日志
- 记录所有登录尝试（成功/失败）
- 记录管理员操作（密码重置、用户禁用等）
- 记录 IP 地址和用户代理，便于安全分析

### 5.6 权限控制
- 普通用户只能操作自己的 TOTP
- 管理员可操作所有用户（不能操作自己）
- SSO 用户密码由外部系统管理，不支持密码重置

---

## 六、技术依赖

```go
// 核心依赖
github.com/labstack/echo/v4        // Web 框架
github.com/jmoiron/sqlx            // SQL 封装
github.com/lib/pq                  // PostgreSQL 驱动
github.com/pquerna/otp             // TOTP 算法实现
github.com/golang-jwt/jwt/v5       // JWT 认证
golang.org/x/crypto/bcrypt         // 密码哈希
github.com/rs/zerolog              // 结构化日志
github.com/kelseyhightower/envconfig  // 环境变量配置
github.com/go-playground/validator/v10 // 请求参数验证
```

---

## 七、SSO 扩展预留

当前架构已为未来引入 SSO 预留扩展点：

### 7.1 数据库层面
- `users.sso_provider` 和 `sso_id` 字段支持多源认证
- `sso_configs` 表存储外部认证配置（JSONB 格式，灵活扩展）

### 7.2 后端层面
- JWT 认证与 SSO 兼容
- 可新增 `/api/auth/sso/:provider/callback` 路由
- 登录逻辑支持 provider 路由分发

### 7.3 支持的 SSO 类型（预留）
- OAuth2
- OpenID Connect (OIDC)
- LDAP
- SAML

### 7.4 前端层面
- 登录页预留 SSO 登录按钮区域
- 通过 API 获取启用的 SSO 提供商列表

---

## 八、架构设计原则

1. **前后端分离**：前端负责二维码解析（jsQR），后端专注安全存储和验证码生成
2. **密钥不落地**：TOTP 原始密钥只在内存中短暂存在，全程加密存储
3. **无状态设计**：JWT 认证便于水平扩展
4. **最小权限原则**：API 按需授权，列表接口不返回敏感密钥
5. **预留扩展**：SSO 相关表和字段已预留，未来无需改动核心架构
6. **简单身份体系**：使用工号（6位数字）作为唯一标识，简化登录流程
