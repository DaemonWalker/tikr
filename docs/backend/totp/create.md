# 添加 TOTP API

## 接口信息

| 项目 | 内容 |
|------|------|
| **接口路径** | `/api/totp` |
| **请求方法** | `POST` |
| **接口描述** | 添加新的 TOTP 条目，密钥将使用 AES 加密存储 |
| **是否需要认证** | 是（需要有效的 Access Token） |

---

## 请求参数

### Header 参数

| 参数名 | 类型 | 必填 | 描述 |
|--------|------|------|------|
| `Authorization` | string | 是 | Bearer Token，格式：`Bearer {access_token}` |

### Body 参数 (application/json)

| 参数名 | 类型 | 必填 | 描述 | 验证规则 |
|--------|------|------|------|----------|
| `secret` | string | 是 | TOTP 密钥（Base32 编码） | 非空，有效的 Base32 字符串 |
| `name` | string | 是 | 显示名称 | 长度 1-100 |
| `description` | string | 否 | 备注说明 | 长度 0-500 |
| `issuer` | string | 否 | 服务商 | 长度 0-100 |
| `algorithm` | string | 否 | 算法 | SHA1/SHA256/SHA512，默认 SHA1 |
| `digits` | integer | 否 | 验证码位数 | 6 或 8，默认 6 |
| `period` | integer | 否 | 更新周期（秒） | 默认 30 |

### 请求示例

```json
{
  "secret": "JBSWY3DPEHPK3PXP",
  "name": "公司邮箱",
  "description": "IT部门提供的邮箱",
  "issuer": "Google",
  "algorithm": "SHA1",
  "digits": 6,
  "period": 30
}
```

---

## 响应格式

