import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
  type ReactNode,
} from "react";

import { apiFetch } from "@/lib/api";
import {
  clearSession,
  readSession,
  writeSession,
  type StoredSession,
} from "@/lib/token";
import type { LoginResponse, SignupResponse } from "@/types/api";

interface AuthContextValue {
  session: StoredSession | null;
  isAuthenticated: boolean;
  isInitializing: boolean;
  login: (email: string, password: string) => Promise<void>;
  signup: (input: {
    username: string;
    email: string;
    password: string;
    display_name: string;
  }) => Promise<SignupResponse>;
  logout: () => Promise<void>;
}

const AuthContext = createContext<AuthContextValue | undefined>(undefined);

export function AuthProvider({ children }: { children: ReactNode }) {
  const [session, setSession] = useState<StoredSession | null>(null);
  const [isInitializing, setIsInitializing] = useState(true);

  useEffect(() => {
    setSession(readSession());
    setIsInitializing(false);
  }, []);

  const login = useCallback(async (email: string, password: string) => {
    const result = await apiFetch<LoginResponse>("/auth/login", {
      method: "POST",
      auth: false,
      json: { email, password },
    });
    const stored: StoredSession = {
      accessToken: result.access_token,
      expiresAt: result.expires_at,
      user: result.user,
    };
    writeSession(stored);
    setSession(stored);
  }, []);

  const signup = useCallback<AuthContextValue["signup"]>(async (input) => {
    return apiFetch<SignupResponse>("/auth/signup", {
      method: "POST",
      auth: false,
      json: input,
    });
  }, []);

  const logout = useCallback(async () => {
    try {
      await apiFetch<void>("/auth/logout", { method: "POST" });
    } catch {
      // Ignore logout errors; we still clear local session.
    } finally {
      clearSession();
      setSession(null);
    }
  }, []);

  const value = useMemo<AuthContextValue>(
    () => ({
      session,
      isAuthenticated: Boolean(session),
      isInitializing,
      login,
      signup,
      logout,
    }),
    [session, isInitializing, login, signup, logout],
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth(): AuthContextValue {
  const ctx = useContext(AuthContext);
  if (!ctx) {
    throw new Error("useAuth must be used within an AuthProvider");
  }
  return ctx;
}
