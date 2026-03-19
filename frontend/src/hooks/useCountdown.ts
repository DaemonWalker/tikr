import { useState, useEffect, useCallback } from 'react';

interface UseCountdownOptions {
  duration: number;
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
          return duration;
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
