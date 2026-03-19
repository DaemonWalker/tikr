# 健康检查 API

## 接口信息

| 项目 | 内容 |
|------|------|
| **接口路径** | `/healthz` |
| **请求方法** | `GET` |
| **接口描述** | 服务健康状态检查，用于负载均衡和监控 |
| **是否需要认证** | 否 |

---

## 请求参数

无

---

## 响应格式

### 成功响应 (HTTP 200)

**简单健康检查（默认）**：
```json
{
  "status": "healthy",
  "timestamp": "2024-01-15T08:30:00Z"
}
```

**详细健康检查（可选，通过 `?detail=true`）**：
```json
{
  "status": "healthy",
  "timestamp": "2024-01-15T08:30:00Z",
  "version": "1.0.0",
  "checks": {
    "database": {
      "status": "up",
      "response_time_ms": 5
    },
    "disk": {
      "status": "up",
      "free_space_gb": 45.2
    }
  }
}
```

### 异常响应

**数据库连接异常 (HTTP 503)**
```json
{
  "status": "unhealthy",
  "timestamp": "2024-01-15T08:30:00Z",
  "checks": {
    "database": {
      "status": "down",
      "error": "connection refused"
    }
  }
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
│ 1. 解析查询参数                                              │
│    - detail: bool, 是否返回详细信息，默认 false              │
└──────────────────────────────────┬──────────────────────────┘
                                   │
                    ┌──────────────┴──────────────┐
                    │                             │
                    ▼                             ▼
            ┌───────────┐                ┌──────────────┐
            │  detail   │                │  detail=true │
            │  =false   │                │   执行详细   │
            │  或省略   │                │   健康检查   │
            └─────┬─────┘                └──────┬───────┘
                  │                             │
                  ▼                             ▼
┌──────────────────────────────────────┐ ┌─────────────────────────────┐
│ 2a. 简单健康检查                      │ │ 2b. 详细健康检查            │
│    - 返回 HTTP 200                    │ │    - 检查数据库连接         │
│    - status: healthy                  │ │    - 检查磁盘空间（可选）   │
│    - 包含当前时间戳                   │ │    - 检查其他依赖服务       │
└──────────────────┬───────────────────┘ └─────────────┬─────────────┘
                   │                                   │
                   │          ┌────────────────────────┘
                   │          │
                   ▼          ▼
    ┌──────────────────────────────────────┐
    │ 3. 判断检查结果                        │
    │    - 所有检查通过: status = healthy    │
    │    - 任一检查失败: status = unhealthy  │
    └──────────────────┬───────────────────┘
                       │
        ┌──────────────┴──────────────┐
        │                             │
        ▼                             ▼
┌───────────────┐            ┌─────────────────┐
│   healthy     │            │   unhealthy     │
│   HTTP 200    │            │   HTTP 503      │
└───────────────┘            └─────────────────┘
```

---

## 健康检查项

### 基础检查（必须）

| 检查项 | 说明 | 失败处理 |
|--------|------|----------|
| HTTP 服务 | Echo 服务是否正常响应 | 返回 503 |

### 详细检查（可选）

| 检查项 | 说明 | 实现方式 |
|--------|------|----------|
| Database | PostgreSQL 连接是否正常 | 执行 `SELECT 1` |
| Disk Space | 磁盘空间是否充足 | 检查剩余空间比例 |
| Memory | 内存使用是否过高 | 检查内存使用率 |

---

## 实现代码示例

```go
func HealthCheck(c echo.Context) error {
    ctx := c.Request().Context()
    detail := c.QueryParam("detail") == "true"
    
    response := map[string]interface{}{
        "status":    "healthy",
        "timestamp": time.Now().UTC().Format(time.RFC3339),
    }
    
    if detail {
        response["version"] = config.Version
        checks := make(map[string]interface{})
        
        // 数据库检查
        dbCheck := map[string]interface{}{
            "status": "up",
        }
        start := time.Now()
        if err := db.PingContext(ctx); err != nil {
            dbCheck["status"] = "down"
            dbCheck["error"] = err.Error()
            response["status"] = "unhealthy"
            c.Response().WriteHeader(http.StatusServiceUnavailable)
        } else {
            dbCheck["response_time_ms"] = time.Since(start).Milliseconds()
        }
        checks["database"] = dbCheck
        
        response["checks"] = checks
    }
    
    status := http.StatusOK
    if response["status"] == "unhealthy" {
        status = http.StatusServiceUnavailable
    }
    
    return c.JSON(status, response)
}
```

---

## 使用场景

1. **负载均衡健康检查**
   - 配置在 Nginx/HAProxy/云负载均衡器
   - 定期检查 `/healthz`
   - 失败时自动剔除故障节点

2. **容器编排（Kubernetes）**
   ```yaml
   livenessProbe:
     httpGet:
       path: /healthz
       port: 8080
     initialDelaySeconds: 10
     periodSeconds: 10
   
   readinessProbe:
     httpGet:
       path: /healthz?detail=true
       port: 8080
     initialDelaySeconds: 5
     periodSeconds: 5
   ```

3. **监控告警**
   - Prometheus 采集健康状态
   - 异常时触发告警通知

---

## 错误码说明

| 状态码 | 说明 |
|--------|------|
| 200 | 服务健康 |
| 503 | 服务不健康（某项检查失败） |

---

## 安全考虑

1. **信息公开度**：
   - 简单检查不暴露内部细节
   - 详细检查需要内部网络访问或认证（可选）

2. **敏感信息**：
   - 不返回数据库连接字符串
   - 不返回服务器内部路径

3. **限流保护**：
   - 健康检查接口可被频繁调用
   - 可考虑添加 IP 白名单或限流

---

## 数据库变更

涉及的表：无
