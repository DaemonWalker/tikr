# 获取用户列表 API（预留管理接口）

## 接口信息

| 项目 | 内容 |
|------|------|
| **接口路径** | `/api/admin/users` |
| **请求方法** | `GET` |
| **接口描述** | 管理员获取所有用户列表（预留接口） |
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

### Query 参数

| 参数名 | 类型 | 必填 | 描述 | 默认值 |
|--------|------|------|------|--------|
| `page` | integer | 否 | 页码 | 1 |
| `page_size` | integer | 否 | 每页数量 | 20 |
| `search` | string | 否 | 用户名/邮箱搜索 | - |
| `sso_provider` | string | 否 | 按认证源筛选 | - |
| `is_active` | boolean | 否 | 按状态筛选 | - |

---

## 响应格式（设计）

### 成功响应 (HTTP 200)

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "total": 100,
    "page": 1,
    "page_size": 20,
    "items": [
      {
        "id": 1,
        "username": "zhangsan",
        "email": "zhangsan@company.com",
        "sso_provider": "local",
        "is_active": true,
        "totp_count": 5,
        "last_login_at": "2024-01-15T08:30:00Z",
        "created_at": "2024-01-10T06:00:00Z"
      }
    ]
  }
}
```

---

## 权限设计

### 角色定义（预留）

```go
type Role string

const (
    RoleUser  Role = "user"   // 普通用户
    RoleAdmin Role = "admin"  // 管理员
)
```

### JWT 扩展

```json
{
  "sub": "1",
  "username": "admin",
  "role": "admin",
  "type": "access",
  "iat": 1705312200,
  "exp": 1705314000
}
```

### 权限检查中间件

```go
func AdminOnly(next echo.HandlerFunc) echo.HandlerFunc {
    return func(c echo.Context) error {
        user := c.Get("user").(*jwt.Token)
        claims := user.Claims.(jwt.MapClaims)
        
        role, ok := claims["role"].(string)
        if !ok || role != "admin" {
            return echo.NewHTTPError(403, "admin access required")
        }
        
        return next(c)
    }
}
```

---

## 数据库变更（预留）

```sql
-- 用户表添加角色字段
ALTER TABLE users ADD COLUMN role VARCHAR(20) DEFAULT 'user';

-- 创建索引
CREATE INDEX idx_users_role ON users(role);
```

---

## 实现优先级

| 功能 | 优先级 | 说明 |
|------|--------|------|
| 用户列表查询 | 低 | 管理后台需要时实现 |
| 分页功能 | 低 | 配合列表查询 |
| 搜索功能 | 低 | 按用户名/邮箱搜索 |
| 角色系统 | 低 | 需设计完整的 RBAC |
