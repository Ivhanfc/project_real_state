import React, { useState } from 'react'
import { ArrowRight, Building2, Eye, EyeOff, User, Briefcase } from 'lucide-react'
import { LoginField } from './LoginField'
import { useAuth } from '@/context/AuthContext'
import type { UserRole } from '@/types/user'
import { hasErrors, type ValidationErrors } from '@/validators/common'
import { validateLoginForm, validateRegisterForm } from '@/validators/authValidator'

export type AuthMode = 'login' | 'register'

export interface LoginCardProps {
  mode: AuthMode
  role: UserRole
  onModeChange: (mode: AuthMode) => void
  onRoleChange: (role: UserRole) => void
  onNext: () => void
}

// Apple-style login and registration panel with sliding controls and smooth height accordions
export const LoginCard: React.FC<LoginCardProps> = ({
  mode,
  role,
  onModeChange,
  onRoleChange,
  onNext,
}) => {
  const { login, register } = useAuth()

  const [showPassword, setShowPassword] = useState(false)
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [fieldErrors, setFieldErrors] = useState<ValidationErrors>({})

  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [firstName, setFirstName] = useState('')
  const [lastName, setLastName] = useState('')
  const [phone, setPhone] = useState('')
  const [licenseNumber, setLicenseNumber] = useState('')
  const [agentType, setAgentType] = useState('Residencial')

  const isRegister = mode === 'register'
  const isAgentRegister = isRegister && role === 'agent'

  const switchMode = (nextMode: AuthMode) => {
    onModeChange(nextMode)
    setError(null)
    setFieldErrors({})
  }

  // Clear stale field errors when switching between user and agent roles.
  const handleRoleChange = (nextRole: UserRole) => {
    onRoleChange(nextRole)
    setFieldErrors({})
  }

  const handleSubmit = async (e: React.FormEvent<HTMLFormElement>) => {
    e.preventDefault()
    setError(null)

    // Run modular client-side validation before sending the request.
    const errors =
      mode === 'login'
        ? validateLoginForm({ email, password })
        : validateRegisterForm({
            firstName,
            lastName,
            phone,
            email,
            password,
            role,
            licenseNumber,
            agentType,
          })

    setFieldErrors(errors)
    if (hasErrors(errors)) {
      return
    }

    setSubmitting(true)

    try {
      if (mode === 'login') {
        await login({ email: email.trim(), password })
      } else {
        await register({
          first_name: firstName.trim(),
          last_name: lastName.trim(),
          phone: phone.trim(),
          email: email.trim(),
          password,
          role,
          license_number: role === 'agent' ? licenseNumber.trim() : undefined,
          type: role === 'agent' ? agentType.trim() : undefined,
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
      aria-label={isRegister ? 'Registro de cuenta' : 'Inicio de sesión'}
      className="flex flex-col justify-between md:h-full md:overflow-y-auto scrollbar-subtle px-6 py-6 sm:px-9 sm:py-7 lg:px-11"
    >
      <div className="my-auto">
        {/* Brand header with smooth copy transition */}
        <div className="mb-5">
          <div className="w-10 h-10 rounded-2xl bg-zinc-900/95 flex items-center justify-center text-white shadow-[0_8px_20px_rgba(0,0,0,0.14)] ring-1 ring-white/20 mb-4 transition-transform duration-300 hover:scale-105">
            <Building2 className="w-4.5 h-4.5 stroke-[1.6]" />
          </div>

          <div key={mode} className="animate-copy-swap">
            <p className="text-[11px] font-light tracking-[0.22em] uppercase text-zinc-500 mb-1">
              {isRegister ? 'Nueva cuenta' : 'Bienvenido'}
            </p>

            <h1 className="text-[26px] leading-tight font-light tracking-[-0.025em] text-[#1d1d1f]">
              {isRegister ? 'Crear cuenta' : 'Iniciar sesión'}
            </h1>

            <p className="mt-1 text-xs sm:text-sm font-light text-zinc-500">
              {isRegister
                ? 'Regístrate como usuario comprador o agente inmobiliario.'
                : 'Ingresa para continuar a tu espacio de KairoState.'}
            </p>
          </div>
        </div>

        {/* Sliding segmented mode switcher */}
        <div className="relative grid grid-cols-2 p-1 rounded-2xl bg-black/[0.055] mb-4">
          <div
            aria-hidden="true"
            className={`absolute top-1 bottom-1 left-1 w-[calc(50%-4px)] rounded-xl bg-white shadow-[0_2px_8px_rgba(0,0,0,0.08)] transition-transform duration-300 ease-[cubic-bezier(0.22,1,0.36,1)] ${
              isRegister ? 'translate-x-full' : 'translate-x-0'
            }`}
          />
          <button
            type="button"
            onClick={() => switchMode('login')}
            className={`relative z-10 py-2 text-xs font-medium rounded-xl transition-colors duration-200 cursor-pointer ${
              !isRegister ? 'text-zinc-900' : 'text-zinc-500 hover:text-zinc-800'
            }`}
          >
            Iniciar sesión
          </button>
          <button
            type="button"
            onClick={() => switchMode('register')}
            className={`relative z-10 py-2 text-xs font-medium rounded-xl transition-colors duration-200 cursor-pointer ${
              isRegister ? 'text-zinc-900' : 'text-zinc-500 hover:text-zinc-800'
            }`}
          >
            Registrarse
          </button>
        </div>

        {error && (
          <div
            role="alert"
            className="mb-3.5 rounded-2xl border border-red-200/90 bg-red-50/90 px-4 py-2.5 text-xs text-red-700 animate-panel-enter"
          >
            {error}
          </div>
        )}

        <form onSubmit={handleSubmit} noValidate className="space-y-3">
          {/* Smoothly expanding registration fields (zero snap) */}
          <div className="collapse-grid" data-open={isRegister} aria-hidden={!isRegister}>
            <div className="collapse-grid-inner">
              <div className="space-y-3 pb-0.5">
                {/* Sliding account role selector */}
                <div className="space-y-1">
                  <span className="block text-[11px] font-normal tracking-wide text-zinc-500">
                    Tipo de cuenta
                  </span>
                  <div className="relative grid grid-cols-2 p-1 rounded-2xl bg-white/65 border border-black/[0.08]">
                    <div
                      aria-hidden="true"
                      className={`absolute top-1 bottom-1 left-1 w-[calc(50%-4px)] rounded-xl bg-zinc-900 shadow-xs transition-transform duration-300 ease-[cubic-bezier(0.22,1,0.36,1)] ${
                        role === 'agent' ? 'translate-x-full' : 'translate-x-0'
                      }`}
                    />
                    <button
                      type="button"
                      tabIndex={isRegister ? 0 : -1}
                      onClick={() => handleRoleChange('user')}
                      className={`relative z-10 flex items-center justify-center gap-1.5 py-2 px-3 rounded-xl text-xs font-medium transition-colors duration-200 cursor-pointer ${
                        role === 'user' ? 'text-white' : 'text-zinc-600 hover:text-zinc-900'
                      }`}
                    >
                      <User className="w-3.5 h-3.5" />
                      Usuario
                    </button>
                    <button
                      type="button"
                      tabIndex={isRegister ? 0 : -1}
                      onClick={() => handleRoleChange('agent')}
                      className={`relative z-10 flex items-center justify-center gap-1.5 py-2 px-3 rounded-xl text-xs font-medium transition-colors duration-200 cursor-pointer ${
                        role === 'agent' ? 'text-white' : 'text-zinc-600 hover:text-zinc-900'
                      }`}
                    >
                      <Briefcase className="w-3.5 h-3.5" />
                      Agente
                    </button>
                  </div>
                </div>

                <div className="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
                  <LoginField
                    label="Nombre"
                    type="text"
                    required={isRegister}
                    tabIndex={isRegister ? 0 : -1}
                    placeholder="Ej. Ana"
                    value={firstName}
                    error={fieldErrors.firstName}
                    onChange={(e) => setFirstName(e.target.value)}
                  />
                  <LoginField
                    label="Apellido"
                    type="text"
                    required={isRegister}
                    tabIndex={isRegister ? 0 : -1}
                    placeholder="Ej. Torres"
                    value={lastName}
                    error={fieldErrors.lastName}
                    onChange={(e) => setLastName(e.target.value)}
                  />
                </div>

                <LoginField
                  label="Teléfono"
                  type="tel"
                  tabIndex={isRegister ? 0 : -1}
                  placeholder="+51 987 654 321"
                  value={phone}
                  error={fieldErrors.phone}
                  onChange={(e) => setPhone(e.target.value)}
                />

                {/* Nested smooth accordion for agent-only fields */}
                <div className="collapse-grid" data-open={isAgentRegister} aria-hidden={!isAgentRegister}>
                  <div className="collapse-grid-inner">
                    <div className="grid grid-cols-1 sm:grid-cols-2 gap-2.5 pt-0.5">
                      <LoginField
                        label="N° de Licencia"
                        type="text"
                        required={isAgentRegister}
                        tabIndex={isAgentRegister ? 0 : -1}
                        placeholder="Ej. KS-204510"
                        value={licenseNumber}
                        error={fieldErrors.licenseNumber}
                        onChange={(e) => setLicenseNumber(e.target.value)}
                      />
                      <LoginField
                        label="Tipo de Agente"
                        type="text"
                        required={isAgentRegister}
                        tabIndex={isAgentRegister ? 0 : -1}
                        placeholder="Residencial, Comercial..."
                        value={agentType}
                        error={fieldErrors.agentType}
                        onChange={(e) => setAgentType(e.target.value)}
                      />
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <LoginField
            label="Correo electrónico"
            type="email"
            autoComplete="email"
            required
            placeholder="nombre@kairostate.com"
            value={email}
            error={fieldErrors.email}
            onChange={(e) => setEmail(e.target.value)}
          />

          <LoginField
            label="Contraseña"
            type={showPassword ? 'text' : 'password'}
            autoComplete={isRegister ? 'new-password' : 'current-password'}
            required
            minLength={6}
            placeholder="••••••••"
            value={password}
            error={fieldErrors.password}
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

          <div className="pt-1.5">
            <button
              type="submit"
              disabled={submitting}
              className="group w-full h-11 rounded-2xl bg-zinc-900 hover:bg-zinc-800 disabled:opacity-60 text-white text-sm font-normal tracking-wide inline-flex items-center justify-center gap-2 shadow-[0_8px_22px_rgba(0,0,0,0.14)] hover:shadow-[0_12px_28px_rgba(0,0,0,0.18)] hover:-translate-y-[1px] active:scale-[0.985] active:translate-y-0 transition-all duration-300 ease-[cubic-bezier(0.22,1,0.36,1)] cursor-pointer focus:outline-none focus:ring-2 focus:ring-zinc-900 focus:ring-offset-2 focus:ring-offset-white/60"
            >
              <span>
                {submitting
                  ? 'Procesando...'
                  : !isRegister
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
      <div className="mt-5 pt-3.5 border-t border-black/[0.06] flex items-center justify-between text-[11px] font-light tracking-wide text-zinc-400">
        <span>KairoState</span>
        <span>Acceso privado</span>
      </div>
    </section>
  )
}
