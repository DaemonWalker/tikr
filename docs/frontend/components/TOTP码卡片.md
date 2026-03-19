# TOTP码卡片组件设计

## 组件信息

| 项目 | 内容 |
|------|------|
| 组件名 | `TOTPCodeCard` |
| 路径 | `src/components/TOTPCodeCard.tsx` |
| 用途 | 展示单个TOTP的当前验证码 |

## Props定义

```typescript
interface TOTPCodeCardProps {
  item: TOTPItem;  // TOTP 数据对象
}

interface TOTPItem {
  id: number;
  name: string;
  description?: string;
  issuer?: string;
  algorithm: string;
  digits: number;
  period: number;
  is_favorite: boolean;
  sort_order: number;
  created_at: string;
}
```

## 组件结构

```
TOTPCodeCard
├── 卡片头部
│   ├── 收藏按钮
│   ├── 信息区
│   │   ├── 名称（Title，自动换行）
│   │   └── 服务商（Text，可选）
│   └── 操作区
│       └── 更多操作下拉菜单（编辑/删除）
├── 卡片主体
│   ├── TOTP码显示
│   │   ├── 6位数字（大字体，等宽）
│   │   └── 复制按钮
│   └── 备注（可选）
└── 底部说明
    └── 描述信息
```

## 与全局倒计时的配合

本组件**不再包含独立的倒计时显示**，改为配合全局倒计时组件 `GlobalCountdown`：

- 全局倒计时位于页面底部，统一显示所有 TOTP 的刷新时间
- 卡片内仅显示当前验证码和复制按钮
- 倒计时归零时，全局组件触发刷新事件，所有卡片同步更新验证码

## 状态管理

```typescript
// 使用 useTOTPRefresh Hook 管理
const { code, expiresAt, refresh } = useTOTPRefresh({ id: item.id });
```

## 核心逻辑

### TOTP码获取

```
组件挂载 → 立即获取当前码
              ↓
    监听全局刷新事件 → 重新获取验证码
```

### 刷新机制

- 使用 `useTOTPRefresh` Hook 管理验证码获取
- 监听 `totp-refresh` 全局事件进行同步刷新
- 每个卡片独立维护自己的验证码状态

## 交互设计

### 复制操作

- 点击复制按钮或TOTP码区域
- 复制到剪贴板
- 显示成功提示

### 更多操作

下拉菜单包含以下操作：

| 操作 | 说明 |
|------|------|
| 导出二维码 | 打开弹窗显示TOTP二维码，可扫描到其他设备 |
| 编辑 | 跳转 `/edit/:id` |
| 删除 | 弹出确认对话框后删除 |

### 收藏切换

- 点击星形图标切换收藏状态
- 收藏后卡片在列表中置顶显示

## API调用

```typescript
// 获取当前验证码
const data = await totpApi.getCode(id);
// 返回: { code: string, expires_at: number, period: number }

// 获取导出数据（用于生成二维码）
const data = await totpApi.getExportData(id);
// 返回: { secret, name, issuer, algorithm, digits, period }
```

## 样式规范

- 卡片圆角：`border-radius: 8px`
- TOTP码字体：`font-family: 'Roboto Mono', monospace`
- 码字体大小：`32px`
- **码颜色**：根据 `id` + `name` + `issuer` 动态生成
- **背景色**：根据相同种子动态生成的浅色版本
- 标题最大宽度：`140px`，超长自动换行

## 动态颜色生成

每个 TOTP 卡片的数字颜色和背景颜色会根据卡片信息动态生成，确保不同卡片有独特的视觉标识。

### 颜色生成逻辑

```typescript
// 基于 id + name + issuer 生成唯一颜色
const colors = generateTOTPColor(item);
// 返回: { primary: string, background: string, light: string }
```

### 实现细节

| 属性 | 说明 |
|------|------|
| 种子数据 | `${id}-${name}-${issuer}` |
| 色相 | 哈希值对 360 取模，范围 0-360 |
| 饱和度 | 50-70%，保证颜色鲜艳但不刺眼 |
| 亮度（数字） | 45-55%，保证文字可读性 |
| 亮度（背景） | 95%，浅色背景 |

### 颜色工具函数

```typescript
// src/utils/color.ts
import { generateTOTPColor } from '@/utils/color';

// 生成 HSL 颜色
const colors = generateTOTPColor({
  id: 1,
  name: 'GitHub',
  issuer: 'GitHub Inc'
});
// colors.primary     // 主色调（用于数字）
// colors.background  // 背景色（浅色版本）
// colors.light       // 浅色（用于边框等）
```

## 依赖

- `antd` - Card, Button, Dropdown, Popconfirm, Typography, Space
- `@ant-design/icons` - 图标
- `CopyButton` - 复制按钮子组件
- `QRCodeModal` - 二维码导出弹窗子组件
- `useTOTPRefresh` - TOTP刷新Hook
- `useTOTPStore` - TOTP状态管理
- `generateTOTPColor` - 动态颜色生成工具

## 二维码导出功能

### 功能说明

用户可以通过"导出二维码"功能，将TOTP密钥以二维码形式展示，方便在其他设备（如备用手机）上绑定。

### 流程

1. 用户点击「更多」→「导出二维码」
2. 调用 `totpApi.getExportData(id)` 获取密钥数据
3. 前端构造 `otpauth://` URI
4. 使用 `qrcode.react` 生成二维码
5. 弹窗显示安全警告和二维码
6. 用户可下载二维码图片

### 安全提示

弹窗中会显示以下安全警告：
- 此二维码包含完整的密钥信息
- 请妥善保管，不要分享给他人
- 此操作已被记录到系统日志

### URI 格式

```
otpauth://totp/{issuer}:{name}?secret={secret}&algorithm={algorithm}&digits={digits}&period={period}&issuer={issuer}
```
