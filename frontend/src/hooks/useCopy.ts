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
