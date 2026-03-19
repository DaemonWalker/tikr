# 获取 TOTP 导出数据

获取 TOTP 密钥等敏感数据，用于前端生成二维码。此操作会被记录到审计日志。

## 请求

```
GET /api/totp/{id}/export
```

### 路径参数

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| id | integer | 是 | TOTP ID |

### 请求头

```
Authorization: Bearer {access_token}
```

## 响应

### 成功 (200)

```json
{
  "code": 0,
  "data": {
    "secret": "JBSWY3DPEHPK3PXP",
    "name": "公司邮箱",
    "issuer": "Google",
    "algorithm": "SHA1",
    "digits": 6,
    "period": 30
  }
}
```

### 字段说明

| 字段 | 类型 | 说明 |
|------|------|------|
| secret | string | Base32 编码的密钥 |
| name | string | 显示名称 |
| issuer | string | 服务商（可能为 null）|
| algorithm | string | 哈希算法（SHA1/SHA256/SHA512）|
| digits | integer | 验证码位数（6 或 8）|
| period | integer | 有效期（秒）|

### 错误响应

**401 Unauthorized** - 未登录或 Token 无效
```json
{
  "code": 1001,
  "message": "unauthorized"
}
```

**403 Forbidden** - 无权访问（非自己的 TOTP）
```json
{
  "code": 2002,
  "message": "you don't have permission to access this TOTP"
}
```

**404 Not Found** - TOTP 不存在
```json
{
  "code": 2001,
  "message": "TOTP not found"
}
```

## 前端生成二维码

获取数据后，前端构造 `otpauth://` URI 并生成二维码：

```javascript
// 构造 URI
const uri = `otpauth://totp/${encodeURIComponent(issuer)}:${encodeURIComponent(name)}?secret=${secret}&algorithm=${algorithm}&digits=${digits}&period=${period}&issuer=${encodeURIComponent(issuer)}`;

// 使用 qrcode.react 生成
<QRCodeSVG value={uri} size={256} />
```

## 审计日志

每次调用此接口会记录到 `totp_export_logs` 表：

| 字段 | 说明 |
|------|------|
| user_id | 操作用户ID |
| totp_id | 导出的TOTP ID |
| ip_address | 客户端IP |
| user_agent | 客户端标识 |
| created_at | 操作时间 |

## 安全提示

1. 此接口返回**明文密钥**，仅在需要导出时使用
2. 前端生成二维码后应立即**从内存中清除**密钥数据
3. 用户导出时应明确提示安全警告
