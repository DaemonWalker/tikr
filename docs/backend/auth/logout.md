# 用户登出 API

## 接口信息

| 项目 | 内容 |
|------|------|
| **接口路径** | `/api/auth/logout` |
| **请求方法** | `POST` |
| **接口描述** | 用户主动登出，使当前 Token 失效（可选实现） |
| **是否需要认证** | 是（需要有效的 Access Token） |

---

## 请求参数

### Header 参数

| 参数名 | 类型 | 必填 | 描述 |
|--------|------|------|------|
| `Authorization` | string | 是 | Bearer Token，格式：`Bearer {access_token}` |

### Body 参数 (application/json) - 可选

| 参数名 | 类型 | 必填 | 描述 | 验证规则 |
|--------|------|------|------|----------|
| `refresh_token` | string | 否 | 刷新令牌（用于撤销） | JWT 字符串 |

### 请求示例

```json
{
  "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

---

## 响应格式

### 成功响应 (HTTP 200)

```json
{
  "code": 0,
  "message": "success",
  "data": null
}
```

### 错误响应

**未提供 Token (HTTP 401)**
```json
{
  "code": 1301,
  "message": "authorization header required"
}
```

**Token 无效 (HTTP 401)**
```json
{
  "code": 1302,
  "message": "invalid or expired token"
}
```

---

## 业务逻辑流程

```
┌─────────────────────────────────────────────────────────────┐
│                         开始                                │
└──────────────────────────────────┬──────────────────────────┘
                                   │
                                   ▼
┌─────────────────────────────────────────────────────────────┐
│ 1. JWT 认证中间件验证                                        │
│    - 检查 Authorization Header 是否存在                      │
│    - 验证 Bearer Token 格式                                  │
│    - 验证 Access Token 签名和有效期                          │
│    - 将 user_id 存入上下文                                   │
└──────────────────────────────────┬──────────────────────────┘
                                   │
                    ┌──────────────┴──────────────┐
                    │                             │
                    ▼                             ▼
            ┌───────────┐                ┌──────────────┐
            │  验证失败  │                │   验证通过   │
            │ 返回 401   │                │   继续处理   │
            └───────────┘                └──────┬───────┘
                                                │
                                                ▼
┌─────────────────────────────────────────────────────────────┐
│ 2. 获取请求中的 Refresh Token（如提供）                       │
│    - 从请求体中解析 refresh_token 字段                       │
└──────────────────────────────────┬──────────────────────────┘
                                   │
                    ┌──────────────┴──────────────┐
                    │                             │
                    ▼                             ▼
            ┌───────────┐                ┌──────────────┐
            │  未提供   │                │    提供      │
            │ 仅使 Access │               │   同时撤销    │
            │ Token 失效  │               │   Refresh    │
            └─────┬─────┘                └──────┬───────┘
                  │                             │
                  ▼                             ▼
┌──────────────────────────────────────┐ ┌─────────────────────────────┐
│ 3a. Access Token 失效处理（可选）      │ │ 3b. Refresh Token 撤销处理  │
│    无状态 JWT 实现方式：               │ │    - 将 Refresh Token 的 jti│
│    - 将当前 Access Token 加入黑名单    │ │      加入撤销列表            │
│    - 记录 token jti + exp 时间         │ │    - 或从有效 Token 存储中   │
│    - 黑名单定期清理（过期后删除）       │ │      删除该记录              │
└──────────────────┬───────────────────┘ └─────────────┬─────────────┘
                   │                                   │
                   └───────────────┬───────────────────┘
                                   │
                                   ▼
┌─────────────────────────────────────────────────────────────┐
│ 4. 清理客户端存储（前端职责，后端建议）                        │
│    - 建议返回响应后前端清除 localStorage/sessionStorage       │
│      中的 access_token 和 refresh_token                      │
└──────────────────────────────────┬──────────────────────────┘
                                   │
                                   ▼
┌─────────────────────────────────────────────────────────────┐
│ 5. 返回成功响应                                              │
└──────────────────────────────────┬──────────────────────────┘
                                   │
                                   ▼
┌─────────────────────────────────────────────────────────────┐
│                         结束                                │
└─────────────────────────────────────────────────────────────┘
```

---

## Token 撤销策略

### 策略一：无状态 JWT（简单实现）
- 客户端直接删除 Token
- 服务端不做任何处理
- **缺点**：Token 在有效期内仍可被使用

### 策略二：Token 黑名单（推荐）

**实现方式**：
1. 使用 Redis 存储已撤销的 Token JTI
2. 每个 JWT 包含唯一标识 `jti` (JWT ID)
3. 验证 JWT 时检查 JTI 是否在黑名单中

**Redis 数据结构**：
```
Key: token:blacklist:{jti}
Value: user_id
TTL: Token 剩余有效期（自动过期删除）
```

**JWT 验证中间件增加检查**：
```go
// 检查 Token 是否在黑名单中
if exists, _ := redis.Exists(ctx, "token:blacklist:"+jti).Result(); exists {
    return errors.New("token has been revoked")
}
```

### 策略三：Refresh Token 存储表

**实现方式**：
1. 数据库存储所有有效的 Refresh Token
2. 登出时删除该用户的 Refresh Token 记录
3. 刷新 Token 时检查数据库中是否存在

**表结构**：
```sql
CREATE TABLE refresh_tokens (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_jti VARCHAR(255) UNIQUE NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

---

## 错误码说明

| 错误码 | 说明 | HTTP状态码 |
|--------|------|-----------|
| 1301 | 缺少 Authorization Header | 401 |
| 1302 | Token 无效或已过期 | 401 |
| 1303 | Token 格式错误（非 Bearer） | 401 |
| 1304 | 撤销 Token 失败 | 500 |

---

## 安全考虑

1. **Token 清理**：建议前端同时清理客户端存储的 Token
2. **HTTPS 强制**：防止 Token 被截获
3. **黑名单清理**：设置合理的 TTL，自动清理过期的黑名单记录
4. **全端登出**：如需支持，可撤销该用户的所有 Refresh Token

---

## 数据库/Redis 变更

### Redis（Token 黑名单方案）
- 使用 Redis 存储撤销的 Token JTI

### 数据库（Refresh Token 表方案）
涉及的表：
- `refresh_tokens` - 删除用户的 Refresh Token 记录
