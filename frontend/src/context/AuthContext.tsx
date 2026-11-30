import { createContext, useContext, useState, type ReactNode } from "react";
import { loginRequest, registerRequest, type AuthResponse } from "../api";
import type { AuthSession } from "../types";

const SESSION_KEY = "ticketflow_auth_session";

interface AuthContextValue {
  session: AuthSession | null;
  isAuthenticated: boolean;
  login: (email: string, password: string) => Promise<void>;
  register: (email: string, password: string) => Promise<void>;
  logout: () => void;
}

const AuthContext = createContext<AuthContextValue | undefined>(undefined);

function loadStoredSession(): AuthSession | null {
  const raw = localStorage.getItem(SESSION_KEY);
  if (!raw) return null;
  try {
    return JSON.parse(raw) as AuthSession;
  } catch {
    localStorage.removeItem(SESSION_KEY);
    return null;
  }
}

export function AuthProvider({ children }: { children: ReactNode }) {
  const [session, setSession] = useState<AuthSession | null>(() => loadStoredSession());

  const saveSession = (res: AuthResponse) => {
    const nextSession: AuthSession = {
      id: res.user.id,
      email: res.user.email,
      role: res.user.role,
      token: res.access_token,
    };
    localStorage.setItem(SESSION_KEY, JSON.stringify(nextSession));
    setSession(nextSession);
  };

  const login = async (email: string, password: string) => {
    const res = await loginRequest(email.trim(), password);
    saveSession(res);
  };

  const register = async (email: string, password: string) => {
    const res = await registerRequest(email.trim(), password);
    saveSession(res);
  };

  const logout = () => {
    localStorage.removeItem(SESSION_KEY);
    setSession(null);
  };

  return (
    <AuthContext.Provider
      value={{
        session,
        isAuthenticated: session !== null,
        login,
        register,
        logout,
      }}
    >
      {children}
    </AuthContext.Provider>
  );
}

export function useAuth(): AuthContextValue {
  const ctx = useContext(AuthContext);
  if (!ctx) {
    throw new Error("useAuth must be used inside AuthProvider");
  }
  return ctx;
}
