import React, { useState } from 'react'
import { ArrowRight, Building2, Eye, EyeOff, User, Briefcase } from 'lucide-react'
import { LoginField } from './LoginField'
import { useAuth } from '@/context/AuthContext'
import type { UserRole } from '@/types/user'

export interface LoginCardProps {
  onNext: () => void
}

type AuthMode = 'login' | 'register'

// Apple-style login and registration panel connected to backend users/agents auth
export const LoginCard: React.FC<LoginCardProps> = ({ onNext }) => {
  const { login, register } = useAuth()

  const [mode, setMode] = useState<AuthMode>('login')
  const [role, setRole] = useState<UserRole>('user')
  const [showPassword, setShowPassword] = useState(false)
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [firstName, setFirstName] = useState('')
  const [lastName, setLastName] = useState('')
  const [phone, setPhone] = useState('')
  const [licenseNumber, setLicenseNumber] = useState('')
  const [agentType, setAgentType] = useState('Residencial')

  const switchMode = (nextMode: AuthMode) => {
    setMode(nextMode)
    setError(null)
  }

  const handleSubmit = async (e: React.FormEvent<HTMLFormElement>) => {
    e.preventDefault()
    setError(null)
    setSubmitting(true)

    try {
      if (mode === 'login') {
        await login({ email, password })
      } else {
        await register({
          first_name: firstName,
          last_name: lastName,
          phone,
          email,
          password,
          role,
          license_number: role === 'agent' ? licenseNumber : undefined,
          type: role === 'agent' ? agentType : undefined,
        })
      }
      onNext()
    } catch (err) {
      setError(err instanceof Error ? err.message : 'No se pudo completar la operación')
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <section
      aria-label={mode === 'login' ? 'Inicio de sesión' : 'Registro de cuenta'}
      className="flex flex-col justify-between px-6 py-8 sm:px-10 sm:py-9 lg:px-12"
    >
      <div className="my-auto">
        {/* Brand header */}
        <div className="mb-6">
          <div className="w-11 h-11 rounded-2xl bg-zinc-900/95 flex items-center justify-center text-white shadow-[0_8px_20px_rgba(0,0,0,0.14)] ring-1 ring-white/20 mb-5">
            <Building2 className="w-5 h-5 stroke-[1.6]" />
          </div>

          <p className="text-[11px] font-light tracking-[0.22em] uppercase text-zinc-500 mb-1.5">
            {mode === 'login' ? 'Bienvenido' : 'Nueva cuenta'}
          </p>

          <h1 className="text-[28px] leading-tight font-light tracking-[-0.025em] text-[#1d1d1f]">
            {mode === 'login' ? 'Iniciar sesión' : 'Crear cuenta'}
          </h1>

          <p className="mt-1.5 text-sm font-light text-zinc-500">
            {mode === 'login'
              ? 'Ingresa para continuar a tu espacio de KairoState.'
              : 'Regístrate como usuario comprador o como agente inmobiliario.'}
          </p>
        </div>

        {/* Mode switcher */}
        <div className="grid grid-cols-2 gap-1 p-1 rounded-2xl bg-black/[0.05] mb-5">
          <button
            type="button"
            onClick={() => switchMode('login')}
            className={`py-2 text-xs font-medium rounded-xl transition-all duration-200 cursor-pointer ${
              mode === 'login'
                ? 'bg-white text-zinc-900 shadow-xs'
                : 'text-zinc-500 hover:text-zinc-800'
            }`}
          >
            Iniciar sesión
          </button>
          <button
            type="button"
            onClick={() => switchMode('register')}
            className={`py-2 text-xs font-medium rounded-xl transition-all duration-200 cursor-pointer ${
              mode === 'register'
                ? 'bg-white text-zinc-900 shadow-xs'
                : 'text-zinc-500 hover:text-zinc-800'
            }`}
          >
            Registrarse
          </button>
        </div>

        {error && (
          <div
            role="alert"
            className="mb-4 rounded-2xl border border-red-200/90 bg-red-50/90 px-4 py-2.5 text-xs text-red-700 animate-panel-enter"
          >
            {error}
          </div>
        )}

        <form onSubmit={handleSubmit} className="space-y-3.5">
          {mode === 'register' && (
            <>
              {/* Account role selector */}
              <div className="space-y-1.5">
                <span className="block text-[11px] font-normal tracking-wide text-zinc-500">
                  Tipo de cuenta
                </span>
                <div className="grid grid-cols-2 gap-2">
                  <button
                    type="button"
                    onClick={() => setRole('user')}
                    className={`flex items-center justify-center gap-2 py-2.5 px-3 rounded-2xl border text-xs font-medium transition-all duration-200 cursor-pointer ${
                      role === 'user'
                        ? 'bg-zinc-900 text-white border-zinc-900 shadow-xs'
                        : 'bg-white/65 text-zinc-700 border-black/[0.08] hover:bg-white/90'
                    }`}
                  >
                    <User className="w-3.5 h-3.5" />
                    Usuario
                  </button>
                  <button
                    type="button"
                    onClick={() => setRole('agent')}
                    className={`flex items-center justify-center gap-2 py-2.5 px-3 rounded-2xl border text-xs font-medium transition-all duration-200 cursor-pointer ${
                      role === 'agent'
                        ? 'bg-zinc-900 text-white border-zinc-900 shadow-xs'
                        : 'bg-white/65 text-zinc-700 border-black/[0.08] hover:bg-white/90'
                    }`}
                  >
                    <Briefcase className="w-3.5 h-3.5" />
                    Agente
                  </button>
                </div>
              </div>

              <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
                <LoginField
                  label="Nombre"
                  type="text"
                  required
                  placeholder="Ej. Ana"
                  value={firstName}
                  onChange={(e) => setFirstName(e.target.value)}
                />
                <LoginField
                  label="Apellido"
                  type="text"
                  required
                  placeholder="Ej. Torres"
                  value={lastName}
                  onChange={(e) => setLastName(e.target.value)}
                />
              </div>

              <LoginField
                label="Teléfono"
                type="tel"
                placeholder="+51 987 654 321"
                value={phone}
                onChange={(e) => setPhone(e.target.value)}
              />

              {role === 'agent' && (
                <div className="grid grid-cols-1 sm:grid-cols-2 gap-3 animate-panel-enter">
                  <LoginField
                    label="N° de Licencia"
                    type="text"
                    required
                    placeholder="Ej. KS-204510"
                    value={licenseNumber}
                    onChange={(e) => setLicenseNumber(e.target.value)}
                  />
                  <LoginField
                    label="Tipo de Agente"
                    type="text"
                    required
                    placeholder="Residencial, Comercial..."
                    value={agentType}
                    onChange={(e) => setAgentType(e.target.value)}
                  />
                </div>
              )}
            </>
          )}

          <LoginField
            label="Correo electrónico"
            type="email"
            autoComplete="email"
            required
            placeholder="nombre@kairostate.com"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
          />

          <LoginField
            label="Contraseña"
            type={showPassword ? 'text' : 'password'}
            autoComplete={mode === 'login' ? 'current-password' : 'new-password'}
            required
            minLength={6}
            placeholder="••••••••"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            trailing={
              <button
                type="button"
                onClick={() => setShowPassword((prev) => !prev)}
                aria-label={showPassword ? 'Ocultar contraseña' : 'Mostrar contraseña'}
                className="p-1.5 rounded-lg text-zinc-400 hover:text-zinc-700 transition-colors duration-200 cursor-pointer"
              >
                {showPassword ? (
                  <EyeOff className="w-4 h-4 stroke-[1.5]" />
                ) : (
                  <Eye className="w-4 h-4 stroke-[1.5]" />
                )}
              </button>
            }
          />

          <div className="pt-2">
            <button
              type="submit"
              disabled={submitting}
              className="group w-full h-12 rounded-2xl bg-zinc-900 hover:bg-zinc-800 disabled:opacity-60 text-white text-[15px] font-light tracking-wide inline-flex items-center justify-center gap-2 shadow-[0_8px_22px_rgba(0,0,0,0.14)] hover:shadow-[0_12px_28px_rgba(0,0,0,0.18)] hover:-translate-y-[1px] active:scale-[0.985] active:translate-y-0 transition-all duration-300 ease-[cubic-bezier(0.22,1,0.36,1)] cursor-pointer focus:outline-none focus:ring-2 focus:ring-zinc-900 focus:ring-offset-2 focus:ring-offset-white/60"
            >
              <span>
                {submitting
                  ? 'Procesando...'
                  : mode === 'login'
                    ? 'Ingresar'
                    : role === 'agent'
                      ? 'Registrarme como Agente'
                      : 'Registrarme como Usuario'}
              </span>
              <ArrowRight className="w-4 h-4 stroke-[1.6] transition-transform duration-300 ease-[cubic-bezier(0.22,1,0.36,1)] group-hover:translate-x-0.5" />
            </button>
          </div>
        </form>
      </div>

      {/* Subtle footer caption */}
      <div className="mt-6 pt-4 border-t border-black/[0.06] flex items-center justify-between text-[11px] font-light tracking-wide text-zinc-400">
        <span>KairoState</span>
        <span>Acceso privado</span>
      </div>
    </section>
  )
}
