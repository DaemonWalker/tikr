import axios, { AxiosError } from 'axios';
import { message } from 'antd';
import { useAuthStore } from '@/store/authStore';

const apiClient = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL || '/api',
  timeout: 10000,
  headers: {
    'Content-Type': 'application/json',
  },
});

// 请求拦截器 - 添加Token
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

// 响应拦截器 - 统一错误处理
apiClient.interceptors.response.use(
  (response) => {
    // 提取统一响应格式中的 data 字段
    const data = response.data;
    if (data && typeof data === 'object' && 'data' in data) {
      return data.data;
    }
    return data;
  },
  async (error: AxiosError<{ message?: string }>) => {
    const originalRequest = error.config as any;
    
    // Token过期，尝试刷新
    if (error.response?.status === 401 && !originalRequest?._retry) {
      originalRequest._retry = true;
      try {
        const newToken = await useAuthStore.getState().refreshAccessToken();
        originalRequest.headers.Authorization = `Bearer ${newToken}`;
        return apiClient(originalRequest);
      } catch (refreshError) {
        useAuthStore.getState().logout();
        window.location.href = '/login';
        return Promise.reject(refreshError);
      }
    }
    
    // 错误提示
    const status = error.response?.status;
    const errMessage = error.response?.data?.message;
    
    switch (status) {
      case 400:
        message.error(errMessage || '请求参数错误');
        break;
      case 401:
        message.error(errMessage || '登录失败，请检查账号密码');
        break;
      case 403:
        message.error('无权访问');
        break;
      case 404:
        message.error('资源不存在');
        break;
      case 409:
        message.error(errMessage || '资源冲突');
        break;
      case 422:
        message.error(errMessage || '数据验证失败');
        break;
      case 500:
        message.error('服务器错误，请稍后重试');
        break;
      default:
        if (!error.response) {
          message.error('网络错误，请检查连接');
        }
    }
    
    return Promise.reject(error);
  }
);

export default apiClient;
