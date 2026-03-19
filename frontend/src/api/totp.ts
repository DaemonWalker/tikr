import apiClient from './client';
import type {
  TOTPItem,
  CreateTOTPRequest,
  TOTPCodeResponse,
} from '@/types';

export const totpApi = {
  // 获取列表
  getList: (): Promise<{ total: number; items: TOTPItem[] }> =>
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
  getCode: (id: number): Promise<TOTPCodeResponse> =>
    apiClient.post(`/totp/${id}/code`),

  // 获取TOTP导出数据（用于生成二维码）
  getExportData: (id: number): Promise<{
    secret: string;
    name: string;
    issuer?: string;
    algorithm: string;
    digits: number;
    period: number;
  }> =>
    apiClient.get(`/totp/${id}/export`),
};
