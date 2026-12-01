import React from 'react'
import { Navigate, useNavigate } from 'react-router-dom'
import { useAuth } from '@/context/AuthContext'
import { LoginBackdrop } from './components/LoginBackdrop'
import { LoginShowcase } from './components/LoginShowcase'
import { LoginCard } from './components/LoginCard'

// Standalone split-glass login window
export const LoginPage: React.FC = () => {
  const navigate = useNavigate()
  const { isAuthenticated, isLoading } = useAuth()

  if (!isLoading && isAuthenticated) {
    return <Navigate to="/inicio" replace />
  }

  return (
    <div className="relative min-h-screen flex items-center justify-center px-4 py-8 sm:px-6 bg-[#e6e6eb] text-[#1d1d1f] overflow-hidden">
      <LoginBackdrop />

      <main className="relative z-10 w-full max-w-[960px]">
        <div className="glass-window animate-panel-enter grid grid-cols-1 md:grid-cols-[1.12fr_1fr] rounded-[32px] p-2.5 sm:p-3">
          <LoginShowcase />
          <LoginCard onNext={() => navigate('/inicio')} />
        </div>
      </main>
    </div>
  )
}
