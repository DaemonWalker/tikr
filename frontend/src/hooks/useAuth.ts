import { useNavigate } from 'react-router-dom';
import { useAuthStore } from '@/store';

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
