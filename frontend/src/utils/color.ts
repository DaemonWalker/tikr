/**
 * 从字符串生成一致的颜色
 * 使用简单的哈希算法将字符串转换为颜色值
 */
export function generateColorFromString(str: string): {
  primary: string;
  background: string;
  light: string;
} {
  // 计算字符串的哈希值
  let hash = 0;
  for (let i = 0; i < str.length; i++) {
    const char = str.charCodeAt(i);
    hash = ((hash << 5) - hash) + char;
    hash = hash & hash; // 转换为 32bit 整数
  }

  // 使用哈希值生成 HSL 颜色
  // 色相：0-360
  const hue = Math.abs(hash % 360);
  
  // 饱和度：50-70%，保证颜色鲜艳但不刺眼
  const saturation = 50 + Math.abs((hash >> 8) % 20);
  
  // 亮度：45-55%，保证文字可读性
  const lightness = 45 + Math.abs((hash >> 16) % 10);

  // 主色调（用于数字）
  const primary = `hsl(${hue}, ${saturation}%, ${lightness}%)`;
  
  // 背景色（浅色版本）
  const background = `hsl(${hue}, ${saturation}%, 95%)`;
  
  // 浅色（用于边框或其他装饰）
  const light = `hsl(${hue}, ${saturation}%, 85%)`;

  return { primary, background, light };
}

/**
 * 从 TOTP 项目信息生成颜色
 * 优先使用 id + name + issuer 组合来生成唯一颜色
 */
export function generateTOTPColor(item: {
  id: number;
  name: string;
  issuer?: string;
}): {
  primary: string;
  background: string;
  light: string;
} {
  // 组合多个字段生成更唯一的颜色
  const seed = `${item.id}-${item.name}-${item.issuer || ''}`;
  return generateColorFromString(seed);
}
