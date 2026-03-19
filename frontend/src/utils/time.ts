import dayjs from 'dayjs';
import relativeTime from 'dayjs/plugin/relativeTime';
import 'dayjs/locale/zh-cn';

dayjs.extend(relativeTime);
dayjs.locale('zh-cn');

// 格式化日期时间
export const formatDateTime = (date: string | number | Date): string => {
  return dayjs(date).format('YYYY-MM-DD HH:mm:ss');
};

// 格式化日期
export const formatDate = (date: string | number | Date): string => {
  return dayjs(date).format('YYYY-MM-DD');
};

// 相对时间
export const fromNow = (date: string | number | Date): string => {
  return dayjs(date).fromNow();
};

// 计算TOTP剩余秒数
export const getTOTPRemainingSeconds = (period: number = 30): number => {
  const now = Math.floor(Date.now() / 1000);
  return period - (now % period);
};

// 计算TOTP过期时间戳
export const getTOTPExpiresAt = (period: number = 30): number => {
  const now = Math.floor(Date.now() / 1000);
  return now + (period - (now % period));
};
