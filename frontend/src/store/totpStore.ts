import { create } from 'zustand';
import { totpApi } from '@/api';
import type { TOTPItem, CreateTOTPRequest } from '@/types';

interface TOTPState {
  // 状态
  items: TOTPItem[];
  isLoading: boolean;
  error: string | null;

  // 方法
  fetchItems: () => Promise<void>;
  addItem: (data: CreateTOTPRequest) => Promise<void>;
  updateItem: (id: number, data: Partial<CreateTOTPRequest>) => Promise<void>;
  deleteItem: (id: number) => Promise<void>;
  toggleFavorite: (id: number) => Promise<void>;
  clear: () => void;
}

export const useTOTPStore = create<TOTPState>((set, get) => ({
  // 初始状态
  items: [],
  isLoading: false,
  error: null,

  // 获取列表
  fetchItems: async () => {
    set({ isLoading: true, error: null });
    try {
      const response = await totpApi.getList();
      // 后端返回 { total, items }
      const items = response.items || [];
      set({ items, isLoading: false });
    } catch (error: any) {
      set({
        error: error.response?.data?.message || '获取失败',
        isLoading: false,
      });
    }
  },

  // 添加
  addItem: async (data) => {
    set({ isLoading: true });
    try {
      const newItem = await totpApi.create(data);
      set((state) => ({
        items: [...state.items, newItem],
        isLoading: false,
      }));
    } catch (error) {
      set({ isLoading: false });
      throw error;
    }
  },

  // 更新
  updateItem: async (id, data) => {
    const updated = await totpApi.update(id, data);
    set((state) => ({
      items: state.items.map((item) =>
        item.id === id ? updated : item
      ),
    }));
  },

  // 删除
  deleteItem: async (id) => {
    await totpApi.delete(id);
    set((state) => ({
      items: state.items.filter((item) => item.id !== id),
    }));
  },

  // 切换收藏
  toggleFavorite: async (id) => {
    const item = get().items.find((i) => i.id === id);
    if (item) {
      await get().updateItem(id, { is_favorite: !item.is_favorite });
    }
  },

  // 清除
  clear: () => set({ items: [], error: null }),
}));
