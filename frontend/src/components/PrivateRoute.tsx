import React, { useEffect } from 'react';
import { Navigate, useLocation, Outlet } from 'react-router-dom';
import { useAuthStore } from '@/store';

const PrivateRoute: React.FC = () => {
  const { isAuthenticated, token } = useAuthStore();
  const location = useLocation();

  // 如果未登录，重定向到登录页
  if (!isAuthenticated || !token) {
    return <Navigate to="/login" state={{ from: location }} replace />;
  }

  return <Outlet />;
};

export default PrivateRoute;
