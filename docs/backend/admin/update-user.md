# 更新用户状态 API（预留管理接口）

## 接口信息

| 项目 | 内容 |
|------|------|
| **接口路径** | `/api/admin/users/:id` |
| **请求方法** | `PUT` |
| **接口描述** | 管理员更新用户状态（启用/禁用）或角色 |
| **是否需要认证** | 是（需要管理员权限） |
| **实现状态** | 预留，暂不实现 |

---

## 预留说明

此接口为未来管理后台预留，当前版本暂不实现。当需要管理员功能时，按此设计书实现。

---

## 请求参数

### Header 参数

| 参数名 | 类型 | 必填 | 描述 |
|--------|------|------|------|
| `Authorization` | string | 是 | Bearer Token，需要管理员权限 |

### Path 参数

| 参数名 | 类型 | 必填 | 描述 |
|--------|------|------|------|
| `id` | integer | 是 | 用户 ID |

### Body 参数 (application/json)

| 参数名 | 类型 | 必填 | 描述 | 验证规则 |
|--------|------|------|------|----------|
| `is_active` | boolean | 条件 | 是否启用账户 | true/false |
| `role` | string | 条件 | 用户角色 | user/admin |

**注意：至少提供一个字段**

---

## 响应格式（设计）

### 成功响应 (HTTP 200)

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "id": 1,
    "employee_id": "123456",
    "is_active": false,
    "role": "user",
    "updated_at": "2024-01-15T10:00:00Z"
  }
}
```

### 错误响应（设计）

**无权访问 (HTTP 403)**
```json
{
  "code": 3001,
  "message": "admin access required"
}
```

**不能操作自己 (HTTP 400)**
```json
{
  "code": 3002,
  "message": "cannot modify your own account"
}
```

**用户不存在 (HTTP 404)**
```json
{
  "code": 3003,
  "message": "user not found"
}
```

---

## 业务逻辑流程（设计）

```
┌─────────────────────────────────────────────────────────────┐
│                         开始                                │
└──────────────────────────────────┬──────────────────────────┘
                                   │
                                   ▼
┌─────────────────────────────────────────────────────────────┐
│ 1. JWT 认证 + 管理员权限检查                                  │
│    - 验证 Token 有效性                                       │
│    - 检查 role = "admin"                                     │
│    - 防止操作自己的账户                                      │
└──────────────────────────────────┬──────────────────────────┘
                                   │
                                   ▼
┌─────────────────────────────────────────────────────────────┐
│ 2. 查询目标用户                                              │
│    - 验证用户存在                                            │
│    - 检查不是当前管理员自己                                   │
└──────────────────────────────────┬──────────────────────────┘
                                   │
                                   ▼
┌─────────────────────────────────────────────────────────────┐
│ 3. 更新用户状态                                              │
│    - 更新 is_active 或 role                                  │
│    - 如禁用账户，可选择撤销其所有 Token                       │
└──────────────────────────────────┬──────────────────────────┘
                                   │
                                   ▼
┌─────────────────────────────────────────────────────────────┐
│ 4. 记录管理操作日志                                          │
│    - 记录操作人、操作对象、修改内容                           │
└──────────────────────────────────┬──────────────────────────┘
                                   │
                                   ▼
┌─────────────────────────────────────────────────────────────┐
│ 5. 返回更新后的用户信息                                      │
└─────────────────────────────────────────────────────────────┘
```

---

## 禁用用户时的附加操作

当 `is_active` 设置为 `false` 时：

1. **撤销所有 Token**
   - 删除用户的所有 Refresh Token
   - Access Token 等待自然过期

2. **记录禁用原因**（可选）
   - 添加 `disabled_reason` 字段
   - 添加 `disabled_by` 字段
   - 添加 `disabled_at` 字段

---

## 密码重置功能

管理员重置用户密码的独立接口：

| 接口 | 方法 | 说明 |
|------|------|------|
| `/api/admin/users/:id/reset-password` | POST | 重置密码为工号 |

详见：`reset-password.md`

---

## 数据库变更（预留）

```sql
-- 用户表添加角色字段
ALTER TABLE users ADD COLUMN role VARCHAR(20) DEFAULT 'user';

-- 创建索引
CREATE INDEX idx_users_role ON users(role);
```

---

## 管理操作日志表（预留）

```sql
CREATE TABLE admin_logs (
    id SERIAL PRIMARY KEY,
    admin_id INTEGER NOT NULL REFERENCES users(id),
    action VARCHAR(50) NOT NULL,           -- 'disable_user', 'enable_user', 'change_role', 'reset_password'
    target_type VARCHAR(50) NOT NULL,      -- 'user', 'totp', etc.
    target_id INTEGER NOT NULL,
    old_value JSONB,
    new_value JSONB,
    ip_address INET,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_admin_logs_admin_id ON admin_logs(admin_id);
CREATE INDEX idx_admin_logs_created_at ON admin_logs(created_at);
```

---

## 实现优先级

| 功能 | 优先级 | 说明 |
|------|--------|------|
| 用户启用/禁用 | 低 | 基础管理功能 |
| 密码重置 | 低 | 管理员重置为工号 |
| Token 撤销 | 低 | 禁用用户/重置密码时触发 |
| 角色修改 | 低 | 需完整 RBAC 设计 |
| 操作日志 | 低 | 审计需要 |
