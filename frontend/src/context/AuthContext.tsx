import React, { createContext, useCallback, useContext, useEffect, useMemo, useState } from 'react'
import type { AuthAccount, LoginInput, RegisterInput } from '@/types/user'
import { authService } from '@/services/authService'

export interface AuthContextValue {
  account: AuthAccount | null
  isLoading: boolean
  isAuthenticated: boolean
  isAgent: boolean
  isUser: boolean
  login: (input: LoginInput) => Promise<AuthAccount>
  register: (input: RegisterInput) => Promise<AuthAccount>
  logout: () => void
}

const AuthContext = createContext<AuthContextValue | null>(null)

export const AuthProvider: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const [account, setAccount] = useState<AuthAccount | null>(null)
  const [isLoading, setIsLoading] = useState(true)

  useEffect(() => {
    let cancelled = false

    authService
      .me()
      .then((loaded) => {
        if (!cancelled) {
          setAccount(loaded)
        }
      })
      .catch(() => {
        authService.clearToken()
        if (!cancelled) {
          setAccount(null)
        }
      })
      .finally(() => {
        if (!cancelled) {
          setIsLoading(false)
        }
      })

    return () => {
      cancelled = true
    }
  }, [])

  const login = useCallback(async (input: LoginInput): Promise<AuthAccount> => {
    const res = await authService.login(input)
    setAccount(res.account)
    return res.account
  }, [])

  const register = useCallback(async (input: RegisterInput): Promise<AuthAccount> => {
    const res = await authService.register(input)
    setAccount(res.account)
    return res.account
  }, [])

  const logout = useCallback(() => {
    authService.clearToken()
    setAccount(null)
  }, [])

  const value = useMemo<AuthContextValue>(
    () => ({
      account,
      isLoading,
      isAuthenticated: Boolean(account),
      isAgent: account?.role === 'agent',
      isUser: account?.role === 'user',
      login,
      register,
      logout,
    }),
    [account, isLoading, login, register, logout]
  )

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}

export function useAuth(): AuthContextValue {
  const ctx = useContext(AuthContext)
  if (!ctx) {
    throw new Error('useAuth must be used within an AuthProvider')
  }
  return ctx
}
