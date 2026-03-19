import { useState, useEffect, useCallback } from 'react';
import { totpApi } from '@/api';

interface UseTOTPRefreshOptions {
  id: number;
  period?: number;
  autoRefresh?: boolean;
}

export function useTOTPRefresh(options: UseTOTPRefreshOptions) {
  const { id, period = 30, autoRefresh = true } = options;

  const [code, setCode] = useState<string>('------');
  const [expiresAt, setExpiresAt] = useState<number>(0);
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  // 获取最新码
  const fetchCode = useCallback(async () => {
    // 验证 id 是否有效
    if (!id || !Number.isFinite(id) || id <= 0) {
      setError('无效的ID');
      return;
    }
    setIsLoading(true);
    setError(null);
    try {
      const data = await totpApi.getCode(id);
      setCode(data.code);
      setExpiresAt(data.expires_at);
    } catch (err: any) {
      setError(err.response?.data?.message || '获取失败');
    } finally {
      setIsLoading(false);
    }
  }, [id]);

  // 计算剩余时间
  const getRemainingSeconds = useCallback(() => {
    const remaining = Math.max(0, expiresAt - Math.floor(Date.now() / 1000));
    return remaining;
  }, [expiresAt]);

  // 自动刷新
  useEffect(() => {
    fetchCode();

    if (!autoRefresh) return;

    const checkInterval = setInterval(() => {
      const remaining = getRemainingSeconds();
      if (remaining <= 0) {
        fetchCode();
      }
    }, 1000);

    // 监听全局刷新事件
    const handleGlobalRefresh = () => {
      fetchCode();
    };
    window.addEventListener('totp-refresh', handleGlobalRefresh);

    return () => {
      clearInterval(checkInterval);
      window.removeEventListener('totp-refresh', handleGlobalRefresh);
    };
  }, [fetchCode, autoRefresh, getRemainingSeconds]);

  return {
    code,
    expiresAt,
    isLoading,
    error,
    refresh: fetchCode,
    getRemainingSeconds,
  };
}
