// 用户类型
export interface User {
  id: number;
  employee_id: string;
  role: 'user' | 'admin';
  sso_provider: string;
  is_active: boolean;
  last_login_at?: string;
  created_at: string;
}

// TOTP项目类型
export interface TOTPItem {
  id: number;
  name: string;
  description?: string;
  issuer?: string;
  icon_url?: string;
  algorithm: string;
  digits: number;
  period: number;
  is_favorite: boolean;
  sort_order: number;
  created_at: string;
}

// TOTP验证码响应
export interface TOTPCodeResponse {
  code: string;
  expires_at: number;
}

// 创建TOTP请求
export interface CreateTOTPRequest {
  name: string;
  description?: string;
  secret: string;
  issuer?: string;
  algorithm?: string;
  digits?: number;
  period?: number;
}

// 登录请求
export interface LoginRequest {
  employee_id: string;
  password: string;
}

// 登录响应
export interface LoginResponse {
  access_token: string;
  refresh_token: string;
  user: User;
}

// 登录日志
export interface LoginLog {
  id: number;
  ip_address: string;
  user_agent: string;
  success: boolean;
  fail_reason?: string;
  created_at: string;
}

// 分页参数
export interface PaginationParams {
  page?: number;
  page_size?: number;
}

// 分页响应
export interface PaginatedResponse<T> {
  items: T[];
  total: number;
  page: number;
  page_size: number;
}

// 二维码解析数据
export interface QRCodeData {
  secret: string;
  issuer?: string;
  account?: string;
  algorithm?: string;
  digits?: number;
  period?: number;
}
