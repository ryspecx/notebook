import { useCallback, useEffect, useMemo, useState } from 'react';
import type { ReactNode } from 'react';
import { api, UNAUTHORIZED_EVENT } from '../api';
import type { User } from '../types';
import { AuthContext } from './authContext';
import type { AuthContextValue } from './authContext';

/** 认证状态提供者，负责恢复登录态与处理会话失效。 */
export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<User | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    let active = true;
    api
      .me()
      .then((current) => {
        if (active) {
          setUser(current);
        }
      })
      .catch(() => {
        // 未登录属于正常状态，无需提示。
      })
      .finally(() => {
        if (active) {
          setLoading(false);
        }
      });
    return () => {
      active = false;
    };
  }, []);

  useEffect(() => {
    const handleUnauthorized = () => setUser(null);
    window.addEventListener(UNAUTHORIZED_EVENT, handleUnauthorized);
    return () => window.removeEventListener(UNAUTHORIZED_EVENT, handleUnauthorized);
  }, []);

  const login = useCallback(async (username: string, password: string) => {
    const current = await api.login(username, password);
    setUser(current);
  }, []);

  const register = useCallback(async (username: string, password: string, displayName: string) => {
    const current = await api.register(username, password, displayName);
    setUser(current);
  }, []);

  const logout = useCallback(async () => {
    try {
      await api.logout();
    } finally {
      setUser(null);
    }
  }, []);

  const value = useMemo<AuthContextValue>(
    () => ({ user, loading, login, register, logout }),
    [user, loading, login, register, logout],
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}
