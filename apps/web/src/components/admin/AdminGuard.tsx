'use client';

import { useEffect } from 'react';
import { useRouter } from 'next/navigation';
import { useAuthStore } from '@/store/auth.store';
import { authApi } from '@/lib/api/auth';

interface AdminGuardProps {
  children: React.ReactNode;
}

/**
 * AdminGuard protects admin routes.
 * On mount, it tries to refresh the access token using the HttpOnly cookie.
 * If refresh fails, redirects to login.
 */
export function AdminGuard({ children }: AdminGuardProps) {
  const router = useRouter();
  const { isAuthenticated, isLoading, login, logout, setLoading } = useAuthStore();

  useEffect(() => {
    const initAuth = async () => {
      try {
        // Try to refresh token (uses HttpOnly cookie)
        const refreshResponse = await authApi.refresh();
        if (refreshResponse.success && refreshResponse.data) {
          login(refreshResponse.data.user, refreshResponse.data.access_token);
        } else {
          logout();
          router.push('/admin/login');
        }
      } catch {
        logout();
        router.push('/admin/login');
      }
    };

    if (!isAuthenticated) {
      initAuth();
    } else {
      setLoading(false);
    }
  }, []);

  if (isLoading) {
    return (
      <div className="min-h-screen flex items-center justify-center bg-gray-50">
        <div className="text-center">
          <div className="w-8 h-8 border-4 border-blue-600 border-t-transparent rounded-full animate-spin mx-auto mb-4" />
          <p className="text-gray-500">Loading...</p>
        </div>
      </div>
    );
  }

  if (!isAuthenticated) {
    return null;
  }

  return <>{children}</>;
}
