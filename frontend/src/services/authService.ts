import type {
  AgentLeadsResponse,
  AuthAccount,
  AuthResponse,
  Lead,
  LoginInput,
  PublicAgentInfo,
  RegisterInput,
} from '@/types/user'
import { apiRequest } from './apiClient'

const TOKEN_STORAGE_KEY = 'kairostate_auth_token'

export const authService = {
  getToken(): string | null {
    try {
      return window.localStorage.getItem(TOKEN_STORAGE_KEY)
    } catch {
      return null
    }
  },

  setToken(token: string): void {
    try {
      window.localStorage.setItem(TOKEN_STORAGE_KEY, token)
    } catch {
      // Ignore storage failures in restricted browser modes.
    }
  },

  clearToken(): void {
    try {
      window.localStorage.removeItem(TOKEN_STORAGE_KEY)
    } catch {
      // Ignore storage failures in restricted browser modes.
    }
  },

  async login(input: LoginInput): Promise<AuthResponse> {
    const res = await apiRequest<AuthResponse>('/api/auth/login', {
      method: 'POST',
      body: JSON.stringify(input),
    })
    this.setToken(res.token)
    return res
  },

  async register(input: RegisterInput): Promise<AuthResponse> {
    const res = await apiRequest<AuthResponse>('/api/auth/register', {
      method: 'POST',
      body: JSON.stringify(input),
    })
    this.setToken(res.token)
    return res
  },

  async me(): Promise<AuthAccount | null> {
    const token = this.getToken()
    if (!token) return null

    const res = await apiRequest<{ account: AuthAccount }>('/api/auth/me', {
      method: 'GET',
      headers: {
        Authorization: `Bearer ${token}`,
      },
    })
    return res.account
  },

  async getAgentById(agentId: number): Promise<PublicAgentInfo | null> {
    try {
      return await apiRequest<PublicAgentInfo>(`/api/agents/${agentId}`, {
        method: 'GET',
      })
    } catch {
      return null
    }
  },

  async recordPropertyView(propertyId: number): Promise<{ tracked: boolean; lead?: Lead }> {
    const token = this.getToken()
    if (!token) return { tracked: false }

    try {
      return await apiRequest<{ tracked: boolean; lead?: Lead }>(`/api/properties/${propertyId}/view`, {
        method: 'POST',
        headers: {
          Authorization: `Bearer ${token}`,
        },
      })
    } catch {
      return { tracked: false }
    }
  },

  async sendContactRequest(propertyId: number, message: string): Promise<{ id: number; lead?: Lead }> {
    const token = this.getToken()
    if (!token) {
      throw new Error('Debes iniciar sesión para contactar al agente')
    }

    return apiRequest<{ id: number; lead?: Lead }>('/api/contact-requests', {
      method: 'POST',
      headers: {
        Authorization: `Bearer ${token}`,
      },
      body: JSON.stringify({
        property_id: propertyId,
        message,
      }),
    })
  },

  async getAgentLeads(propertyId?: number): Promise<AgentLeadsResponse> {
    const token = this.getToken()
    if (!token) {
      return { leads: [] }
    }

    const query = propertyId ? `?property_id=${propertyId}` : ''
    return apiRequest<AgentLeadsResponse>(`/api/agent/leads${query}`, {
      method: 'GET',
      headers: {
        Authorization: `Bearer ${token}`,
      },
    })
  },
}
