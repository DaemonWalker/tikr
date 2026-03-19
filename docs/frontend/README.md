# TOTP系统前端设计文档

本文档包含TOTP在线服务系统的前端完整设计方案。

## 文档结构

```
docs/frontend/
├── README.md                    # 本文档
├── auth/                        # 认证模块
│   ├── 登录.md
│   └── 注册.md
├── totp/                        # TOTP管理模块
│   ├── 仪表盘.md
│   ├── 添加TOTP.md
│   └── 编辑TOTP.md
├── settings/                    # 个人设置模块
│   └── 个人设置.md
├── admin/                       # 管理后台模块
│   └── 用户管理.md
├── common/                      # 公共组件
│   └── 布局.md
├── components/                  # 业务组件
│   ├── TOTP码卡片.md
│   ├── 二维码上传器.md
│   └── 倒计时圆环.md
├── api/                         # API层设计
│   └── API设计.md
├── store/                       # 状态管理
│   └── 状态管理.md
└── hooks/                       # 自定义Hooks
    └── 自定义Hooks.md
```

## 技术栈概览

| 类别 | 技术 | 版本 |
|------|------|------|
| 框架 | React | v18+ |
| 语言 | TypeScript | v5+ |
| 构建 | Vite | v5+ |
| UI组件 | Ant Design | v5+ |
| 路由 | React Router | v6+ |
| 数据获取 | TanStack Query | v5+ |
| 状态管理 | Zustand | v4+ |
| HTTP客户端 | Axios | v1.6+ |
| 表单处理 | React Hook Form | v7+ |
| 二维码解析 | jsQR | 最新 |
| 二维码生成 | qrcode.react | 最新 |

## 页面清单

| 路由 | 页面 | 权限 | 设计文档 |
|------|------|------|----------|
| `/login` | 登录页 | 公开 | [auth/登录.md](auth/登录.md) |
| `/register` | 注册页 | 公开 | [auth/注册.md](auth/注册.md) |
| `/` | 仪表盘 | 登录用户 | [totp/仪表盘.md](totp/仪表盘.md) |
| `/add` | 添加TOTP | 登录用户 | [totp/添加TOTP.md](totp/添加TOTP.md) |
| `/edit/:id` | 编辑TOTP | 登录用户 | [totp/编辑TOTP.md](totp/编辑TOTP.md) |
| `/settings` | 个人设置 | 登录用户 | [settings/个人设置.md](settings/个人设置.md) |
| `/admin` | 用户管理 | 管理员 | [admin/用户管理.md](admin/用户管理.md) |

## 组件清单

### 业务组件

| 组件名 | 路径 | 用途 | 设计文档 |
|--------|------|------|----------|
| TOTPCodeCard | `components/TOTPCodeCard.tsx` | TOTP码展示卡片，支持动态配色 | [components/TOTP码卡片.md](components/TOTP码卡片.md) |
| QRCodeUploader | `components/QRCodeUploader.tsx` | 二维码上传解析 | [components/二维码上传器.md](components/二维码上传器.md) |
| CountdownCircle | `components/GlobalCountdown.tsx` | 全局倒计时 | - |
| QRCodeModal | `components/QRCodeModal.tsx` | TOTP二维码导出弹窗 | [components/二维码弹窗.md](components/二维码弹窗.md) |
| QRCodeModal | `components/QRCodeModal.tsx` | TOTP二维码导出弹窗 | [components/二维码弹窗.md](components/二维码弹窗.md) |

### 公共组件

| 组件名 | 路径 | 用途 | 设计文档 |
|--------|------|------|----------|
| Layout | `components/Layout.tsx` | 主布局 | [common/布局.md](common/布局.md) |
| PrivateRoute | `components/PrivateRoute.tsx` | 路由守卫 | [common/布局.md](common/布局.md) |
| Header | `components/Header.tsx` | 顶部导航 | [common/布局.md](common/布局.md) |
| Sidebar | `components/Sidebar.tsx` | 侧边菜单 | [common/布局.md](common/布局.md) |

## 工具函数清单

| 工具名 | 路径 | 用途 | 设计文档 |
|--------|------|------|----------|
| color | `utils/color.ts` | 基于字符串生成一致颜色 | [utils/颜色工具.md](utils/颜色工具.md) |
| time | `utils/time.ts` | 时间相关工具函数 | - |
| copy | `utils/copy.ts` | 剪贴板操作工具 | - |

## 核心设计原则

### 1. 隐私保护

- **二维码本地解析**：使用 `jsQR` 在前端完成二维码解析，图片不上传到服务器
- **密钥不暴露**：TOTP密钥仅用于添加时传输，后续通过后端获取验证码

### 2. 实时性

- **自动刷新**：TOTP码30秒周期自动刷新
- **倒计时提示**：圆环进度直观显示码的有效期

### 3. 安全性

- **JWT认证**：Token存储在内存，Refresh Token使用httpOnly cookie
- **路由守卫**：未登录自动跳转
- **权限控制**：管理员功能严格隔离

### 4. 用户体验

- **一键复制**：点击即可复制TOTP码
- **响应式布局**：适配桌面、平板、手机
- **加载状态**：所有异步操作有明确反馈

## 扩展预留

### SSO集成

- 登录页预留SSO按钮区域
- 用户表预留 `sso_provider` 字段
- API预留 SSO 相关接口

## 开发规范

### 文件命名

- 组件：PascalCase（如 `TOTPCodeCard.tsx`）
- 工具函数：camelCase（如 `useCountdown.ts`）
- 样式：组件名.module.css（如 `TOTPCodeCard.module.css`）

### 代码风格

- 使用 TypeScript 严格模式
- 组件使用函数式 + Hooks
- 异步使用 async/await
- 错误统一处理

### 状态管理原则

- 服务端状态使用 TanStack Query
- 客户端全局状态使用 Zustand
- 组件本地状态使用 useState/useReducer

## 相关文档

- [架构设计](../architecture-echo-react-pg.md) - 整体系统架构
