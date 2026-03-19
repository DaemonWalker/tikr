# 自定义Hooks设计

## 目录结构

```
src/hooks/
├── useAuth.ts       # 认证相关Hook
├── useTOTP.ts       # TOTP刷新逻辑
├── useCountdown.ts  # 倒计时Hook
└── useCopy.ts       # 剪贴板操作
```

## useAuth Hook

### 功能

封装认证相关的常用操作

### 实现

```typescript
// src/hooks/useAuth.ts
import { useAuthStore } from '@/store';
import { useNavigate } from 'react-router-dom';

export function useAuth() {
  const navigate = useNavigate();
  const {
    user,
    isAuthenticated,
    isLoading,
    error,
    login,
    logout,
    clearError,
  } = useAuthStore();

  // 带跳转的登录
  const loginWithRedirect = async (
    employeeId: string,
    password: string,
    redirectTo: string = '/'
  ) => {
    await login(employeeId, password);
    navigate(redirectTo);
  };

  // 带跳转的登出
  const logoutWithRedirect = async () => {
    await logout();
    navigate('/login');
  };

  // 检查权限
  const hasRole = (role: string) => user?.role === role;
  const isAdmin = () => user?.role === 'admin';

  return {
    user,
    isAuthenticated,
    isLoading,
    error,
    login,
    loginWithRedirect,
    logout,
    logoutWithRedirect,
    clearError,
    hasRole,
    isAdmin,
  };
}
```

## useTOTPRefresh Hook

### 功能

管理TOTP码的自动刷新逻辑

### 实现

```typescript
// src/hooks/useTOTP.ts
import { useState, useEffect, useCallback } from 'react';
import { totpApi } from '@/api/totp';

interface UseTOTPRefreshOptions {
  id: number;
  period?: number;  // 默认30秒
  autoRefresh?: boolean;  // 默认true
}

export function useTOTPRefresh(options: UseTOTPRefreshOptions) {
  const { id, period = 30, autoRefresh = true } = options;
  
  const [code, setCode] = useState<string>('');
  const [expiresAt, setExpiresAt] = useState<number>(0);
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  // 获取最新码
  const fetchCode = useCallback(async () => {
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

    // 检查是否需要刷新的定时器
    const checkInterval = setInterval(() => {
      const remaining = getRemainingSeconds();
      if (remaining <= 0) {
        fetchCode();
      }
    }, 1000);

    return () => clearInterval(checkInterval);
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
```

## useCountdown Hook

### 功能

通用倒计时Hook

### 实现

```typescript
// src/hooks/useCountdown.ts
import { useState, useEffect, useCallback } from 'react';

interface UseCountdownOptions {
  duration: number;  // 总时长（秒）
  onComplete?: () => void;
  autoStart?: boolean;
}

export function useCountdown(options: UseCountdownOptions) {
  const { duration, onComplete, autoStart = true } = options;
  
  const [timeLeft, setTimeLeft] = useState(duration);
  const [isRunning, setIsRunning] = useState(autoStart);

  // 重置倒计时
  const reset = useCallback((newDuration?: number) => {
    setTimeLeft(newDuration ?? duration);
    setIsRunning(true);
  }, [duration]);

  // 暂停/继续
  const pause = useCallback(() => setIsRunning(false), []);
  const resume = useCallback(() => setIsRunning(true), []);

  // 倒计时逻辑
  useEffect(() => {
    if (!isRunning) return;

    const timer = setInterval(() => {
      setTimeLeft((prev) => {
        if (prev <= 1) {
          onComplete?.();
          return duration;  // 重置
        }
        return prev - 1;
      });
    }, 1000);

    return () => clearInterval(timer);
  }, [isRunning, duration, onComplete]);

  // 计算进度（0-1）
  const progress = timeLeft / duration;

  return {
    timeLeft,
    progress,
    isRunning,
    reset,
    pause,
    resume,
  };
}
```

## useCopy Hook

### 功能

封装剪贴板复制操作

### 实现

```typescript
// src/hooks/useCopy.ts
import { useState, useCallback } from 'react';
import { message } from 'antd';

interface UseCopyOptions {
  successMessage?: string;
  errorMessage?: string;
  showToast?: boolean;
}

export function useCopy(options: UseCopyOptions = {}) {
  const {
    successMessage = '已复制到剪贴板',
    errorMessage = '复制失败',
    showToast = true,
  } = options;

  const [copied, setCopied] = useState(false);

  const copy = useCallback(
    async (text: string) => {
      try {
        await navigator.clipboard.writeText(text);
        setCopied(true);
        if (showToast) {
          message.success(successMessage);
        }
        // 2秒后重置状态
        setTimeout(() => setCopied(false), 2000);
        return true;
      } catch (err) {
        if (showToast) {
          message.error(errorMessage);
        }
        return false;
      }
    },
    [successMessage, errorMessage, showToast]
  );

  return { copy, copied };
}
```

## useDebounce Hook

### 功能

防抖Hook，用于搜索输入

### 实现

```typescript
// src/hooks/useDebounce.ts
import { useState, useEffect } from 'react';

export function useDebounce<T>(value: T, delay: number = 300): T {
  const [debouncedValue, setDebouncedValue] = useState(value);

  useEffect(() => {
    const timer = setTimeout(() => {
      setDebouncedValue(value);
    }, delay);

    return () => clearTimeout(timer);
  }, [value, delay]);

  return debouncedValue;
}
```

## useMediaQuery Hook

### 功能

响应式断点检测

### 实现

```typescript
// src/hooks/useMediaQuery.ts
import { useState, useEffect } from 'react';

export function useMediaQuery(query: string): boolean {
  const [matches, setMatches] = useState(
    () => window.matchMedia(query).matches
  );

  useEffect(() => {
    const media = window.matchMedia(query);
    const listener = (e: MediaQueryListEvent) => setMatches(e.matches);
    
    media.addEventListener('change', listener);
    return () => media.removeEventListener('change', listener);
  }, [query]);

  return matches;
}

// 预设断点
export const useIsMobile = () => useMediaQuery('(max-width: 768px)');
export const useIsTablet = () => useMediaQuery('(max-width: 1024px)');
```

## 使用示例

```tsx
// TOTP卡片组件中使用
function TOTPCodeCard({ id }: { id: number }) {
  const { code, refresh, getRemainingSeconds } = useTOTPRefresh({ id });
  const { copy } = useCopy();
  
  return (
    <div>
      <span>{code}</span>
      <button onClick={() => copy(code)}>复制</button>
      <CountdownCircle seconds={getRemainingSeconds()} />
    </div>
  );
}

// 搜索组件中使用
function SearchInput() {
  const [keyword, setKeyword] = useState('');
  const debouncedKeyword = useDebounce(keyword, 300);
  
  useEffect(() => {
    // 执行搜索
  }, [debouncedKeyword]);
}
```