### 成功响应 (HTTP 201)

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "id": 1,
    "name": "公司邮箱",
    "description": "IT部门提供的邮箱",
    "issuer": "Google",
    "algorithm": "SHA1",
    "digits": 6,
    "period": 30,
    "is_favorite": false,
    "sort_order": 0,
    "created_at": "2024-01-15T08:30:00Z"
  }
}
```

### 错误响应

**密钥格式错误 (HTTP 400)**
```json
{
  "code": 2101,
  "message": "invalid secret format",
  "details": "secret must be a valid base32 string"
}
```

**参数验证失败 (HTTP 400)**
```json
{
  "code": 2102,
  "message": "validation failed",
  "errors": [
    {"field": "name", "message": "name is required"}
  ]
}
```

**无效的算法 (HTTP 400)**
```json
{
  "code": 2103,
  "message": "invalid algorithm, must be SHA1, SHA256 or SHA512"
}
```

**无效的 digits (HTTP 400)**
```json
{
  "code": 2104,
  "message": "digits must be 6 or 8"
}
```

**未提供 Token (HTTP 401)**
```json
{
  "code": 2105,
  "message": "authorization header required"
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
│ 2. 参数校验                                                  │
│    - secret: 非空，尝试 Base32 解码验证                      │
│    - name: 长度 1-100                                        │
│    - description: 长度 0-500                                 │
│    - issuer: 长度 0-100                                      │
│    - algorithm: 枚举值 SHA1/SHA256/SHA512                    │
│    - digits: 枚举值 6 或 8                                   │
│    - period: 正整数，默认 30                                 │
└──────────────────────────────────┬──────────────────────────┘
                                   │
                    ┌──────────────┴──────────────┐
                    │                             │
                    ▼                             ▼
            ┌───────────┐                ┌──────────────┐
            │  验证失败  │                │   验证通过   │
            │ 返回 400   │                │   继续加密   │
            └───────────┘                └──────┬───────┘
                                                │
                                                ▼
┌─────────────────────────────────────────────────────────────┐
│ 3. AES 加密 TOTP 密钥                                        │
│    - 从环境变量获取 AES 密钥 (TOTP_ENCRYPTION_KEY)           │
│    - 使用 AES-256-GCM 算法                                   │
│    - 生成随机 nonce/IV                                       │
│    - 加密后的格式: nonce(12字节) + ciphertext + tag(16字节)  │
│    - 最终存储: Base64(nonce || ciphertext || tag)            │
└──────────────────────────────────┬──────────────────────────┘
                                   │
                                   ▼
┌─────────────────────────────────────────────────────────────┐
│ 4. 计算 sort_order（新条目放到末尾）                          │
│    SQL: SELECT COALESCE(MAX(sort_order), 0) + 1              │
│         FROM totp_secrets WHERE user_id = $1                 │
└──────────────────────────────────┬──────────────────────────┘
                                   │
                                   ▼
┌─────────────────────────────────────────────────────────────┐
│ 5. 插入数据库记录                                            │
│    SQL: INSERT INTO totp_secrets (                           │
│           user_id, name, description, issuer,                │
│           secret_encrypted, algorithm, digits, period,       │
│           sort_order, is_favorite, created_at, updated_at    │
│         ) VALUES (                                           │
│           $1, $2, $3, $4, $5, $6, $7, $8, $9, false,        │
│           NOW(), NOW()                                       │
│         ) RETURNING id, name, description, issuer,           │
│                   algorithm, digits, period,                 │
│                   is_favorite, sort_order, created_at        │
└──────────────────────────────────┬──────────────────────────┘
                                   │
                                   ▼
┌─────────────────────────────────────────────────────────────┐
│ 6. 组装响应（不包含密钥）                                     │
│    - 将插入结果映射到响应结构体                               │
│    - 确保不包含 secret_encrypted                             │
└──────────────────────────────────┬──────────────────────────┘
                                   │
                                   ▼
┌─────────────────────────────────────────────────────────────┐
│ 7. 返回创建的 TOTP 条目                                      │
└──────────────────────────────────┬──────────────────────────┘
                                   │
                                   ▼
┌─────────────────────────────────────────────────────────────┐
│                         结束                                │
└─────────────────────────────────────────────────────────────┘
```

---

## AES 加密实现细节

### 加密算法：AES-256-GCM

```go
// 加密函数
func EncryptSecret(plaintext, key []byte) (string, error) {
    block, err := aes.NewCipher(key)
    if err != nil {
        return "", err
    }
    
    gcm, err := cipher.NewGCM(block)
    if err != nil {
        return "", err
    }
    
    nonce := make([]byte, gcm.NonceSize())
    if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
        return "", err
    }
    
    ciphertext := gcm.Seal(nonce, nonce, plaintext, nil)
    return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// 解密函数
func DecryptSecret(ciphertextB64 string, key []byte) ([]byte, error) {
    ciphertext, err := base64.StdEncoding.DecodeString(ciphertextB64)
    if err != nil {
        return nil, err
    }
    
    block, err := aes.NewCipher(key)
    if err != nil {
        return nil, err
    }
    
    gcm, err := cipher.NewGCM(block)
    if err != nil {
        return nil, err
    }
    
    nonceSize := gcm.NonceSize()
    if len(ciphertext) < nonceSize {
        return nil, errors.New("ciphertext too short")
    }
    
    nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
    return gcm.Open(nil, nonce, ciphertext, nil)
}
```

### 密钥管理
- AES 密钥从环境变量 `TOTP_ENCRYPTION_KEY` 读取
- 密钥长度必须是 32 字节（256 位）
- 生产环境应使用密钥管理系统（KMS）

---

## 错误码说明

| 错误码 | 说明 | HTTP状态码 |
|--------|------|-----------|
| 2101 | 密钥格式错误（非有效 Base32） | 400 |
| 2102 | 参数验证失败 | 400 |
| 2103 | 无效的算法 | 400 |
| 2104 | 无效的 digits | 400 |
| 2105 | 未提供认证信息 | 401 |
| 2106 | Token 无效或过期 | 401 |
| 2107 | 加密失败 | 500 |
| 2108 | 数据库插入失败 | 500 |

---

## 安全考虑

1. **密钥加密**：原始密钥必须 AES-256-GCM 加密后存储
2. **密钥不返回**：创建成功后响应不包含密钥
3. **Base32 验证**：验证密钥是有效的 Base32 字符串
4. **用户隔离**：插入时明确指定 user_id，防止跨用户数据
5. **环境变量**：加密密钥通过环境变量注入，不存储在代码中

---

## 数据库变更

涉及的表：
- `totp_secrets` - 插入新记录
