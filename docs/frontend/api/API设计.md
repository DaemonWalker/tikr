# API层设计

## 目录结构

```
src/api/
├── client.ts      # Axios实例配置
├── auth.ts        # 认证相关接口
├── totp.ts        # TOTP相关接口
└── admin.ts       # 管理后台接口
```

## Client配置 (client.ts)

### Axios实例

```typescript
import axios from 'axios';

const apiClient = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL || '/api',
  timeout: 10000,
  headers: {
    'Content-Type': 'application/json',
  },
});
```

### 请求拦截器

```typescript
// 添加Token
apiClient.interceptors.request.use(
  (config) => {
    const token = useAuthStore.getState().token;
    if (token) {
      config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
  },
  (error) => Promise.reject(error)
);
```

### 响应拦截器

```typescript
// 统一错误处理 + Token刷新
apiClient.interceptors.response.use(
  (response) => response.data,
  async (error) => {
    const originalRequest = error.config;
    
    // Token过期，尝试刷新
    if (error.response?.status === 401 && !originalRequest._retry) {
      originalRequest._retry = true;
      try {
        const newToken = await refreshToken();
        originalRequest.headers.Authorization = `Bearer ${newToken}`;
        return apiClient(originalRequest);
      } catch (refreshError) {
        // 刷新失败，跳转登录
        useAuthStore.getState().logout();
        window.location.href = '/login';
        return Promise.reject(refreshError);
      }
    }
    
    return Promise.reject(error);
  }
);
```

## 认证接口 (auth.ts)

```typescript
export interface LoginRequest {
  employee_id: string;
  password: string;
}

export interface LoginResponse {
  token: string;
  refresh_token: string;
  user: User;
}

export const authApi = {
  // 登录
  login: (data: LoginRequest): Promise<LoginResponse> =>
    apiClient.post('/auth/login', data),
  
  // 注册
  register: (data: LoginRequest): Promise<{ message: string }> =>
    apiClient.post('/auth/register', data),
  
  // 刷新Token
  refresh: (refreshToken: string): Promise<{ token: string }> =>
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
```

## TOTP接口 (totp.ts)

```typescript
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

export interface CreateTOTPRequest {
  name: string;
  description?: string;
  secret: string;
  issuer?: string;
  algorithm?: string;
  digits?: number;
  period?: number;
}

export const totpApi = {
  // 获取列表
  getList: (): Promise<TOTPItem[]> =>
    apiClient.get('/totp'),
  
  // 获取详情
  getById: (id: number): Promise<TOTPItem> =>
    apiClient.get(`/totp/${id}`),
  
  // 添加
  create: (data: CreateTOTPRequest): Promise<TOTPItem> =>
    apiClient.post('/totp', data),
  
  // 更新
  update: (id: number, data: Partial<CreateTOTPRequest>): Promise<TOTPItem> =>
    apiClient.put(`/totp/${id}`, data),
  
  // 删除
  delete: (id: number): Promise<void> =>
    apiClient.delete(`/totp/${id}`),
  
  // 获取当前验证码
  getCode: (id: number): Promise<{ code: string; expires_at: number }> =>
    apiClient.post(`/totp/${id}/code`),
};
```

## 管理接口 (admin.ts)

```typescript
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
```

## 类型定义

```typescript
// 通用类型
export interface User {
  id: number;
  employee_id: string;
  role: 'user' | 'admin';
  sso_provider: string;
  is_active: boolean;
  last_login_at?: string;
  created_at: string;
}

export interface LoginLog {
  id: number;
  ip_address: string;
  user_agent: string;
  success: boolean;
  fail_reason?: string;
  created_at: string;
}

export interface PaginationParams {
  page?: number;
  page_size?: number;
}

export interface PaginatedResponse<T> {
  items: T[];
  total: number;
  page: number;
  page_size: number;
}
```

## 错误处理

```typescript
// 统一错误码处理
export const handleApiError = (error: AxiosError) => {
  const status = error.response?.status;
  const data = error.response?.data as { message?: string };
  
  switch (status) {
    case 400:
      message.error(data?.message || '请求参数错误');
      break;
    case 401:
      message.error('登录已过期，请重新登录');
      break;
    case 403:
      message.error('无权访问');
      break;
    case 404:
      message.error('资源不存在');
      break;
    case 409:
      message.error(data?.message || '资源冲突');
      break;
    case 422:
      message.error(data?.message || '数据验证失败');
      break;
    case 500:
      message.error('服务器错误，请稍后重试');
      break;
    default:
      message.error('网络错误，请检查连接');
  }
  
  throw error;
};
```
