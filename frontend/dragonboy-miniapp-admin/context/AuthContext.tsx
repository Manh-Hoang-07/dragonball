import { createContext, useContext, useEffect, useRef, useState, type PropsWithChildren } from 'react';

import * as authApi from '@/api/auth';
import { setAuthHandlers } from '@/utils/axios';
import { storage } from '@/utils/storage';

const ACCESS_TOKEN_KEY = 'nro_access_token';
const REFRESH_TOKEN_KEY = 'nro_refresh_token';
const AUTH_ID_KEY = 'nro_auth_id';
const ROLE_KEY = 'nro_role';

interface Session {
  accessToken: string;
  refreshToken: string;
  authId: number;
  role: string;
}

interface SignInTokens {
  access_token: string;
  refresh_token: string;
  auth_id: number;
  role: string;
}

interface AuthContextValue {
  session: Session | null;
  isLoading: boolean;
  signIn: (tokens: SignInTokens) => Promise<void>;
  signOut: () => Promise<void>;
}

const AuthContext = createContext<AuthContextValue | null>(null);

export function AuthProvider({ children }: PropsWithChildren) {
  const [session, setSession] = useState<Session | null>(null);
  const [isLoading, setIsLoading] = useState(true);
  const sessionRef = useRef<Session | null>(null);

  const applySession = (next: Session | null) => {
    sessionRef.current = next;
    setSession(next);
  };

  const signOut = async () => {
    const current = sessionRef.current;
    applySession(null);
    await Promise.all([
      storage.deleteItem(ACCESS_TOKEN_KEY),
      storage.deleteItem(REFRESH_TOKEN_KEY),
      storage.deleteItem(AUTH_ID_KEY),
      storage.deleteItem(ROLE_KEY),
    ]);
    if (current?.refreshToken) {
      authApi.logout(current.refreshToken).catch(() => {});
    }
  };

  const signIn = async (tokens: SignInTokens) => {
    const next: Session = {
      accessToken: tokens.access_token,
      refreshToken: tokens.refresh_token,
      authId: tokens.auth_id,
      role: tokens.role,
    };
    await Promise.all([
      storage.setItem(ACCESS_TOKEN_KEY, next.accessToken),
      storage.setItem(REFRESH_TOKEN_KEY, next.refreshToken),
      storage.setItem(AUTH_ID_KEY, String(next.authId)),
      storage.setItem(ROLE_KEY, next.role),
    ]);
    applySession(next);
  };

  useEffect(() => {
    (async () => {
      const [accessToken, refreshTokenValue, authIdRaw, role] = await Promise.all([
        storage.getItem(ACCESS_TOKEN_KEY),
        storage.getItem(REFRESH_TOKEN_KEY),
        storage.getItem(AUTH_ID_KEY),
        storage.getItem(ROLE_KEY),
      ]);
      if (accessToken && refreshTokenValue && authIdRaw && role) {
        applySession({
          accessToken,
          refreshToken: refreshTokenValue,
          authId: Number(authIdRaw),
          role,
        });
      }
      setIsLoading(false);
    })();
  }, []);

  useEffect(() => {
    setAuthHandlers({
      refreshAccessToken: async () => {
        const current = sessionRef.current;
        if (!current) return null;
        try {
          const { data } = await authApi.refreshToken(current.refreshToken);
          const next: Session = {
            ...current,
            accessToken: data.access_token,
            refreshToken: data.refresh_token,
          };
          await Promise.all([
            storage.setItem(ACCESS_TOKEN_KEY, next.accessToken),
            storage.setItem(REFRESH_TOKEN_KEY, next.refreshToken),
          ]);
          applySession(next);
          return next.accessToken;
        } catch {
          return null;
        }
      },
      onAuthFailure: () => {
        signOut();
      },
    });
    return () => setAuthHandlers(null);
  }, []);

  return (
    <AuthContext.Provider value={{ session, isLoading, signIn, signOut }}>
      {children}
    </AuthContext.Provider>
  );
}

export function useAuth() {
  const ctx = useContext(AuthContext);
  if (!ctx) throw new Error('useAuth must be used within an AuthProvider');
  return ctx;
}
