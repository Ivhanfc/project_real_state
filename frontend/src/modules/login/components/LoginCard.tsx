import React, { useState } from 'react'
import { ArrowRight, Building2, Eye, EyeOff } from 'lucide-react'
import { LoginField } from './LoginField'

export interface LoginCardProps {
  onNext: () => void
}

// Visual-only Apple-style login form panel
export const LoginCard: React.FC<LoginCardProps> = ({ onNext }) => {
  const [showPassword, setShowPassword] = useState(false)

  const handleSubmit = (e: React.FormEvent<HTMLFormElement>) => {
    e.preventDefault()
    onNext()
  }

  return (
    <section
      aria-label="Inicio de sesión"
      className="flex flex-col justify-between px-6 py-8 sm:px-10 sm:py-10 lg:px-12"
    >
      <div className="my-auto">
        {/* Brand header */}
        <div className="mb-8">
          <div className="w-11 h-11 rounded-2xl bg-zinc-900/95 flex items-center justify-center text-white shadow-[0_8px_20px_rgba(0,0,0,0.14)] ring-1 ring-white/20 mb-6">
            <Building2 className="w-5 h-5 stroke-[1.6]" />
          </div>

          <p className="text-[11px] font-light tracking-[0.22em] uppercase text-zinc-500 mb-2">
            Bienvenido
          </p>

          <h1 className="text-[30px] leading-tight font-light tracking-[-0.025em] text-[#1d1d1f]">
            Iniciar sesión
          </h1>

          <p className="mt-2 text-sm font-light text-zinc-500">
            Ingresa para continuar a tu espacio de KairoState.
          </p>
        </div>

        {/* Visual-only form */}
        <form onSubmit={handleSubmit} noValidate className="space-y-4">
          <LoginField
            label="Correo electrónico"
            type="email"
            autoComplete="email"
            placeholder="nombre@kairostate.com"
          />

          <LoginField
            label="Contraseña"
            type={showPassword ? 'text' : 'password'}
            autoComplete="current-password"
            placeholder="••••••••"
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

          <div className="pt-3">
            <button
              type="submit"
              className="group w-full h-12 rounded-2xl bg-zinc-900 hover:bg-zinc-800 text-white text-[15px] font-light tracking-wide inline-flex items-center justify-center gap-2 shadow-[0_8px_22px_rgba(0,0,0,0.14)] hover:shadow-[0_12px_28px_rgba(0,0,0,0.18)] hover:-translate-y-[1px] active:scale-[0.985] active:translate-y-0 transition-all duration-300 ease-[cubic-bezier(0.22,1,0.36,1)] cursor-pointer focus:outline-none focus:ring-2 focus:ring-zinc-900 focus:ring-offset-2 focus:ring-offset-white/60"
            >
              <span>Siguiente</span>
              <ArrowRight className="w-4 h-4 stroke-[1.6] transition-transform duration-300 ease-[cubic-bezier(0.22,1,0.36,1)] group-hover:translate-x-0.5" />
            </button>
          </div>
        </form>
      </div>

      {/* Subtle footer caption */}
      <div className="mt-8 pt-5 border-t border-black/[0.06] flex items-center justify-between text-[11px] font-light tracking-wide text-zinc-400">
        <span>KairoState</span>
        <span>Acceso privado</span>
      </div>
    </section>
  )
}
