import React, { useState } from 'react'
import { Navigate, useNavigate } from 'react-router-dom'
import { useAuth } from '@/context/AuthContext'
import type { UserRole } from '@/types/user'
import { LoginBackdrop } from './components/LoginBackdrop'
import { LoginShowcase } from './components/LoginShowcase'
import { LoginCard, type AuthMode } from './components/LoginCard'

// Standalone split-glass login window with fixed desktop height so toggling modes never snaps the showcase image
export const LoginPage: React.FC = () => {
  const navigate = useNavigate()
  const { isAuthenticated, isLoading } = useAuth()
  const [mode, setMode] = useState<AuthMode>('login')
  const [role, setRole] = useState<UserRole>('user')

  if (!isLoading && isAuthenticated) {
    return <Navigate to="/inicio" replace />
  }

  return (
    <div className="relative min-h-screen flex items-center justify-center px-4 py-6 sm:px-6 bg-[#e6e6eb] text-[#1d1d1f] overflow-hidden">
      <LoginBackdrop />

      <main className="relative z-10 w-full max-w-[980px]">
        <div className="glass-window animate-panel-enter grid grid-cols-1 md:grid-cols-[1.08fr_1fr] md:h-[680px] rounded-[32px] p-2.5 sm:p-3 overflow-hidden">
          <LoginShowcase mode={mode} role={role} />
          <LoginCard
            mode={mode}
            role={role}
            onModeChange={setMode}
            onRoleChange={setRole}
            onNext={() => navigate('/inicio')}
          />
        </div>
      </main>
    </div>
  )
}
