import apiClient from './client';
import type {
  LoginRequest,
  LoginResponse,
  User,
  LoginLog,
  PaginationParams,
  PaginatedResponse,
} from '@/types';

export const authApi = {
  // 登录
  login: (data: LoginRequest): Promise<LoginResponse> =>
    apiClient.post('/auth/login', data),

  // 注册
  register: (data: LoginRequest): Promise<{ message: string }> =>
    apiClient.post('/auth/register', data),

  // 刷新Token
  refresh: (refreshToken: string): Promise<{ access_token: string }> =>
    apiClient.post('/auth/refresh', { refresh_token: refreshToken }),

  // 登出
  logout: (): Promise<void> =>
    apiClient.post('/auth/logout'),

  // 获取当前用户
  getMe: (): Promise<User> =>
    apiClient.get('/auth/me'),

  // 修改密码
  changePassword: (data: {
    old_password: string;
    new_password: string;
  }): Promise<{ message: string }> =>
    apiClient.put('/auth/password', data),

  // 获取登录日志
  getLoginLogs: (params?: PaginationParams): Promise<PaginatedResponse<LoginLog>> =>
    apiClient.get('/auth/login-logs', { params }),
};
