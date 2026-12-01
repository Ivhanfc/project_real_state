export type UserRole = 'user' | 'agent'

export interface User {
  user_id: number
  first_name: string
  last_name: string
  phone: string
  email: string
  created_at: string
  is_active: boolean
}

export interface Agent extends User {
  license_number: string
  type: string
}

export interface AuthAccount extends User {
  role: UserRole
  license_number?: string
  type?: string
}

export interface PublicAgentInfo {
  user_id: number
  first_name: string
  last_name: string
  phone: string
  email: string
  license_number: string
  type: string
}

export interface LoginInput {
  email: string
  password: string
}

export interface RegisterInput {
  first_name: string
  last_name: string
  phone: string
  email: string
  password: string
  role: UserRole
  license_number?: string
  type?: string
}

export interface AuthResponse {
  token: string
  account: AuthAccount
}

export interface Lead {
  lead_id: number
  user_id: number
  property_id: number
  agent_id: number
  source_lead: string
  views_count: number
  contact_count: number
  interest_level: number
  last_message: string
  created_at: string
  updated_at: string
}

export interface LeadDetail extends Lead {
  property_name: string
  user_name: string
  user_email: string
  user_phone: string
  interest_tier: 'Bajo' | 'Medio' | 'Alto'
}

export interface PropertyInterestSummary {
  property_id: number
  unique_interested_users: number
  total_views: number
  total_contact_requests: number
  average_interest: number
}

export interface AgentLeadsResponse {
  leads: LeadDetail[]
  summary?: PropertyInterestSummary
}
