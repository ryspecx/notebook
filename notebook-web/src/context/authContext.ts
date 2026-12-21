import { createContext, useContext } from 'react';
import type { User } from '../types';

/** 认证上下文提供的方法与状态。 */
export interface AuthContextValue {
  user: User | null;
  loading: boolean;
  login: (username: string, password: string) => Promise<void>;
  register: (username: string, password: string, displayName: string) => Promise<void>;
  logout: () => Promise<void>;
}

/** 认证上下文，供 AuthProvider 与 useAuth 共用。 */
export const AuthContext = createContext<AuthContextValue | null>(null);

/** 读取认证上下文。 */
export function useAuth(): AuthContextValue {
  const context = useContext(AuthContext);
  if (!context) {
    throw new Error('useAuth 必须在 AuthProvider 内使用');
  }
  return context;
}
