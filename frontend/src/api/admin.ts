import apiClient from './client';
import type {
  User,
  LoginLog,
  PaginationParams,
  PaginatedResponse,
} from '@/types';

export const adminApi = {
  // 获取用户列表
  getUsers: (params?: {
    page?: number;
    page_size?: number;
    role?: string;
    is_active?: boolean;
    keyword?: string;
  }): Promise<PaginatedResponse<User>> =>
    apiClient.get('/admin/users', { params }),

  // 更新用户
  updateUser: (id: number, data: {
    role?: string;
    is_active?: boolean;
  }): Promise<User> =>
    apiClient.put(`/admin/users/${id}`, data),

  // 重置密码
  resetPassword: (id: number): Promise<{ message: string }> =>
    apiClient.post(`/admin/users/${id}/reset-password`),

  // 获取用户日志
  getUserLogs: (id: number, params?: PaginationParams): Promise<PaginatedResponse<LoginLog>> =>
    apiClient.get(`/admin/users/${id}/logs`, { params }),
};
