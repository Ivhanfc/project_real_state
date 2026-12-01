import React from 'react'
import { Building2 } from 'lucide-react'
import { SmoothImage } from '@/components/ui/SmoothImage'
import type { UserRole } from '@/types/user'
import type { AuthMode } from './LoginCard'

export interface LoginShowcaseProps {
  mode: AuthMode
  role: UserRole
}

// Architectural showcase panel with fixed-frame GPU motion so mode toggles never snap or flicker
export const LoginShowcase: React.FC<LoginShowcaseProps> = ({ mode, role }) => {
  const isRegister = mode === 'register'
  const isAgentRegister = isRegister && role === 'agent'

  const headlineTop = isRegister
    ? isAgentRegister
      ? 'Impulsa tu cartera'
      : 'Encuentra tu lugar'
    : 'Espacios pensados'

  const headlineAccent = isRegister
    ? isAgentRegister
      ? 'con precisión.'
      : 'sin fricción.'
    : 'con precisión.'

  const description = isRegister
    ? isAgentRegister
      ? 'Publica propiedades, gestiona leads reales y mide el interés de cada cliente en un solo lugar.'
      : 'Explora inmuebles verificados y contacta directamente al agente encargado de cada propiedad.'
    : 'Administra, publica y presenta propiedades exclusivas desde una interfaz limpia y moderna.'

  const leftCard = isAgentRegister
    ? { label: 'Leads', value: 'Niveles de Interés' }
    : { label: 'Catálogo', value: 'Residencial & Premium' }

  const rightCard = isRegister && !isAgentRegister
    ? { label: 'Contacto', value: 'Agentes Verificados' }
    : { label: 'Plataforma', value: 'Gestión Inteligente' }

  const copyKey = `${mode}-${role}`

  return (
    <aside className="relative hidden md:flex flex-col justify-between h-full overflow-hidden rounded-[24px] p-8 lg:p-10 select-none ring-1 ring-inset ring-white/20 bg-zinc-900">
      {/* Fixed-frame architectural wallpaper with smooth GPU-only zoom/pan on mode change */}
      <SmoothImage
        src="https://images.unsplash.com/photo-1600607687939-ce8a6c25118c?auto=format&fit=crop&w=1600&q=85"
        alt="Arquitectura residencial moderna"
        wrapperClassName="absolute inset-0 w-full h-full"
        placeholderClassName="from-zinc-800 via-zinc-900 to-zinc-800"
        className={`w-full h-full object-cover will-change-transform blur-[1.5px] transition-all duration-700 ease-[cubic-bezier(0.22,1,0.36,1)] ${
          isRegister
            ? isAgentRegister
              ? 'scale-[1.09] -translate-y-1.5'
              : 'scale-[1.06] -translate-y-0.5'
            : 'scale-[1.02] translate-y-0'
        }`}
      />

      {/* Atmospheric gradient overlays with gentle mood shift */}
      <div
        className={`absolute inset-0 transition-opacity duration-700 ease-[cubic-bezier(0.22,1,0.36,1)] bg-gradient-to-t from-zinc-950/88 via-zinc-950/32 to-zinc-950/24 ${
          isRegister ? 'opacity-95' : 'opacity-100'
        }`}
      />
      <div className="absolute inset-0 bg-gradient-to-br from-white/[0.08] via-transparent to-black/35" />

      {/* Top frosted brand pill */}
      <div className="relative z-10 flex items-center justify-between">
        <div className="inline-flex items-center gap-2.5 px-3.5 py-1.5 rounded-full bg-white/12 backdrop-blur-md border border-white/20 text-white/95 shadow-[inset_0_1px_0_rgba(255,255,255,0.2)] transition-transform duration-300 hover:scale-[1.02]">
          <Building2 className="w-3.5 h-3.5 stroke-[1.6]" />
          <span className="text-[11px] font-light tracking-[0.2em] uppercase">
            Kairo<span className="text-white/65">State</span>
          </span>
        </div>
        <span className="text-[11px] font-bold tracking-[0.2em] uppercase text-white/95 flex items-center gap-2">
          inmobiliaria
        </span>
      </div>

      {/* Bottom editorial headline and glass highlights */}
      <div key={copyKey} className="relative z-10 space-y-6 animate-copy-swap">
        <div className="space-y-3">
          <h2 className="text-3xl lg:text-[38px] leading-[1.12] font-bold tracking-[-0.03em] text-white drop-shadow-xs">
            {headlineTop}
            <br />
            <span className="bg-gradient-to-r from-white via-zinc-200 to-zinc-400 bg-clip-text text-transparent font-light">
              {headlineAccent}
            </span>
          </h2>

          <p className="text-sm font-light text-zinc-200/85 max-w-sm leading-relaxed">
            {description}
          </p>
        </div>

        <div className="grid grid-cols-2 gap-3 pt-1">
          <div className="rounded-2xl bg-white/10 backdrop-blur-md border border-white/15 px-4 py-3 shadow-[inset_0_1px_0_rgba(255,255,255,0.16)] transition-all duration-300 hover:bg-white/15 hover:-translate-y-0.5">
            <p className="text-[10px] font-light uppercase tracking-[0.16em] text-zinc-300/80">
              {leftCard.label}
            </p>
            <p className="mt-1 text-sm font-light text-white">
              {leftCard.value}
            </p>
          </div>

          <div className="rounded-2xl bg-white/10 backdrop-blur-md border border-white/15 px-4 py-3 shadow-[inset_0_1px_0_rgba(255,255,255,0.16)] transition-all duration-300 hover:bg-white/15 hover:-translate-y-0.5">
            <p className="text-[10px] font-light uppercase tracking-[0.16em] text-zinc-300/80">
              {rightCard.label}
            </p>
            <p className="mt-1 text-sm font-light text-white">
              {rightCard.value}
            </p>
          </div>
        </div>
      </div>
    </aside>
  )
}
