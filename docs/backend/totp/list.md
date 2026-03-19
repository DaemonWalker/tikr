# 获取 TOTP 列表 API

## 接口信息

| 项目 | 内容 |
|------|------|
| **接口路径** | `/api/totp` |
| **请求方法** | `GET` |
| **接口描述** | 获取当前用户的 TOTP 条目列表（不包含密钥） |
| **是否需要认证** | 是（需要有效的 Access Token） |

---

## 请求参数

### Header 参数

| 参数名 | 类型 | 必填 | 描述 |
|--------|------|------|------|
| `Authorization` | string | 是 | Bearer Token，格式：`Bearer {access_token}` |

### Query 参数

| 参数名 | 类型 | 必填 | 描述 | 默认值 |
|--------|------|------|------|--------|
| `favorite_only` | boolean | 否 | 只返回收藏的条目 | false |
| `sort_by` | string | 否 | 排序字段（created_at/name/sort_order） | sort_order |
| `sort_order` | string | 否 | 排序方向（asc/desc） | asc |

---

## 响应格式

### 成功响应 (HTTP 200)

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "total": 3,
    "items": [
      {
        "id": 1,
        "name": "公司邮箱",
        "description": "IT部门提供的邮箱",
        "issuer": "Google",
        "icon_url": "https://...",
        "algorithm": "SHA1",
        "digits": 6,
        "period": 30,
        "is_favorite": true,
        "sort_order": 0,
        "created_at": "2024-01-10T06:00:00Z",
        "updated_at": "2024-01-15T08:30:00Z"
      },
      {
        "id": 2,
        "name": "GitHub",
        "description": "个人GitHub账号",
        "issuer": "GitHub",
        "icon_url": null,
        "algorithm": "SHA1",
        "digits": 6,
        "period": 30,
        "is_favorite": false,
        "sort_order": 1,
        "created_at": "2024-01-12T10:00:00Z",
        "updated_at": "2024-01-12T10:00:00Z"
      }
    ]
  }
}
```

**字段说明：**
- `id` - TOTP 条目唯一标识
- `name` - 显示名称（用户自定义）
- `description` - 用户备注
- `issuer` - 服务商（如 Google/GitHub）
- `icon_url` - 图标 URL 或 base64
- `algorithm` - 算法（SHA1/SHA256/SHA512）
- `digits` - 验证码位数（6 或 8）
- `period` - 更新周期（秒）
- `is_favorite` - 是否收藏
- `sort_order` - 排序权重
- `created_at` - 创建时间
- `updated_at` - 更新时间

**注意：响应中不包含 `secret_encrypted` 密钥字段**

### 错误响应

**未提供 Token (HTTP 401)**
```json
{
  "code": 2001,
  "message": "authorization header required"
}
```

**Token 无效 (HTTP 401)**
```json
{
  "code": 2002,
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
│    - 验证 Access Token 有效性                                │
│    - 从 Token 中提取 user_id                                 │
└──────────────────────────────────┬──────────────────────────┘
                                   │
                                   ▼
┌─────────────────────────────────────────────────────────────┐
│ 2. 解析查询参数                                              │
│    - favorite_only: bool, 默认 false                         │
│    - sort_by: string, 默认 "sort_order"                      │
│    - sort_order: string (asc/desc), 默认 "asc"               │
└──────────────────────────────────┬──────────────────────────┘
                                   │
                                   ▼
┌─────────────────────────────────────────────────────────────┐
│ 3. 构建查询条件                                              │
│    - WHERE user_id = $1                                      │
│    - 如 favorite_only=true: AND is_favorite = true           │
│    - ORDER BY {sort_by} {sort_order}, id asc                 │
└──────────────────────────────────┬──────────────────────────┘
                                   │
                                   ▼
┌─────────────────────────────────────────────────────────────┐
│ 4. 执行查询（不包含密钥字段）                                 │
│    SQL: SELECT id, name, description, issuer, icon_url,      │
│                  algorithm, digits, period,                  │
│                  is_favorite, sort_order,                    │
│                  created_at, updated_at                      │
│         FROM totp_secrets                                    │
│         WHERE user_id = $1                                   │
│         ORDER BY sort_order ASC, id ASC                      │
└──────────────────────────────────┬──────────────────────────┘
                                   │
                                   ▼
┌─────────────────────────────────────────────────────────────┐
│ 5. 统计总数（可选，分页时使用）                               │
│    SQL: SELECT COUNT(*) FROM totp_secrets WHERE user_id = $1 │
└──────────────────────────────────┬──────────────────────────┘
                                   │
                                   ▼
┌─────────────────────────────────────────────────────────────┐
│ 6. 组装响应数据                                              │
│    - 将查询结果映射到响应结构体                               │
│    - 时间格式转换为 ISO 8601                                 │
│    - 确保不包含 secret_encrypted                             │
└──────────────────────────────────┬──────────────────────────┘
                                   │
                                   ▼
┌─────────────────────────────────────────────────────────────┐
│ 7. 返回 TOTP 列表                                            │
└──────────────────────────────────┬──────────────────────────┘
                                   │
                                   ▼
┌─────────────────────────────────────────────────────────────┐
│                         结束                                │
└─────────────────────────────────────────────────────────────┘
```

---

## 性能优化

### 数据量预估
- 单个用户 TOTP 条目通常 < 50 条
- 无需分页，一次性返回全部

### 排序策略
- 优先按 `sort_order` 排序（用户自定义）
- 其次按 `id` 排序（创建顺序）
- 收藏条目置顶可在前端实现

---

## 错误码说明

| 错误码 | 说明 | HTTP状态码 |
|--------|------|-----------|
| 2001 | 缺少 Authorization Header | 401 |
| 2002 | Token 无效或已过期 | 401 |
| 2003 | 无效的排序参数 | 400 |

---

## 安全考虑

1. **密钥不返回**：SQL 查询明确排除 `secret_encrypted` 字段
2. **数据隔离**：只返回当前用户的 TOTP，WHERE 条件必须包含 user_id
3. **权限验证**：通过 JWT 中间件确保用户已登录

---

## 数据库变更

涉及的表：
- `totp_secrets` - 查询用户的 TOTP 条目列表
